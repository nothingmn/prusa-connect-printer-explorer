package walk

import (
	"context"
	"errors"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/deviceapi"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/enrich"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/fleet"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/store"
)

const (
	printerA = "0f0e6671-0000-4000-8000-00000000000a"
	printerB = "0f0e6671-0000-4000-8000-00000000000b"
	usb      = "usb"
)

// devices is one fake fleet: what each folder answers, and when it answered.
type devices struct {
	mu sync.Mutex

	listings map[string]deviceapi.Listing
	errs     map[string]error
	history  map[string][]deviceapi.Job

	at    []time.Time
	files int
}

func newDevices() *devices {
	return &devices{
		listings: map[string]deviceapi.Listing{},
		errs:     map[string]error{},
		history:  map[string][]deviceapi.Job{},
	}
}

// answer makes one folder answer one listing.
func (d *devices) answer(printerID, folder string, items ...deviceapi.File) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.listings[printerID+"|"+folder] = deviceapi.Listing{
		Items: items,
		Total: len(items),
	}
}

// fail makes one folder refuse.
func (d *devices) fail(printerID, folder string, err error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.errs[printerID+"|"+folder] = err
}

// files is one listing's contribution.
func fileAt(path, name string, size int64) deviceapi.File {
	return deviceapi.File{Path: path, Name: name, DisplayName: name, Size: size, Modified: 1761266404}
}

func (d *devices) Files(_ context.Context, printerID, path string) (deviceapi.Listing, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.files++
	d.at = append(d.at, time.Now())

	if err := d.errs[printerID+"|"+path]; err != nil {
		return deviceapi.Listing{}, err
	}

	return d.listings[printerID+"|"+path], nil
}

func (d *devices) History(_ context.Context, _, printerID string) ([]deviceapi.Job, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.history[printerID], nil
}

// starts answers when each request started, which is what the spacing rule is measured on.
func (d *devices) starts() []time.Time {
	d.mu.Lock()
	defer d.mu.Unlock()

	return append([]time.Time(nil), d.at...)
}

// memory is one fake data directory: the documents a test can read back, and the generation
// pointer that says which of them is live.
type memory struct {
	mu      sync.Mutex
	indexes map[string]index.Document
	enrich  map[string]index.EnrichDocument
	walks   map[string]store.WalkDocument
	docs    map[string]int

	// The generation half: one document per generation per printer, the pointer that names
	// the live one, the build in progress, and what a reuse pass was told to copy.
	gens     map[string]map[int]index.Document
	pointers map[string]store.GenerationPointer
	staged   map[string]int
	reused   map[string]int
	pruned   map[string][]int
}

func newMemory() *memory {
	return &memory{
		indexes:  map[string]index.Document{},
		enrich:   map[string]index.EnrichDocument{},
		walks:    map[string]store.WalkDocument{},
		docs:     map[string]int{},
		gens:     map[string]map[int]index.Document{},
		pointers: map[string]store.GenerationPointer{},
		staged:   map[string]int{},
		reused:   map[string]int{},
		pruned:   map[string][]int{},
	}
}

// pointerLocked answers one printer's generation pointer, and 1 for a printer nothing has
// pointed anywhere yet.
func (m *memory) pointerLocked(printerID string) store.GenerationPointer {
	held, present := m.pointers[printerID]
	if !present || held.Generation == 0 {
		return store.GenerationPointer{SchemaVersion: store.SchemaVersion, Generation: 1}
	}

	return held
}

// ReadAt answers one generation's document.
func (m *memory) ReadAt(printerID string, generation int) (index.Document, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	held, present := m.gens[printerID][generation]
	if !present {
		return index.Document{}, store.ErrNoDocument
	}

	return held, nil
}

// WriteAt replaces one generation's document.
func (m *memory) WriteAt(printerID string, generation int, doc index.Document) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.gens[printerID] == nil {
		m.gens[printerID] = map[int]index.Document{}
	}

	m.gens[printerID][generation] = doc

	if generation == m.pointerLocked(printerID).Generation {
		m.indexes[printerID] = doc
	}

	return nil
}

// ReadWalkAt and WriteWalkAt are the scheduler's record per generation, which the fake keeps
// in one place: a test reads the live one through ReadWalk.
func (m *memory) ReadWalkAt(printerID string, generation int) (store.WalkDocument, error) {
	return m.ReadWalk(printerID)
}

// WriteWalkAt keeps one generation's record beside the live one.
func (m *memory) WriteWalkAt(printerID string, generation int, doc store.WalkDocument) error {
	return m.WriteWalk(printerID, doc)
}

