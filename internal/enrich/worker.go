package enrich

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/gcode"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/prusalink"
)

// The two reads this worker makes, as counters are keyed.
const (
	sourceHead = "head"
	sourceFull = "full"
)

// The two extensions the reads apply to, and nothing else: a .gcode file is read whole for
// the settings at its end, and a .bgcode file is read at its head for the blocks it carries.
const (
	extensionBGCode = "bgcode"
	extensionGCode  = "gcode"
)

// MaxAttempts is how many times one version is tried before it is left for a later release
// rather than retried for ever. A file the printer answers 404 for is not going to appear
// because the worker asked a fourth time.
const MaxAttempts = 3

// The sentences the worker stores as its own reason when a read cannot be counted.
const (
	// sentenceNoPrinter is the address naming a printer this build cannot see.
	sentenceNoPrinter = "the PrusaLink address names a printer this module cannot see"
	// sentenceIncomplete is a read whose document is not the whole of the file's metadata: kept
	// and marked, asked again, and after MaxAttempts left alone with this sentence on its page.
	sentenceIncomplete = "the read stopped before the file's metadata was whole, so it is not read again"
)

// Printer is the part of a snapshot this worker reads: which files exist, at which version,
// and whether one of them is printing now.
type Printer interface {
	Get(printerID string) (*index.Snapshot, bool)
	IDs() []string
}

// Store is the part of the data directory the worker writes: its own document, one raw
// document per read version, and the one temporary file.
type Store interface {
	ReadEnrich(printerID string) (index.EnrichDocument, error)
	WriteEnrich(printerID string, doc index.EnrichDocument) error
	WriteDoc(printerID string, raw gcode.RawDocument) error
	// ReadDoc answers one version's stored raw document, and false for a version no read has
	// written. It is how the worker asks whether a version it is told was read really was
	// (PMC-08): the completed list is a cache of that answer, and a document that is not whole
	// disagrees with it.
	ReadDoc(printerID, versionKey string) (gcode.RawDocument, bool, error)
	NewTempFile() (*os.File, error)
}

// Prefs is the four values one bridge's preferences decide, as the worker reads them: the two
// reads and the day's budget.
type Prefs struct {
	HeadRead bool
	FullRead bool
	DailyMB  int
}

// Options is how a worker is built.
type Options struct {
	// Logf takes one transition line. Nil logs nothing.
	Logf func(format string, args ...any)
	// Now replaces the clock a test measures with.
	Now func() time.Time
	// HeadRead is enrich_from_prusalink: the .bgcode head read. It is the default a bridge
	// starts from, and the answer for a printer no bridge names.
	HeadRead bool
	// FullRead is enrich_gcode_full_read: the whole-file .gcode read.
	FullRead bool
	// DailyMB is enrich_gcode_daily_mb, already clamped by the settings decode.
	DailyMB int
	// Client answers the PrusaLink client bound to one printer, and false when no enabled
	// bridge addresses it. It is what makes five slots one answer at the read site: the worker
	// asks per printer and never holds one client of its own (PMC-03).
	Client func(printerID string) (*prusalink.Client, bool)
	// PrefsFor answers one printer's bridge preferences, and false when no bridge names it. Nil
	// means every printer starts from the three values above.
	PrefsFor func(printerID string) (Prefs, bool)
	// LightDone answers whether one printer's light pass has completed, which is what unlocks
	// its deep reads (PMC-05). Nil unlocks them at once, which is what a test wants.
	LightDone func(printerID string) bool
	// Printing answers whether one printer has a job running. A read never starts while it
	// does; the pause is about the metadata passes, not about the picture.
	Printing func(printerID string) bool
	// Applied takes one finished read, so the walk can put its state on the record and
	// publish. The worker never writes the index document itself, and the version travels with
	// it so a file re-uploaded during the read is not given the old file's settings.
	Applied func(applied Applied)
}

// Counters is what /status reports: requests and bytes per source, per printer, and how deep
// the queue is.
type Counters struct {
	Head       Source `json:"head"`
	Full       Source `json:"full"`
	QueueDepth int    `json:"queue_depth"`
	Skipped    int    `json:"skipped"`
}

// Applied is one finished read, as the walk hears about it.
type Applied struct {
	PrinterID   string
	Path        string
	Version     string
	State       string
	Keys        int
	SHA256      *string
	Tools       []int
	ToolChanges *int
	// Derived is what the document says about the file in the record's own fields: the model,
	// the material, the nozzle, the layer height, the filament and the estimated time. A
	// name-derived value is never replaced by one of these (FR-86); they fill the gaps.
	Derived Fields
}

