// Command prusa-connect-printer-explorer is a Prusa Connect module that indexes the files on the
// printers' own USB sticks and serves a search-first page over them: find a file by part of its
// name, narrow by material or by when it was printed, read the settings it was sliced with, and
// start a print.
//
// # What it is
//
// One process, kind sink, contract 1. It holds one in-memory index per enabled printer, built by
// one background scheduler that walks that printer's storage through the host's own device
// surface, and it serves a Svelte bundle from the host as a page in the sidebar. It starts with
// nothing configured, serves an empty index, and does nothing at all until either a printer is
// visible to the caller or the operator writes the per-printer grant.
//
// # The routes
//
//	GET    /printers        the caller's printers, each with its enabled flag and index line
//	POST   /printers        switch one printer's indexing on or off
//	GET    /files           the grid: query, filters, printer filter, sort, page
//	GET    /file            one file, its slicer configuration and its history
//	GET    /live            one printer as the host reports it now, and its running job
//	GET    /printer-state   the printer's own state word, read now
//	GET    /thumbnail       the preview the printer renders from one file
//	POST   /print           start one print, behind a confirmation
//	POST   /reindex         queue a full pass over the printers the caller can see
//	GET    /status          the module's counters, per printer and across the fleet
//
// The paths are relative to the mount, so a caller reaches /files at <mount>/files. Every read
// answers as the person who called it: a printer that person may not see is absent from every
// answer, and a printer that does not exist is answered exactly as one that does.
//
// # The four loops
//
// Nothing in a handler starts a loop or waits on one (FR-60, NFR-2). A start runs four: the event
// subscriber on the module's own principal, the walk that reads one folder at a time, the
// enrichment worker that reads the settings inside files, and the dispatcher that applies what
// arrived to the walk and to the last-known record.
//
// # Settings
//
// module.yaml declares every setting this module reads and the host sends the operator's config
// block on plugin.configure before the first request arrives. No setting is read from the
// environment: a setting an operator cannot see in the manifest is a setting nobody can find.
//
// # Errors
//
// faults.go lists every code this module answers with. A refusal a person can see is a registered
// code and its English title, never a bare sentence, because a client cannot check a sentence.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/accessapi"
	"github.com/prusa3d/prusa-connect/sdk/deviceapi"
	"github.com/prusa3d/prusa-connect/sdk/extension"
	"github.com/prusa3d/prusa-connect/sdk/fault"
	"github.com/prusa3d/prusa-connect/sdk/routesapi"
	"github.com/prusa3d/prusa-connect/sdk/wire"
	"github.com/prusa3d/prusa-connect/sdk/wirerpc"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/bridge"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/enrich"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/fleet"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/guard"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/prusalink"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/store"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/walk"
)

// What this child reports when the host asks it what it is. The name is the manifest's, and the
// version must equal module.yaml's exactly: the host compares the two as strings, so a prerelease
// suffix in either one installs a module that never starts.
const (
	name    = "prusa-connect-printer-explorer"
	release = extension.Version("0.1.0")
)

// namespace is the name the host mounts this module under: the Go module path with its domain in
// reverse. It is this module's own identity in two places — the fault domain its codes are
// registered under, and the instance subject the paste-ready grant request carries.
const namespace = "com.github.aux.nothingmn.prusa-connect-printer-explorer"

// repository is where a defect is filed: module.yaml's issue_tracker without its /issues tail.
const repository = "https://github.com/nothingmn/prusa-connect-printer-explorer"

// connectBase is the address the paste-ready grant request names. The module has no address for
// the server it is installed in, so the request prints the one every deployment this module was
// written for answers on, and the page says so beside it: an operator running elsewhere
// substitutes their own.
const connectBase = "http://localhost:8080"

// openAPI is the fragment describing the routes, with every path relative to the mount. The host
// holds it to routesapi.ParseFragment at launch and serves it rebased under the namespace.
//
//go:embed openapi.json
var openAPI []byte

// The process's session and the context everything watches on. They are written once in run,
// before the wire can carry a call.
//
//nolint:gochecknoglobals // the session a module runs inside, by design.
var (
	session    *wirerpc.Conn
	sessionCtx context.Context
)

// running is what a start built. It is nil before plugin.configure and after a stop, which is a
// state every route answers for rather than assumes away.
//
//nolint:gochecknoglobals // one process, one start.
var running atomic.Pointer[app]