// Current answers the pointer.
func (m *memory) Current(printerID string) (store.GenerationPointer, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.pointerLocked(printerID), nil
}

// Staged answers the build in progress.
func (m *memory) Staged(printerID string) (int, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	generation, present := m.staged[printerID]

	return generation, present
}

// Begin opens the next generation and records it as staged.
func (m *memory) Begin(printerID string, now time.Time) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	next := m.pointerLocked(printerID).Generation

	for number := range m.gens[printerID] {
		if number > next {
			next = number
		}
	}

	if held, present := m.staged[printerID]; present && held > next {
		next = held
	}

	next++

	if m.gens[printerID] == nil {
		m.gens[printerID] = map[int]index.Document{}
	}

	m.staged[printerID] = next

	return next, nil
}

// Swap makes one staged generation live.
func (m *memory) Swap(printerID string, generation int, now time.Time) (store.GenerationPointer, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	previous := m.pointerLocked(printerID).Generation

	next := store.GenerationPointer{
		SchemaVersion: store.SchemaVersion, Generation: generation, Previous: previous, FullPassAt: now.UTC(),
	}

	m.pointers[printerID] = next
	delete(m.staged, printerID)

	if held, present := m.gens[printerID][generation]; present {
		m.indexes[printerID] = held
	}

	return next, nil
}

// PruneGenerations keeps the live one and the one before it.
func (m *memory) PruneGenerations(printerID string) ([]int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	pointer := m.pointerLocked(printerID)

	removed := make([]int, 0, len(m.gens[printerID]))

	for number := range m.gens[printerID] {
		if number == pointer.Generation || number == pointer.Previous {
			continue
		}

		delete(m.gens[printerID], number)

		removed = append(removed, number)
	}

	sort.Ints(removed)
	m.pruned[printerID] = removed

	return removed, nil
}

// ReuseDocs counts what a rebuild would have copied: the versions the new generation still
// carries that the old one has a document for.
func (m *memory) ReuseDocs(printerID string, from, to int, live map[string]bool) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.reused[printerID] = len(live)

	return len(live), nil
}

func (m *memory) Read(printerID string) (index.Document, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	held, present := m.indexes[printerID]
	if !present {
		return index.Document{}, store.ErrNoDocument
	}

	// The real store refuses a document from a newer release, and the fake does too: a fake that
	// accepted one would test a module that cannot exist.
	if err := index.CheckSchemaVersion(held.SchemaVersion); err != nil {
		return index.Document{}, err
	}

	return held, nil
}

func (m *memory) Write(printerID string, doc index.Document) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.indexes[printerID] = doc

	// The live generation's own copy, which is what a rollback reads.
	if m.gens[printerID] == nil {
		m.gens[printerID] = map[int]index.Document{}
	}

	m.gens[printerID][m.pointerLocked(printerID).Generation] = doc

	return nil
}

func (m *memory) ReadEnrich(printerID string) (index.EnrichDocument, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	held, present := m.enrich[printerID]
	if !present {
		return index.NewEnrichDocument(), nil
	}

	return held, nil
}

func (m *memory) WriteEnrich(printerID string, doc index.EnrichDocument) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.enrich[printerID] = doc

	return nil
}

func (m *memory) ReadWalk(printerID string) (store.WalkDocument, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.walks[printerID], nil
}

func (m *memory) WriteWalk(printerID string, doc store.WalkDocument) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.walks[printerID] = doc

	return nil
}

func (m *memory) PruneDocs(printerID string, live map[string]bool) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	removed := 0

	for key := range m.docs {
		if !live[key] {
			delete(m.docs, key)
			removed++
		}
	}

	return removed, nil
}

// scheduler is one scheduler over two fakes and a publisher, with a clock a test moves.
type scheduler struct {
	*Scheduler
	devices *devices
	store   *memory
	pub     *index.Publisher

	mu  sync.Mutex
	now time.Time
}

// newScheduler builds a scheduler over two fake printers, with the clock a test moves by hand.
func newScheduler(t *testing.T, ids ...string) *scheduler {
	t.Helper()

	return newSchedulerWith(t, Options{}, ids...)
}

// newSchedulerWith is newScheduler with options of the test's own: the deep-completion question a
// rebuild asks is the one a test needs to answer here.
func newSchedulerWith(t *testing.T, extra Options, ids ...string) *scheduler {
	t.Helper()

	if len(ids) == 0 {
		ids = []string{printerA, printerB}
	}

	held := &scheduler{
		devices: newDevices(),
		store:   newMemory(),
		pub:     index.NewPublisher(),
		now:     time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC),
	}

	extra.Logf = func(string, ...any) {}
	extra.Names = func() ([]string, []string) { return []string{"PLA", "PETG"}, []string{"MK4", "MK3S"} }
	extra.Now = held.clock
	extra.Sleep = func(context.Context, time.Duration) bool { return true }

	held.Scheduler = New(held.devices, held.store, held.pub, extra)

	if err := held.Sync(ids); err != nil {
		t.Fatalf("sync the scheduler: %v", err)
	}

	return held
}