// Fields is the handful of facts a read yields that the record itself carries, so a details
// answer can state them without loading the raw document.
type Fields struct {
	PrinterModel     *string
	Material         *string
	NozzleMM         *float64
	LayerHeightMM    *float64
	FilamentGrams    *float64
	EstimatedSeconds *int64
}

// Source is one read's tally.
type Source struct {
	Requests int   `json:"requests"`
	Bytes    int64 `json:"bytes"`
}

// printerCounters is one printer's own tally.
type printerCounters struct {
	head Source
	full Source
}

// Worker is the enrichment loop.
type Worker struct {
	client *prusalink.Client
	store  Store
	where  Printer
	logf   func(format string, args ...any)
	now    func() time.Time
	opts   Options

	mu    sync.Mutex
	off   *prusalink.OffReason
	bound map[string]bool
	// refused is the printers whose own PrusaLink refused the login. With five bridges a
	// refusal is one bridge's, so it stops that printer's reads and no other's.
	refused  map[string]bool
	counters map[string]*printerCounters
	order    []string
	next     int
	reads    int
	failures int
	// forgotten is the printers whose completed list has already been held up against the
	// documents on disk, so that sweep runs once per printer per process (PMC-08).
	forgotten map[string]bool
	// wholeDocs caches one version's answer to "is its stored document whole?", keyed by printer
	// and version, so neither the sweep nor a generation's wait re-reads a document.
	wholeDocs map[string]bool
}

// New returns a worker over one PrusaLink client, one data directory and one snapshot
// source. A nil client is enrichment switched off, which is a state and not a failure: the
// worker holds the reason and logs it once.
func New(client *prusalink.Client, st Store, where Printer, options Options) *Worker {
	held := &Worker{
		client:    client,
		store:     st,
		where:     where,
		logf:      options.Logf,
		now:       options.Now,
		opts:      options,
		bound:     map[string]bool{},
		refused:   map[string]bool{},
		counters:  map[string]*printerCounters{},
		forgotten: map[string]bool{},
		wholeDocs: map[string]bool{},
	}

	if held.logf == nil {
		held.logf = func(string, ...any) {}
	}

	if held.now == nil {
		held.now = time.Now
	}

	if client == nil {
		held.off = &prusalink.OffReason{
			Code:     prusalink.ReasonNoAddress,
			Sentence: "no PrusaLink address is set, so the settings inside files are not read",
		}
	}

	return held
}

// OffReason is why enrichment is not reading anything, and nil when it is.
func (w *Worker) OffReason() *prusalink.OffReason {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.off
}

// SetOffReason records one reason enrichment stopped, or nil when it may read.
func (w *Worker) SetOffReason(reason *prusalink.OffReason) {
	w.mu.Lock()
	defer w.mu.Unlock()

	changed := (w.off == nil) != (reason == nil) || (reason != nil && w.off != nil && w.off.Code != reason.Code)

	w.off = reason

	if changed && reason != nil {
		w.logf("PrusaLink is switched off: %s", reason.Sentence)
	}
}

// Bind is the address rule's second stage: the address belongs to the printer whose reported
// lan_ipv4 equals it, and every other printer has enrichment off with a reason that says so.
//
// It runs on the first fleet answer, again before every pass and on every
// device.record.changed, and a match **clears** the reason, so an address refused while no
// printer had answered starts working as soon as one does (§11.2).
func (w *Worker) Bind(reported map[string]string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.client == nil {
		return
	}

	address := w.client.Address()
	claimed := ""

	for id, host := range reported {
		if address.Claims(host) {
			claimed = id

			break
		}
	}

	if claimed == "" {
		w.off = &prusalink.OffReason{Code: prusalink.ReasonHost, Sentence: sentenceNoPrinter}
		w.bound = map[string]bool{}

		return
	}

	// One address serves one printer, and this map is what the read path consults.
	w.bound = map[string]bool{claimed: true}
	w.off = nil
}

// BoundTo reports whether the configured address is bound to this printer, which is the whole of
// whether the thumbnail route can relay for it.
func (w *Worker) BoundTo(printerID string) bool { return w.boundTo(printerID) }

// boundTo reports whether the address was bound to this printer, and whether the binding has
// been decided at all.
func (w *Worker) boundTo(printerID string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.bound[printerID]
}

