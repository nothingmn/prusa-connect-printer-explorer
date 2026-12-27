package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/accessapi"
	"github.com/prusa3d/prusa-connect/sdk/deviceapi"
	"github.com/prusa3d/prusa-connect/sdk/routesapi"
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

// The fake host this package's tests run against: two printers, two people, and one place every
// question is answered from. It is deliberately a fake of the two SDK contracts and nothing else,
// so a test exercises the same code a real host drives.
const (
	alice        = "user:alice" // sees both printers, and may act on both
	bob          = "user:bob"   // sees one printer, and may act on nothing
	carol        = "user:carol" // may change this module, and may operate no printer
	dave         = "user:dave"  // may change this module, and may operate printer A
	printerA     = "0f0e6671-0000-4000-8000-00000000000a"
	printerB     = "0f0e6671-0000-4000-8000-00000000000b"
	nameA        = "Hermes MK4"
	nameB        = "Workshop MK3"
	driverXBuddy = "xbuddy"
)

// fakeFleet is one host's device surface.
type fakeFleet struct {
	mu sync.Mutex

	devices map[string]deviceapi.Device
	visible map[string][]string

	listings map[string]deviceapi.Listing
	filesErr map[string]error

	jobs    map[string]deviceapi.Jobs
	history map[string][]deviceapi.Job

	prints   []deviceapi.PrintParams
	printErr error

	listErr error
	getErr  map[string]error

	calls []string

	// pages is how many history rows one page holds, so a test can drive the cursor.
	pages int
	// cursorForever makes JobHistory answer a cursor for ever, which is the bound's test.
	cursorForever bool
}

// newFakeFleet builds a host with two printers and two people.
func newFakeFleet() *fakeFleet {
	held := &fakeFleet{
		devices:  map[string]deviceapi.Device{},
		visible:  map[string][]string{},
		listings: map[string]deviceapi.Listing{},
		filesErr: map[string]error{},
		jobs:     map[string]deviceapi.Jobs{},
		history:  map[string][]deviceapi.Job{},
		getErr:   map[string]error{},
		pages:    deviceapi.MaxPageLimit,
	}

	held.devices[printerA] = deviceapi.Device{
		Kind:         "printer",
		ID:           printerA,
		Name:         nameA,
		Model:        "MK4",
		Firmware:     "6.2.0",
		Driver:       driverXBuddy,
		Connected:    true,
		Capabilities: []string{"core.command.start_print", "core.files.list"},
		State: map[string]json.RawMessage{
			"/state":            json.RawMessage(`"FINISHED"`),
			"/network/lan_ipv4": json.RawMessage(`"10.0.0.114"`),
		},
	}

	held.devices[printerB] = deviceapi.Device{
		Kind:         "printer",
		ID:           printerB,
		Name:         nameB,
		Model:        "MK3S",
		Firmware:     "3.14.0",
		Driver:       driverXBuddy,
		Connected:    true,
		Capabilities: []string{"core.command.start_print"},
		State: map[string]json.RawMessage{
			"/state":            json.RawMessage(`"IDLE"`),
			"/network/lan_ipv4": json.RawMessage(`"10.0.0.115"`),
		},
	}

	held.visible[alice] = []string{printerA, printerB}
	held.visible[bob] = []string{printerA}
	held.visible[carol] = []string{printerA}
	// The module's own listing: what this instance may index, which is every printer its grant
	// names. A module granted nothing lists nothing, and that is the empty list.
	held.visible[""] = []string{printerA, printerB}
	held.visible[dave] = []string{printerA}

	return held
}

// List answers one page of the devices the principal may see.
func (f *fakeFleet) List(_ context.Context, params deviceapi.ListParams) (deviceapi.Page, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls = append(f.calls, "list")

	if f.listErr != nil {
		return deviceapi.Page{}, f.listErr
	}

	ids := f.visible[params.Principal]
	items := make([]deviceapi.Device, 0, len(ids))

	for _, id := range ids {
		if device, present := f.devices[id]; present && !device.Retired {
			items = append(items, device)
		}
	}

	return deviceapi.Page{Items: items, Total: len(items), Limit: params.Limit, Offset: params.Offset}, nil
}

