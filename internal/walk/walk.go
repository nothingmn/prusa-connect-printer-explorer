// Package walk is the listing scheduler: one goroutine that reads every enabled
// printer's storage a folder at a time and publishes one immutable snapshot per printer
// as it goes.
//
// # One goroutine, one request in flight, one second apart
//
// The loop is single-threaded, so exactly one listing request is in flight for the whole
// module (FR-110, AC-24). Requests are spaced by at least one second, measured from the
// start of the previous request module-wide and not per printer (FR-63), because the
// printer is what paces: the measured median is 0.38 s a folder and 0.62 s on a cold one,
// so at 1 s the walk takes about fifteen minutes over the reference tree and the printer
// never sees a burst.
//
// # Round robin, per-printer backoff, print-aware pause
//
// The loop takes the next printer with work and one folder from it, then moves on: one
// printer's slow walk delays only its own records. A printer whose job is running is
// skipped for folder reads while the others continue, and the pause is not a lock — the
// printer stays in the rotation and is asked again on its next turn, so a print that ends
// mid-pass resumes within one turn. Consecutive failures back off 5 s, 15 s, 60 s, 300 s
// and are reset by any completed folder read. A refusal carrying the host's access code is
// not a backoff but the grant-missing state, which no amount of retrying clears.
//
// # An empty answer is a deferred read
//
// The wired listing carries `Entry`, `Storages`, `Items`, `Total`, `Limit` and `Offset` and
// no reading flag of any kind, so no rule may be written as though one could be read. The
// rule is therefore inverted: a read replaces a folder's rows **only when its `Items` is
// non-empty** and only when the storage root read in the same pass found the configured
// mount present. Every empty answer is a deferred read — retried after 2 s, at most three
// attempts in one pass, keeping the folder's previous rows and marking `complete: false` —
// because a listing cache that was flushed or a host that restarted answers empty for a
// folder that is full. A folder still empty after three attempts is counted, logged once,
// queued for the next pass, and the pass still finishes (AC-8).
//
// # What it publishes
//
// After each completed folder, and after each settle, the document's aggregates are
// recomputed, a new Snapshot is built and Publisher.Publish stores it in one atomic step.
// A request either sees the folder or does not. Nothing in a handler starts a loop or
// waits on one (FR-60, NFR-2).
package walk

import (
	"context"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/deviceapi"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/store"
)

// The pacing and retry rules, as numbers rather than prose (FR-63, FR-110, AC-8).
const (
	// Spacing is the module-wide minimum between the starts of two listing requests.
	Spacing = time.Second
	// EmptyRetryAfter is how long an empty answer waits before it is tried again.
	EmptyRetryAfter = 2 * time.Second
	// EmptyAttempts is how many times one folder is tried in one pass.
	EmptyAttempts = 3
	// EchoWindow is how long after this module read a folder the host's own
	// files.changed frame for that read is treated as the echo of it and not a
	// reason to read it again. A host answers a held listing with its cache and
	// still announces the folder as changed when the read lands, so without this
	// every read of every folder queued the same folder again for ever — one read
	// a second across the whole tree, about 1,900 log lines an hour on the live
	// instance, with the index complete and nothing changed.
	EchoWindow = 5 * time.Second
	// SweepEvery is how long after a completed pass the daily sweep runs.
	SweepEvery = 24 * time.Hour
	// BackoffFloor and BackoffCeiling bound the per-printer backoff.
	BackoffFloor   = 5 * time.Second
	BackoffCeiling = 300 * time.Second
	// idleWait is how long the loop waits when no printer has work: it wakes on an
	// event, a timer or a stop, and never spins.
	idleWait = 5 * time.Second
)

// The reasons a printer's walk state carries. A grant-missing refusal is not a backoff:
// no amount of retrying clears it, and the page turns it into the paste-ready request.
const (
	// ReasonGrantMissing is the host refusing this module's own read of a real folder.
	ReasonGrantMissing = "grant-missing"
	// ReasonNotAnswering is a printer that did not answer.
	ReasonNotAnswering = "not-answering"
	// ReasonStorageAbsent is a printer with no storage to read.
	ReasonStorageAbsent = "storage-absent"
)

// Device is the half of the fleet this package calls. fleet.Client satisfies it, and so
// does a test's fake.
type Device interface {
	Files(ctx context.Context, printerID, path string) (deviceapi.Listing, error)
	History(ctx context.Context, principal, printerID string) ([]deviceapi.Job, error)
}

// Store is the part of the data directory the scheduler writes: the live generation's
// documents, the generation a rebuild builds beside it, and the pointer between them.
type Store interface {
	Read(printerID string) (index.Document, error)
	Write(printerID string, doc index.Document) error
	ReadAt(printerID string, generation int) (index.Document, error)
	ReadEnrich(printerID string) (index.EnrichDocument, error)
	ReadWalk(printerID string) (store.WalkDocument, error)
	WriteWalk(printerID string, doc store.WalkDocument) error
	ReadWalkAt(printerID string, generation int) (store.WalkDocument, error)
	WriteWalkAt(printerID string, generation int, doc store.WalkDocument) error
	PruneDocs(printerID string, live map[string]bool) (int, error)

	// The generation pointer, and the build beside it.
	Current(printerID string) (store.GenerationPointer, error)
	Staged(printerID string) (int, bool)
	Begin(printerID string, now time.Time) (int, error)
	Swap(printerID string, generation int, now time.Time) (store.GenerationPointer, error)
	PruneGenerations(printerID string) ([]int, error)
	ReuseDocs(printerID string, from, to int, live map[string]bool) (int, error)
}

// Options is how a scheduler is built.
type Options struct {
	// Logf takes one transition line. Nil logs nothing.
	Logf func(format string, args ...any)
	// Names answers the two name lists the name parser reads. Nil parses names with no
	// material and no model, which is a legal answer.
	Names func() (materials, models []string)
	// DeepDone answers whether every one of these file versions has had the read it asks
	// for: the third condition a rebuilt generation is swapped on (PMC-07). Nil means a
	// rebuild waits on nothing but its own walk and history.
	DeepDone func(printerID string, versions []string) bool
	// Now replaces the clock a test measures with.
	Now func() time.Time
	// Sleep replaces the wait. A test drives the loop by hand instead.
	Sleep func(ctx context.Context, d time.Duration) bool
}

// Scheduler is one module's listing loop.
type Scheduler struct {
	devices Device
	store   Store
	pub     *index.Publisher
	logf    func(format string, args ...any)
	names   func() ([]string, []string)
	now     func() time.Time
	sleep   func(ctx context.Context, d time.Duration) bool
	opts    Options

	// work is the mailbox an event handler writes into. It is buffered and a full one
	// drops rather than blocking: a callback that waits stalls the host's event stream.
	work chan signal

	mu        sync.Mutex
	order     []string
	printers  map[string]*printerWork
	lastReq   time.Time
	inflight  int
	requests  int
	completed int
	deferred  int

	// sampling is a test hook: it is called before and after every listing request with
	// the number in flight, so a test can assert it is never more than one.
	sampling func(inflight int)
}

