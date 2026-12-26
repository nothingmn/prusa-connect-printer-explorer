// Command prusa-connect-printer-explorer is a Prusa Connect module that indexes
// the files on the printers' own USB sticks and serves a search-first page over
// them: find a file by part of its name, narrow by material or by when it was
// printed, read the settings it was sliced with, and start a print.
//
// # What it is
//
// One process, kind sink, contract 1. It holds one in-memory index per enabled
// printer, built by one background scheduler that walks that printer's storage
// through the host's own device surface, and it serves a Svelte bundle from the
// host as a page in the sidebar. It starts with nothing configured, serves an
// empty index, and does nothing at all until either a printer is visible to the
// caller or the operator writes the per-printer grant.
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
// The paths are relative to the mount, so a caller reaches /files at
// <mount>/files. Every read answers as the person who called it: a printer that
// person may not see is absent from every answer, and a printer that does not exist
// is answered exactly as one that does.
//
// # What this wave holds
//
// The handshake, the manifest, the route table and the pure-logic packages are
// here: the name parser, the search matcher, the history dedupe and join, the
// snapshot and its publisher, both metadata readers, the PrusaLink address rule and
// its Digest request, and the free-space question behind its two build-tagged
// files. The routes themselves answer their refusal and nothing else — the walk,
// the enrichment worker and the page are the next wave — and each handler says so
// in its own words rather than pretending to serve an empty index.
//
// # Settings
//
// module.yaml declares every setting this module reads and the host sends the
// operator's config block on plugin.configure before the first request arrives. No
// setting is read from the environment: a setting an operator cannot see in the
// manifest is a setting nobody can find.
//
// # Errors
//
// faults.go lists every code this module answers with. A refusal a person can see
// is a registered code and its English title, never a bare sentence, because a
// client cannot check a sentence.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/extension"
	"github.com/prusa3d/prusa-connect/sdk/fault"
	"github.com/prusa3d/prusa-connect/sdk/routesapi"
	"github.com/prusa3d/prusa-connect/sdk/wire"
	"github.com/prusa3d/prusa-connect/sdk/wirerpc"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/prusalink"
)

// What this child reports when the host asks it what it is. The name is the
// manifest's, and the version must equal module.yaml's exactly: the host compares
// the two as strings, so a prerelease suffix in either one installs a module that
// never starts.
const (
	name    = "prusa-connect-printer-explorer"
	release = extension.Version("0.1.0")
)

// repository is where a defect is filed: module.yaml's issue_tracker without its
// /issues tail.
const repository = "https://github.com/nothingmn/prusa-connect-printer-explorer"

// openAPI is the fragment describing the routes, with every path relative to the
// mount. The host holds it to routesapi.ParseFragment at launch and serves it
// rebased under the namespace.
//
//go:embed openapi.json
var openAPI []byte

// The process's session and the context everything watches on. They are written
// once in run, before the wire can carry a call.
//
//nolint:gochecknoglobals // the session a module runs inside, by design.
var (
	session    *wirerpc.Conn
	sessionCtx context.Context
)

// running is what a start built. It is nil before plugin.configure and after a
// stop, which is a state every route answers for rather than assumes away.
//
//nolint:gochecknoglobals // one process, one start.
var running atomic.Pointer[app]

// held is the settings this module is running on. It is an atomic value because
// plugin.configure is answered on the wire goroutine and the routes are served on
// others.
//
//nolint:gochecknoglobals // the one piece of state a module has.
var held atomic.Pointer[Settings]

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)

		os.Exit(1)
	}
}

// run writes the handshake line and then serves frames until the host closes the
// channel.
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

// methods is the lifecycle set every child answers, plus the one call that carries
// this module's own HTTP surface.
func methods() wirerpc.Methods {
	return wirerpc.Methods{
		wirerpc.MethodInfo: func(context.Context, wirerpc.Call) (any, error) {
			return routesapi.Describe(
				wirerpc.Info{
					Name:     name,
					Version:  release,
					Contract: wirerpc.Contract,
					// Naming the call is what asks the host for the settings. A module that
					// names none is never configured.
					Serves: []wirerpc.Method{wirerpc.MethodConfigure},
				}, openAPI)
		},
		// The settings and grants the host sends once before the first request.
		wirerpc.MethodConfigure: wirerpc.ConfigureGranted(configure),
		// The host is stopping this module. Anything it started is cancelled and waited
		// for here rather than abandoned.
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
// It makes no network call and sends nothing: the host waits ten seconds on a
// configure, and a start that dialled a printer from here would spend them. What it
// does is what the design's start-up order asks of the settings: apply every
// default, clamp the daily budget with one logged line, validate the PrusaLink
// address's **shape** only, and serve whatever the answer is. A bad address sets the
// off reason and the module runs.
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

// app is one start: everything a running module holds, and the one call that ends
// it. The publisher and the hints are here from the first wave because every later
// one publishes through them, and a route that finds nothing yet must still find the
// same two structures it will find later.
type app struct {
	settings  Settings
	offReason *prusalink.OffReason
	publisher *index.Publisher
	hints     *index.Hints
	dataDir   string
	startedAt time.Time

	cancel context.CancelFunc
	done   chan struct{}
}

// start builds one running module. Nothing here reads a printer: the walk is the
// next wave, and a start that read one would be a ten-second configure.
func start(sent Settings, grants wirerpc.Grants, reason *prusalink.OffReason) *app {
	ctx, cancel := context.WithCancel(sessionCtx)

	next := &app{
		settings:  sent,
		offReason: reason,
		publisher: index.NewPublisher(),
		hints:     index.NewHints(),
		dataDir:   grants.Data,
		startedAt: time.Now().UTC(),
		cancel:    cancel,
		done:      make(chan struct{}),
	}

	logf("settings: printer=%q head read=%t full read=%t daily budget=%d MiB data=%q",
		sent.Printer, sent.headRead(), sent.fullRead(), sent.dailyMiB(), grants.Data)

	if reason != nil {
		logf("PrusaLink is switched off: %s", reason.Sentence)
	}

	go func() {
		defer close(next.done)
		<-ctx.Done()
	}()

	return next
}

// stop ends this start and waits for what it began.
func (a *app) stop() {
	a.cancel()
	<-a.done
}

// runningApp is the start requests answer against, or nil before the first
// configure.
func runningApp() *app {
	return running.Load()
}

// refuse answers one refusal: a registered code as problem+json, never a bare
// sentence.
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

// logf writes one transition line. NFR-8: no per-file line, no per-request line, no
// credential, no file content.
func logf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, name+": "+format+"\n", args...)
}

// stdio is the channel the host already has: its own pipes.
type stdio struct{}

func (stdio) Read(p []byte) (int, error)  { return os.Stdin.Read(p) }
func (stdio) Write(p []byte) (int, error) { return os.Stdout.Write(p) }
func (stdio) Close() error                { return os.Stdin.Close() }
