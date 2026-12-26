package fleet

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/accessapi"
	"github.com/prusa3d/prusa-connect/sdk/deviceapi"
)

const (
	alice    = "user:alice" // sees both printers, may operate both
	bob      = "user:bob"   // sees one printer, may operate none
	printerA = "0f0e6671-0000-4000-8000-00000000000a"
	printerB = "0f0e6671-0000-4000-8000-00000000000b"
)

// host is one fake fleet.
type host struct {
	devices map[string]deviceapi.Device
	visible map[string][]string

	listErr error
	getErr  error

	listings map[string]deviceapi.Listing
	history  map[string][]deviceapi.Job

	prints []deviceapi.PrintParams
	// pages is how many rows one history page answers, so a test drives the cursor.
	pages int
	// forever answers a cursor for ever, which is the bound's test.
	forever bool
	calls   int
}

// newHost answers a host with two printers and two people.
func newHost() *host {
	held := &host{
		devices: map[string]deviceapi.Device{},
		visible: map[string][]string{
			alice: {printerA, printerB},
			bob:   {printerA},
		},
		listings: map[string]deviceapi.Listing{},
		history:  map[string][]deviceapi.Job{},
		pages:    deviceapi.MaxPageLimit,
	}

	for _, id := range []string{printerA, printerB} {
		held.devices[id] = deviceapi.Device{
			ID:           id,
			Name:         "Printer " + id[len(id)-1:],
			Model:        "MK4",
			Driver:       "xbuddy",
			Connected:    true,
			Capabilities: []string{"core.command.start_print"},
			State: map[string]json.RawMessage{
				"/state":            json.RawMessage(`"FINISHED"`),
				"/network/lan_ipv4": json.RawMessage(`"10.0.0.114"`),
			},
		}
	}

	return held
}

func (h *host) List(_ context.Context, params deviceapi.ListParams) (deviceapi.Page, error) {
	h.calls++

	if h.listErr != nil {
		return deviceapi.Page{}, h.listErr
	}

	items := make([]deviceapi.Device, 0, len(h.visible[params.Principal]))

	for _, id := range h.visible[params.Principal] {
		items = append(items, h.devices[id])
	}

	return deviceapi.Page{Items: items, Total: len(items)}, nil
}

func (h *host) Get(_ context.Context, params deviceapi.GetParams) (deviceapi.Device, error) {
	if h.getErr != nil {
		return deviceapi.Device{}, h.getErr
	}

	for _, id := range h.visible[params.Principal] {
		if id == params.ID {
			return h.devices[id], nil
		}
	}

	return deviceapi.Device{}, deviceapi.ErrNoDevice
}

func (h *host) Jobs(_ context.Context, params deviceapi.JobsParams) (deviceapi.Jobs, error) {
	return deviceapi.Jobs{}, nil
}

func (h *host) Files(_ context.Context, params deviceapi.FilesParams) (deviceapi.Listing, error) {
	return h.listings[params.ID+"|"+params.Path], nil
}

func (h *host) JobHistory(_ context.Context, params deviceapi.JobHistoryParams) (deviceapi.JobPage, error) {
	rows := h.history[params.ID]

	if h.forever {
		return deviceapi.JobPage{Items: rows, Cursor: "more", Limit: params.Limit}, nil
	}

	at := 0

	if params.Cursor != "" {
		for _, char := range params.Cursor {
			if char >= '0' && char <= '9' {
				at = at*10 + int(char-'0')
			}
		}
	}

	limit := params.Limit
	if limit <= 0 || limit > h.pages {
		limit = h.pages
	}

	end := at + limit
	if end > len(rows) {
		end = len(rows)
	}

	page := deviceapi.JobPage{Items: rows[at:end], Limit: limit}

	if end < len(rows) {
		page.Cursor = "page-" + itoa(end)
	}

	return page, nil
}

func (h *host) Print(_ context.Context, params deviceapi.PrintParams) (deviceapi.Started, error) {
	h.prints = append(h.prints, params)

	return deviceapi.Started{CommandID: "c1"}, nil
}

// itoa renders one small number.
func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}

	return itoa(n/10) + itoa(n%10)
}

// gate is one fake access session.
type gate struct {
	may      map[string]map[string]bool
	module   map[string]bool
	resource map[string]bool

	err   error
	asked int
}

func newGate() *gate {
	return &gate{
		may: map[string]map[string]bool{
			alice: {printerA: true, printerB: true},
			bob:   {printerA: false},
		},
		module:   map[string]bool{printerA: true, printerB: true},
		resource: map[string]bool{alice: true, bob: false},
	}
}