// signal is one queued nudge: a folder to read, or a whole printer to re-read.
type signal struct {
	printerID string
	folder    string
	whole     bool
}

// printerWork is one enabled printer's own state.
type printerWork struct {
	id   string
	name string

	// queue is the folder paths this pass still has to read, and seen is what has been
	// queued in this pass so a folder is queued once.
	queue []string
	seen  map[string]bool

	// dirty is the folders a file event named while a print ran. They are read after the
	// settle, which is what lets a print's changes land without a read during the print.
	dirty map[string]bool

	// pass is the light pass in progress, and nil between passes. Its two sets are what
	// decide whether the pass is finished: the folders it discovered, and the folders it has
	// read. An announcement is queued and is never discovered, so the host's own walk
	// announcements cannot hold a pass open (PMC-07).
	pass *lightPass

	// staged is the generation being built beside this printer's live index, and nil when no
	// rebuild is running.
	staged *stagedBuild

	// turn alternates between the staged generation and the live one while a rebuild runs, so
	// neither starves the other: the live index still takes its event-driven reads.
	turn bool

	// lightDone is true once one light pass has completed, which is what unlocks this
	// printer's deep reads (PMC-05).
	lightDone bool

	// waiting is a folder whose read answered empty: it is retried after EmptyRetryAfter,
	// up to EmptyAttempts times, and then queued for the next pass.
	waiting *deferred

	// readAt is when this module last read each folder, which is what EchoWindow is
	// measured on: an announcement inside the window is the echo of that read.
	readAt map[string]time.Time

	attempts int
	backoff  time.Duration
	nextTry  time.Time

	nextSweep time.Time
	lastSweep time.Time

	printing bool
	storage  string
	grant    bool

	doc    index.Document
	mount  string
	rooted bool
}

// deferred is one folder waiting to be read again.
type deferred struct {
	folder   string
	attempts int
	at       time.Time
}

// New returns a scheduler over one fleet, one data directory and one publisher.
func New(devices Device, st Store, pub *index.Publisher, options Options) *Scheduler {
	held := &Scheduler{
		devices:  devices,
		store:    st,
		pub:      pub,
		logf:     options.Logf,
		names:    options.Names,
		now:      options.Now,
		sleep:    options.Sleep,
		opts:     options,
		work:     make(chan signal, 256),
		printers: map[string]*printerWork{},
	}

	if held.logf == nil {
		held.logf = func(string, ...any) {}
	}

	if held.now == nil {
		held.now = time.Now
	}

	if held.sleep == nil {
		held.sleep = SleepContext
	}

	if held.names == nil {
		held.names = func() ([]string, []string) { return nil, nil }
	}

	return held
}

// SetSampler installs the hook a test asserts the in-flight count with.
func (s *Scheduler) SetSampler(sampling func(inflight int)) {
	s.sampling = sampling
}

// Sync makes the scheduler hold exactly the printers in the enabled set, loading each
// one's document from disk and publishing it as that printer's first snapshot so a
// request answered a millisecond after start is answered from disk and never from an empty
// index (FR-6, FR-77).
//
// A printer whose document comes from a newer release is refused by name and skipped:
// refusing one printer's document never stops another's from loading (FR-109). The error
// that comes back is the first such refusal, and the caller logs it; every other printer
// is serving.
func (s *Scheduler) Sync(ids []string) error {
	wanted := make(map[string]bool, len(ids))
	for _, id := range ids {
		wanted[id] = true
	}

	s.mu.Lock()

	removed := make([]string, 0)

	for id := range s.printers {
		if !wanted[id] {
			removed = append(removed, id)
		}
	}

	abandoned := make([]int, 0, len(removed))

	for _, id := range removed {
		// A printer leaving the enabled set takes any build in flight with it: a generation for a
		// printer no page will answer for must not be swapped in behind the operator's back. The
		// build is dropped here, with the lock this function already holds; the line is logged
		// after it is released.
		if work, known := s.printers[id]; known && work.staged != nil {
			abandoned = append(abandoned, work.staged.generation)
			work.staged = nil
		}

		delete(s.printers, id)
	}

	order := make([]string, 0, len(wanted))
	for id := range wanted {
		order = append(order, id)
	}

	sort.Strings(order)
	s.order = order

	s.mu.Unlock()

	s.pub.Set(order)

	for _, id := range removed {
		s.logf("printer=%s is switched off: its rows leave every grid and count at once", id)
	}

	for _, generation := range abandoned {
		s.logf("a rebuild into generation %d was abandoned: its printer is no longer enabled", generation)
	}

	var first error

	for _, id := range order {
		if err := s.add(id); err != nil && first == nil {
			first = err
		}
	}

	return first
}

// add loads one printer's documents and queues its first pass.
func (s *Scheduler) add(printerID string) error {
	s.mu.Lock()
	_, known := s.printers[printerID]
	s.mu.Unlock()

	if known {
		return nil
	}

	now := s.now()

	work := &printerWork{
		id:        printerID,
		queue:     []string{},
		seen:      map[string]bool{},
		dirty:     map[string]bool{},
		storage:   index.StorageMounted,
		nextSweep: now.Add(SweepEvery),
	}

	doc := index.NewDocument(index.PrinterRef{ID: printerID})

	if s.store != nil {
		held, err := s.store.Read(printerID)

		switch {
		case err == nil:
			doc = held
		case errors.Is(err, store.ErrNoDocument):
			// A printer this build has never read: an empty document is the truth, and the
			// first pass fills it.
		case index.Newer(err):
			return fmt.Errorf("walk: printer=%s: %w", printerID, err)
		default:
			return fmt.Errorf("walk: read the index of %s: %w", printerID, err)
		}

		if walked, walkErr := s.store.ReadWalk(printerID); walkErr == nil {
			work.nextSweep = nextSweepFrom(walked.NextSweep, now)
			work.lastSweep = walked.LastSweep

			if walked.Storage != "" {
				work.storage = walked.Storage
			}
		}
	}

	work.doc = doc
	work.name = doc.Printer.Name
	// A printer whose document records a completed pass has already had its light tier
	// published once, so a restart does not make its deep reads wait for a new walk.
	work.lightDone = !doc.CompletedAt.IsZero()

	s.mu.Lock()
	s.printers[printerID] = work
	s.mu.Unlock()

	s.publish(work, false)
	s.queuePass(work)

	if len(doc.Files) > 0 {
		s.logf("printer=%s loaded from disk: %d files, %d folders", printerID, len(doc.Files), len(doc.Folders))
	}

	return nil
}

