// Package fleet is the host's device surface as this module uses it: one page of the
// devices a person may see, one device by id, one folder of a printer's storage, its
// jobs, its paged job history, and the one print command; plus the three questions a
// route asks about a caller — may they act on this printer, does the module itself
// hold that grant, and which printers may they see — and the per-printer last-known
// record that lets a grid row carry a reason without a device read.
//
// # Every read answers as somebody
//
// Each call carries a principal. A route passes the principal the host authorized for
// that request back out, and the host decides what that person may see before the
// module sees a row. A call with no principal is this module's own work — the walk, the
// enrichment worker, a print it sends — and the host resolves it against the
// instance's own principal, so a module granted nothing lists nothing.
//
// # Three answers, cached for sixty seconds, per principal
//
// A page view asks at most one of each: what may this person see, may they act on this
// printer, does the module hold the grant on it. All three are kept 60 s and never
// across principals. A denial is *not* kept — it invalidates the entry instead — so a
// role granted on the host takes effect immediately for somebody the module had just
// refused, while an allow is at most a minute stale. A question that could not be
// answered is never kept at all: an error is not an answer.
//
// # Fail closed
//
// No principal is a refusal, and a host that cannot answer is a refusal rather than an
// empty list or a full one. The cache is a cache, never a fallback: an error never
// returns a stale fleet.
//
// # The last-known record
//
// A grid request may not make a device read (FR-8, FR-92), so the printer's connected
// flag, its state word and its running job are remembered here instead: refreshed by
// GET /live, by device.record.changed, and by the two job events. It never reaches
// disk, because it is re-learned cheaply. The row carries its age, and a record older
// than RecordTTL stays **permissive** — a stale fact must never disable a button that
// would work.
package fleet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/accessapi"
	"github.com/prusa3d/prusa-connect/sdk/deviceapi"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// TTL is how long one question's answer is kept, and how old a last-known record may
// be and still be acted on. One number governs both on purpose: a person looking at a
// page sees one notion of "now".
const TTL = 60 * time.Second

// The two things a per-printer access question names. The action is spelled as the
// host's vocabulary spells it and the object is a device by its id — never a resource
// kind, which is the module's own question and a different one.
const (
	// ActionOperate is the device action this module asks about.
	ActionOperate = "operate"
	// ObjectTypeDevice is a device named by the id the fleet listing reports.
	ObjectTypeDevice = "device"
)

// The state tree paths the module reads. Both are published by every printer dialect
// this build was written against, and both are read as open values: a driver may
// report a path this build has never seen, and that is not a failure.
const (
	statePathState   = "/state"
	statePathLANIPv4 = "/network/lan_ipv4"
)

// ErrNoPrincipal is a route reached without the host naming who is calling.
var ErrNoPrincipal = errors.New("fleet: the request named no principal")

// Host is the half of the SDK's fleet contract this package calls. deviceapi.Fleet
// satisfies it, and so does a test's fake.
type Host interface {
	List(ctx context.Context, params deviceapi.ListParams) (deviceapi.Page, error)
	Get(ctx context.Context, params deviceapi.GetParams) (deviceapi.Device, error)
	Jobs(ctx context.Context, params deviceapi.JobsParams) (deviceapi.Jobs, error)
	Files(ctx context.Context, params deviceapi.FilesParams) (deviceapi.Listing, error)
	JobHistory(ctx context.Context, params deviceapi.JobHistoryParams) (deviceapi.JobPage, error)
	Print(ctx context.Context, params deviceapi.PrintParams) (deviceapi.Started, error)
}

// Access is the half of the SDK's access contract this package calls.
type Access interface {
	Check(ctx context.Context, params accessapi.CheckParams) (accessapi.Decision, error)
}

// Printer is one device as an answer names it: identity, what the host says about it,
// and the two facts its state tree carries that this module reads.
type Printer struct {
	ID           string
	Name         string
	Model        string
	Firmware     string
	Driver       string
	Connected    bool
	State        string
	LANIPv4      string
	Capabilities []string
	Retired      bool
}

// Known reports whether the host answered this printer's record at all.
func (p Printer) Known() bool { return p.ID != "" }

// LastKnown is one printer's record as this module last observed it. It is never
// written to disk: a restart re-learns it from the first device answer.
type LastKnown struct {
	Connected bool
	// State is the printer's own word, from /state. It is quoted and never
	// interpreted: the guard reads it, and the page shows it.
	State string
	// JobID and JobPath name the running job, and are empty when none runs.
	JobID   string
	JobPath string
	// At is when it was observed.
	At time.Time
}