func (g *gate) Check(_ context.Context, params accessapi.CheckParams) (accessapi.Decision, error) {
	g.asked++

	if g.err != nil {
		return accessapi.Decision{}, g.err
	}

	if params.ObjectType == ObjectTypeDevice && params.Subject == "" {
		return accessapi.Decision{Allowed: g.module[params.ObjectID]}, nil
	}

	return accessapi.Decision{Allowed: g.may[params.Subject][params.ObjectID]}, nil
}

// TestListAsCaller is R8 at its source: principal A sees two printers, B sees one, and the answer is
// ordered by name so two requests agree.
func TestListAsCaller(t *testing.T) {
	client := New(newHost(), newGate())

	aliceList, err := client.List(context.Background(), alice)
	if err != nil {
		t.Fatalf("alice's list: %v", err)
	}

	if len(aliceList) != 2 {
		t.Fatalf("alice's list holds %d printers, want two", len(aliceList))
	}

	bobList, err := client.List(context.Background(), bob)
	if err != nil {
		t.Fatalf("bob's list: %v", err)
	}

	if len(bobList) != 1 || bobList[0].ID != printerA {
		t.Fatalf("bob's list is %+v, want the one printer", bobList)
	}

	// The two facts the state tree carries are read out of the open values.
	if aliceList[0].State == "" || aliceList[0].LANIPv4 == "" {
		t.Fatalf("the printer's state word or address is missing: %+v", aliceList[0])
	}
}

// TestVisibilityCachePerPrincipal is §9.2: the answer is kept 60 s per principal and never shared.
func TestVisibilityCachePerPrincipal(t *testing.T) {
	host := newHost()
	client := New(host, newGate())

	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	client.SetClock(func() time.Time { return now })

	if _, err := client.List(context.Background(), alice); err != nil {
		t.Fatalf("alice's list: %v", err)
	}

	before := host.calls

	// A second question inside the window is answered from the cache.
	if _, err := client.List(context.Background(), alice); err != nil {
		t.Fatalf("alice's list again: %v", err)
	}

	if host.calls != before {
		t.Fatalf("the second question reached the host, and it was inside the sixty seconds")
	}

	// bob's question is his own, so it reaches the host.
	if _, err := client.List(context.Background(), bob); err != nil {
		t.Fatalf("bob's list: %v", err)
	}

	if host.calls == before {
		t.Fatal("bob's question was answered from alice's cache")
	}

	// And after the window, the question is asked again.
	now = now.Add(TTL + time.Second)

	if _, err := client.List(context.Background(), alice); err != nil {
		t.Fatalf("alice's list after the window: %v", err)
	}

	if host.calls == before+1 {
		t.Fatal("the cache survived past its sixty seconds")
	}
}

// TestDenialInvalidates is §9.2's rule for a no: it is not kept, so a role granted on the host takes
// effect on the very next request.
func TestDenialInvalidates(t *testing.T) {
	gate := newGate()
	client := New(newHost(), gate)

	if allowed, err := client.MayOperate(context.Background(), bob, printerA); err != nil || allowed {
		t.Fatalf("bob was allowed to operate, or the question failed: %v %v", allowed, err)
	}

	asked := gate.asked

	// The answer is a no, so the next question reaches the host again.
	if _, err := client.MayOperate(context.Background(), bob, printerA); err != nil {
		t.Fatalf("the question failed: %v", err)
	}

	if gate.asked == asked {
		t.Fatal("a denial was cached, and a role granted a second later would wait out a clock")
	}

	// An allow *is* kept, which is the other half of the trade.
	if allowed, err := client.MayOperate(context.Background(), alice, printerA); err != nil || !allowed {
		t.Fatalf("alice was refused: %v %v", allowed, err)
	}

	asked = gate.asked

	if _, err := client.MayOperate(context.Background(), alice, printerA); err != nil {
		t.Fatalf("the question failed: %v", err)
	}

	if gate.asked != asked {
		t.Fatal("an allow was not kept, and a page's twenty-five rows would be twenty-five questions")
	}
}

// TestEmptyPrincipalRefuses is FR-70 for the per-printer question: a person's question needs a
// person, because an empty subject is the module asking about itself.
func TestEmptyPrincipalRefuses(t *testing.T) {
	client := New(newHost(), newGate())

	if _, err := client.MayOperate(context.Background(), "", printerA); !errors.Is(err, ErrNoPrincipal) {
		t.Fatalf("a question with no subject answered %v, want ErrNoPrincipal", err)
	}
}