// nextSweepFrom answers when a printer's next sweep is due: the instant it recorded, or a
// full interval from now for a printer that has never been swept. A stored instant in the
// past is brought forward rather than run at once, so an instance that was off for a week
// does not sweep ten times to catch up.
func nextSweepFrom(recorded, now time.Time) time.Time {
	if recorded.IsZero() || recorded.Before(now) {
		return now.Add(SweepEvery)
	}

	return recorded
}

// Reload re-reads one printer's document from the data directory and publishes it, which is what
// a start does for every printer and what a test does when it changes the tree underneath a
// running scheduler.
func (s *Scheduler) Reload(printerID string) error {
	s.mu.Lock()
	delete(s.printers, printerID)
	s.mu.Unlock()

	if !s.Enabled(printerID) {
		found := false

		for _, id := range s.order {
			if id == printerID {
				found = true
			}
		}

		if !found {
			s.mu.Lock()
			s.order = append(s.order, printerID)
			s.mu.Unlock()
		}
	}

	s.pub.Publish(printerID, nil)

	return s.add(printerID)
}

// Queue asks for a full rebuild of one printer, which is what POST /reindex does.
//
// A full pass is a generation (PMC-06): it is built beside the live index and swapped in
// when it is complete, so the screen keeps answering from the index it already has. It
// answers false for a printer this scheduler does not hold, and false for one whose rebuild
// could not start yet — a printer with no mount has nothing to read a generation from.
func (s *Scheduler) Queue(printerID string) bool {
	s.mu.Lock()
	work, known := s.printers[printerID]
	s.mu.Unlock()

	if !known {
		return false
	}

	if s.beginRebuild(work) {
		return true
	}

	// No generation could start — no mount, or one already building. The pass request is kept,
	// because a rebuild is what the caller asked for and a printer that answers its root read a
	// moment later can serve it.
	s.nudge(signal{printerID: printerID, whole: true})

	return true
}

// QueueFolder asks for one folder to be read, which is what a files.changed frame does. A
// folder event that arrives while the printer prints is recorded as dirty instead, and
// drained on the settle (FR-64, REV-18).
func (s *Scheduler) QueueFolder(printerID, folder string) {
	s.mu.Lock()
	work, known := s.printers[printerID]

	printing := false

	absent := false

	echo := false

	if known {
		printing = work.printing
		absent = work.doc.Storage != index.StorageMounted || work.mount == ""

		if at, ok := work.readAt[folder]; ok && s.now().Sub(at) < EchoWindow {
			echo = true
		}

		if printing && folder != "" {
			work.dirty[folder] = true
		}
	}
	s.mu.Unlock()

	if !known || printing {
		return
	}

	// While the storage is not mounted no folder read can land: the mount gate defers every
	// one of them, and the host announces a folder again for each deferral, which is the
	// loop the read root below exists to leave. The scheduler's own root probe recovers the
	// mount, and a mounted storage re-queues the pass, so the announcement is dropped here.
	if absent || echo {
		return
	}

	// The frame names the folder, and the folder is the whole of what this module reads next: a
	// log that says which one arrived is the difference between "the walk is quiet" and "the same
	// folder changed twenty times because reading it changed it".
	s.logf("printer=%s: folder %q changed on the printer, so it is queued for a read", printerID, folder)

	s.nudge(signal{printerID: printerID, folder: folder})
}

// SetPrinting marks whether one printer has a job running. It is what the two job events
// set, and what the walk asks before it reads a folder.
func (s *Scheduler) SetPrinting(printerID string, printing bool) {
	s.mu.Lock()
	work, known := s.printers[printerID]
	changed := false

	if known {
		changed = work.printing != printing
		work.printing = printing
	}
	s.mu.Unlock()

	if !known || !changed {
		return
	}

	if printing {
		s.logf("printer=%s is printing: its folder reads pause and its events wait as dirty folders", printerID)

		return
	}

	s.drainDirty(printerID)
}

// SetStorage records whether one printer's storage is mounted, and publishes at once: a
// stick that is out empties nothing and the screen says so (FR-93, AC-18).
func (s *Scheduler) SetStorage(printerID, state string) {
	s.mu.Lock()
	work, known := s.printers[printerID]

	if known {
		work.storage = state
		work.doc.Storage = state
		work.waiting = nil

		if state == index.StorageMounted {
			// A storage that came back re-queues the pass: the folders it holds are read
			// again from a root that now answers.
			work.rooted = false
			work.mount = ""
			work.queue = queueAll(work.doc)
			work.seen = map[string]bool{}
			work.pass = nil
		}
	}
	s.mu.Unlock()

	if !known {
		return
	}

	s.publish(work, false)
	s.saveWalk(work)
}

// drainDirty queues every folder a print hid, which is the one place a print's changes are
// read.
func (s *Scheduler) drainDirty(printerID string) {
	s.mu.Lock()
	work, known := s.printers[printerID]

	if !known {
		s.mu.Unlock()

		return
	}

	held := make([]string, 0, len(work.dirty))
	for folder := range work.dirty {
		held = append(held, folder)
	}

	work.dirty = map[string]bool{}
	s.mu.Unlock()

	sort.Strings(held)

	for _, folder := range held {
		s.nudge(signal{printerID: printerID, folder: folder})
	}

	if len(held) > 0 {
		s.logf("printer=%s settled: reading the %d folders its print changed", printerID, len(held))
	}
}

// DirtyFolders is how many folders one printer's print is holding back, which a test reads
// and /status reports.
func (s *Scheduler) DirtyFolders(printerID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	work, known := s.printers[printerID]
	if !known {
		return 0
	}

	return len(work.dirty)
}

// nudge hands one signal to the loop without waiting on it.
func (s *Scheduler) nudge(one signal) {
	select {
	case s.work <- one:
	default:
		// The mailbox is full. The next pass reads everything anyway, and dropping is the
		// only answer that does not stall the host's event stream.
		s.logf("printer=%s: the scheduler's mailbox is full, so one event was folded into the next pass", one.printerID)
	}
}

// Run is the loop. It never returns until ctx ends.
func (s *Scheduler) Run(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}

		s.absorb(ctx)

		one, wait, ok := s.take()
		if ok {
			if !s.execute(ctx, one) {
				return
			}

			// A rebuild whose three conditions are met is swapped in even while other work is
			// queued: a host that never stops announcing must not defer a finished generation.
			s.settleStaged()

			continue
		}

		s.finishCompletePasses()
		s.settleStaged()

		if !s.sleep(ctx, wait) {
			return
		}
	}
}