// Get answers one device the principal may see.
func (f *fakeFleet) Get(_ context.Context, params deviceapi.GetParams) (deviceapi.Device, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls = append(f.calls, "get:"+params.ID)

	if err := f.getErr[params.ID]; err != nil {
		return deviceapi.Device{}, err
	}

	for _, id := range f.visible[params.Principal] {
		if id == params.ID {
			return f.devices[params.ID], nil
		}
	}

	// Invisible and nonexistent are one refusal, exactly as the host makes them.
	return deviceapi.Device{}, deviceapi.ErrNoDevice
}

// Jobs answers what one printer is printing.
func (f *fakeFleet) Jobs(_ context.Context, params deviceapi.JobsParams) (deviceapi.Jobs, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls = append(f.calls, "jobs:"+params.ID)

	return f.jobs[params.ID], nil
}

// Files answers one folder of one printer's storage.
func (f *fakeFleet) Files(_ context.Context, params deviceapi.FilesParams) (deviceapi.Listing, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls = append(f.calls, "files:"+params.ID+"|"+params.Path)

	if err := f.filesErr[params.ID+"|"+params.Path]; err != nil {
		return deviceapi.Listing{}, err
	}

	return f.listings[params.ID+"|"+params.Path], nil
}

// JobHistory answers one page of prints that have ended.
func (f *fakeFleet) JobHistory(_ context.Context, params deviceapi.JobHistoryParams) (deviceapi.JobPage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls = append(f.calls, "history:"+params.ID)

	rows := f.history[params.ID]

	if f.cursorForever {
		return deviceapi.JobPage{Items: rows, Cursor: "more", Limit: params.Limit}, nil
	}

	at := 0

	if params.Cursor != "" {
		fmt.Sscanf(params.Cursor, "page-%d", &at)
	}

	limit := params.Limit
	if limit <= 0 || limit > f.pages {
		limit = f.pages
	}

	end := at + limit
	if end > len(rows) {
		end = len(rows)
	}

	page := deviceapi.JobPage{Items: rows[at:end], Limit: limit}

	if end < len(rows) {
		page.Cursor = fmt.Sprintf("page-%d", end)
	}

	return page, nil
}

// Print records one print command.
func (f *fakeFleet) Print(_ context.Context, params deviceapi.PrintParams) (deviceapi.Started, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls = append(f.calls, "print:"+params.ID+"|"+params.Path)

	if f.printErr != nil {
		return deviceapi.Started{}, f.printErr
	}

	f.prints = append(f.prints, params)

	return deviceapi.Started{CommandID: "command-1"}, nil
}

// printed is how many commands reached the printer, which is what a double press is measured by.
func (f *fakeFleet) printed() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return len(f.prints)
}

// fakeAccess is one host's answer to the three questions this module asks.
type fakeAccess struct {
	mu sync.Mutex

	// may is `operate` on a device, per person.
	may map[string]map[string]bool
	// module is this instance's own `operate` on a device.
	module map[string]bool
	// resource is `operate_resource` on resource_kind: sink, per person.
	resource map[string]bool

	err   error
	asked int
}

// newFakeAccess builds the two people: alice an operator, bob a viewer.
func newFakeAccess() *fakeAccess {
	return &fakeAccess{
		may: map[string]map[string]bool{
			alice: {printerA: true, printerB: true},
			bob:   {printerA: false, printerB: false},
			carol: {printerA: false, printerB: false},
			dave:  {printerA: true, printerB: false},
		},
		module:   map[string]bool{printerA: true, printerB: true},
		resource: map[string]bool{alice: true, bob: false, carol: true, dave: true},
	}
}

// Check answers one question.
func (f *fakeAccess) Check(_ context.Context, params accessapi.CheckParams) (accessapi.Decision, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.asked++

	if f.err != nil {
		return accessapi.Decision{}, f.err
	}

	if params.ObjectType == objectTypeResourceKind {
		return accessapi.Decision{Allowed: f.resource[params.Subject]}, nil
	}

	if params.Subject == "" {
		return accessapi.Decision{Allowed: f.module[params.ObjectID]}, nil
	}

	return accessapi.Decision{Allowed: f.may[params.Subject][params.ObjectID]}, nil
}

// testFile is one file on one printer, as the harness writes it.
type testFile struct {
	path     string
	display  string
	size     int64
	modified time.Time
}