// Fresh reports whether this record is young enough to disable a row. A stale record is
// permissive: the send-time re-read is the authority and it always runs.
func (k LastKnown) Fresh(now time.Time) bool {
	return !k.At.IsZero() && now.Sub(k.At) < TTL
}

// Printing reports whether this record says a job runs now.
func (k LastKnown) Printing() bool { return k.JobID != "" || k.JobPath != "" }

// Age is how old the record is, and never negative.
func (k LastKnown) Age(now time.Time) time.Duration {
	if k.At.IsZero() {
		return 0
	}

	if age := now.Sub(k.At); age > 0 {
		return age
	}

	return 0
}

// Client is this module's own way onto the fleet, with the three caches and the record
// cache beside it.
type Client struct {
	host   Host
	access Access
	now    func() time.Time
	ttl    time.Duration

	mu      sync.Mutex
	visible map[string]keptList
	operate map[string]keptAnswer
	grant   map[string]keptAnswer
	record  map[string]LastKnown
}

// keptList is one person's visible fleet and the moment it stops being an answer.
type keptList struct {
	printers []Printer
	until    time.Time
}

// keptAnswer is one yes and the moment it stops being one. A no is never kept.
type keptAnswer struct {
	allowed bool
	until   time.Time
}

// New returns a client over one host session and one access session. Either may be nil
// in a test that exercises the other.
func New(host Host, access Access) *Client {
	return &Client{
		host:    host,
		access:  access,
		now:     time.Now,
		ttl:     TTL,
		visible: map[string]keptList{},
		operate: map[string]keptAnswer{},
		grant:   map[string]keptAnswer{},
		record:  map[string]LastKnown{},
	}
}

// SetClock replaces the clock a test measures with.
func (c *Client) SetClock(now func() time.Time) {
	if now != nil {
		c.now = now
	}
}

// SetTTL replaces how long an answer is kept. A test sets it to zero to see every
// question reach the host.
func (c *Client) SetTTL(ttl time.Duration) {
	if ttl >= 0 {
		c.ttl = ttl
	}
}

// List answers the printers one person may see, ordered by name and then by id.
//
// It is the only function in this package that reads a fleet page, so a route cannot
// answer with a list built another way. The answer is cached for this principal alone
// for TTL; a failed read is never cached and never turned into an empty list.
// An empty principal is this module's own work — the walk asking what it may index — and the host
// resolves it against the instance's own principal. A route's refusal of a request that named
// nobody is asked before this function is reached, by principalOf.
func (c *Client) List(ctx context.Context, principal string) ([]Printer, error) {
	now := c.now()

	c.mu.Lock()
	kept, present := c.visible[principal]
	c.mu.Unlock()

	if present && now.Before(kept.until) {
		return append([]Printer(nil), kept.printers...), nil
	}

	held, err := c.readFleet(ctx, principal)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	c.visible[principal] = keptList{printers: held, until: now.Add(c.ttl)}
	c.mu.Unlock()

	return append([]Printer(nil), held...), nil
}

// VisibleMap is List keyed by device id, which is what every route compares against.
func (c *Client) VisibleMap(ctx context.Context, principal string) (map[string]Printer, error) {
	held, err := c.List(ctx, principal)
	if err != nil {
		return nil, err
	}

	out := make(map[string]Printer, len(held))
	for _, printer := range held {
		out[printer.ID] = printer
	}

	return out, nil
}

// readFleet pages the whole visible fleet and folds each device into a Printer.
func (c *Client) readFleet(ctx context.Context, principal string) ([]Printer, error) {
	if c.host == nil {
		return nil, errors.New("fleet: this module has no session with the host")
	}

	held := make([]Printer, 0, 8)

	for offset, pages := 0, 0; pages < maxFleetPages; pages++ {
		page, err := c.host.List(ctx, deviceapi.ListParams{
			Principal: principal,
			Limit:     deviceapi.MaxPageLimit,
			Offset:    offset,
		})
		if err != nil {
			return nil, fmt.Errorf("fleet: read the printer list for %s: %w", principal, err)
		}

		for _, device := range page.Items {
			held = append(held, of(device))
		}

		offset += len(page.Items)

		if len(page.Items) == 0 || offset >= page.Total {
			break
		}
	}

	sort.SliceStable(held, func(a, b int) bool {
		left, right := strings.ToLower(held[a].Name), strings.ToLower(held[b].Name)
		if left != right {
			return left < right
		}

		if held[a].Name != held[b].Name {
			return held[a].Name < held[b].Name
		}

		return held[a].ID < held[b].ID
	})

	return held, nil
}