// finishCompletePasses ends any pass whose every discovered folder has been read.
//
// It is the second way a pass can end, and it exists because the first — a completed read
// arriving with nothing left behind it — is not the only way a pass finishes: a folder whose
// read was deferred, the last folder of a resync, and a pass whose remaining folders were
// drained by an earlier turn all reach completion with no read to announce it.
func (s *Scheduler) finishCompletePasses() {
	s.mu.Lock()

	done := make([]*printerWork, 0, len(s.printers))

	for _, work := range s.printers {
		// A pass is over when its own record says so. A printer left `walking` with no pass and
		// nothing queued — what an older build could leave behind, and what the live instance was
		// found in — is over too: `walking` with no work is a flag with nothing behind it.
		if work.pass != nil && !work.pass.complete() {
			continue
		}

		if work.pass == nil && (work.doc.Walk.State != index.WalkWalking || len(work.queue) > 0) {
			continue
		}

		done = append(done, work)
	}
	s.mu.Unlock()

	for _, work := range done {
		s.finishPass(work)
	}
}

// settleStaged swaps in a rebuilt generation whose three conditions have all come true, or
// reports nothing and lets it keep filling.
func (s *Scheduler) settleStaged() {
	s.mu.Lock()

	ready := make([]*printerWork, 0, len(s.printers))

	for _, work := range s.printers {
		if work.staged != nil && !work.staged.queued() && work.staged.lightComplete && work.staged.historyDone {
			ready = append(ready, work)
		}
	}
	s.mu.Unlock()

	for _, work := range ready {
		if s.stagedReady(work) {
			s.swapStaged(work)
		}
	}
}

// Tick runs at most one listing request and answers whether it did one. It is what Run
// calls, and it is exported so a test can drive the loop without a clock.
func (s *Scheduler) Tick(ctx context.Context) bool {
	s.absorb(ctx)

	one, _, ok := s.take()
	if !ok {
		s.finishCompletePasses()
		s.settleStaged()

		return false
	}

	done := s.execute(ctx, one)

	s.settleStaged()

	return done
}

// absorb moves every queued signal into the rotation.
func (s *Scheduler) absorb(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case one := <-s.work:
			s.apply(one)
		default:
			return
		}
	}
}

// apply folds one signal into one printer's work.
func (s *Scheduler) apply(one signal) {
	s.mu.Lock()
	defer s.mu.Unlock()

	work, known := s.printers[one.printerID]
	if !known {
		return
	}

	switch {
	case one.whole:
		// A full pass starts at the storage root again: the mount is read before any folder, so a
		// stick that was swapped while this module was running is discovered rather than read
		// through paths that no longer exist.
		work.queue = queueAll(work.doc)
		work.rooted = false
		work.seen = map[string]bool{}
		work.pass = nil
		work.nextSweep = s.now().Add(SweepEvery)
	case one.folder != "":
		if work.printing {
			work.dirty[one.folder] = true

			return
		}

		// An announcement asks for one folder to be read again. It is **queued** and it is
		// never discovered: a pass is complete when the folders it discovered have been read,
		// so the host's own announcements — one per folder of this module's own walk — cannot
		// hold a pass open (PMC-07).
		if !contains(work.queue, one.folder) {
			work.queue = append(work.queue, one.folder)
		}
	default:
		// A frame with no folder is the resync signal: re-read what this printer holds,
		// starting at the storage root so a reconnect or a lost stream re-reads the mount
		// as well as the folders (FR-93: the root read is the mount gate).
		//
		// It **adds** to the queue rather than replacing it. A resync frame arriving between the root
		// read and the mount's own read used to wipe the mount the root had just queued, and the pass
		// then ended with nothing but the folders that were already known — which, on a fresh
		// install, is none. That is a walk that reports *index completed, 0 files* for ever while
		// every route answers.
		for _, folder := range queueAll(work.doc) {
			if work.seen[folder] || contains(work.queue, folder) {
				continue
			}

			work.queue = append(work.queue, folder)
			work.seen[folder] = true
		}

		// The root read comes first again: the resync is the one moment the module learns
		// the stream was lost, and the mount it is holding may be the last thing it heard
		// before the gap (as on the live instance, where the stream broke on a printer's
		// firmware update and the mount state said absent for a day).
		work.rooted = false
		work.waiting = nil
	}
}

// job is one unit of work: one folder of one printer, read either into the live index or into
// the generation being built beside it.
type job struct {
	printerID string
	folder    string
	root      bool
	staged    bool
}

// take answers the next folder to read, how long to wait when there is none yet, and
// whether there was one at all.
func (s *Scheduler) take() (job, time.Duration, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	wait := time.Duration(0)
	spaced := s.lastReq.IsZero() || now.Sub(s.lastReq) >= Spacing

	consider := func(left time.Duration) {
		if left > 0 && (wait == 0 || left < wait) {
			wait = left
		}
	}

	for _, id := range s.order {
		work, known := s.printers[id]
		if !known {
			continue
		}

		if work.printing {
			// The pause is not a lock: this printer is asked again on the next turn.
			continue
		}

		if now.Before(work.nextTry) {
			consider(work.nextTry.Sub(now))

			continue
		}

		if work.waiting != nil && now.Before(work.waiting.at) {
			consider(work.waiting.at.Sub(now))

			continue
		}

		// The spacing rule is asked **before** the queue is read, because nextFolder pops: a turn
		// that looks at the head of the queue and then declines to run it throws that folder away
		// for the rest of the pass. The head is the mount itself right after a root read — the
		// spacing clock is a fraction of a second old at that moment — so the folder thrown away was
		// always the mount, and a pass on a fresh install ended having read nothing at all.
		if !spaced {
			consider(Spacing - now.Sub(s.lastReq))

			continue
		}

		// A rebuild runs beside the live pass, one folder each turn: neither the live index's
		// event-driven reads nor the generation's walk can starve the other.
		if work.staged != nil {
			if folder, ok := stagedTurnLocked(work, now); ok {
				return job{printerID: work.id, folder: folder, staged: true}, 0, true
			}
		}

		one, ok := nextFolder(work)
		if !ok {
			s.sweepIfDue(work, now)

			continue
		}

		return one, 0, true
	}

	if wait <= 0 {
		wait = idleWait
	}

	return job{}, wait, false
}

// stagedTurn answers the next folder a rebuild reads, and takes the turn it was offered.
//
// The alternation is per printer and it is a flag rather than a queue: the live queue is
// served on every other turn, so a folder announced during a rebuild is read while the
// rebuild is still running, which is what "the live generation keeps serving throughout"
// means in practice.
func stagedTurnLocked(work *printerWork, now time.Time) (string, bool) {
	build := work.staged
	if build == nil {
		return "", false
	}

	work.turn = !work.turn

	if build.waiting != nil && now.Before(build.waiting.at) {
		if !work.turn || len(build.queue) == 0 {
			return "", false
		}

		build.waiting = nil
	}

	folder, ok := build.next()
	if !ok {
		return "", false
	}

	return folder, true
}

