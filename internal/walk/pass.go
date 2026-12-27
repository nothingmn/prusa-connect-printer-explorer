package walk

// The light pass, and the generation a rebuild builds beside it.
//
// # The light pass, and what "complete" means (PMC-07, defect)
//
// A pass is complete when **every folder it discovered has been read**, not when the event
// stream goes quiet. That distinction is the whole of the defect the acceptance run found:
// the host announces a `device.files.changed` frame for every folder of the module's own
// walk, so a pass that ended "when nothing more was announced" never ended — each folder it
// read produced another announcement, `/files` said `building: true` for ever, and the index
// was in fact complete.
//
// So a pass carries the two sets that answer the question directly: the folders it
// discovered (the mount, every folder the previous generation knew, and every subfolder a
// listing named) and the folders it read. A folder announced while a pass is open is queued
// and **not** discovered: it is an incremental update, and an update cannot hold a pass open.
// A folder whose read was deferred counts as read, because the pass's rule is that a
// deferral is a fact about the read and never about the folder (FR-61).
//
// # The generation (PMC-06)
//
// A nightly rebuild builds a new generation directory beside the live one: a fresh walk of
// the tree into a fresh document, a fresh history snapshot, and the raw metadata documents
// reused from the live generation only where the file's path, size and modified instant all
// match. Head reads for versions the new generation has not seen land in it (the store
// writes them into both), and the generation is swapped in by one atomic pointer write once
// its light pass is complete, its history has landed, and every eligible `.bgcode` version in
// it has been head-read (PMC-07).
//
// While it builds, the live generation keeps serving and its event-driven folder updates
// apply to it; a folder the live pass re-reads during the build is read by the staged pass
// too, and the staged record takes the live record's enrichment state where the version still
// matches, which is what carries a print's own changes across the swap.