// Counters answers one printer's tally, and the queue's depth.
func (w *Worker) Counters(printerID string) Counters {
	w.mu.Lock()
	held := w.counters[printerID]
	w.mu.Unlock()

	out := Counters{}

	if held != nil {
		out.Head, out.Full = held.head, held.full
	}

	if w.store != nil {
		if doc, err := w.store.ReadEnrich(printerID); err == nil {
			out.QueueDepth = len(doc.Queue)
			out.Skipped = len(doc.Skipped)
		}
	}

	return out
}

// Totals answers the module-wide tally, which /status prints beside the per-printer rows.
func (w *Worker) Totals() Source {
	w.mu.Lock()
	defer w.mu.Unlock()

	held := Source{}

	for _, one := range w.counters {
		held.Requests += one.head.Requests + one.full.Requests
		held.Bytes += one.head.Bytes + one.full.Bytes
	}

	return held
}

// refuse records that one printer's PrusaLink refused the credential.
func (w *Worker) refuse(printerID string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.refused == nil {
		w.refused = map[string]bool{}
	}

	w.refused[printerID] = true
}

// refusedTo reports whether one printer refused the credential.
func (w *Worker) refusedTo(printerID string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.refused[printerID]
}

// Complete answers whether every one of these file versions has had the read a rebuilt
// generation waits for (PMC-07).
//
// Only the head read is waited on: it is the tier that runs by default and the one whose
// absence would leave a page without its model and material. A whole-file `.gcode` read is
// opportunistic by design — it is off unless the operator turns it on, and it stops at a daily
// budget — so it never holds a generation back; what it has read carries across the swap
// because the enrichment document is per printer and not per generation.
func (w *Worker) Complete(printerID string, versions []string) bool {
	if w.store == nil {
		return true
	}

	doc, err := w.store.ReadEnrich(printerID)
	if err != nil {
		// A document that cannot be read is not evidence that the reads are done.
		return false
	}

	done := make(map[string]bool, len(doc.Completed))

	for _, key := range doc.Completed {
		done[key] = true
	}

	snapshot, present := w.where.Get(printerID)
	if !present || snapshot == nil {
		return false
	}

	prefs := w.prefsFor(printerID)

	for _, key := range versions {
		record, known := recordForKey(snapshot, key)
		if !known {
			// A version the live index does not hold is one this worker could not have read
			// from it, so it is not this question's business: the staged generation knows it
			// exists, and its own read is what the queue carries.
			continue
		}

		kind, wanted := kindOf(record, prefs)
		if !wanted || kind != index.KindHead {
			continue
		}

		if doc.Skipped[key] != "" {
			continue
		}

		// A version the completed list holds whose stored document is not whole has not been
		// read: the generation waits for the read that reaches the metadata prefix (PMC-08).
		if done[key] && w.wholeDocument(printerID, key) {
			continue
		}

		return false
	}

	return true
}

// wholeDocument answers whether one version's stored document is the whole of the metadata the
// file carries, and caches the answer (PMC-08).
//
// A document that is not there, and a document that cannot be read, are both "no": neither is
// evidence that the version was read, and asking a second time is cheaper than believing a
// cache. The cache exists because a staged generation asks this question once per eligible
// version and the sweep asks it once per completed one.
func (w *Worker) wholeDocument(printerID, key string) bool {
	if w.store == nil {
		return true
	}

	cacheKey := printerID + "|" + key

	w.mu.Lock()
	held, known := w.wholeDocs[cacheKey]
	w.mu.Unlock()

	if known {
		return held
	}

	raw, present, err := w.store.ReadDoc(printerID, key)
	if err != nil || !present {
		return false
	}

	whole := raw.Whole()
	w.remember(printerID, key, whole)

	return whole
}

// remember records whether one version's stored document is whole, which is what keeps a read
// this worker has just made from being judged by the document it replaced (PMC-08).
func (w *Worker) remember(printerID, key string, whole bool) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.wholeDocs[printerID+"|"+key] = whole
}

// forgetIncomplete takes the versions whose stored document is not a whole parse off the
// completed list, so the queue carries them again (PMC-08).
//
// The completed list is a cache of "this version has been read", and a build that stopped before
// the metadata prefix was whole wrote entries that were never true: the live instance answered
// 661 documents with two keys each, `complete: false`, and a queue of five paths the printer no
// longer had — a version in that list is never asked for again (FR-83), so the fixed reader could
// not reach a single file on the stick. The stored document is the authority, and this is where
// the two are reconciled.
//
// It runs once per printer per process. After it has run, a read that is not whole never enters
// the completed list again, so there is nothing left to forget.
func (w *Worker) forgetIncomplete(printerID string, doc *index.EnrichDocument) {
	w.mu.Lock()
	seen := w.forgotten[printerID]
	w.forgotten[printerID] = true
	w.mu.Unlock()

	if seen || w.store == nil {
		return
	}

	kept := make([]string, 0, len(doc.Completed))

	for _, key := range doc.Completed {
		if w.wholeDocument(printerID, key) {
			kept = append(kept, key)
		}
	}

	dropped := len(doc.Completed) - len(kept)
	if dropped == 0 {
		return
	}

	doc.Completed = kept

	w.logf("printer=%s: %d versions were stored without reaching the metadata prefix, so they are queued again",
		printerID, dropped)
}