// held is the settings this module is running on. It is an atomic value because plugin.configure
// is answered on the wire goroutine and the routes are served on others.
//
//nolint:gochecknoglobals // the one piece of state a module has.
var held atomic.Pointer[Settings]

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)

		os.Exit(1)
	}
}

// run writes the handshake line and then serves frames until the host closes the channel.
func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	sessionCtx = ctx

	defer func() {
		if current := running.Swap(nil); current != nil {
			current.stop()
		}
	}()

	line, err := wire.Handshake{
		Protocol: wire.ProtocolMajor,
		MinMinor: wire.MinMinor,
		MaxMinor: wire.MaxMinor,
		Address:  wire.StdioAddress,
	}.Line()
	if err != nil {
		return fmt.Errorf("render the handshake: %w", err)
	}

	if _, err = os.Stdout.WriteString(line); err != nil {
		return fmt.Errorf("write the handshake: %w", err)
	}

	serves := wirerpc.Methods{}

	conn, err := wirerpc.NewConn(stdio{}, wirerpc.Options{Role: wirerpc.RoleChild, Methods: serves})
	if err != nil {
		return fmt.Errorf("build the session: %w", err)
	}

	session = conn

	for method, handler := range methods() {
		serves[method] = handler
	}

	logf("%s %s is serving on stdio as pid %d", name, release, os.Getpid())

	if err = conn.Serve(ctx); err != nil {
		return fmt.Errorf("serve: %w", err)
	}

	return nil
}

// methods is the lifecycle set every child answers, plus the one call that carries this module's
// own HTTP surface.
func methods() wirerpc.Methods {
	return wirerpc.Methods{
		wirerpc.MethodInfo: func(context.Context, wirerpc.Call) (any, error) {
			return routesapi.Describe(
				wirerpc.Info{
					Name:     name,
					Version:  release,
					Contract: wirerpc.Contract,
					// Naming the call is what asks the host for the settings. A module that names
					// none is never configured.
					Serves: []wirerpc.Method{wirerpc.MethodConfigure},
				}, openAPI)
		},
		// The settings and grants the host sends once before the first request.
		wirerpc.MethodConfigure: wirerpc.ConfigureGranted(configure),
		// The host is stopping this module. Anything it started is cancelled and waited for here
		// rather than abandoned.
		wirerpc.MethodShutdown: func(context.Context, wirerpc.Call) (any, error) {
			logf("%s was asked to stop", name)

			if current := running.Swap(nil); current != nil {
				current.stop()
			}

			return nil, nil
		},
		routesapi.MethodServe: routesapi.Serve(routes()),
	}
}

// configure turns one settings block into one running module.
//
// It makes no network call and sends nothing: the host waits ten seconds on a configure, and a
// start that dialled a printer from here would spend them. What it does is what the design's
// start-up order asks of the settings: apply every default, clamp the daily budget with one
// logged line, validate the PrusaLink address's **shape** only, and serve whatever the answer is.
// A bad address sets the off reason and the module runs.
func configure(_ context.Context, sent Settings, grants wirerpc.Grants) error {
	prepared, reason, err := sent.check()
	if err != nil {
		return err
	}

	held.Store(&prepared)

	if previous := running.Swap(nil); previous != nil {
		previous.stop()
	}

	next := start(prepared, grants, reason)
	running.Store(next)

	return nil
}

// app is one start: everything a running module holds, and the one call that ends it.
type app struct {
	settings Settings
	// bridges is the five PrusaLink slots: which printer each addresses, and the four
	// preferences an operator changes per bridge (PMC-03).
	bridges   *bridge.Set
	publisher *index.Publisher
	hints     *index.Hints
	store     *store.Store
	fleet     *fleet.Client
	walk      *walk.Scheduler
	enrich    *enrich.Worker
	guard     *guard.Guard
	nonces    *nonceStore
	events    *fleet.Subscriber
	access    *accessapi.Client

	// changes is the dispatcher's mailbox: a subscription callback writes one value and returns,
	// because a callback that waits stalls the host's event stream.
	changes chan fleet.Change
	// materials and models are the two name lists, read from the data directory and kept here so
	// the walk does not read a file per folder.
	namesMu   sync.RWMutex
	materials []string
	models    []string
	// fleetMu serialises a reconcile, so two requests cannot both start a pass for one printer.
	fleetMu sync.Mutex
	// prefsMu serialises a per-bridge preference change, so two presses cannot interleave a
	// read of the slot with the write of the other.
	prefsMu sync.Mutex

	dataDir   string
	startedAt time.Time

	cancel context.CancelFunc
	done   chan struct{}
	wg     sync.WaitGroup
}