// sweepIfDue starts the nightly rebuild for a printer whose sweep is due. It is called with
// the scheduler's lock held.
//
// The daily sweep is the full rebuild (PMC-06): it builds a generation and swaps it in when
// it is complete, rather than rewriting the index a request is being answered from.
func (s *Scheduler) sweepIfDue(work *printerWork, now time.Time) {
	if work.nextSweep.IsZero() || now.Before(work.nextSweep) {
		return
	}

	work.nextSweep = now.Add(SweepEvery)
	work.lastSweep = now.UTC()

	// The sweep's own build starts under the lock this function is called with: a second
	// turn cannot start a second generation, and the store's small writes are the only work
	// done while holding it.
	s.beginRebuildLocked(work)
}

// nextFolder answers the next folder of one printer: a deferred retry first, then the
// storage root, then the queue.
func nextFolder(work *printerWork) (job, bool) {
	// The mount gate: while the storage this pass read is not mounted, no folder read can
	// land. Probe the storage root again instead of deferring folders for ever — the root
	// read is what refreshes the mount, and its failure carries the per-printer backoff so
	// a printer that really has no storage is asked minutes apart and never in a loop.
	if work.doc.Storage != index.StorageMounted || work.mount == "" {
		work.waiting = nil

		return job{printerID: work.id, root: true}, true
	}

	if work.waiting != nil {
		return job{printerID: work.id, folder: work.waiting.folder}, true
	}

	if !work.rooted {
		return job{printerID: work.id, root: true}, true
	}

	if len(work.queue) == 0 {
		return job{}, false
	}

	folder := work.queue[0]
	work.queue = work.queue[1:]

	return job{printerID: work.id, folder: folder}, true
}

// execute makes one listing request and applies what it answered. It answers false when the
// context ended.
func (s *Scheduler) execute(ctx context.Context, one job) bool {
	s.mu.Lock()
	work, known := s.printers[one.printerID]

	if !known {
		s.mu.Unlock()

		return true
	}

	s.inflight++
	s.lastReq = s.now()
	s.requests++
	inflight := s.inflight
	s.mu.Unlock()

	if s.sampling != nil {
		s.sampling(inflight)
	}

	listing, err := s.devices.Files(ctx, one.printerID, one.folder)

	s.mu.Lock()
	s.inflight--

	if one.folder != "" {
		if work, ok := s.printers[one.printerID]; ok {
			if work.readAt == nil {
				work.readAt = map[string]time.Time{}
			}

			work.readAt[one.folder] = s.now()
		}
	}
	s.mu.Unlock()

	if s.sampling != nil {
		s.sampling(s.inflight)
	}

	if ctx.Err() != nil {
		return false
	}

	if one.staged {
		// A rebuild reads the same tree through the same rules; only where the result lands
		// differs.
		s.applyStagedFolder(work, one.folder, listing, err)

		return true
	}

	if one.root {
		s.applyRoot(ctx, work, listing, err)

		return true
	}

	s.applyFolder(ctx, work, one.folder, listing, err)

	return true
}

// applyRoot is the pass's first read: the storages the printer reports, which is also the
// mount gate every folder read in this pass is judged by.
func (s *Scheduler) applyRoot(ctx context.Context, work *printerWork, listing deviceapi.Listing, err error) {
	if err != nil {
		s.applyFailure(work, err, isGrantMissing(err))

		return
	}

	mount := chooseStorage(listing.Storages)
	if mount == "" {
		s.applyFailure(work, errNoStorage, false)

		return
	}

	s.mu.Lock()
	work.rooted = true
	work.mount = mount

	work.doc.Storage = index.StorageMounted
	work.doc.Connection = index.ConnectionConnected
	work.doc.Walk = index.WalkState{State: index.WalkWalking, Last: s.now().UTC()}
	work.queue = queuePass(work.doc, mount)
	work.seen = map[string]bool{}

	for _, folder := range work.queue {
		work.seen[folder] = true
	}

	// The pass's own record: the folders it has to read, and the folders it has read. The
	// pass is finished when the second covers the first, whatever else is announced meanwhile.
	work.pass = newPass(work.queue, s.now())

	work.attempts = 0
	work.backoff = 0
	work.nextTry = time.Time{}

	queued := len(work.queue)

	s.mu.Unlock()

	// One line per pass, not per folder: what the walk is doing is a transition, and a start nobody
	// can see in the log is a walk nobody can diagnose. This line is what says the mount was found
	// and how much of the tree this pass has queued — the figure that goes up while a pass descends
	// and stays at zero when a pass has nothing to read.
	s.logf("printer=%s: pass over storage %s, %d folder(s) queued", work.id, mount, queued)

	s.publish(work, false)
	s.saveWalk(work)
}

// errNoStorage is the printer reporting no storage device at all.
var errNoStorage = errors.New("walk: the printer reports no storage")

// applyFolder applies one folder read, which is where the inverted empty-answer rule lives.
func (s *Scheduler) applyFolder(ctx context.Context, work *printerWork, folder string, listing deviceapi.Listing, err error) {
	if err != nil {
		s.applyFailure(work, err, isGrantMissing(err))

		return
	}

	s.mu.Lock()
	mounted := work.mount != "" && work.doc.Storage == index.StorageMounted
	s.mu.Unlock()

	if !mounted {
		// The mount gate: a folder read that lands in a pass whose root read found no mount
		// is a deferred read, never a completed one (§8.2).
		s.deferFolder(work, folder)

		return
	}

	if len(listing.Items) == 0 {
		// The inverted rule: an empty answer is never a fact about the folder, only about
		// the read (§8.4).
		s.deferFolder(work, folder)

		return
	}

	s.replace(work, folder, listing)

	joined, unmatched := s.joinHistory(ctx, work)

	s.mu.Lock()
	work.doc.History, work.doc.HistoryUnmatched = joined, unmatched
	work.doc.BuiltAt = s.now().UTC()
	work.attempts = 0
	work.backoff = 0
	work.nextTry = time.Time{}
	work.waiting = nil
	work.doc.Recompute()

	if work.pass != nil {
		work.pass.done(folder)
	}

	s.completed++

	// The pass is over when every folder it discovered has been read — not when its queue is
	// empty and not when the event stream is quiet. A queue can empty and refill for ever on a
	// host that announces its own walk, which is exactly the defect this rule replaces.
	passEnded := work.pass != nil && work.pass.complete()
	s.mu.Unlock()

	s.publish(work, true)
	s.saveWalk(work)

	if passEnded {
		s.finishPass(work)
	}
}