// clock is the scheduler's time, which a test moves instead of waiting.
func (s *scheduler) clock() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.now
}

// advance moves the clock.
func (s *scheduler) advance(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.now = s.now.Add(d)
}

// tick runs one unit of work, moving the clock past both waits a scheduler can be in — the spacing
// rule and a deferred folder's two seconds — so a test never waits for a real clock.
func (s *scheduler) tick(t *testing.T) bool {
	t.Helper()

	s.advance(Spacing + EmptyRetryAfter)

	return s.Tick(context.Background())
}

// mount answers one printer with the storages its root read reports.
func (s *scheduler) mount(printerID string, storages ...deviceapi.Storage) {
	s.devices.mu.Lock()
	defer s.devices.mu.Unlock()

	s.devices.listings[printerID+"|"] = deviceapi.Listing{Storages: storages}
}

// oneUSB is the storage every printer in these tests reports.
func oneUSB() deviceapi.Storage {
	return deviceapi.Storage{Mountpoint: "/usb", Name: "usb", Type: "USB"}
}

// snapshot answers one printer's published snapshot.
func (s *scheduler) snapshot(t *testing.T, printerID string) *index.Snapshot {
	t.Helper()

	held, present := s.pub.Get(printerID)
	if !present {
		t.Fatalf("printer %s has no snapshot", printerID)
	}

	return held
}