// start builds one running module and starts its loops.
//
// The order is the design's §4.1: the store, then the guard, then the publisher, then the four
// loops — event subscriber, scheduler, enrichment worker, dispatcher — and one transition line.
// Nothing here reads a printer: the walk starts its own first pass.
func start(sent Settings, grants wirerpc.Grants, reason *prusalink.OffReason) *app {
	ctx, cancel := context.WithCancel(sessionCtx)

	next := &app{
		settings:  sent,
		publisher: index.NewPublisher(),
		hints:     index.NewHints(),
		dataDir:   grants.Data,
		startedAt: time.Now().UTC(),
		changes:   make(chan fleet.Change, 512),
		cancel:    cancel,
		done:      make(chan struct{}),
	}

	defer func() {
		logf("settings: printer=%q head read=%t full read=%t daily budget=%d MiB data=%q",
			sent.Printer, sent.headRead(), sent.fullRead(), sent.dailyMiB(), grants.Data)
	}()

	if held, err := guard.Load(); err != nil {
		// A guard that does not validate is a table of words that could offer a print the printer
		// will reject. The module still serves: it refuses the print route with a named code
		// rather than offering a button it cannot stand behind.
		logf("the captured device-state table does not validate, so no print can be started: %v", err)
	} else {
		next.guard = held
	}

	nonces, err := newNonceStore()
	if err != nil {
		logf("no key could be read for print confirmations, so no print can be started: %v", err)
	} else {
		next.nonces = nonces
	}

	if next.guard == nil {
		next.guard = guard.None()
	}

	if next.nonces == nil {
		next.nonces = nonceStoreRefusing()
	}

	next.openStore(grants.Data)

	next.access = accessapi.NewClient(session)
	next.fleet = fleet.New(deviceapi.NewClient(session), next.access)

	next.walk = walk.New(next.fleet, next.store, next.publisher, walk.Options{
		Logf:  logf,
		Names: next.nameLists,
		// A staged generation is swapped in only when its walk, its history **and every
		// eligible deep read** have landed (PMC-07, FR-121). The worker is built below and
		// assigned to `next` before the scheduler runs, so this asks it at swap time rather
		// than at construction: without it the third condition answered itself yes, and a
		// generation could go live with none of its files read.
		DeepDone: func(printerID string, versions []string) bool {
			if next.enrich == nil {
				return false
			}

			return next.enrich.Complete(printerID, versions)
		},
	})

	next.bridges = next.bridgeSet(sent, reason)

	next.enrich = enrich.New(nil, next.store, next.publisher, enrich.Options{
		Logf:     logf,
		HeadRead: sent.headRead(),
		FullRead: sent.fullRead(),
		DailyMB:  sent.dailyMiB(),
		Printing: next.printing,
		Applied:  next.walk.ApplyEnrichment,
		// The five slots answer the read path's three questions per printer: is a bridge
		// bound to it, what are its preferences, and has its light pass completed.
		Client:    next.bridges.ClientFor,
		PrefsFor:  next.bridgePrefs,
		LightDone: next.walk.LightComplete,
	})

	// A refusal on a slot is a value, and the module line says so; nothing here stops the
	// module or the index.
	if reason := next.bridges.OffReason(); reason != nil {
		next.enrich.SetOffReason(reason)
	} else {
		next.enrich.SetOffReason(nil)
	}

	next.events = fleet.NewSubscriber(session, cursorOf(next.store), next.dispatch, fleet.Options{Logf: logf})

	// The first reconcile is what makes the enabled set real: it lists the fleet as this module,
	// applies the printer setting and the operator's switches, and publishes each printer's
	// document from disk so an answer one millisecond after start is never an empty index.
	next.reconcile()

	next.wg.Add(1)

	go func() {
		defer next.wg.Done()

		next.walk.Run(ctx)
	}()

	next.wg.Add(1)

	go func() {
		defer next.wg.Done()

		next.enrich.Run(ctx)
	}()

	next.wg.Add(1)

	go func() {
		defer next.wg.Done()

		next.events.Run(ctx)
	}()

	next.wg.Add(1)

	go func() {
		defer next.wg.Done()

		next.applyChanges(ctx)
	}()

	logf("printer list: %d enabled, %d files held", len(next.walk.Printers()), next.heldFiles())

	return next
}