// finishPass records the completed pass and prunes the raw documents of versions that no
// longer exist (FR-109, §8.7).
func (s *Scheduler) finishPass(work *printerWork) {
	s.mu.Lock()
	files := len(work.doc.Files)
	folders := len(work.doc.Folders)
	deferCount := work.doc.DeferredFolders()
	versions := make(map[string]bool, len(work.doc.Files))

	for at := range work.doc.Files {
		record := work.doc.Files[at]
		versions[index.VersionKey(record)] = true
	}

	// A folder announced while this pass was reading is still in `queue`, which the loop drains
	// under the idle state: it is an incremental update and it is never part of the pass.
	work.pass = nil
	work.lightDone = true
	work.doc.CompletedAt = s.now().UTC()
	work.doc.Walk = index.WalkState{State: index.WalkIdle, Last: s.now().UTC()}
	requests := s.requests
	s.mu.Unlock()

	removed := 0

	if s.store != nil {
		if held, err := s.store.PruneDocs(work.id, versions); err != nil {
			s.logf("printer=%s: the raw documents could not be pruned: %v", work.id, err)
		} else {
			removed = held
		}
	}

	s.publish(work, true)
	s.saveWalk(work)

	s.logf("index completed printer=%s files=%d folders=%d requests=%d deferred=%d pruned=%d",
		work.id, files, folders, requests, deferCount, removed)
}

// replace replaces one folder's rows wholesale with one completed read: every file the read
// did not name goes, and nothing is merged on a timestamp.
func (s *Scheduler) replace(work *printerWork, folder string, listing deviceapi.Listing) {
	materials, models := s.names()
	now := s.now().UTC()

	s.mu.Lock()
	previous := make(map[string]index.FileRecord, len(work.doc.Files))

	for at, record := range work.doc.Files {
		if folderOf(at, folder) != folder {
			continue
		}

		previous[at] = record
		delete(work.doc.Files, at)
	}
	s.mu.Unlock()

	for _, entry := range listing.Items {
		if entry.Folder {
			// A subfolder is the next folder this pass reads: queueing it here is what makes the
			// walk a depth-first walk of the whole tree rather than a read of the level it started
			// on. The folder's own record is written when its listing arrives, so nothing claims to
			// have been read before it has.
			s.queueChild(work, entry.Path)

			continue
		}

		// The record's folder is the one its own path sits in, not necessarily the folder this read was
		// for: a deep read's root answers entries in subfolders, and a record that said otherwise would
		// break the join and the wholesale replace alike.
		record := recordOf(work.id, work.name, entry, folderOf(entry.Path, folder), materials, models, now)

		if held, seen := previous[record.Path]; seen {
			// The aggregates belong to the file, not to the version: a re-uploaded file
			// keeps its print count until the history moves it.
			record.TimesPrinted = held.TimesPrinted
			record.LastPrintedAt = held.LastPrintedAt
			record.LastOutcome = held.LastOutcome
			record.LastDurationSeconds = held.LastDurationSeconds
			record.TotalPrintSeconds = held.TotalPrintSeconds

			if index.Version(held) == record.Version {
				// The same version keeps what was read of it, so a pass over an unchanged
				// tree reads no metadata twice — and that includes what the read said about
				// the file, not only that a read happened. A folder read builds a fresh
				// record from the listing and the name, so a field only a header carries
				// (grams, above all) would be dropped here while its raw document sat on
				// disk with the value: the record answered `filament_g: null` and the grid's
				// grams column was empty for a file whose block holds 581.15.
				record.ConfigState = held.ConfigState
				record.ConfigKeys = held.ConfigKeys
				record.RawDoc = held.RawDoc
				record.SHA256 = held.SHA256
				record.ToolChanges = held.ToolChanges
				record.ToolsUsed = held.ToolsUsed
				keepDerived(&record, held)
			}
		}

		s.mu.Lock()
		work.doc.Files[record.Path] = record
		s.mu.Unlock()
	}

	s.mu.Lock()
	work.doc.Folders[folder] = index.FolderRecord{
		Path:     folder,
		ReadAt:   now,
		Entries:  len(listing.Items),
		Complete: true,
		Attempts: 1,
	}
	s.mu.Unlock()
}

// keepDerived carries a previous record's derived fields onto a fresh one, and only into the
// blanks.
//
// The rule is FR-86's: a value the file name gave is never replaced by one a header gave, so a field
// the new record already holds stays exactly as the name wrote it. A field it does not hold takes
// the previous record's value — which for grams is always the header's own answer, because the name
// never carries one — so a folder read over an unchanged tree costs no read and loses nothing.
func keepDerived(record *index.FileRecord, held index.FileRecord) {
	if record.PrinterModel == nil && held.PrinterModel != nil {
		model := *held.PrinterModel
		record.PrinterModel = &model
	}

	if record.Material == nil && held.Material != nil {
		material := *held.Material
		record.Material = &material
	}

	if record.NozzleMM == nil && held.NozzleMM != nil {
		nozzle := *held.NozzleMM
		record.NozzleMM = &nozzle
	}

	if record.LayerHeightMM == nil && held.LayerHeightMM != nil {
		height := *held.LayerHeightMM
		record.LayerHeightMM = &height
	}

	if record.FilamentG == nil && held.FilamentG != nil {
		grams := *held.FilamentG
		record.FilamentG = &grams
	}

	if record.EstimatedSeconds == nil && held.EstimatedSeconds != nil {
		seconds := *held.EstimatedSeconds
		record.EstimatedSeconds = &seconds
	}
}