// recordForKey answers the snapshot record one version key names.
func recordForKey(snapshot *index.Snapshot, key string) (index.FileRecord, bool) {
	for at := range snapshot.Files {
		if index.VersionKey(snapshot.Files[at]) == key {
			return snapshot.Files[at], true
		}
	}

	return index.FileRecord{}, false
}

// Reads is how many files this worker has read since it started, which a test asserts and
// /status reports as part of the counters.
func (w *Worker) Reads() int {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.reads
}

// Failures is how many reads failed since this worker started.
func (w *Worker) Failures() int {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.failures
}

// Run is the loop: one file at a time, one printer at a time, until ctx ends.
//
// A failure never ends it. An address the printer refuses, a login that fails and a printer
// that does not answer are all states this worker remembers and reports; the module keeps
// serving and prints keep working (FR-94, AC-20).
func (w *Worker) Run(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}

		if !w.Tick(ctx) {
			select {
			case <-ctx.Done():
				return
			case <-time.After(idleWait):
			}
		}
	}
}

// idleWait is how long the loop waits when there is nothing to read.
const idleWait = 10 * time.Second

// Tick makes at most one read and answers whether it made one. It is what Run calls, and it is
// exported so a test can drive the worker without a clock.
//
// The three questions are asked per printer, because each printer has its own bridge: is a
// bridge bound to it, has its light pass completed, and is it printing (PMC-03, PMC-05).
func (w *Worker) Tick(ctx context.Context) bool {
	if w.store == nil || w.where == nil {
		return false
	}

	// One client means one bridge: a reason that stopped it stopped the whole worker. With a
	// provider the answer is per printer, and the module-level reason is only what /status says.
	if w.opts.Client == nil && w.OffReason() != nil {
		return false
	}

	ids := w.rotation()

	for _, printerID := range ids {
		if ctx.Err() != nil {
			return false
		}

		if _, bound := w.clientFor(printerID); !bound {
			continue
		}

		if w.refusedTo(printerID) {
			// This printer's own PrusaLink refused the credential: retrying it three hundred
			// times hammers a login that will not answer differently.
			continue
		}

		if w.opts.LightDone != nil && !w.opts.LightDone(printerID) {
			// The deep tier starts after the light pass completes: there is no point reading the
			// settings inside files whose file list has not been published yet.
			continue
		}

		if w.opts.Printing != nil && w.opts.Printing(printerID) {
			// No read while that printer prints: one printer at a time, and a read never
			// competes with a job for the printer's own time (§11.4).
			continue
		}

		if w.readOne(ctx, printerID) {
			return true
		}
	}

	return false
}

// rotation answers the printers to consider, in a stable order rotated by one each pass so
// one printer cannot starve another.
func (w *Worker) rotation() []string {
	held := w.where.IDs()

	sort.Strings(held)

	w.mu.Lock()
	defer w.mu.Unlock()

	if len(held) == 0 {
		return nil
	}

	start := w.next % len(held)
	w.next++

	out := make([]string, 0, len(held))
	out = append(out, held[start:]...)
	out = append(out, held[:start]...)

	return out
}

// clientFor answers the PrusaLink client one printer's reads go through: the bridge's own
// client when the module supplies one, and the single client a test built otherwise.
func (w *Worker) clientFor(printerID string) (*prusalink.Client, bool) {
	if w.opts.Client != nil {
		return w.opts.Client(printerID)
	}

	if w.client == nil || !w.boundTo(printerID) {
		return nil, false
	}

	return w.client, true
}

// prefsFor answers the preferences one printer is read under: its bridge's, or the three
// values this worker was built with.
func (w *Worker) prefsFor(printerID string) Prefs {
	if w.opts.PrefsFor != nil {
		if held, ok := w.opts.PrefsFor(printerID); ok {
			return held
		}
	}

	return Prefs{HeadRead: w.opts.HeadRead, FullRead: w.opts.FullRead, DailyMB: w.opts.DailyMB}
}