// harness is one running module under test: its two fakes, its data directory and the app the
// routes answer from.
type harness struct {
	t      *testing.T
	fleet  *fakeFleet
	access *fakeAccess
	app    *app
	dir    string
	store  *store.Store
	// seeded is every printer this harness has written a document for, because the scheduler's set
	// is exactly what it is told, and a second seed must not drop the first printer.
	seeded []string
}

// newHarness builds a module with two printers indexed and two people able to see them.
func newHarness(t *testing.T) *harness {
	t.Helper()

	dir := t.TempDir()

	st, err := store.Open(dir)
	if err != nil {
		t.Fatalf("open the data directory: %v", err)
	}

	host := newFakeFleet()
	gate := newFakeAccess()

	loaded, err := guard.Load()
	if err != nil {
		t.Fatalf("load the captured guard: %v", err)
	}

	nonces, err := newNonceStore()
	if err != nil {
		t.Fatalf("build the nonce store: %v", err)
	}

	held := &harness{t: t, fleet: host, access: gate, dir: dir, store: st}

	held.app = &app{
		settings:  Settings{EnrichFromPrusaLink: "true", EnrichGcodeFullRead: "false", EnrichGcodeDailyMB: "500"},
		publisher: index.NewPublisher(),
		hints:     index.NewHints(),
		store:     st,
		fleet:     fleet.New(host, gate),
		guard:     loaded,
		nonces:    nonces,
		access:    accessapiClientOf(gate),
		changes:   make(chan fleet.Change, 8),
		dataDir:   dir,
		startedAt: time.Now().UTC(),
	}

	// The two name lists are data, and the parser reads them: a harness that skipped this would
	// have every material and model read as "the file did not say".
	held.app.loadNames()

	held.app.walk = walk.New(held.app.fleet, st, held.app.publisher, walk.Options{Logf: func(string, ...any) {}})

	// The one PrusaLink slot a harness carries is printer A's address, which is what the fake
	// host reports for it. A test that needs a printer answering stands a server behind it
	// (withPrusaLink); a test that does not gets a client that is never dialled.
	held.app.bridges = bridge.New(
		bridge.Defaults{HeadRead: true, FullRead: false, DailyMB: 500},
		[]bridge.Spec{{Number: 1, URL: "http://10.0.0.114", User: "maker", Password: "secret"}},
		prusalink.Options{},
	)
	held.app.bridges.Bind(map[string]string{printerA: "10.0.0.114", printerB: "10.0.0.115"},
		map[string]string{printerA: nameA, printerB: nameB})

	held.app.enrich = enrich.New(nil, st, held.app.publisher, enrich.Options{
		Logf:      func(string, ...any) {},
		HeadRead:  true,
		DailyMB:   500,
		Client:    held.app.bridges.ClientFor,
		PrefsFor:  held.app.bridgePrefs,
		LightDone: held.app.walk.LightComplete,
	})
	held.app.enrich.SetOffReason(nil)

	// The two printers' documents are written to the data directory and then loaded by the
	// scheduler, exactly as a start does: the walk owns the document, so a harness that published a
	// snapshot beside it would be testing a second owner that does not exist.
	held.seed(printerA,
		[]testFile{
			{"usb/rich/fence/FENCEP~1.GCO", "fence-post_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode", 1024, time.Date(2025, 10, 24, 0, 30, 4, 0, time.UTC)},
			{"usb/rich/skull/SKULL-~1.GCO", "skull-bowl_0.4n_0.2mm_PETG_MK4IS_2h10m.gcode", 2048, time.Date(2025, 11, 2, 19, 40, 0, 0, time.UTC)},
		},
		[]index.HistoryRecord{
			{
				JobID: "018f3a5e-0000-7000-8000-000000000001", DeviceJobID: "2159",
				Started: time.Date(2026, 11, 2, 19, 41, 0, 0, time.UTC),
				State:   "FINISHED", Outcome: index.OutcomeFinished, MatchKind: index.MatchFolderShort,
				PrinterPath:     "/usb/rich/skull/SKULL-~1.GCO",
				MatchedPath:     pointerOf("usb/rich/skull/SKULL-~1.GCO"),
				DurationSeconds: int64Pointer(7800),
			},
		},
	)

	held.seed(printerB,
		[]testFile{
			{"usb/models/benchy.gcode", "benchy_0.4n_0.2mm_PLA_MK3S_1h20m.gcode", 4096, time.Date(2025, 9, 1, 8, 0, 0, 0, time.UTC)},
		},
		nil,
	)

	// The scheduler's own state for both printers, so a row's enabled flag and its storage are the
	// real answers rather than a default.
	held.app.fleet.Remember(printerA, fleet.LastKnown{Connected: true, State: "FINISHED", At: time.Now().UTC()})
	held.app.fleet.Remember(printerB, fleet.LastKnown{Connected: true, State: "IDLE", At: time.Now().UTC()})

	running.Store(held.app)

	t.Cleanup(func() {
		running.Store(nil)
	})

	return held
}