// queueChild adds one subfolder a listing named to the front of this pass's queue, so the walk
// descends as it goes rather than sweeping one level at a time.
//
// `seen` is what keeps it honest: a folder is queued once per pass, so a listing that names the
// same folder twice, or a stick whose paths point at each other, cannot spin the walk for ever.
// The name is stored the way every other path in the index is — no leading slash — because the
// folder a record reports and the folder a listing is asked for have to be the same string.
func (s *Scheduler) queueChild(work *printerWork, path string) {
	child := strings.TrimPrefix(strings.TrimSpace(path), "/")
	if child == "" {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// A subfolder a listing named is a folder this pass has to read, so it is discovered as
	// well as queued: it is part of what "every discovered folder has been read" counts.
	work.pass.discover(child)

	if work.seen[child] || contains(work.queue, child) {
		return
	}

	work.queue = append([]string{child}, work.queue...)
	work.seen[child] = true
}

// recordOf builds one file record from one listing entry.
func recordOf(
	printerID, printerName string, entry deviceapi.File, folder string,
	materials, models []string, now time.Time,
) index.FileRecord {
	display := strings.TrimSpace(entry.DisplayName)
	if display == "" {
		display = entry.Name
	}

	held := index.FileRecord{
		PrinterID:    printerID,
		PrinterName:  printerName,
		Path:         strings.TrimPrefix(entry.Path, "/"),
		Folder:       folder,
		ShortName:    entry.Name,
		DisplayName:  display,
		SizeBytes:    entry.Size,
		Modified:     time.Unix(entry.Modified, 0).UTC(),
		ReadOnly:     entry.ReadOnly,
		Extension:    extensionOf(display),
		ConfigState:  index.ConfigNone,
		HasThumbnail: index.HintUnknown,
		FolderReadAt: now,
	}

	held.Version = index.Version(held)

	named := index.ParseName(display, materials, models)
	held.Material = named.Material
	held.NozzleMM = named.NozzleMM
	held.LayerHeightMM = named.LayerMM
	held.PrinterModel = named.Model
	held.EstimatedSeconds = named.Seconds

	return held
}

// applyFailure records one failed request: the grant-missing state for a refusal the module
// can never clear by retrying, and a backoff for everything else.
func (s *Scheduler) applyFailure(work *printerWork, err error, grantMissing bool) {
	s.mu.Lock()
	work.attempts++
	work.backoff = nextBackoff(work.backoff)
	work.nextTry = s.now().Add(work.backoff)
	s.deferred++

	switch {
	case grantMissing:
		work.doc.Walk = index.WalkState{
			State:    index.WalkBackoff,
			Attempts: work.attempts,
			Last:     s.now().UTC(),
			Reason:   ReasonGrantMissing,
		}
		work.grant = false
	case errors.Is(err, errNoStorage):
		work.doc.Walk = index.WalkState{
			State:    index.WalkBackoff,
			Attempts: work.attempts,
			Last:     s.now().UTC(),
			Reason:   ReasonStorageAbsent,
		}
		work.storage = index.StorageAbsent
		work.doc.Storage = index.StorageAbsent
	default:
		work.doc.Walk = index.WalkState{
			State:    index.WalkBackoff,
			Attempts: work.attempts,
			Last:     s.now().UTC(),
			Reason:   ReasonNotAnswering,
		}
		work.doc.Connection = index.ConnectionNotAnswering
	}

	backoff := work.backoff
	attempts := work.attempts
	s.mu.Unlock()

	s.publish(work, false)
	s.saveWalk(work)

	if grantMissing {
		if attempts == 1 {
			s.logf("printer=%s: the module has no operator grant on this printer yet, so its folders are not read", work.id)
		}

		return
	}

	s.logf("printer=%s did not answer (%v): the next read is in %s", work.id, err, backoff)
}

// SetGrant records the module's own operate answer, which the snapshot carries so a row can
// say the grant is missing without a second question.
func (s *Scheduler) SetGrant(printerID string, held bool) {
	s.mu.Lock()
	work, known := s.printers[printerID]
	changed := false

	if known {
		changed = work.grant != held
		work.grant = held
	}
	s.mu.Unlock()

	if !known || !changed {
		return
	}

	s.publish(work, false)
}

// deferFolder records one empty or gated read.
//
// It is retried after EmptyRetryAfter, up to EmptyAttempts times in this pass, keeping the
// folder's rows and marking complete false meanwhile; after that the folder is counted as
// deferred, logged once, and queued for the next pass. The pass still finishes (AC-8).
func (s *Scheduler) deferFolder(work *printerWork, folder string) {
	s.mu.Lock()

	record, present := work.doc.Folders[folder]
	if !present {
		record = index.FolderRecord{Path: folder}
	}

	attempts := 1
	if work.waiting != nil && work.waiting.folder == folder {
		attempts = work.waiting.attempts + 1
	}

	record.Complete = false
	record.Attempts = attempts
	done := attempts >= EmptyAttempts

	if done {
		record.Deferred = true
		work.waiting = nil

		if !contains(work.queue, folder) {
			work.queue = append(work.queue, folder)
			work.seen[folder] = true
		}
	} else {
		work.waiting = &deferred{folder: folder, attempts: attempts, at: s.now().Add(EmptyRetryAfter)}
	}

	// A folder whose read was deferred is a folder this pass has finished with: the deferral is
	// a fact about the read, never about the folder, and the pass still finishes (FR-61).
	if done && work.pass != nil {
		work.pass.done(folder)
	}

	// A folder whose rows this read did not replace keeps them: nothing above touched
	// work.doc.Files, which is the whole point of the inverted rule.
	work.doc.Folders[folder] = record
	s.deferred++
	files := len(work.doc.Files)
	s.mu.Unlock()

	// The folder's completeness changed, so the document is written: a restart that read a deferred
	// folder as complete would show rows it never confirmed.
	s.publish(work, true)

	if done {
		s.logf("printer=%s folder=%q answered nothing after %d attempts: kept its %d rows and deferred it to the next pass",
			work.id, folder, attempts, files)
	}
}

// joinHistory refreshes one printer's deduped, joined history. It is called after a completed
// folder and after each settle, which is what moves Last printed and the count.
func (s *Scheduler) joinHistory(ctx context.Context, work *printerWork) ([]index.HistoryRecord, int) {
	rows, err := s.devices.History(ctx, "", work.id)
	if err != nil {
		// A history read that failed is not a reason to lose the rows this printer had: the
		// snapshot keeps them and the next pass tries again.
		s.logf("printer=%s: the job history could not be read: %v", work.id, err)

		s.mu.Lock()
		defer s.mu.Unlock()

		return work.doc.History, work.doc.HistoryUnmatched
	}

	s.mu.Lock()
	files := make(map[string]*index.FileRecord, len(work.doc.Files))

	for at := range work.doc.Files {
		record := work.doc.Files[at]
		files[at] = &record
	}
	s.mu.Unlock()

	joined, unmatched := index.JoinHistory(rows, files)

	return joined, unmatched
}

// RefreshHistory re-reads one printer's history and publishes, which is what the two job
// events do.
func (s *Scheduler) RefreshHistory(ctx context.Context, printerID string) {
	s.mu.Lock()
	work, known := s.printers[printerID]
	s.mu.Unlock()

	if !known {
		return
	}

	joined, unmatched := s.joinHistory(ctx, work)

	s.mu.Lock()
	work.doc.History, work.doc.HistoryUnmatched = joined, unmatched
	work.doc.Recompute()
	s.mu.Unlock()

	s.publish(work, true)
}

// publish builds one immutable snapshot and stores it in one atomic step.
//
// Everything that reads the document happens under the one lock the walk writes it under. Building
// the snapshot walks the document's maps and the store's own encode does too, and the enrichment
// worker publishes from its own goroutine — so a read outside the lock is not a race a detector
// reports and a test can wait on, it is `fatal error: concurrent map iteration and map write`, which
// took the live module down mid-pass with 650 reads in flight (PMC-08). The lock is held for the
// encode and the write; the answer is published after it is released.
func (s *Scheduler) publish(work *printerWork, persist bool) {
	enrichState := index.EnrichState{}

	if s.store != nil {
		if held, err := s.store.ReadEnrich(work.id); err == nil {
			enrichState = held.EnrichState
		}
	}

	s.mu.Lock()

	doc := work.doc
	grant := work.grant

	snapshot := index.NewSnapshot(doc, enrichState)
	snapshot.Enabled = true
	snapshot.Grant = grant

	var writeErr error

	if persist && s.store != nil {
		writeErr = s.store.Write(work.id, doc)
	}

	s.mu.Unlock()

	s.pub.Publish(work.id, snapshot)

	if writeErr != nil {
		s.logf("printer=%s: the index could not be written: %v", work.id, writeErr)
	}
}

// saveWalk writes the scheduler's own record for one printer, which is kept apart from the
// index so a folder's publish rewrites the index and not this.
func (s *Scheduler) saveWalk(work *printerWork) {
	if s.store == nil {
		return
	}

	s.mu.Lock()
	held := store.WalkDocument{
		PrinterID: work.id,
		Walk:      work.doc.Walk,
		Storage:   work.doc.Storage,
		NextSweep: work.nextSweep,
		LastSweep: work.lastSweep,
	}
	s.mu.Unlock()

	if err := s.store.WriteWalk(work.id, held); err != nil {
		s.logf("printer=%s: the walk state could not be written: %v", work.id, err)
	}
}

// queuePass queues the folders this printer's next pass reads: the mount itself, then every
// folder the document already knows under it.
func (s *Scheduler) queuePass(work *printerWork) {
	s.mu.Lock()
	defer s.mu.Unlock()

	work.queue = queueAll(work.doc)
	work.seen = map[string]bool{}

	for _, folder := range work.queue {
		work.seen[folder] = true
	}
}

// queueAll answers every folder this printer has been read at, sorted. The mount is
// discovered from the root read, so it is not in this list: the root read comes first.
func queueAll(doc index.Document) []string {
	held := make([]string, 0, len(doc.Folders))

	for folder := range doc.Folders {
		held = append(held, folder)
	}

	sort.Strings(held)

	return held
}

// queuePass(mount) is queueAll for the storage a root read just named.
func queuePass(doc index.Document, mount string) []string {
	held := make([]string, 0, len(doc.Folders)+1)

	for folder := range doc.Folders {
		if folder == "" || folder == mount || strings.HasPrefix(folder, mount+"/") {
			held = append(held, folder)
		}
	}

	if !contains(held, mount) {
		held = append(held, mount)
	}

	sort.Strings(held)

	return held
}

// contains reports whether one string is in a list.
func contains(held []string, wanted string) bool {
	for _, one := range held {
		if one == wanted {
			return true
		}
	}

	return false
}

// chooseStorage names the storage to read: the sole `usb` entry; else the one whose
// mountpoint is /usb; else the first; and empty for a printer that reports none.
func chooseStorage(storages []deviceapi.Storage) string {
	if len(storages) == 0 {
		return ""
	}

	usb := make([]deviceapi.Storage, 0, len(storages))

	for _, storage := range storages {
		if strings.EqualFold(strings.TrimSpace(storage.Name), "usb") {
			usb = append(usb, storage)
		}
	}

	switch {
	case len(usb) == 1:
		return strings.Trim(usb[0].Name, "/")
	case len(usb) == 0:
		// Nothing names usb: the first storage the printer reported is the one its own
		// screen shows first, and one log line says so.
		return strings.Trim(strings.TrimSpace(storages[0].Name), "/")
	}

	for _, storage := range usb {
		if strings.EqualFold(strings.TrimSuffix(storage.Mountpoint, "/"), "/usb") {
			return strings.Trim(storage.Name, "/")
		}
	}

	return strings.Trim(usb[0].Name, "/")
}

// nextBackoff is the per-printer backoff: 5 s, 15 s, 60 s, 300 s, and 300 s for ever.
func nextBackoff(held time.Duration) time.Duration {
	switch {
	case held < BackoffFloor:
		return BackoffFloor
	case held < 15*time.Second:
		return 15 * time.Second
	case held < 60*time.Second:
		return 60 * time.Second
	default:
		return BackoffCeiling
	}
}

// isGrantMissing reports whether one refusal is the host's access code, which is the
// grant-missing state and not a backoff.
func isGrantMissing(err error) bool {
	if err == nil {
		return false
	}

	return errors.Is(err, deviceapi.ErrDenied) || errors.Is(err, deviceapi.ErrVerbUnknown)
}

// extensionOf is the lower-case extension of a display name, and empty for one with none.
func extensionOf(name string) string {
	at := strings.LastIndexByte(name, '.')
	if at <= 0 || at == len(name)-1 {
		return ""
	}

	return strings.ToLower(name[at+1:])
}

// folderOf is the folder one storage-prefixed path sits in: usb for a file at the mount
// root, usb/rich/fence for usb/rich/fence/PART.GCO.
func folderOf(filePath, fallback string) string {
	cleaned := strings.TrimPrefix(strings.TrimSpace(filePath), "/")
	if cleaned == "" {
		return fallback
	}

	dir := path.Dir(cleaned)
	if dir == "." || dir == "/" {
		return ""
	}

	return dir
}

// FolderOf is folderOf for a path whose folder is not known yet.
func FolderOf(filePath string) string {
	return folderOf(filePath, "")
}

// Printers lists the printer ids this scheduler holds, sorted.
func (s *Scheduler) Printers() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]string(nil), s.order...)
}