// openStore opens the data directory and prunes what the printer setting excludes.
func (a *app) openStore(dir string) {
	st, err := store.Open(dir)

	switch {
	case errors.Is(err, store.ErrNoDirectory):
		logf("no data directory was granted: the index lives in memory alone and every document write is refused")
	case err != nil:
		logf("the data directory could not be opened, so the index lives in memory alone: %v", err)
	default:
		a.store = st

		if swept := st.SweptTemp(); swept > 0 {
			logf("removed %d leftover download(s) from a previous run", swept)
		}

		// PruneExcluded runs after the settings decode and before anything is published (FR-77).
		removed, pruneErr := st.PruneExcluded(a.settings.Printer, nil)
		if pruneErr != nil {
			logf("the printers the printer setting excludes could not all be removed: %v", pruneErr)
		}

		for _, document := range removed {
			logf("removed %s: the printer setting excludes that printer", document)
		}
	}

	a.loadNames()
}

// loadNames reads the two name lists, which are data (a material the module has never seen is
// read as soon as it is in the list, with no release).
func (a *app) loadNames() {
	materials, models := []string(nil), []string(nil)

	if a.store != nil {
		if held, err := a.store.Materials(); err == nil {
			materials = held
		}

		if held, err := a.store.PrinterModels(); err == nil {
			models = held
		}
	}

	if len(materials) == 0 {
		materials = store.DefaultMaterials
	}

	if len(models) == 0 {
		models = store.DefaultPrinterModels
	}

	a.namesMu.Lock()
	a.materials, a.models = materials, models
	a.namesMu.Unlock()
}

// nameLists answers the two lists the name parser reads.
func (a *app) nameLists() (materials, models []string) {
	a.namesMu.RLock()
	defer a.namesMu.RUnlock()

	return a.materials, a.models
}

// bridgeSet builds the five PrusaLink slots: each address sanitised, each slot bound to a
// printer when one reports that address, and each slot's preferences restored from the
// module's own store over the manifest's defaults (PMC-03, PMC-04, FR-126).
//
// A refused address is a value on its slot and nothing more: the module starts, the index is
// served, and the other four slots read (FR-94, FR-125).
func (a *app) bridgeSet(sent Settings, firstReason *prusalink.OffReason) *bridge.Set {
	defaults := bridge.Defaults{
		HeadRead: sent.headRead(),
		FullRead: sent.fullRead(),
		DailyMB:  sent.dailyMiB(),
	}

	held := bridge.New(defaults, sent.Slots(), prusalink.Options{})

	if a.store != nil {
		if stored, err := a.store.Bridges(); err != nil {
			logf("the per-bridge preferences could not be read, so every bridge runs on the manifest's values: %v", err)
		} else {
			held.Restore(stored, enrich.ClampDailyMB)
		}
	}

	for _, slot := range held.Views(nil, nil) {
		if slot.State != bridge.StateRefused {
			continue
		}

		logf("PrusaLink slot %d is switched off: %s", slot.Slot, slot.Status)
	}

	if firstReason != nil {
		logf("PrusaLink is switched off: %s", firstReason.Sentence)
	}

	return held
}

// bridgePrefs answers one printer's bridge preferences as the enrichment worker reads them.
func (a *app) bridgePrefs(printerID string) (enrich.Prefs, bool) {
	held, ok := a.bridges.PrefsFor(printerID)
	if !ok {
		return enrich.Prefs{}, false
	}

	return enrich.Prefs{HeadRead: held.HeadRead, FullRead: held.FullRead, DailyMB: held.DailyMB}, true
}

