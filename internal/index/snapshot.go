package index

import (
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// Snapshot is one printer's index as one request sees it: immutable, never edited
// in place. A request takes one and uses that pointer to the end of its answer, so
// a page can never be drawn half from one pass and half from the next (FR-97).
type Snapshot struct {
	Printer     PrinterRef
	Walk        WalkState
	BuiltAt     time.Time
	CompletedAt time.Time
	Storage     string
	Connection  string
	Enabled     bool
	Grant       bool
	Files       []FileRecord
	History     []HistoryRecord
	Unmatched   int
	Folders     int
	// Deferred is the folders the printer still has to read, which the index line
	// reports beside the folder count. The design's own Snapshot does not name it,
	// and its /printers answer prints the figure, so it is carried here rather than
	// read from the document a second time.
	Deferred int
	Enrich   EnrichState

	byPath map[string]*FileRecord
}

// NewSnapshot builds a snapshot from one document and the enrichment state beside
// it. The files are sorted by path here, once, so every later reader of the same
// snapshot sees one order and the search table is built over a stable slice.
//
// Enabled and Grant are left as the caller sets them: the walk publishes a
// printer it has read, and whether the operator has that printer switched on is
// the publisher's own answer, not the document's.
func NewSnapshot(doc Document, enrich EnrichState) *Snapshot {
	files := make([]FileRecord, 0, len(doc.Files))

	for _, path := range doc.Paths() {
		files = append(files, doc.Files[path])
	}

	held := &Snapshot{
		Printer:     doc.Printer,
		Walk:        doc.Walk,
		BuiltAt:     doc.BuiltAt,
		CompletedAt: doc.CompletedAt,
		Storage:     doc.Storage,
		Connection:  doc.Connection,
		Files:       files,
		History:     append([]HistoryRecord(nil), doc.History...),
		Unmatched:   doc.HistoryUnmatched,
		Folders:     len(doc.Folders),
		Deferred:    doc.DeferredFolders(),
		Enrich:      copyEnrich(enrich),
		byPath:      make(map[string]*FileRecord, len(files)),
	}

	for at := range held.Files {
		held.byPath[held.Files[at].Path] = &held.Files[at]
	}

	return held
}

// File answers one file record of this snapshot, by path. The pointer belongs to
// the snapshot, so a caller must not write through it.
func (s *Snapshot) File(path string) (*FileRecord, bool) {
	if s == nil {
		return nil, false
	}

	held, present := s.byPath[path]

	return held, present
}

// copyEnrich copies an enrichment state, because the snapshot carries a *copy* of
// it: the worker keeps writing its own document, and a request reading the queue
// must not race it.
func copyEnrich(state EnrichState) EnrichState {
	return EnrichState{
		Queue:      append([]EnrichItem(nil), state.Queue...),
		SpentToday: copySpend(state.SpentToday),
		Completed:  append([]string(nil), state.Completed...),
		Off:        state.Off,
		Skipped:    copyStrings(state.Skipped),
	}
}

// copyStrings copies a key-to-sentence map, and a nil one stays nil.
func copyStrings(held map[string]string) map[string]string {
	if held == nil {
		return nil
	}

	copied := make(map[string]string, len(held))
	for key, value := range held {
		copied[key] = value
	}

	return copied
}

// copySpend copies the day-to-bytes map. A nil map stays nil, which reads as "no
// bytes spent" without allocating one per printer at start.
func copySpend(spent map[string]int64) map[string]int64 {
	if spent == nil {
		return nil
	}

	copied := make(map[string]int64, len(spent))
	for day, bytes := range spent {
		copied[day] = bytes
	}

	return copied
}

// Publisher owns the current snapshot per printer.
//
// One atomic pointer per printer and a map guarded by a mutex: a publish is one
// atomic store, so a reader either sees the whole new state or the whole old one,
// and printers can be added and removed while requests are being answered.
type Publisher struct {
	mu   sync.RWMutex
	held map[string]*slot
}

// slot is one printer's current snapshot. The pointer is the whole of the state,
// which is what makes a publish atomic without a lock a reader has to take.
type slot struct {
	current atomic.Pointer[Snapshot]
}

// NewPublisher returns a publisher holding no printers.
func NewPublisher() *Publisher {
	return &Publisher{held: map[string]*slot{}}
}

// Get answers the snapshot a request should read for one printer.
func (p *Publisher) Get(printerID string) (*Snapshot, bool) {
	p.mu.RLock()
	held, present := p.held[printerID]
	p.mu.RUnlock()

	if !present {
		return nil, false
	}

	snapshot := held.current.Load()
	if snapshot == nil {
		return nil, false
	}

	return snapshot, true
}

// Publish replaces one printer's snapshot in one atomic store. The snapshot the
// caller passes must be complete: nothing here edits it.
func (p *Publisher) Publish(printerID string, snapshot *Snapshot) {
	if snapshot == nil {
		// A nil snapshot clears nothing: a publisher that dropped a printer's last good answer on a
		// nil argument would be a route answering an empty index between two passes.
		return
	}

	p.mu.RLock()
	held, present := p.held[printerID]
	p.mu.RUnlock()

	if !present {
		p.mu.Lock()

		held, present = p.held[printerID]
		if !present {
			held = &slot{}
			p.held[printerID] = held
		}

		p.mu.Unlock()
	}

	held.current.Store(snapshot)
}

// Set makes the publisher hold exactly these printers — the enabled set, and
// nothing else.
//
// It takes the enabled set on purpose. Putting one request's visible set into
// module-global state would make the walk index for one caller and stop indexing
// for the next; the caller's visible set is applied where it belongs, at request
// time, by the handler holding the principal.
func (p *Publisher) Set(ids []string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	wanted := make(map[string]bool, len(ids))
	for _, id := range ids {
		wanted[id] = true
	}

	for id := range p.held {
		if !wanted[id] {
			delete(p.held, id)
		}
	}

	for id := range wanted {
		if _, present := p.held[id]; !present {
			p.held[id] = &slot{}
		}
	}
}

// IDs lists the printers this publisher holds, sorted, so a log line and an
// answer are stable between runs.
func (p *Publisher) IDs() []string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	held := make([]string, 0, len(p.held))
	for id := range p.held {
		held = append(held, id)
	}

	sort.Strings(held)

	return held
}