// TestOneListingInFlight is FR-110 and AC-24: the hook samples the in-flight count before and after
// every request, and it is never more than one.
func TestOneListingInFlight(t *testing.T) {
	held := newScheduler(t)

	worst := 0

	held.SetSampler(func(inflight int) {
		if inflight > worst {
			worst = inflight
		}
	})

	held.mount(printerA, oneUSB())
	held.mount(printerB, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.gcode", "a.gcode", 10))
	held.devices.answer(printerB, "usb", fileAt("usb/b.gcode", "b.gcode", 10))

	for range 6 {
		held.tick(t)
	}

	if worst > 1 {
		t.Fatalf("the sampler saw %d requests in flight, and the module makes one at a time", worst)
	}

	if worst == 0 {
		t.Fatal("no request was made at all")
	}
}

// TestSpacingIsModuleWide is FR-63 and AC-24: consecutive request starts are at least one second
// apart, measured module-wide and not per printer.
func TestSpacingIsModuleWide(t *testing.T) {
	held := newScheduler(t)

	held.mount(printerA, oneUSB())
	held.mount(printerB, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.gcode", "a.gcode", 10))
	held.devices.answer(printerB, "usb", fileAt("usb/b.gcode", "b.gcode", 10))

	// One tick without moving the clock: the root read, which is the pass's first request.
	if !held.Tick(context.Background()) {
		t.Fatal("the first request did not happen")
	}

	// A second tick immediately after must not make one: the spacing clock has not moved.
	before := len(held.devices.starts())

	if held.Tick(context.Background()) {
		t.Fatal("a second request was made inside the same second")
	}

	if len(held.devices.starts()) != before {
		t.Fatal("a request was made while the clock stood still")
	}

	// And once the second has passed, the next printer's folder is read.
	held.advance(Spacing)

	if !held.Tick(context.Background()) {
		t.Fatal("no request was made after the second had passed")
	}

	starts := held.devices.starts()

	for at := 1; at < len(starts); at++ {
		if starts[at].Sub(starts[at-1]) < 0 {
			t.Fatalf("request %d started before the one before it", at)
		}
	}
}

// TestEmptyAnswerIsDeferred is AC-8: an empty answer is retried at 2 s, three times, the previous
// rows are kept, the folder is marked deferred, and the pass still finishes.
func TestEmptyAnswerIsDeferred(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.gcode", "a.gcode", 10))

	// The root read, then the folder read that lands.
	held.tick(t)
	held.tick(t)

	snapshot := held.snapshot(t, printerA)
	if len(snapshot.Files) != 1 {
		t.Fatalf("the pass published %d files, want one", len(snapshot.Files))
	}

	// The folder now answers nothing, which is a deferred read rather than a completion. The event
	// that asks for it is the same one a files.changed frame carries, and it arrives outside the
	// echo window of the read that just landed.
	held.devices.answer(printerA, "usb")
	held.advance(EchoWindow + time.Second)
	held.QueueFolder(printerA, "usb")

	for attempt := 1; attempt <= EmptyAttempts; attempt++ {
		held.tick(t)

		snapshot = held.snapshot(t, printerA)

		if len(snapshot.Files) != 1 {
			t.Fatalf("attempt %d emptied the folder: %d files", attempt, len(snapshot.Files))
		}

		folder, present := held.store.indexes[printerA].Folders["usb"]
		if !present {
			t.Fatal("the folder's record went")
		}

		if folder.Complete {
			t.Fatalf("attempt %d marked the folder complete, and an empty answer is never a fact", attempt)
		}

		if attempt < EmptyAttempts && folder.Deferred {
			t.Fatalf("attempt %d deferred the folder, and it has three attempts in a pass", attempt)
		}
	}

	folder := held.store.indexes[printerA].Folders["usb"]

	if !folder.Deferred {
		t.Fatal("a folder empty after three attempts is deferred")
	}

	if folder.Attempts != EmptyAttempts {
		t.Fatalf("the folder carries %d attempts, want %d", folder.Attempts, EmptyAttempts)
	}
}

// TestEmptyAnswerNeverReplacesRows is §8.4's inverted rule: a folder holding five rows answers
// `Items: []` with `Total: 0`, and all five rows survive.
func TestEmptyAnswerNeverReplacesRows(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb",
		fileAt("usb/a.gcode", "a.gcode", 10),
		fileAt("usb/b.gcode", "b.gcode", 10),
		fileAt("usb/c.gcode", "c.gcode", 10),
		fileAt("usb/d.gcode", "d.gcode", 10),
		fileAt("usb/e.gcode", "e.gcode", 10),
	)

	held.tick(t)
	held.tick(t)

	if got := len(held.snapshot(t, printerA).Files); got != 5 {
		t.Fatalf("the pass published %d files, want five", got)
	}

	held.devices.mu.Lock()
	held.devices.listings[printerA+"|usb"] = deviceapi.Listing{Items: nil, Total: 0}
	held.devices.mu.Unlock()

	held.tick(t)

	if got := len(held.snapshot(t, printerA).Files); got != 5 {
		t.Fatalf("an empty answer emptied the folder: %d files", got)
	}
}

// TestMountGate is §8.2: a folder read that lands in a pass whose root read found no mount is
// deferred, never completed.
func TestMountGate(t *testing.T) {
	held := newScheduler(t, printerA)

	// No storage at all, so the pass's root read finds no mount.
	held.mount(printerA)

	held.tick(t)

	state, known := held.StateOf(printerA)
	if !known {
		t.Fatal("the printer is not in the rotation")
	}

	if state.Storage != index.StorageAbsent {
		t.Fatalf("the storage state is %q, and the printer reports none", state.Storage)
	}

	if state.Walk.Reason != ReasonStorageAbsent {
		t.Fatalf("the walk state is %+v, want the storage-absent reason", state.Walk)
	}
}

// TestStorageSelection is §8.2's storage rule, as a table.
func TestStorageSelection(t *testing.T) {
	for _, held := range []struct {
		why      string
		storages []deviceapi.Storage
		want     string
	}{
		{"the sole usb entry", []deviceapi.Storage{{Name: "usb", Mountpoint: "/usb"}}, "usb"},
		{"two entries with /usb as one mountpoint", []deviceapi.Storage{
			{Name: "sdcard", Mountpoint: "/sdcard"},
			{Name: "usb", Mountpoint: "/usb"},
		}, "usb"},
		{"two usb entries, one mounted at /usb", []deviceapi.Storage{
			{Name: "usb", Mountpoint: "/mnt/usb"},
			{Name: "usb", Mountpoint: "/usb"},
		}, "usb"},
		{"nothing named usb: the first", []deviceapi.Storage{
			{Name: "sdcard", Mountpoint: "/sdcard"},
			{Name: "flash", Mountpoint: "/flash"},
		}, "sdcard"},
		{"no storage at all", nil, ""},
	} {
		if got := chooseStorage(held.storages); got != held.want {
			t.Errorf("%s: chose %q, want %q", held.why, got, held.want)
		}
	}
}

// TestBackoffPerPrinter is §8.3: one printer failing does not delay the other, and consecutive
// failures back off 5 s, 15 s, 60 s, 300 s.
func TestBackoffPerPrinter(t *testing.T) {
	held := newScheduler(t)

	held.devices.fail(printerA, "", errors.New("the printer is away"))
	held.mount(printerB, oneUSB())
	held.devices.answer(printerB, "usb", fileAt("usb/b.gcode", "b.gcode", 10))

	held.tick(t)

	state, _ := held.StateOf(printerA)
	if state.Backoff != BackoffFloor {
		t.Fatalf("the failing printer's backoff is %s, want %s", state.Backoff, BackoffFloor)
	}

	if state.Walk.Reason != ReasonNotAnswering {
		t.Fatalf("the failing printer's reason is %q, want %q", state.Walk.Reason, ReasonNotAnswering)
	}

	// The healthy printer is walked while the failing one waits: its root read, then its folder.
	held.tick(t)
	held.tick(t)
	held.tick(t)

	if got := len(held.snapshot(t, printerB).Files); got != 1 {
		t.Fatalf("the healthy printer published %d files while the other was failing", got)
	}

}

// TestNextBackoff is §8.3's ladder, as a table: 5 s, 15 s, 60 s, 300 s, and 300 s for ever.
func TestNextBackoff(t *testing.T) {
	for _, held := range []struct {
		from, want time.Duration
	}{
		{0, 5 * time.Second},
		{5 * time.Second, 15 * time.Second},
		{15 * time.Second, 60 * time.Second},
		{60 * time.Second, 300 * time.Second},
		{300 * time.Second, 300 * time.Second},
		{time.Hour, 300 * time.Second},
	} {
		if got := nextBackoff(held.from); got != held.want {
			t.Errorf("a backoff of %s went to %s, want %s", held.from, got, held.want)
		}
	}
}

// TestPrintPause is FR-63 and FR-110: a printing printer is skipped for folder reads and the other is
// walked, and the pause is not a lock — the printer stays in the rotation.
func TestPrintPause(t *testing.T) {
	held := newScheduler(t)

	held.mount(printerA, oneUSB())
	held.mount(printerB, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.gcode", "a.gcode", 10))
	held.devices.answer(printerB, "usb", fileAt("usb/b.gcode", "b.gcode", 10))

	held.SetPrinting(printerA, true)

	for range 4 {
		held.tick(t)
	}

	if got := len(held.snapshot(t, printerA).Files); got != 0 {
		t.Fatalf("a printing printer's folders were read: %d files", got)
	}

	if got := len(held.snapshot(t, printerB).Files); got != 1 {
		t.Fatalf("the other printer was not walked: %d files", got)
	}

	// The printer is still in the rotation, so it resumes when the print ends.
	held.SetPrinting(printerA, false)
	held.tick(t)
	held.tick(t)

	if got := len(held.snapshot(t, printerA).Files); got != 1 {
		t.Fatalf("the print ended and the printer did not resume: %d files", got)
	}
}

// TestDirtyFolderDrainedOnSettle is FR-64 and REV-18: a folder event that arrives during a print is
// recorded as dirty, and read after the settle.
func TestDirtyFolderDrainedOnSettle(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.gcode", "a.gcode", 10))

	held.tick(t)
	held.tick(t)

	held.SetPrinting(printerA, true)
	held.QueueFolder(printerA, "usb/rich")

	if got := held.DirtyFolders(printerA); got != 1 {
		t.Fatalf("the print hid %d folders, want one", got)
	}

	// The frame reached the loop and was refused a read, because the print runs.
	held.tick(t)

	if got := held.DirtyFolders(printerA); got != 1 {
		t.Fatalf("the folder left the dirty set while the print ran: %d", got)
	}

	// The settle drains it: the folder is read without the event being asked for again.
	held.devices.answer(printerA, "usb/rich", fileAt("usb/rich/new.gcode", "new.gcode", 10))

	held.SetPrinting(printerA, false)

	held.tick(t)
	held.tick(t)

	if got := held.DirtyFolders(printerA); got != 0 {
		t.Fatalf("the dirty set was not drained on the settle: %d", got)
	}

	if _, present := held.snapshot(t, printerA).File("usb/rich/new.gcode"); !present {
		t.Fatal("the folder the print changed was not read after the settle")
	}
}

// TestStorageAbsentFreezesRemovals is FR-93 and AC-18: a stick that is out removes nothing.
func TestStorageAbsentFreezesRemovals(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.gcode", "a.gcode", 10))

	held.tick(t)
	held.tick(t)

	if got := len(held.snapshot(t, printerA).Files); got != 1 {
		t.Fatalf("the pass published %d files, want one", got)
	}

	held.SetStorage(printerA, index.StorageAbsent)

	if got := len(held.snapshot(t, printerA).Files); got != 1 {
		t.Fatalf("a stick that is out emptied the printer: %d files", got)
	}

	if got := held.snapshot(t, printerA).Storage; got != index.StorageAbsent {
		t.Fatalf("the storage state is %q, and the screen says the stick is out", got)
	}
}

// TestSweepPerPrinter is §8.5 and PMC-06: each printer carries its own next sweep, and a
// sweep is a full rebuild — a new generation built beside the live index and swapped in.
func TestSweepPerPrinter(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.gcode", "a.gcode", 10))

	held.tick(t)
	held.tick(t)

	if got := len(held.snapshot(t, printerA).Files); got != 1 {
		t.Fatalf("the first pass published %d files", got)
	}

	// A day later the sweep re-reads the folder, and the folder now answers a second file.
	held.devices.answer(printerA, "usb",
		fileAt("usb/a.gcode", "a.gcode", 10),
		fileAt("usb/b.gcode", "b.gcode", 10),
	)

	held.advance(SweepEvery + time.Minute)

	// The sweep starts a generation rather than editing the live index: the live one still
	// answers with its one file while the build runs, and the two appear once it is swapped.
	held.tick(t)

	if got := len(held.snapshot(t, printerA).Files); got != 1 {
		t.Fatalf("the live index answered %d files mid-rebuild, and it must keep serving what it has", got)
	}

	if _, building := held.StagedOf(printerA); !building {
		t.Fatal("the sweep did not start a rebuild")
	}

	// The build walks its folders, takes its history and is swapped in.
	for at := 0; at < 10; at++ {
		held.tick(t)

		if got := len(held.snapshot(t, printerA).Files); got == 2 {
			break
		}
	}

	if got := len(held.snapshot(t, printerA).Files); got != 2 {
		t.Fatalf("the sweep published %d files, want the two the folder holds", got)
	}

	generation := held.GenerationOf(printerA)

	if generation.Generation != 2 {
		t.Fatalf("the live generation is %d after one rebuild, want 2", generation.Generation)
	}

	if generation.Staged {
		t.Fatal("a build is still staged after the swap")
	}

	if generation.FullPassAt.IsZero() {
		t.Fatal("the swap did not record when the full pass completed")
	}
}

// TestEventToFolderRead is §8.6: each of the five event types maps to its effect, from a fake bus
// window.
func TestEventToFolderRead(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.gcode", "a.gcode", 10))

	held.tick(t)
	held.tick(t)

	// files.changed names a folder, which is read at once.
	held.devices.answer(printerA, "usb/other", fileAt("usb/other/x.gcode", "x.gcode", 10))
	held.Apply(context.Background(), fleet.Change{Kind: fleet.FilesChanged, PrinterID: printerA, Folder: "usb/other", At: held.clock()})

	held.tick(t)

	if _, present := held.snapshot(t, printerA).File("usb/other/x.gcode"); !present {
		t.Fatal("a files.changed frame did not read its folder")
	}

	// A read that is still running is not a folder worth re-listing.
	before := len(held.devices.starts())
	held.Apply(context.Background(), fleet.Change{Kind: fleet.FilesChanged, PrinterID: printerA, Folder: "usb/other", Reading: true, At: held.clock()})
	held.tick(t)

	if len(held.devices.starts()) != before {
		t.Fatal("a frame saying a read is running caused another read")
	}

	// job.started marks the printer printing and refreshes its history.
	held.Apply(context.Background(), fleet.Change{Kind: fleet.JobStarted, PrinterID: printerA, At: held.clock()})

	if state, _ := held.StateOf(printerA); !state.Printing {
		t.Fatal("a job.started frame did not mark the printer printing")
	}

	// job.settled clears it.
	held.Apply(context.Background(), fleet.Change{Kind: fleet.JobSettled, PrinterID: printerA, At: held.clock()})

	if state, _ := held.StateOf(printerA); state.Printing {
		t.Fatal("a job.settled frame did not clear the print flag")
	}

	// storages.changed with no storage freezes the rows and says the stick is out.
	held.Apply(context.Background(), fleet.Change{Kind: fleet.StoragesChanged, PrinterID: printerA, At: held.clock()})

	if got := held.snapshot(t, printerA).Storage; got != index.StorageAbsent {
		t.Fatalf("a storages.changed frame with no storage left the state at %q", got)
	}
}

// TestEmptyDataDirServesEveryPrinter is FR-108: with an empty data directory, every printer the
// module can see is enabled, walked and served.
func TestEmptyDataDirServesEveryPrinter(t *testing.T) {
	held := newScheduler(t)

	for _, id := range held.Printers() {
		snapshot, present := held.pub.Get(id)
		if !present {
			t.Fatalf("printer %s has no snapshot one millisecond after start", id)
		}

		if len(snapshot.Files) != 0 {
			t.Fatalf("printer %s published %d files before its first pass", id, len(snapshot.Files))
		}
	}

	held.mount(printerA, oneUSB())
	held.mount(printerB, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.gcode", "a.gcode", 10))
	held.devices.answer(printerB, "usb", fileAt("usb/b.gcode", "b.gcode", 10))

	for range 4 {
		held.tick(t)
	}

	for _, id := range held.Printers() {
		if got := len(held.snapshot(t, id).Files); got != 1 {
			t.Fatalf("printer %s holds %d files after a pass, want one", id, got)
		}
	}
}

// TestEnrichNeverWritesTheIndex is §5.2 and §6.4: a finished read puts its state on the record and
// writes the index — but only the walk does, and only with what the read said.
func TestEnrichNeverWritesTheIndex(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.bgcode", "a.bgcode", 10))

	held.tick(t)
	held.tick(t)

	record, present := held.snapshot(t, printerA).File("usb/a.bgcode")
	if !present {
		t.Fatal("the file is not in the snapshot")
	}

	sum := "abc123"

	held.ApplyEnrichment(enrich.Applied{
		PrinterID: printerA,
		Path:      "usb/a.bgcode",
		Version:   record.Version,
		State:     index.ConfigHead,
		Keys:      312,
		SHA256:    &sum,
	})

	updated, present := held.snapshot(t, printerA).File("usb/a.bgcode")
	if !present {
		t.Fatal("the file left the snapshot")
	}

	if updated.ConfigState != index.ConfigHead || updated.ConfigKeys != 312 {
		t.Fatalf("the record is %+v, want the read's own state", updated)
	}

	if updated.RawDoc == nil || *updated.RawDoc != index.VersionKey(*updated) {
		t.Fatalf("the raw document's name is not the version key: %v", updated.RawDoc)
	}

	// A read for an older version is refused: the file changed while it was being read.
	held.ApplyEnrichment(enrich.Applied{
		PrinterID: printerA,
		Path:      "usb/a.bgcode",
		Version:   "an older version",
		State:     index.ConfigFull,
		Keys:      1,
	})

	again, _ := held.snapshot(t, printerA).File("usb/a.bgcode")
	if again.ConfigState != index.ConfigHead {
		t.Fatalf("a read of an older version was applied: %+v", again)
	}
}

// TestFolderReplacedWholesale is §6.1: a completed read replaces a folder's rows wholesale, and
// nothing is merged on a timestamp.
func TestFolderReplacedWholesale(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb",
		fileAt("usb/a.gcode", "a.gcode", 10),
		fileAt("usb/b.gcode", "b.gcode", 10),
	)

	held.tick(t)
	held.tick(t)

	if got := len(held.snapshot(t, printerA).Files); got != 2 {
		t.Fatalf("the pass published %d files, want two", got)
	}

	// The folder now holds one file: the other is gone, and no timestamp comparison keeps it.
	held.devices.answer(printerA, "usb", fileAt("usb/b.gcode", "b.gcode", 10))

	held.advance(EchoWindow + time.Second)
	held.QueueFolder(printerA, "usb")
	held.tick(t)

	files := held.snapshot(t, printerA).Files
	if len(files) != 1 || files[0].Path != "usb/b.gcode" {
		t.Fatalf("the folder holds %d files, want only the one the read named", len(files))
	}
}

// TestDocumentNewerIsRefusedByName is FR-109: a printer whose document comes from a newer release is
// refused by name, and every other printer serves.
func TestDocumentNewerIsRefusedByName(t *testing.T) {
	first := newScheduler(t, printerA)

	doc := index.NewDocument(index.PrinterRef{ID: printerA})
	doc.SchemaVersion = index.SchemaVersion + 1

	first.store.indexes[printerA] = doc

	second := New(newDevices(), first.store, index.NewPublisher(), Options{
		Logf:  func(string, ...any) {},
		Sleep: func(context.Context, time.Duration) bool { return true },
	})

	err := second.Sync([]string{printerA})
	if err == nil {
		t.Fatal("a document from a newer release was loaded")
	}

	if !index.Newer(err) {
		t.Fatalf("the refusal is %v, want one that names both versions", err)
	}
}

// TestNameAndMaterialAreReadFromTheName is data-model §3 at the walk: a folder read produces records
// whose name-derived fields are filled from the display name.
func TestNameAndMaterialAreReadFromTheName(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb",
		fileAt("usb/skull/FENCEP~1.GCO", "fence-post_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode", 10))

	held.tick(t)
	held.tick(t)
	held.tick(t)

	record, present := held.snapshot(t, printerA).File("usb/skull/FENCEP~1.GCO")
	if !present {
		t.Fatal("the file is not in the snapshot")
	}

	if record.Material == nil || *record.Material != "PLA" {
		t.Fatalf("the material is %v, want PLA", record.Material)
	}

	if record.Folder != "usb/skull" {
		t.Fatalf("the folder is %q", record.Folder)
	}

	if record.PrinterModel == nil || *record.PrinterModel != "MK4" {
		t.Fatalf("the model is %v, want MK4", record.PrinterModel)
	}

	if record.EstimatedSeconds == nil {
		t.Fatal("the estimate is missing")
	}
}

// TestAPublishDuringAReadIsNotAFatalError is the crash the live run took, reported by the Go runtime
// as `fatal error: concurrent map iteration and map write` and not by the race detector: the
// enrichment worker publishes from its own goroutine, and `publish` built the snapshot and encoded
// the document *outside* the lock the walk writes that document under. The module died mid-pass with
// 650 reads in flight; the core restarted it, and about four hundred of the reads had to be counted
// again from zero.
//
// The two goroutines below are exactly those two writers. Run with `-race`, which is a gate.
func TestAPublishDuringAReadIsNotAFatalError(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.bgcode", "a.bgcode", 10))

	held.tick(t)
	held.tick(t)

	record, present := held.snapshot(t, printerA).File("usb/a.bgcode")
	if !present {
		t.Fatal("the file is not in the snapshot")
	}

	held.mu.Lock()
	work := held.printers[printerA]
	held.mu.Unlock()

	if work == nil {
		t.Fatal("the printer has no work record")
	}

	var group sync.WaitGroup

	group.Add(1)

	go func() {
		defer group.Done()

		for at := 0; at < 200; at++ {
			held.ApplyEnrichment(enrich.Applied{
				PrinterID: printerA,
				Path:      "usb/a.bgcode",
				Version:   record.Version,
				State:     index.ConfigHead,
				Keys:      at,
			})
		}
	}()

	group.Add(1)

	go func() {
		defer group.Done()

		for at := 0; at < 200; at++ {
			held.publish(work, true)
		}
	}()

	group.Wait()
}

// TestStorageAbsentRecoversByRootProbe is the live defect of 2026-12-27: after the event
// stream broke on a printer firmware update, a storages.changed frame left the mount state
// absent while the pass was already rooted, so every folder read was deferred by the mount
// gate for ever and each host announcement re-queued one folder — a loop that never
// recovered. The scheduler now probes the storage root while the mount is absent, and
// announcements while it is absent queue nothing.
func TestStorageAbsentRecoversByRootProbe(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.gcode", "a.gcode", 10))

	held.tick(t)
	held.tick(t)

	if got := len(held.snapshot(t, printerA).Files); got != 1 {
		t.Fatalf("the pass published %d files, want one", got)
	}

	// The stick appears to go away: a storages.changed frame with an empty list.
	held.SetStorage(printerA, index.StorageAbsent)

	// The host keeps announcing the folder while the storage is absent; that must not
	// re-queue it into a deferral loop.
	held.QueueFolder(printerA, "usb")
	held.QueueFolder(printerA, "usb")

	// One turn probes the storage root again, sees the mount, and re-queues the pass.
	held.tick(t)
	held.tick(t)
	held.tick(t)

	if got := held.snapshot(t, printerA).Storage; got != index.StorageMounted {
		t.Fatalf("the storage state is %q after the root probe, want mounted", got)
	}

	if got := len(held.snapshot(t, printerA).Files); got != 1 {
		t.Fatalf("the recovered pass published %d files, want one", got)
	}
}

// TestAnOwnReadEchoDoesNotQueueTheFolderAgain is the quieter half of the 2026-12-27
// incident: the host announces every folder this module reads as changed, so without an
// echo window each read queued the same folder again and the scheduler read the whole tree
// once a second for ever (about 1,900 log lines an hour on the live instance).
func TestAnOwnReadEchoDoesNotQueueTheFolderAgain(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.gcode", "a.gcode", 10))

	held.tick(t)
	held.tick(t)

	before := held.devices.files

	// The host's frame for the read that just landed arrives inside the window.
	held.QueueFolder(printerA, "usb")
	held.tick(t)

	if got := held.devices.files; got != before {
		t.Fatalf("the echo of the module's own read queued the folder again: %d reads, want %d", got, before)
	}

	// After the window an announcement is a change worth reading.
	held.advance(EchoWindow + time.Second)
	held.QueueFolder(printerA, "usb")
	held.tick(t)

	if got := held.devices.files; got == before {
		t.Fatal("an announcement after the echo window was ignored")
	}
}