// bindBridges is the address rule's second stage, run on every fleet answer and every device
// record change: a slot binds when a printer reports its address, and a host that matched
// nothing binds as soon as something does (PMC-04).
func (a *app) bindBridges(reported map[string]string) {
	visible, err := a.visiblePrinters()
	if err != nil {
		logf("the printer names could not be read while binding PrusaLink addresses: %v", err)
	}

	a.bridges.Bind(reported, visible)

	if reason := a.bridges.OffReason(); reason != nil {
		a.enrich.SetOffReason(reason)
	} else {
		a.enrich.SetOffReason(nil)
	}
}

// visiblePrinters answers the printers this module may index, by id and display name, which is
// what a bridge's answer names beside the slot it is bound to.
func (a *app) visiblePrinters() (map[string]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), fleetReadTimeout)
	defer cancel()

	seen, err := a.fleet.List(ctx, modulePrincipal)
	if err != nil {
		return nil, err
	}

	held := make(map[string]string, len(seen))

	for _, printer := range seen {
		held[printer.ID] = printer.Name
	}

	return held, nil
}

// reconcile asks the host which printers this module may see, applies the operator's switches and
// the printer setting, and makes the scheduler hold exactly that set.
func (a *app) reconcile() {
	a.fleetMu.Lock()
	defer a.fleetMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), fleetReadTimeout)
	defer cancel()

	// The module's own fleet, not a caller's: what it may index is what its own grant names.
	seen, err := a.fleet.List(ctx, modulePrincipal)
	if err != nil {
		logf("the printer list could not be read as this module, so nothing new is indexed yet: %v", err)

		return
	}

	off := map[string]bool{}

	if a.store != nil {
		if held, readErr := a.store.Enabled(); readErr == nil {
			off = held
		}
	}

	setting := strings.TrimSpace(a.settings.Printer)
	enabled := make([]string, 0, len(seen))
	reported := make(map[string]string, len(seen))

	for _, printer := range seen {
		if printer.LANIPv4 != "" {
			reported[printer.ID] = printer.LANIPv4
		}

		if setting != "" && setting != printer.ID {
			continue
		}

		if !store.EnabledFor(off, printer.ID) {
			continue
		}

		enabled = append(enabled, printer.ID)
	}

	// The address rule's second stage: every slot binds to the printer whose lan_ipv4 equals
	// its host, and a host that matches nothing says so on its own slot.
	a.bindBridges(reported)

	if err = a.walk.Sync(enabled); err != nil {
		logf("%v", err)
	}

	for _, printer := range seen {
		if _, known := a.fleet.Record(printer.ID); known {
			continue
		}

		// A printer nobody has observed yet is remembered as connected and idle, which is the
		// permissive side of the record rule: a row's button works until a fresh fact says it
		// would not.
		a.fleet.Remember(printer.ID, fleet.LastKnown{Connected: printer.Connected, State: printer.State, At: time.Now().UTC()})
	}
}

// modulePrincipal is the empty principal: this module's own work, resolved by the host against
// the instance's own principal.
const modulePrincipal = ""

// reportedAddresses answers every printer this module can see with the address it reports,
// which is the map the bridge binding is decided on.
func (a *app) reportedAddresses() map[string]string {
	ctx, cancel := context.WithTimeout(context.Background(), fleetReadTimeout)
	defer cancel()

	seen, err := a.fleet.List(ctx, modulePrincipal)
	if err != nil {
		logf("the printer addresses could not be re-read while binding PrusaLink slots: %v", err)
	}

	held := make(map[string]string, len(seen))

	for _, printer := range seen {
		if printer.LANIPv4 != "" {
			held[printer.ID] = printer.LANIPv4
		}
	}

	return held
}

// queueEnabled re-reconciles after a switch, which is what starts or stops one printer.
func (a *app) queueEnabled() { a.reconcile() }

// printing answers whether one printer has a job running, which the enrichment worker asks before
// every read.
func (a *app) printing(printerID string) bool {
	if state, known := a.walk.StateOf(printerID); known {
		return state.Printing
	}

	return false
}

// heldFiles is how many files every snapshot holds, for the one transition line.
func (a *app) heldFiles() int {
	total := 0

	for _, id := range a.publisher.IDs() {
		if snapshot, present := a.publisher.Get(id); present && snapshot != nil {
			total += len(snapshot.Files)
		}
	}

	return total
}