// accessapiClientOf wraps one fake in the SDK's own client shape, so the routes ask through the
// same adapter a real session provides.
func accessapiClientOf(fake Access) *accessapi.Client {
	return accessapi.NewClient(callerFunc(func(ctx context.Context, method wirerpc.Method, params any) (json.RawMessage, error) {
		if method != accessapi.MethodCheck {
			return nil, errors.New("the fake session carries only access.check")
		}

		held, ok := params.(accessapi.CheckParams)
		if !ok {
			return nil, errors.New("access.check takes CheckParams")
		}

		decision, err := fake.Check(ctx, held)
		if err != nil {
			return nil, err
		}

		return json.Marshal(decision)
	}))
}

// Access is the one method this harness's fake session needs.
type Access interface {
	Check(ctx context.Context, params accessapi.CheckParams) (accessapi.Decision, error)
}

// callerFunc adapts one function onto the session half the SDK's clients call through.
type callerFunc func(ctx context.Context, method wirerpc.Method, params any) (json.RawMessage, error)

// Call makes one round trip.
func (c callerFunc) Call(ctx context.Context, method wirerpc.Method, params any) (json.RawMessage, error) {
	return c(ctx, method, params)
}

// seed writes one printer's document to the data directory and has the scheduler load and publish
// it, which is the one path a document takes in a running module.
func (h *harness) seed(printerID string, files []testFile, history []index.HistoryRecord) {
	h.t.Helper()

	doc := index.NewDocument(index.PrinterRef{ID: printerID, Name: printerNameOf(printerID)})
	doc.CompletedAt = time.Date(2026, 12, 26, 13, 26, 0, 0, time.UTC)
	doc.BuiltAt = doc.CompletedAt

	materials, models := h.app.nameLists()

	for _, file := range files {
		record := index.FileRecord{
			PrinterID:    printerID,
			PrinterName:  doc.Printer.Name,
			Path:         file.path,
			Folder:       walk.FolderOf(file.path),
			ShortName:    lastSegmentOf(file.path),
			DisplayName:  file.display,
			SizeBytes:    file.size,
			Modified:     file.modified,
			Extension:    extensionOfName(file.display),
			ConfigState:  index.ConfigNone,
			HasThumbnail: index.HintUnknown,
			FolderReadAt: file.modified,
		}

		named := index.ParseName(file.display, materials, models)
		record.Material = named.Material
		record.NozzleMM = named.NozzleMM
		record.LayerHeightMM = named.LayerMM
		record.PrinterModel = named.Model
		record.EstimatedSeconds = named.Seconds
		record.Version = index.Version(record)

		doc.Files[record.Path] = record
	}

	doc.Folders[walk.FolderOf(files[0].path)] = index.FolderRecord{
		Path: walk.FolderOf(files[0].path), ReadAt: doc.CompletedAt, Entries: len(files), Complete: true,
	}

	doc.History = history
	doc.Recompute()

	if err := h.store.Write(printerID, doc); err != nil {
		h.t.Fatalf("write the document of %s: %v", printerID, err)
	}

	if h.app.walk == nil {
		snapshot := index.NewSnapshot(doc, index.EnrichState{})
		snapshot.Enabled = true
		snapshot.Grant = true

		h.app.publisher.Publish(printerID, snapshot)

		return
	}

	known := false

	for _, id := range h.seeded {
		if id == printerID {
			known = true
		}
	}

	if !known {
		h.seeded = append(h.seeded, printerID)
	}

	if err := h.app.walk.Sync(h.seeded); err != nil {
		h.t.Fatalf("sync the scheduler for %s: %v", printerID, err)
	}

	if err := h.app.walk.Reload(printerID); err != nil {
		h.t.Fatalf("reload %s: %v", printerID, err)
	}
}

// printerNameOf answers one printer's name as the fake host reports it.
func printerNameOf(printerID string) string {
	if printerID == printerB {
		return nameB
	}

	return nameA
}