// maxFleetPages bounds the fleet read at 4,000 devices, which is more than any instance
// this module was written for and enough that the bound is a bound rather than a guess.
const maxFleetPages = 20

// Get answers one device as the person asking, and false for one they may not see. An
// invisible printer and one that does not exist are the same answer from the host —
// ErrNoDevice — which is exactly the equality the routes need.
func (c *Client) Get(ctx context.Context, principal, printerID string) (Printer, error) {
	if c.host == nil {
		return Printer{}, errors.New("fleet: this module has no session with the host")
	}

	device, err := c.host.Get(ctx, deviceapi.GetParams{Principal: principal, ID: printerID})
	if err != nil {
		return Printer{}, fmt.Errorf("fleet: read printer %s: %w", printerID, err)
	}

	return of(device), nil
}

// Files answers one folder of one printer's storage, as this module's own work. The
// walk is the only caller: a request handler never reads a printer's folders.
func (c *Client) Files(ctx context.Context, printerID, path string) (deviceapi.Listing, error) {
	if c.host == nil {
		return deviceapi.Listing{}, errors.New("fleet: this module has no session with the host")
	}

	listing, err := c.host.Files(ctx, deviceapi.FilesParams{
		Principal: "",
		ID:        printerID,
		Path:      path,
		Limit:     deviceapi.MaxPageLimit,
	})
	if err != nil {
		return deviceapi.Listing{}, fmt.Errorf("fleet: read %s on %s: %w", path, printerID, err)
	}

	return listing, nil
}

// Stat answers one file entry, which is the re-stat the print path makes after a
// refusal: the single-entry read reports the entry while the file exists and nothing
// once it does not.
func (c *Client) Stat(ctx context.Context, printerID, path string) (deviceapi.File, bool, error) {
	listing, err := c.Files(ctx, printerID, path)
	if err != nil {
		return deviceapi.File{}, false, err
	}

	if listing.Entry == nil {
		return deviceapi.File{}, false, nil
	}

	return *listing.Entry, true, nil
}

// Jobs answers what one printer is printing and what it printed last, as the person
// asking.
func (c *Client) Jobs(ctx context.Context, principal, printerID string) (deviceapi.Jobs, error) {
	if c.host == nil {
		return deviceapi.Jobs{}, errors.New("fleet: this module has no session with the host")
	}

	jobs, err := c.host.Jobs(ctx, deviceapi.JobsParams{Principal: principal, ID: printerID})
	if err != nil {
		return deviceapi.Jobs{}, fmt.Errorf("fleet: read the jobs of %s: %w", printerID, err)
	}

	return jobs, nil
}

// History reads one printer's whole job history, page by page, as the person asking.
// The pager and its bound live in internal/index, so the walk and a route page the same
// way.
func (c *Client) History(ctx context.Context, principal, printerID string) ([]deviceapi.Job, error) {
	if c.host == nil {
		return nil, errors.New("fleet: this module has no session with the host")
	}

	read, err := index.ReadHistoryAs(ctx, c.host, principal, printerID)
	if err != nil {
		return nil, err
	}

	return read.Rows, nil
}

// Print sends the one command this module sends. It is made as the module, which is why
// the print route checks the module's own grant before it reaches here.
func (c *Client) Print(ctx context.Context, printerID, path string) (deviceapi.Started, error) {
	if c.host == nil {
		return deviceapi.Started{}, errors.New("fleet: this module has no session with the host")
	}

	started, err := c.host.Print(ctx, deviceapi.PrintParams{Principal: "", ID: printerID, Path: path})
	if err != nil {
		return deviceapi.Started{}, err
	}

	return started, nil
}

// MayOperate answers whether one person may act on one printer now.
//
// The question is `operate` on the device by its id. A no is not cached — it
// invalidates the entry — and a question the host could not answer is an error, never a
// no, because "I could not find out" and "you may not" are different sentences and a
// route tells them apart.
func (c *Client) MayOperate(ctx context.Context, principal, printerID string) (bool, error) {
	if strings.TrimSpace(principal) == "" {
		return false, ErrNoPrincipal
	}

	return c.decide(ctx, c.operate, principal+"\x00"+printerID, accessapi.CheckParams{
		Subject:    principal,
		Action:     ActionOperate,
		ObjectType: ObjectTypeDevice,
		ObjectID:   printerID,
	})
}