// dispatch is the subscription's sink: it hands one frame to the dispatcher and returns, because
// a callback that waits stalls the host's event stream.
func (a *app) dispatch(change fleet.Change) {
	select {
	case a.changes <- change:
	default:
		// The mailbox is full, which is a walk that has fallen a long way behind. Dropping one
		// frame costs a folder read that the next pass makes anyway.
		logf("printer=%s: the event mailbox is full, so one frame was dropped", change.PrinterID)
	}
}

// applyChanges is the dispatcher: what arrived, applied to the walk and to the last-known record.
func (a *app) applyChanges(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case change := <-a.changes:
			a.apply(ctx, change)
		}
	}
}

// apply folds one frame into the two places it matters.
func (a *app) apply(ctx context.Context, change fleet.Change) {
	switch change.Kind {
	case fleet.RecordChanged:
		if change.Record == nil {
			return
		}

		known, present := a.fleet.Record(change.PrinterID)
		if !present {
			known = fleet.LastKnown{}
		}

		known.Connected = change.Record.Connected
		known.At = change.At

		if change.Record.State != "" {
			known.State = change.Record.State
		}

		if change.Record.Retired {
			a.fleet.Forget(change.PrinterID)
			a.walk.Apply(ctx, change)

			return
		}

		a.fleet.Remember(change.PrinterID, known)

		// The host binding is re-checked on every record change, because a printer that starts
		// reporting its address is what turns the address rule from a refusal into a match.
		if change.Record.LANIPv4 != "" {
			// One printer just started reporting its address: the slot that names it binds
			// here, which is what turns "no printer reports this address" into a bound bridge.
			a.bindBridges(a.reportedAddresses())
		}
	case fleet.JobStarted:
		known, present := a.fleet.Record(change.PrinterID)
		if !present {
			known = fleet.LastKnown{Connected: true}
		}

		if change.Job != nil {
			known.JobID = change.Job.JobID
			known.JobPath = change.Job.Path
		}

		known.At = change.At
		a.fleet.Remember(change.PrinterID, known)
	case fleet.JobSettled:
		known, present := a.fleet.Record(change.PrinterID)
		if present {
			known.JobID = ""
			known.JobPath = ""
			known.At = change.At
			a.fleet.Remember(change.PrinterID, known)
		}
	}

	a.walk.Apply(ctx, change)
}

// stop ends one start and waits for what it began.
func (a *app) stop() {
	a.cancel()

	ended := make(chan struct{})

	go func() {
		a.wg.Wait()
		close(ended)
	}()

	select {
	case <-ended:
	case <-time.After(2 * time.Second):
		// A goroutine still working after two seconds is one holding a socket the host is about
		// to close. Waiting for ever here would be a stop that never answers.
	}

	close(a.done)
}

// runningApp is the start requests answer against, or nil before the first configure.
func runningApp() *app {
	return running.Load()
}

// cursorOf is the store as the subscriber reads the stream's place through, and nil for a module
// with no directory: such a module starts at the head of the stream every time, which is the same
// rule a first start follows.
func cursorOf(st *store.Store) fleet.Cursor {
	if st == nil {
		return nil
	}

	return st
}

// decode reads one JSON body, refusing one this module cannot read and one larger than
// routesapi carries.
func decode(w http.ResponseWriter, r *http.Request, into any) error {
	r.Body = http.MaxBytesReader(w, r.Body, routesapi.MaxModuleBody)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(into); err != nil {
		return fmt.Errorf("the body could not be read: %w", err)
	}

	return nil
}

// refuse answers one refusal: a registered code as problem+json, never a bare sentence.
func refuse(w http.ResponseWriter, r *http.Request, raised *fault.Fault) {
	problem := raised.ProblemJSON(r.URL.Path)

	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(problem.Status)

	_ = json.NewEncoder(w).Encode(problem)
}

// answer writes one JSON body.
func answer(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if body == nil {
		return
	}

	_ = json.NewEncoder(w).Encode(body)
}

// logf writes one transition line. NFR-8: no per-file line, no per-request line, no credential, no
// file content.
func logf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, name+": "+format+"\n", args...)
}

// stdio is the channel the host already has: its own pipes.
type stdio struct{}

func (stdio) Read(p []byte) (int, error)  { return os.Stdin.Read(p) }
func (stdio) Write(p []byte) (int, error) { return os.Stdout.Write(p) }
func (stdio) Close() error                { return os.Stdin.Close() }