// readOne makes one read for one printer, and answers whether it made one.
func (w *Worker) readOne(ctx context.Context, printerID string) bool {
	snapshot, ok := w.where.Get(printerID)
	if !ok || snapshot == nil {
		return false
	}

	doc, err := w.store.ReadEnrich(printerID)
	if err != nil {
		w.logf("printer=%s: the enrichment document could not be read: %v", printerID, err)

		return false
	}

	client, bound := w.clientFor(printerID)
	if !bound {
		return false
	}

	w.rebuild(printerID, &doc, snapshot, w.prefsFor(printerID))

	item, ok := w.pick(&doc, printerID)
	if !ok {
		return false
	}

	record, present := snapshot.File(item.Path)
	if !present {
		// The file left between the queue being built and the read being chosen. Dropping the
		// item is honest: there is nothing to read.
		w.drop(&doc, item)

		return false
	}

	if item.Kind == index.KindFull && w.tooLarge(sizeOf(*record), w.prefsFor(printerID)) {
		w.skip(&doc, item, "this file is larger than the deep read's whole daily budget")
		w.save(printerID, doc)

		return true
	}

	w.perform(ctx, printerID, client, *record, item, &doc)

	return true
}

// rebuild makes the document's queue hold exactly the versions the snapshot still carries
// that have not been read: a file whose version changed re-enters, and a file that left takes
// its item with it.
func (w *Worker) rebuild(printerID string, doc *index.EnrichDocument, snapshot *index.Snapshot, prefs Prefs) {
	// A completed entry is only worth what the document behind it says (PMC-08): a version
	// stored by a reader that stopped short of the metadata prefix goes back on the queue here.
	w.forgetIncomplete(printerID, doc)

	completed := make(map[string]bool, len(doc.Completed))
	for _, key := range doc.Completed {
		completed[key] = true
	}

	queued := make(map[string]index.EnrichItem, len(doc.Queue))
	for _, item := range doc.Queue {
		queued[item.VersionKey] = item
	}

	wanted := make([]index.EnrichItem, 0, len(snapshot.Files))

	for _, record := range snapshot.Files {
		kind, ok := kindOf(record, prefs)
		if !ok {
			continue
		}

		key := index.VersionKey(record)
		if completed[key] || doc.Skipped[key] != "" {
			continue
		}

		item := index.EnrichItem{
			Path:       record.Path,
			VersionKey: key,
			SizeBytes:  record.SizeBytes,
			Kind:       kind,
		}

		if held, seen := queued[key]; seen {
			item.Attempts, item.LastError = held.Attempts, held.LastError
		}

		wanted = append(wanted, item)
	}

	sort.SliceStable(wanted, func(a, b int) bool {
		return before(snapshot, wanted[a], wanted[b])
	})

	doc.Queue = wanted
}

// before is the queue order (§11.4, §11.5): the files this person actually prints first, then
// the newest uploads, then by path so two runs agree.
func before(snapshot *index.Snapshot, a, b index.EnrichItem) bool {
	left, leftOK := snapshot.File(a.Path)
	right, rightOK := snapshot.File(b.Path)

	switch {
	case leftOK && rightOK && left.LastPrintedAt != nil && right.LastPrintedAt != nil:
		if !left.LastPrintedAt.Equal(*right.LastPrintedAt) {
			return left.LastPrintedAt.After(*right.LastPrintedAt)
		}
	case leftOK && rightOK && (left.LastPrintedAt == nil) != (right.LastPrintedAt == nil):
		return left.LastPrintedAt != nil
	}

	if leftOK && rightOK && !left.Modified.Equal(right.Modified) {
		return left.Modified.After(right.Modified)
	}

	return a.Path < b.Path
}

// kindOf answers which read one record wants under one bridge's preferences, and false for a
// file neither read applies to.
func kindOf(record index.FileRecord, prefs Prefs) (string, bool) {
	switch record.Extension {
	case extensionBGCode:
		if prefs.HeadRead {
			return index.KindHead, true
		}
	case extensionGCode:
		if prefs.FullRead {
			return index.KindFull, true
		}
	}

	return "", false
}