// TestHostErrorRefuses is R12: a question the host could not answer is an error, never a stale or a
// full answer, and it is never kept.
func TestHostErrorRefuses(t *testing.T) {
	host := newHost()
	gate := newGate()
	client := New(host, gate)

	host.listErr = errors.New("the host is not answering device.list")

	if _, err := client.List(context.Background(), alice); err == nil {
		t.Fatal("a failed fleet read answered a list")
	}

	host.listErr = nil

	// The failure was not cached: the next question is answered.
	if _, err := client.List(context.Background(), alice); err != nil {
		t.Fatalf("the failed read was cached: %v", err)
	}

	gate.err = errors.New("the host is not answering access.check")

	if _, err := client.MayOperate(context.Background(), alice, printerA); err == nil {
		t.Fatal("a failed access question was answered as a no or a yes")
	}

	gate.err = nil

	if allowed, err := client.MayOperate(context.Background(), alice, printerA); err != nil || !allowed {
		t.Fatalf("the failed question was kept: %v %v", allowed, err)
	}
}

// TestInvisibleEqualsNonexistent is FR-68 at its source: the host answers one refusal for both, and
// this package passes it through unchanged.
func TestInvisibleEqualsNonexistent(t *testing.T) {
	client := New(newHost(), newGate())

	if _, err := client.Get(context.Background(), bob, printerB); !errors.Is(err, deviceapi.ErrNoDevice) {
		t.Fatalf("an invisible printer answered %v, want ErrNoDevice", err)
	}

	if _, err := client.Get(context.Background(), bob, "no-such-printer"); !errors.Is(err, deviceapi.ErrNoDevice) {
		t.Fatalf("a nonexistent printer answered %v, want ErrNoDevice", err)
	}
}

// TestModuleGrantAnswer is §9.2's third cache: the module's own answer, keyed by printer, with an
// empty subject.
func TestModuleGrantAnswer(t *testing.T) {
	gate := newGate()
	gate.module[printerB] = false

	client := New(newHost(), gate)

	held, err := client.ModuleOperates(context.Background(), printerA)
	if err != nil || !held {
		t.Fatalf("the module's grant on A is %v (%v)", held, err)
	}

	held, err = client.ModuleOperates(context.Background(), printerB)
	if err != nil || held {
		t.Fatalf("the module's grant on B is %v (%v), want held", held, err)
	}

	// The grant cache and the caller cache are separate questions: bob's no is not the module's.
	if bob, err := client.MayOperate(context.Background(), bob, printerA); err != nil || bob {
		t.Fatalf("bob's answer is %v (%v), and the module's answer is a different question", bob, err)
	}
}

// TestRecordStalenessRule is §5.5 both ways: a fresh busy record refuses a row, a stale one stays
// permissive, and RememberDevice fills it from a device answer.
func TestRecordStalenessRule(t *testing.T) {
	client := New(newHost(), newGate())

	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	client.SetClock(func() time.Time { return now })

	if _, present := client.Record(printerA); present {
		t.Fatal("a printer nobody observed has a record")
	}

	client.Remember(printerA, LastKnown{Connected: true, State: "PRINTING", JobID: "job-1", At: now})

	known, present := client.Record(printerA)
	if !present || !known.Fresh(now) || !known.Printing() {
		t.Fatalf("the record is %+v, want a fresh busy one", known)
	}

	// An hour later it is stale, and a stale fact must never disable a button that would work.
	if known.Fresh(now.Add(time.Hour)) {
		t.Fatal("a record an hour old reads as fresh")
	}

	if age := known.Age(now.Add(time.Hour)); age < time.Hour {
		t.Fatalf("the record's age is %s, want an hour", age)
	}

	// A device answer fills it, which is what device.record.changed and GET /live both do.
	client.RememberDevice(Printer{ID: printerB, Connected: false, State: "IDLE"}, nil, now)

	known, present = client.Record(printerB)
	if !present || known.Connected || known.State != "IDLE" {
		t.Fatalf("the record is %+v, want a disconnected idle one", known)
	}
}

// TestHistoryPagesOnTheCursor is §6.3's pager: 107 rows over pages of fifty are read completely, in
// three calls, and the bound stops a cursor that never empties.
func TestHistoryPagesOnTheCursor(t *testing.T) {
	host := newHost()
	host.pages = 50

	rows := make([]deviceapi.Job, 107)
	for at := range rows {
		rows[at] = deviceapi.Job{ID: "job-" + itoa(at), Started: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	}

	host.history[printerA] = rows

	client := New(host, newGate())

	held, err := client.History(context.Background(), alice, printerA)
	if err != nil {
		t.Fatalf("read the history: %v", err)
	}

	if len(held) != 107 {
		t.Fatalf("the read answered %d rows, want all 107", len(held))
	}

	// A cursor that never empties stops at the bound rather than hanging.
	host.forever = true

	if _, err = client.History(context.Background(), alice, printerA); err != nil {
		t.Fatalf("a never-empty cursor failed instead of stopping: %v", err)
	}
}