// Enabled reports whether one printer is in this scheduler's rotation.
func (s *Scheduler) Enabled(printerID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, known := s.printers[printerID]

	return known
}

// State is one printer's scheduler state, for /status and for a test.
type State struct {
	PrinterID string
	Printing  bool
	Storage   string
	Grant     bool
	Queue     int
	Dirty     int
	Backoff   time.Duration
	Attempts  int
	Walk      index.WalkState
	Deferred  int
}

// StateOf answers one printer's scheduler state.
func (s *Scheduler) StateOf(printerID string) (State, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	work, known := s.printers[printerID]
	if !known {
		return State{}, false
	}

	return State{
		PrinterID: printerID,
		Printing:  work.printing,
		Storage:   work.doc.Storage,
		Grant:     work.grant,
		Queue:     len(work.queue),
		Dirty:     len(work.dirty),
		Backoff:   work.backoff,
		Attempts:  work.attempts,
		Walk:      work.doc.Walk,
		Deferred:  work.doc.DeferredFolders(),
	}, true
}

// Counting is what /status reports module-wide: requests made, folders completed, deferred
// reads, and how many requests are in flight.
type Counting struct {
	Requests  int `json:"requests"`
	Completed int `json:"folders_completed"`
	Deferred  int `json:"deferred_reads"`
	Inflight  int `json:"inflight"`
}

// Counts is this scheduler's tally.
func (s *Scheduler) Counts() Counting {
	s.mu.Lock()
	defer s.mu.Unlock()

	return Counting{Requests: s.requests, Completed: s.completed, Deferred: s.deferred, Inflight: s.inflight}
}

// SleepContext waits, and answers false when the context ended first.
func SleepContext(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}

	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