// pick answers the next item to read: the first in the queue whose read may start now.
func (w *Worker) pick(doc *index.EnrichDocument, printerID string) (index.EnrichItem, bool) {
	prefs := w.prefsFor(printerID)

	budget := NewBudget(prefs.DailyMB)
	budget.Spent = doc.SpentToday

	for _, item := range doc.Queue {
		if item.Attempts >= MaxAttempts {
			// A version tried three times is left for a later release: a printer that
			// answered 404 is not going to change its mind on a fourth ask.
			continue
		}

		if item.Kind == index.KindFull && w.tooLarge(item.SizeBytes, prefs) {
			// A file larger than a whole day's budget is never started, and the item is answered so
			// the caller records why rather than retrying it for ever (FR-83).
			return item, true
		}

		if item.Kind == index.KindFull && !budget.Fits(item.SizeBytes, w.now()) {
			// The day's budget is spent. The next item may still fit it, so this pass moves on.
			continue
		}

		return item, true
	}

	return index.EnrichItem{}, false
}

// tooLarge reports whether a file can never be read at one bridge's budget (FR-83).
func (w *Worker) tooLarge(size int64, prefs Prefs) bool {
	return NewBudget(prefs.DailyMB).LargerThanADay(size)
}

// perform makes one read and applies it: the document on disk, the counters, and the record's
// own state through the walk.
func (w *Worker) perform(
	ctx context.Context, printerID string, client *prusalink.Client,
	record index.FileRecord, item index.EnrichItem, doc *index.EnrichDocument,
) {
	held, err := w.read(ctx, printerID, client, record, item)

	if err != nil {
		item.Attempts++
		item.LastError = err.Error()

		// A whole-file read the printer could not deliver inside the client's deadline is not tried
		// again: the next ask starts the same download from the beginning. The live instance showed
		// what three asks cost — one 90 MB .gcode re-downloaded a megabyte at a time, three times,
		// while every folder read of the walk waited behind it on the same printer, which fell to
		// three reads a minute. The version is left unread and its page says so.
		if item.Kind == index.KindFull && errors.Is(err, prusalink.ErrOffline) {
			item.Attempts = MaxAttempts
		}

		for at := range doc.Queue {
			if doc.Queue[at].VersionKey == item.VersionKey {
				doc.Queue[at] = item
			}
		}

		w.mu.Lock()
		w.failures++
		w.mu.Unlock()

		w.logf("printer=%s file=%q: the %s read failed (%v)", printerID, record.Path, item.Kind, err)

		if errors.Is(err, prusalink.ErrRefused) {
			// A refused login is not this file's fault, and retrying it three hundred times
			// hammers the printer's own login: the reason goes on the module and this printer
			// stops being read until the settings or the address change.
			w.refuse(printerID)
			w.SetOffReason(&prusalink.OffReason{Code: prusalink.ReasonLogin, Sentence: "PrusaLink refused the username and password"})
		}

		w.save(printerID, *doc)

		return
	}

	if !held.Whole {
		w.incomplete(printerID, record, item, held, doc)

		return
	}

	w.remember(printerID, item.VersionKey, true)

	doc.Completed = append(doc.Completed, item.VersionKey)
	delete(doc.Skipped, item.VersionKey)

	for at := len(doc.Queue) - 1; at >= 0; at-- {
		if doc.Queue[at].VersionKey == item.VersionKey {
			doc.Queue = append(doc.Queue[:at], doc.Queue[at+1:]...)
		}
	}

	if item.Kind == index.KindFull && item.SizeBytes > 0 {
		budget := NewBudget(w.prefsFor(printerID).DailyMB)
		budget.Spent = doc.SpentToday
		budget.Spend(item.SizeBytes, w.now())
		doc.SpentToday = budget.Spent
	}

	w.save(printerID, *doc)

	if w.opts.Applied != nil {
		w.opts.Applied(Applied{
			PrinterID:   printerID,
			Path:        record.Path,
			Version:     record.Version,
			State:       held.State,
			Keys:        held.Keys,
			SHA256:      held.SHA256,
			Tools:       held.Tools,
			ToolChanges: held.Changes,
			Derived:     held.Derived,
		})
	}

	w.logf("printer=%s file=%q: read its %s metadata (%d keys)", printerID, record.Path, item.Kind, held.Keys)
}