// ModuleOperates answers whether this instance itself holds operate on one printer.
// The subject is empty, which is the instance asking about its own grant.
func (c *Client) ModuleOperates(ctx context.Context, printerID string) (bool, error) {
	return c.decide(ctx, c.grant, printerID, accessapi.CheckParams{
		Subject:    "",
		Action:     ActionOperate,
		ObjectType: ObjectTypeDevice,
		ObjectID:   printerID,
	})
}

// decide asks one question, or answers it from the cache.
func (c *Client) decide(
	ctx context.Context, cache map[string]keptAnswer, key string, params accessapi.CheckParams,
) (bool, error) {
	now := c.now()

	c.mu.Lock()
	kept, present := cache[key]
	c.mu.Unlock()

	if present && now.Before(kept.until) {
		return kept.allowed, nil
	}

	if c.access == nil {
		return false, errors.New("fleet: this module has no session with the host to ask")
	}

	decision, err := c.access.Check(ctx, params)
	if err != nil {
		// A question with no answer is a refusal of the request, and it is never kept: a host
		// that is momentarily unreachable must not become a minute of "no".
		return false, fmt.Errorf("fleet: ask whether %s may %s the %s %s: %w",
			subjectName(params), params.Action, params.ObjectType, params.ObjectID, err)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	for other, answer := range cache {
		if !now.Before(answer.until) {
			delete(cache, other)
		}
	}

	if decision.Allowed {
		cache[key] = keptAnswer{allowed: true, until: now.Add(c.ttl)}

		return true, nil
	}

	// A denial invalidates the entry rather than being cached as an answer: a person
	// whose role was granted on the host a second ago asks again on their next request
	// instead of waiting out a clock.
	delete(cache, key)

	return false, nil
}

// subjectName is who a question is about, as an error sentence spells it.
func subjectName(params accessapi.CheckParams) string {
	if params.Subject == "" {
		return "this module"
	}

	return params.Subject
}

// Record answers one printer's last-known record, and false when none was observed.
func (c *Client) Record(printerID string) (LastKnown, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	held, present := c.record[printerID]

	return held, present
}

// Remember replaces one printer's last-known record.
func (c *Client) Remember(printerID string, known LastKnown) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if known.At.IsZero() {
		known.At = c.now()
	}

	c.record[printerID] = known
}

// Forget drops one printer's record, for a printer that has left the fleet.
func (c *Client) Forget(printerID string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.record, printerID)
}

// RememberDevice folds one device record into the last-known cache. It is what a
// device.record.changed frame and a GET /live answer both call, so one shape fills the
// cache however the fact arrived.
func (c *Client) RememberDevice(device Printer, job *deviceapi.Job, at time.Time) {
	known := LastKnown{Connected: device.Connected, State: device.State, At: at}

	if job != nil {
		known.JobID = job.ID
		known.JobPath = job.Path
	}

	c.Remember(device.ID, known)
}

// Invalidate drops every kept answer for one person, which a role change on the host
// makes worth doing and which nothing else in this module needs.
func (c *Client) Invalidate(principal string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.visible, principal)

	for key := range c.operate {
		if strings.HasPrefix(key, principal+"\x00") {
			delete(c.operate, key)
		}
	}
}

// of folds one device record into the shape this module answers with.
func of(device deviceapi.Device) Printer {
	return Printer{
		ID:           device.ID,
		Name:         device.Name,
		Model:        device.Model,
		Firmware:     device.Firmware,
		Driver:       device.Driver,
		Connected:    device.Connected,
		State:        stateWord(device),
		LANIPv4:      stateString(device, statePathLANIPv4),
		Capabilities: append([]string(nil), device.Capabilities...),
		Retired:      device.Retired,
	}
}

// stateWord is the printer's own word for what it is doing, read from /state. The value
// stays whatever the driver put there: this module quotes it and never interprets it.
func stateWord(device deviceapi.Device) string {
	return stateString(device, statePathState)
}

// stateString reads one string out of the device's state tree, and empty for a path the
// printer did not report or a value that is not text.
func stateString(device deviceapi.Device, path string) string {
	raw, present := device.State[path]
	if !present || len(raw) == 0 {
		return ""
	}

	var held string
	if err := json.Unmarshal(raw, &held); err != nil {
		return ""
	}

	return strings.TrimSpace(held)
}