// lastSegmentOf is the last segment of one path.
func lastSegmentOf(held string) string {
	at := strings.LastIndexByte(held, '/')
	if at < 0 {
		return held
	}

	return held[at+1:]
}

// extensionOfName is the lower-case extension of one display name.
func extensionOfName(held string) string {
	at := strings.LastIndexByte(held, '.')
	if at < 0 {
		return ""
	}

	return strings.ToLower(held[at+1:])
}

// call serves one request through the real routes and the real routesapi adapter, with the
// principal the host would have set.
func (h *harness) call(method, path, query, principal string, body any) *httptest.ResponseRecorder {
	h.t.Helper()

	var payload []byte

	if body != nil {
		switch held := body.(type) {
		case string:
			payload = []byte(held)
		default:
			encoded, err := json.Marshal(held)
			if err != nil {
				h.t.Fatalf("encode the body: %v", err)
			}

			payload = encoded
		}
	}

	request, err := routesapi.Request{
		Method:    method,
		Path:      path,
		Query:     query,
		Body:      payload,
		Principal: principal,
	}.HTTP(context.Background())
	if err != nil {
		h.t.Fatalf("build the request: %v", err)
	}

	recorded := httptest.NewRecorder()
	routes().ServeHTTP(recorded, request)

	return recorded
}

// decodeInto reads one answer's body into the type it should be.
func decodeInto[T any](t *testing.T, recorded *httptest.ResponseRecorder) T {
	t.Helper()

	held := *new(T)

	if err := json.Unmarshal(recorded.Body.Bytes(), &held); err != nil {
		t.Fatalf("read the answer %q: %v", recorded.Body.String(), err)
	}

	return held
}

// faultCode answers the code one problem+json answer carries.
func faultCode(t *testing.T, recorded *httptest.ResponseRecorder) string {
	t.Helper()

	var held struct {
		Code string `json:"code"`
		Type string `json:"type"`
	}

	if err := json.Unmarshal(recorded.Body.Bytes(), &held); err != nil {
		t.Fatalf("read the refusal %q: %v", recorded.Body.String(), err)
	}

	// The code is qualified by this module's domain, which is what a client switches on. A test
	// compares the tail, so the assertion names the code a reader of faults.go sees.
	if held.Code != "" {
		if at := lastSlash(held.Code); at >= 0 {
			return held.Code[at+1:]
		}

		return held.Code
	}

	return held.Type
}

// testModified is the modified instant every harness file carries unless it says otherwise.
func testModified() time.Time {
	return time.Date(2025, 10, 24, 0, 30, 4, 0, time.UTC)
}

// jobsOf answers one printer printing one file.
func jobsOf(printerID, path string) deviceapi.Jobs {
	return deviceapi.Jobs{
		Current: &deviceapi.Job{
			ID:          "018f3a5e-0000-7000-8000-0000000000aa",
			DeviceJobID: "8891",
			Path:        "/" + path,
			DisplayName: lastSegmentOf(path),
			State:       "PRINTING",
			Progress:    42,
			Started:     time.Date(2026, 12, 26, 16, 40, 0, 0, time.UTC),
		},
	}
}

// lastSlash answers the last slash in one string, or -1.
func lastSlash(held string) int {
	for at := len(held) - 1; at >= 0; at-- {
		if held[at] == '/' {
			return at
		}
	}

	return -1
}

// int64Pointer answers a pointer to one number, which every nullable duration needs.
func int64Pointer(held int64) *int64 { return &held }

// sha256Of answers one file's digest, which a test compares before and after a request to prove
// nothing was written.
func sha256Of(t *testing.T, path string) string {
	t.Helper()

	held, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	sum := sha256.Sum256(held)

	return hex.EncodeToString(sum[:])
}

// indexFile answers the live generation's index document for one printer.
func (h *harness) indexFile(printerID string) string {
	return h.store.IndexPath(printerID)
}

// waitFor polls until the condition holds, and fails the test when it does not.
func waitFor(t *testing.T, what string, condition func() bool) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)

	for time.Now().Before(deadline) {
		if condition() {
			return
		}

		time.Sleep(2 * time.Millisecond)
	}

	t.Fatalf("timed out waiting for %s", what)
}

// silence keeps the two route helpers honest: a request without a principal and a route without a
// start both refuse rather than panic.
var _ = http.MethodGet