// incomplete applies a read whose document is not the whole of the file's metadata (PMC-08).
//
// The document is stored and marked — that has already happened — and what it does hold goes on
// the record, so a page is never blanker for the retry. What it does not do is count as the read:
// the version keeps its place in the queue and is asked again, because the same 64 KiB that
// stopped a build short of the metadata prefix is enough for this reader to reach it. After
// MaxAttempts it is skipped with the sentence its own page shows, so the queue settles rather than
// asking a printer for ever for a file whose metadata cannot fit in one head.
func (w *Worker) incomplete(
	printerID string, record index.FileRecord, item index.EnrichItem, held readOutcome, doc *index.EnrichDocument,
) {
	item.Attempts++
	item.LastError = sentenceIncomplete

	w.remember(printerID, item.VersionKey, false)

	if item.Attempts >= MaxAttempts {
		w.skip(doc, item, sentenceIncomplete)
	} else {
		for at := range doc.Queue {
			if doc.Queue[at].VersionKey == item.VersionKey {
				doc.Queue[at] = item
			}
		}

		w.logf("printer=%s file=%q: the read stopped before the metadata was whole (%d keys), so it is asked again",
			printerID, record.Path, held.Keys)
	}

	w.save(printerID, *doc)

	if w.opts.Applied != nil {
		w.opts.Applied(Applied{
			PrinterID:   printerID,
			Path:        record.Path,
			Version:     record.Version,
			State:       held.State,
			Keys:        held.Keys,
			SHA256:      held.SHA256,
			Tools:       held.Tools,
			ToolChanges: held.Changes,
			Derived:     held.Derived,
		})
	}
}

// readOutcome is what one read produced, before it is applied to the record.
type readOutcome struct {
	// State is the record's config_state after this read: head, full, or failed for a parse that
	// is not whole.
	State string
	// Keys is how many keys the configuration block holds, which is the number the page counts.
	Keys int
	// Whole is whether the document is the whole of the metadata the file carries (PMC-08).
	Whole   bool
	SHA256  *string
	Tools   []int
	Changes *int
	Derived Fields
}

// read makes one read and answers what the record should carry.
func (w *Worker) read(
	ctx context.Context, printerID string, client *prusalink.Client, record index.FileRecord, item index.EnrichItem,
) (readOutcome, error) {
	var raw gcode.RawDocument

	var bytes int64

	var err error

	held := readOutcome{}

	switch item.Kind {
	case index.KindHead:
		raw, bytes, err = client.Head(ctx, record.Path, record.SizeBytes, index.Version(record))
		held.State = index.ConfigHead
	case index.KindFull:
		raw, bytes, err = w.full(ctx, client, record.Path, record.SizeBytes, index.Version(record))
		held.State = index.ConfigFull
	default:
		return readOutcome{State: index.ConfigNone},
			fmt.Errorf("enrich: %q is not a read this worker makes", item.Kind)
	}

	w.count(printerID, item.Kind, bytes, err == nil)

	if err != nil {
		return readOutcome{State: index.ConfigFailed}, err
	}

	if !raw.Whole() {
		// A read that was cut short is kept and marked, never presented as whole.
		held.State = index.ConfigFailed
	}

	if err = w.store.WriteDoc(printerID, raw); err != nil {
		return readOutcome{State: index.ConfigFailed}, err
	}

	w.mu.Lock()
	w.reads++
	w.mu.Unlock()

	held.Keys = raw.ConfigKeys()
	held.Whole = raw.Whole()
	held.SHA256 = raw.SHA256
	held.Tools = raw.ToolsUsedList()
	held.Changes = raw.ToolChanges
	held.Derived = derivedFrom(raw)

	return held, nil
}

// derivedFrom reads the record's own fields out of one raw document.
//
// The keys are the ones the measured files carry (data-model §7.1, §7.2): `printer_model`,
// `filament_type`, `nozzle_diameter`, `layer_height`, `filament used [g]` and
// `estimated printing time (normal mode)`. A per-extruder value is a `;`-separated list, and a
// single-extruder printer is the common case, so the first part is the value; the whole list is
// still in the raw document for a multi-material file. A key this build has never seen is not
// guessed at, and the document keeps it (FR-79).
func derivedFrom(raw gcode.RawDocument) Fields {
	lookup := func(keys ...string) string {
		for _, key := range keys {
			if value, present := raw.Config[key]; present && strings.TrimSpace(value) != "" {
				return value
			}

			if value, present := raw.Comments[key]; present && strings.TrimSpace(value) != "" {
				return value
			}
		}

		return ""
	}

	held := Fields{}

	if model := lookup("printer_model"); model != "" {
		held.PrinterModel = pointerTo(model)
	}

	if material := firstOf(lookup("filament_type")); material != "" {
		held.Material = pointerTo(material)
	}

	if nozzle, ok := numberOf(firstOf(lookup("nozzle_diameter"))); ok {
		held.NozzleMM = &nozzle
	}

	if height, ok := numberOf(firstOf(lookup("layer_height"))); ok {
		held.LayerHeightMM = &height
	}

	if grams, ok := numberOf(lookup("filament used [g]", "total filament used [g]")); ok {
		held.FilamentGrams = &grams
	}

	if estimate := lookup("estimated printing time (normal mode)", "estimated printing time"); estimate != "" {
		if seconds := gcode.ParseDHMS(estimate); seconds > 0 {
			held.EstimatedSeconds = &seconds
		}
	}

	return held
}