import (
	"context"
	"strings"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/deviceapi"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// lightPass is one pass over one printer, as the two sets that decide whether it is done.
type lightPass struct {
	discovered map[string]bool
	read       map[string]bool
	started    time.Time
}

// newPass starts a pass over the folders one root read queued.
func newPass(folders []string, now time.Time) *lightPass {
	held := &lightPass{
		discovered: make(map[string]bool, len(folders)),
		read:       make(map[string]bool, len(folders)),
		started:    now,
	}

	for _, folder := range folders {
		held.discovered[folder] = true
	}

	return held
}

// discover adds one folder the pass has to read, which a listing naming a subfolder does.
func (p *lightPass) discover(folder string) {
	if p == nil || folder == "" {
		return
	}

	p.discovered[folder] = true
}

// done marks one folder read: a completed read, or a read that was deferred after its
// attempts. Both are answers, and the pass may finish on either.
func (p *lightPass) done(folder string) {
	if p == nil {
		return
	}

	p.read[folder] = true
}

// remaining is how many folders the pass has discovered and not yet read.
func (p *lightPass) remaining() int {
	if p == nil {
		return 0
	}

	left := 0

	for folder := range p.discovered {
		if !p.read[folder] {
			left++
		}
	}

	return left
}

// complete reports whether every discovered folder has been read.
func (p *lightPass) complete() bool {
	if p == nil {
		return false
	}

	return p.remaining() == 0
}

// stagedBuild is one generation being built beside the live index.
type stagedBuild struct {
	generation int
	doc        index.Document
	queue      []string
	seen       map[string]bool
	pass       *lightPass
	waiting    *deferred
	// lightComplete is set the moment every folder the build discovered has been read,
	// which is the first of the three conditions the swap waits for.
	lightComplete bool
	// historyDone is the second: the history snapshot has landed in this generation.
	historyDone bool
	started     time.Time
}

// next answers the folder this build reads next: a deferred retry first, then the queue.
func (b *stagedBuild) next() (string, bool) {
	if b == nil {
		return "", false
	}

	if b.waiting != nil {
		return b.waiting.folder, true
	}

	if len(b.queue) == 0 {
		return "", false
	}

	folder := b.queue[0]
	b.queue = b.queue[1:]

	return folder, true
}

// queued reports whether the build has any folder left to read.
func (b *stagedBuild) queued() bool {
	if b == nil {
		return false
	}

	return b.waiting != nil || len(b.queue) > 0
}

// beginRebuild starts a generation for one printer, taking the scheduler's lock itself.
func (s *Scheduler) beginRebuild(work *printerWork) bool {
	s.mu.Lock()

	started := s.beginRebuildLocked(work)

	s.mu.Unlock()

	return started
}

// beginRebuildLocked starts a generation with the scheduler's lock already held.
//
// The store's three calls are small file writes under the lock, which is what makes the
// decision "no build is running, so start one" atomic with respect to a second turn.
func (s *Scheduler) beginRebuildLocked(work *printerWork) bool {
	if s.store == nil {
		return false
	}

	if work.staged != nil || !work.rooted || work.mount == "" {
		// A build needs a mount to walk: without one there is nothing to read into the new
		// generation, and an empty generation must never be swapped in.
		return false
	}

	mount := work.mount
	live := work.doc
	known := queuePass(live, mount)

	generation, err := s.store.Begin(work.id, s.now())
	if err != nil {
		s.logf("printer=%s: a rebuild could not start: %v", work.id, err)

		return false
	}

	build := &stagedBuild{
		generation: generation,
		doc:        index.NewDocument(index.PrinterRef{ID: work.id, Name: live.Printer.Name}),
		queue:      known,
		seen:       map[string]bool{},
		pass:       newPass(known, s.now()),
		started:    s.now(),
	}

	for _, folder := range known {
		build.seen[folder] = true
	}

	build.doc.Storage = index.StorageMounted
	build.doc.Connection = index.ConnectionConnected

	// The documents a version already has are reused rather than re-read: same path, same
	// size, same modified instant, same version key.
	versions := make(map[string]bool, len(live.Files))

	for _, record := range live.Files {
		versions[index.VersionKey(record)] = true
	}

	previous, pointerErr := s.store.Current(work.id)
	if pointerErr == nil {
		if copied, reuseErr := s.store.ReuseDocs(work.id, previous.Generation, generation, versions); reuseErr != nil {
			s.logf("printer=%s: the previous generation's metadata could not all be reused: %v", work.id, reuseErr)
		} else if copied > 0 {
			s.logf("printer=%s: reusing %d metadata document(s) whose version has not changed", work.id, copied)
		}
	}

	work.staged = build
	work.turn = false

	s.logf("printer=%s: rebuild started into generation %d, %d folder(s) queued", work.id, generation, len(known))

	return true
}

// applyStagedFolder applies one folder read into the staged generation.
//
// The rules are the live pass's: an empty answer is a deferred read and never an empty
// folder, and a completed read replaces the folder's rows wholesale. The one addition is the
// carry-over: a record whose version the live generation already read keeps that read's
// state, which is how a head read finished during the build survives into it.
func (s *Scheduler) applyStagedFolder(work *printerWork, folder string, listing deviceapi.Listing, err error) {
	if err != nil {
		s.logf("printer=%s: a rebuild's read of %q failed: %v", work.id, folder, err)

		s.deferStaged(work, folder)

		return
	}

	if len(listing.Items) == 0 {
		s.deferStaged(work, folder)

		return
	}

	s.replaceStaged(work, folder, listing)

	s.mu.Lock()
	build := work.staged
	if build == nil {
		s.mu.Unlock()

		return
	}

	build.waiting = nil
	build.doc.Recompute()

	finished := !build.queued() && build.pass.complete() && !build.lightComplete
	s.mu.Unlock()

	if finished {
		s.completeStagedLight(work)
	}
}

// deferStaged records one folder of a build whose read did not land. It is retried once after
// the ordinary pause and then counted as read: a rebuild that could not read a folder keeps
// the previous generation serving rather than replacing it with a tree missing that folder.
func (s *Scheduler) deferStaged(work *printerWork, folder string) {
	s.mu.Lock()

	build := work.staged
	if build == nil {
		s.mu.Unlock()

		return
	}

	attempts := 1
	if build.waiting != nil && build.waiting.folder == folder {
		attempts = build.waiting.attempts + 1
	}

	record, present := build.doc.Folders[folder]
	if !present {
		record = index.FolderRecord{Path: folder}
	}

	record.Complete = false
	record.Attempts = attempts
	build.doc.Folders[folder] = record

	if attempts >= EmptyAttempts {
		build.waiting = nil
		build.pass.done(folder)
	} else {
		build.waiting = &deferred{folder: folder, attempts: attempts, at: s.now().Add(EmptyRetryAfter)}
	}

	s.mu.Unlock()
}

// completeStagedLight records that a build's walk is finished, and takes the history snapshot
// the swap waits for.
func (s *Scheduler) completeStagedLight(work *printerWork) {
	s.mu.Lock()

	build := work.staged
	if build == nil || build.lightComplete {
		s.mu.Unlock()

		return
	}

	build.lightComplete = true
	files := len(build.doc.Files)
	folders := len(build.doc.Folders)
	generation := build.generation
	s.mu.Unlock()

	// The history is one fleet read, and it lands in the generation being built: a rebuild's
	// snapshot is taken when its tree is read, not carried from the generation it replaces.
	joined, unmatched := s.stagedHistory(work, generation)

	s.mu.Lock()
	if work.staged != nil && work.staged.generation == generation {
		work.staged.doc.History, work.staged.doc.HistoryUnmatched = joined, unmatched
		work.staged.doc.BuiltAt = s.now().UTC()
		work.staged.historyDone = true
		work.staged.doc.Recompute()
	}
	s.mu.Unlock()

	s.logf("printer=%s: generation %d's walk is complete (%d files, %d folders); it waits on the head reads",
		work.id, generation, files, folders)
}

// stagedHistory joins one printer's history into the staged document.
func (s *Scheduler) stagedHistory(work *printerWork, generation int) ([]index.HistoryRecord, int) {
	s.mu.Lock()
	build := work.staged
	if build == nil || build.generation != generation {
		s.mu.Unlock()

		return nil, 0
	}

	snapshot := index.NewSnapshot(build.doc, index.EnrichState{})
	s.mu.Unlock()

	return s.joinHistoryFor(work, snapshot)
}

// replaceStaged replaces one folder's rows in the staged document, carrying the live
// generation's read state where the version has not changed.
func (s *Scheduler) replaceStaged(work *printerWork, folder string, listing deviceapi.Listing) {
	materials, models := s.names()
	now := s.now().UTC()

	s.mu.Lock()

	build := work.staged
	if build == nil {
		s.mu.Unlock()

		return
	}

	live := make(map[string]index.FileRecord, len(work.doc.Files))
	for path, record := range work.doc.Files {
		live[path] = record
	}

	// What this build already holds of the folder, before its rows are replaced: a folder read
	// twice in one build keeps what the first read learned of a version that did not change.
	previous := make(map[string]index.FileRecord, len(build.doc.Files))

	for path, record := range build.doc.Files {
		if record.Folder != folder {
			continue
		}

		previous[path] = record
		delete(build.doc.Files, path)
	}

	s.mu.Unlock()

	for _, entry := range listing.Items {
		if entry.Folder {
			s.queueStagedChild(work, entry.Path)

			continue
		}

		record := recordOf(work.id, work.name, entry, folderOf(entry.Path, folder), materials, models, now)

		// The carry-over, in the order the two sources are trusted: what this build already
		// read of the file, then what the live generation read of the same version.
		for _, source := range []map[string]index.FileRecord{previous, live} {
			held, seen := source[record.Path]
			if !seen {
				continue
			}

			record.TimesPrinted = held.TimesPrinted
			record.LastPrintedAt = held.LastPrintedAt
			record.LastOutcome = held.LastOutcome
			record.LastDurationSeconds = held.LastDurationSeconds
			record.TotalPrintSeconds = held.TotalPrintSeconds

			if index.Version(held) == record.Version {
				record.ConfigState = held.ConfigState
				record.ConfigKeys = held.ConfigKeys
				record.RawDoc = held.RawDoc
				record.SHA256 = held.SHA256
				record.ToolChanges = held.ToolChanges
				record.ToolsUsed = held.ToolsUsed
				keepDerived(&record, held)
			}

			break
		}

		s.mu.Lock()
		if work.staged != nil && work.staged.generation == build.generation {
			work.staged.doc.Files[record.Path] = record
		}
		s.mu.Unlock()
	}

	s.mu.Lock()
	if work.staged != nil && work.staged.generation == build.generation {
		work.staged.doc.Folders[folder] = index.FolderRecord{
			Path: folder, ReadAt: now, Entries: len(listing.Items), Complete: true, Attempts: 1,
		}
		work.staged.pass.done(folder)
	}
	s.mu.Unlock()
}

// queueStagedChild adds one subfolder a staged listing named to the front of the build's
// queue, and to the folders the build has to read.
func (s *Scheduler) queueStagedChild(work *printerWork, path string) {
	child := strings.TrimPrefix(strings.TrimSpace(path), "/")
	if child == "" {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	build := work.staged
	if build == nil {
		return
	}

	build.pass.discover(child)

	if build.seen[child] {
		return
	}

	build.queue = append([]string{child}, build.queue...)
	build.seen[child] = true
}

// stagedReady reports whether a build may be swapped in: its walk is complete, its history
// has landed, and every eligible file version has had the deep read it asks for (PMC-07).
func (s *Scheduler) stagedReady(work *printerWork) bool {
	s.mu.Lock()

	build := work.staged
	if build == nil || !build.lightComplete || !build.historyDone || build.queued() {
		s.mu.Unlock()

		return false
	}

	versions := make([]string, 0, len(build.doc.Files))

	for _, record := range build.doc.Files {
		if record.Extension != extensionBGCodeForSwap && record.Extension != extensionGCodeForSwap {
			continue
		}

		versions = append(versions, index.VersionKey(record))
	}

	s.mu.Unlock()

	if s.opts.DeepDone == nil {
		return true
	}

	return s.opts.DeepDone(work.id, versions)
}

// The two extensions a rebuild waits on, as the enrichment worker names them.
const (
	extensionBGCodeForSwap = "bgcode"
	extensionGCodeForSwap  = "gcode"
)

// swapStaged makes the build the live generation: one pointer write, then the walk's own
// document is the new one, and what is older than the rollback goes.
func (s *Scheduler) swapStaged(work *printerWork) {
	s.mu.Lock()

	build := work.staged
	if build == nil {
		s.mu.Unlock()

		return
	}

	generation := build.generation
	doc := build.doc
	s.mu.Unlock()

	pointer, err := s.store.Swap(work.id, generation, s.now())
	if err != nil {
		s.logf("printer=%s: generation %d could not be swapped in: %v", work.id, generation, err)

		return
	}

	s.mu.Lock()

	doc.Walk = index.WalkState{State: index.WalkIdle, Last: s.now().UTC()}
	doc.CompletedAt = s.now().UTC()
	doc.BuiltAt = build.doc.BuiltAt
	work.doc = doc
	work.staged = nil
	work.pass = nil
	work.lightDone = true
	work.queue = nil
	work.seen = map[string]bool{}
	files := len(work.doc.Files)
	folders := len(work.doc.Folders)
	s.mu.Unlock()

	// The new generation's own document is written by the walk, which is the one writer of an
	// index document: the store's pointer already names it.
	s.publish(work, true)
	s.saveWalk(work)

	removed, pruneErr := s.store.PruneGenerations(work.id)
	if pruneErr != nil {
		s.logf("printer=%s: the generations older than the rollback could not all be removed: %v", work.id, pruneErr)
	}

	s.logf("printer=%s: generation %d is live (%d files, %d folders, full pass %s), previous generation kept, %d pruned",
		work.id, pointer.Generation, files, folders, pointer.FullPassAt.Format(time.RFC3339), len(removed))
}

// abortStaged drops a build without swapping it, which is what a switched-off printer or a
// stop does with a rebuild in flight.
func (s *Scheduler) abortStaged(work *printerWork) {
	s.mu.Lock()
	build := work.staged
	work.staged = nil
	s.mu.Unlock()

	if build != nil {
		s.logf("printer=%s: the rebuild into generation %d was abandoned", work.id, build.generation)
	}
}

// LightComplete reports whether one printer has completed a light pass at least once, which is
// what unlocks its deep reads (PMC-05).
func (s *Scheduler) LightComplete(printerID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	work, known := s.printers[printerID]
	if !known {
		return false
	}

	return work.lightDone
}

// Generation is one printer's index generation as /status and the grid's index block report
// it: which generation is live, when its last full pass completed, and whether a rebuild is
// being built beside it.
type Generation struct {
	Generation int
	FullPassAt time.Time
	Staged     bool
}

// GenerationOf answers one printer's generation state.
func (s *Scheduler) GenerationOf(printerID string) Generation {
	held := Generation{}

	if s.store != nil {
		if pointer, err := s.store.Current(printerID); err == nil {
			held.Generation = pointer.Generation
			held.FullPassAt = pointer.FullPassAt
		}
	}

	s.mu.Lock()
	work, known := s.printers[printerID]

	if known && work.staged != nil {
		held.Staged = true
	}
	s.mu.Unlock()

	if s.store != nil {
		if _, present := s.store.Staged(printerID); present {
			held.Staged = true
		}
	}

	return held
}

// StagedReport is one rebuild as a test and /status read it: the generation being built and
// the three things the swap waits on.
type StagedReport struct {
	Generation    int
	LightComplete bool
	HistoryDone   bool
	Queued        int
	Ready         bool
}

// StagedOf answers one printer's rebuild state.
func (s *Scheduler) StagedOf(printerID string) (StagedReport, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	work, known := s.printers[printerID]
	if !known || work.staged == nil {
		return StagedReport{}, false
	}

	return StagedReport{
		Generation:    work.staged.generation,
		LightComplete: work.staged.lightComplete,
		HistoryDone:   work.staged.historyDone,
		Queued:        len(work.staged.queue) + len(work.staged.pass.discovered) - len(work.staged.pass.read),
	}, true
}

// historyTimeout bounds one history read a rebuild makes. The live pass's own history read
// uses the caller's context; a rebuild's is started from the loop, so it carries its own.
const historyTimeout = 30 * time.Second

// joinHistoryFor joins one printer's history against the records of one document.
func (s *Scheduler) joinHistoryFor(work *printerWork, snapshot *index.Snapshot) ([]index.HistoryRecord, int) {
	ctx, cancel := context.WithTimeout(context.Background(), historyTimeout)

	defer cancel()

	rows, err := s.devices.History(ctx, "", work.id)
	if err != nil {
		s.logf("printer=%s: the job history could not be read for a rebuild: %v", work.id, err)

		return nil, 0
	}

	files := make(map[string]*index.FileRecord, len(snapshot.Files))

	for at := range snapshot.Files {
		record := snapshot.Files[at]
		files[record.Path] = &record
	}

	return index.JoinHistory(rows, files)
}
