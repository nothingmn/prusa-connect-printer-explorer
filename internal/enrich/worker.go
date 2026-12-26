package enrich

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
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

// The sentences the worker stores as its own off reason when a read fails in a way that
// cannot be retried from here.
const (
	// sentenceNoPrinter is the address naming a printer this build cannot see.
	sentenceNoPrinter = "the PrusaLink address names a printer this module cannot see"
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
	NewTempFile() (*os.File, error)
}

// Options is how a worker is built.
type Options struct {
	// Logf takes one transition line. Nil logs nothing.
	Logf func(format string, args ...any)
	// Now replaces the clock a test measures with.
	Now func() time.Time
	// HeadRead is enrich_from_prusalink: the .bgcode head read.
	HeadRead bool
	// FullRead is enrich_gcode_full_read: the whole-file .gcode read.
	FullRead bool
	// DailyMB is enrich_gcode_daily_mb, already clamped by the settings decode.
	DailyMB int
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

	mu       sync.Mutex
	off      *prusalink.OffReason
	bound    map[string]bool
	counters map[string]*printerCounters
	order    []string
	next     int
	reads    int
	failures int
}

// New returns a worker over one PrusaLink client, one data directory and one snapshot
// source. A nil client is enrichment switched off, which is a state and not a failure: the
// worker holds the reason and logs it once.
func New(client *prusalink.Client, st Store, where Printer, options Options) *Worker {
	held := &Worker{
		client:   client,
		store:    st,
		where:    where,
		logf:     options.Logf,
		now:      options.Now,
		opts:     options,
		bound:    map[string]bool{},
		counters: map[string]*printerCounters{},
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
func (w *Worker) Tick(ctx context.Context) bool {
	if w.client == nil || w.store == nil || w.where == nil {
		return false
	}

	if w.OffReason() != nil {
		return false
	}

	ids := w.rotation()

	for _, printerID := range ids {
		if ctx.Err() != nil {
			return false
		}

		if w.opts.Printing != nil && w.opts.Printing(printerID) {
			// No read while that printer prints: one printer at a time, and a read never
			// competes with a job for the printer's own time (§11.4).
			continue
		}

		if !w.boundTo(printerID) {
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

	w.rebuild(&doc, snapshot)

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

	if item.Kind == index.KindFull && w.tooLarge(sizeOf(*record)) {
		w.skip(&doc, item, "this file is larger than the deep read's whole daily budget")
		w.save(printerID, doc)

		return true
	}

	w.perform(ctx, printerID, *record, item, &doc)

	return true
}

// rebuild makes the document's queue hold exactly the versions the snapshot still carries
// that have not been read: a file whose version changed re-enters, and a file that left takes
// its item with it.
func (w *Worker) rebuild(doc *index.EnrichDocument, snapshot *index.Snapshot) {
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
		kind, ok := w.kindOf(record)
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

// kindOf answers which read one record wants, and false for a file neither read applies to.
func (w *Worker) kindOf(record index.FileRecord) (string, bool) {
	switch record.Extension {
	case extensionBGCode:
		if w.opts.HeadRead {
			return index.KindHead, true
		}
	case extensionGCode:
		if w.opts.FullRead {
			return index.KindFull, true
		}
	}

	return "", false
}

// pick answers the next item to read: the first in the queue whose read may start now.
func (w *Worker) pick(doc *index.EnrichDocument, printerID string) (index.EnrichItem, bool) {
	budget := NewBudget(w.opts.DailyMB)
	budget.Spent = doc.SpentToday

	for _, item := range doc.Queue {
		if item.Attempts >= MaxAttempts {
			// A version tried three times is left for a later release: a printer that
			// answered 404 is not going to change its mind on a fourth ask.
			continue
		}

		if item.Kind == index.KindFull && w.tooLarge(item.SizeBytes) {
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

// tooLarge reports whether a file can never be read at this budget (FR-83).
func (w *Worker) tooLarge(size int64) bool {
	return NewBudget(w.opts.DailyMB).LargerThanADay(size)
}

// perform makes one read and applies it: the document on disk, the counters, and the record's
// own state through the walk.
func (w *Worker) perform(ctx context.Context, printerID string, record index.FileRecord, item index.EnrichItem, doc *index.EnrichDocument) {
	state, keys, sum, tools, changes, err := w.read(ctx, printerID, record, item)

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
			// hammers the printer's own login: the reason goes on the module and the worker
			// stops reading until the settings or the address change.
			w.SetOffReason(&prusalink.OffReason{Code: prusalink.ReasonLogin, Sentence: "PrusaLink refused the username and password"})
		}

		w.save(printerID, *doc)

		return
	}

	doc.Completed = append(doc.Completed, item.VersionKey)
	delete(doc.Skipped, item.VersionKey)

	for at := len(doc.Queue) - 1; at >= 0; at-- {
		if doc.Queue[at].VersionKey == item.VersionKey {
			doc.Queue = append(doc.Queue[:at], doc.Queue[at+1:]...)
		}
	}

	if item.Kind == index.KindFull && item.SizeBytes > 0 {
		budget := NewBudget(w.opts.DailyMB)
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
			State:       state,
			Keys:        keys,
			SHA256:      sum,
			Tools:       tools,
			ToolChanges: changes,
		})
	}

	w.logf("printer=%s file=%q: read its %s metadata (%d keys)", printerID, record.Path, item.Kind, keys)
}

// read makes one read and answers what the record should carry.
func (w *Worker) read(
	ctx context.Context, printerID string, record index.FileRecord, item index.EnrichItem,
) (state string, keys int, sum *string, tools []int, changes *int, err error) {
	var raw gcode.RawDocument

	var bytes int64

	switch item.Kind {
	case index.KindHead:
		raw, bytes, err = w.client.Head(ctx, record.Path, record.SizeBytes, index.Version(record))
		state = index.ConfigHead
	case index.KindFull:
		raw, bytes, err = w.full(ctx, record.Path, record.SizeBytes, index.Version(record))
		state = index.ConfigFull
	default:
		return index.ConfigNone, 0, nil, nil, nil, fmt.Errorf("enrich: %q is not a read this worker makes", item.Kind)
	}

	w.count(printerID, item.Kind, bytes, err == nil)

	if err != nil {
		return index.ConfigFailed, 0, nil, nil, nil, err
	}

	if !raw.Complete {
		// A read that was cut short is kept and marked, never presented as whole.
		state = index.ConfigFailed
	}

	if err = w.store.WriteDoc(printerID, raw); err != nil {
		return index.ConfigFailed, 0, nil, nil, nil, err
	}

	w.mu.Lock()
	w.reads++
	w.mu.Unlock()

	return state, raw.ConfigKeys(), raw.SHA256, raw.ToolsUsedList(), raw.ToolChanges, nil
}

// full makes the whole-file read, which needs the one temporary file: created here, and
// removed on every path — success, a parse error, a truncated read, a cancelled context.
func (w *Worker) full(ctx context.Context, filePath string, size int64, version string) (gcode.RawDocument, int64, error) {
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

	raw, written, err := w.client.Full(ctx, filePath, size, temp, version)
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