// firstOf answers the first part of a `;`-separated per-extruder value.
func firstOf(value string) string {
	if at := strings.IndexByte(value, ';'); at >= 0 {
		value = value[:at]
	}

	return strings.TrimSpace(value)
}

// numberOf reads one decimal value, and false for anything that is not one.
func numberOf(value string) (float64, bool) {
	trimmed := strings.TrimSpace(strings.Trim(value, `"`))
	if trimmed == "" {
		return 0, false
	}

	held, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0, false
	}

	return held, true
}

// pointerTo answers a pointer to one string.
func pointerTo(value string) *string { return &value }

// full makes the whole-file read, which needs the one temporary file: created here, and
// removed on every path — success, a parse error, a truncated read, a cancelled context.
func (w *Worker) full(
	ctx context.Context, client *prusalink.Client, filePath string, size int64, version string,
) (gcode.RawDocument, int64, error) {
	temp, err := w.store.NewTempFile()
	if err != nil {
		return gcode.RawDocument{}, 0, err
	}

	name := temp.Name()

	defer func() {
		_ = temp.Close()
		_ = os.Remove(name)
	}()

	if w.store != nil {
		// The room question is asked of the volume the file is being written to, and it is a
		// refusal rather than a warning: a download that fills the volume takes the host's own
		// storage with it (NFR-14).
		if ok, roomErr := hasRoom(dirOf(name), size); roomErr != nil {
			return gcode.RawDocument{}, 0, roomErr
		} else if !ok {
			return gcode.RawDocument{}, 0, fmt.Errorf(
				"enrich: the volume the temporary file is written to has not twice the %d bytes this file needs free", size)
		}
	}

	raw, written, err := client.Full(ctx, filePath, size, temp, version)
	if err != nil {
		return gcode.RawDocument{}, written, err
	}

	return raw, written, nil
}

// dirOf is the directory one temp file sits in.
func dirOf(name string) string {
	at := strings.LastIndexByte(name, '/')
	if at <= 0 {
		return "."
	}

	return name[:at]
}

// skip records a version no read will ever touch, with the reason its own page shows.
func (w *Worker) skip(doc *index.EnrichDocument, item index.EnrichItem, reason string) {
	if doc.Skipped == nil {
		doc.Skipped = map[string]string{}
	}

	doc.Skipped[item.VersionKey] = reason

	for at := len(doc.Queue) - 1; at >= 0; at-- {
		if doc.Queue[at].VersionKey == item.VersionKey {
			doc.Queue = append(doc.Queue[:at], doc.Queue[at+1:]...)
		}
	}

	w.logf("file=%q: %s", item.Path, reason)
}

// drop removes one item without recording anything about it: the file it named is gone.
func (w *Worker) drop(doc *index.EnrichDocument, item index.EnrichItem) {
	for at := len(doc.Queue) - 1; at >= 0; at-- {
		if doc.Queue[at].VersionKey == item.VersionKey {
			doc.Queue = append(doc.Queue[:at], doc.Queue[at+1:]...)
		}
	}
}

// save writes one printer's enrichment document, which is the only document this worker
// touches: the walk owns index.json and this owns enrich.json.
func (w *Worker) save(printerID string, doc index.EnrichDocument) {
	if reason := w.OffReason(); reason != nil {
		doc.Off = reason.Sentence
	} else {
		doc.Off = ""
	}

	if err := w.store.WriteEnrich(printerID, doc); err != nil {
		w.logf("printer=%s: the enrichment document could not be written: %v", printerID, err)
	}
}

// count records one request and its bytes, by source.
func (w *Worker) count(printerID, kind string, bytes int64, ok bool) {
	w.mu.Lock()
	defer w.mu.Unlock()

	held, present := w.counters[printerID]
	if !present {
		held = &printerCounters{}
		w.counters[printerID] = held
	}

	switch kind {
	case index.KindHead:
		held.head.Requests++
		held.head.Bytes += bytes
	case index.KindFull:
		held.full.Requests++
		held.full.Bytes += bytes
	}
}

// sizeOf is one record's size, which the budget and the ceiling both judge.
func sizeOf(record index.FileRecord) int64 { return record.SizeBytes }
