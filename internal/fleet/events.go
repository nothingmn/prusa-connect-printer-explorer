package fleet

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/busapi"
	"github.com/prusa3d/prusa-connect/sdk/deviceapi"
	"github.com/prusa3d/prusa-connect/sdk/event"
)

// The five types this module subscribes to. Four are what the requirement fixes and
// the fifth is the design's own read: device.record.changed refreshes the per-printer
// last-known record and nothing else, which is what lets a grid row carry a *not
// connected* or *printing* reason without a device read inside /files.
//
// The subscription is a read under `observe` and needs no manifest line: module.yaml's
// `events:` block names what a module *publishes*, and this module publishes none.
//
//nolint:gochecknoglobals // a closed list read when the subscription opens.
var Types = []string{
	event.TypeDeviceFilesChanged,
	event.TypeDeviceStoragesChanged,
	event.TypeDeviceJobStarted,
	event.TypeDeviceJobSettled,
	event.TypeDeviceRecordChanged,
}

// Kind is what one frame says about one printer, in the words this module uses.
type Kind string

// The five effects. Each maps to one thing the scheduler does, and the mapping lives in
// the walk; this package only says what arrived.
const (
	// FilesChanged is a read of one folder beginning, landing, or the folder changing.
	FilesChanged Kind = "files.changed"
	// StoragesChanged is the storage devices one printer reported changing.
	StoragesChanged Kind = "storages.changed"
	// JobStarted is a print beginning.
	JobStarted Kind = "job.started"
	// JobSettled is a print ending, with how it ended.
	JobSettled Kind = "job.settled"
	// RecordChanged is the stored record of one device moving.
	RecordChanged Kind = "record.changed"
)

// Change is one decoded frame.
type Change struct {
	Kind      Kind
	PrinterID string
	// Folder is the storage-prefixed folder a files.changed frame names, and empty for
	// every other kind.
	Folder string
	// Reading is what a files.changed frame says about the read that caused it: a read
	// that is still running is not a folder worth re-listing.
	Reading bool
	// Storages is the whole list a storages.changed frame carries.
	Storages []deviceapi.Storage
	// Job is the print a job frame names, and nil for every other kind.
	Job *JobChange
	// Record is what a record.changed frame says about the device.
	Record *RecordChange
	// At is when the host published the frame.
	At time.Time
}

// JobChange is the part of a job frame the walk acts on: which file is printing, and
// whether it is still printing.
type JobChange struct {
	JobID       string
	DeviceJobID string
	Path        string
	DisplayName string
	Outcome     string
	MachineWord string
	Started     time.Time
	Ended       time.Time
}

// RecordChange is the part of a record frame the walk acts on.
type RecordChange struct {
	Name      string
	Connected bool
	Retired   bool
	State     string
	LANIPv4   string
	Changed   []string
}

// Sink takes one decoded frame. It is called on the goroutine reading the stream, so it
// must not block: the walk hands the frame to a per-printer mailbox and returns.
type Sink func(Change)

// Cursor is where the subscription resumes from. *store.Store satisfies it.
type Cursor interface {
	Cursor() string
	SetCursor(cursor string) error
}

// Options is how a subscriber is built.
type Options struct {
	// WindowMS is the coalescing window asked of the bus. Zero takes DefaultWindowMS.
	WindowMS int
	// Logf takes one line per transition and per failed window. Nil logs nothing.
	Logf func(format string, args ...any)
}

// DefaultWindowMS is the coalescing window this module asks for. A files.changed frame is
// produced per folder read, which on a cold walk is one a second: a one-second window
// folds a printer's burst into one handover without hiding a print that started.
const DefaultWindowMS = 1000

// Subscriber follows the state lane until its context ends.
type Subscriber struct {
	conn   busapi.Opener
	cursor Cursor
	sink   Sink
	logf   func(format string, args ...any)
	window int

	mu      sync.Mutex
	windows int
	frames  int
	dropped int
	lastErr string
}

// NewSubscriber builds one subscriber over a session, a cursor and a sink.
func NewSubscriber(conn busapi.Opener, cursor Cursor, sink Sink, options Options) *Subscriber {
	if options.WindowMS <= 0 {
		options.WindowMS = DefaultWindowMS
	}

	if options.Logf == nil {
		options.Logf = func(string, ...any) {}
	}

	return &Subscriber{
		conn:   conn,
		cursor: cursor,
		sink:   sink,
		logf:   options.Logf,
		window: options.WindowMS,
	}
}

// Run follows the stream until ctx ends, opening it again after the host ends it.
//
// The first subscription carries the cursor the store holds, so a restart resumes
// rather than replaying a day. An empty cursor starts at the head, which is what a
// first start wants: a job already on the bed is not news.
func (s *Subscriber) Run(ctx context.Context) {
	if s.conn == nil {
		s.logf("no session to subscribe on: the event stream is off and the walk falls back to its own timer")

		return
	}

	for {
		if ctx.Err() != nil {
			return
		}

		params := busapi.SubscribeParams{
			Types:      Types,
			IntervalMS: s.window,
			Resume:     s.resume(),
		}

		err := busapi.Subscribe(ctx, s.conn, params, s.fold)

		if ctx.Err() != nil {
			return
		}

		if err != nil {
			s.mu.Lock()
			s.lastErr = err.Error()
			s.mu.Unlock()

			s.logf("the event stream ended: %v", err)
		}

		// A re-open without a pause would spin against a host that refuses the
		// subscription once per attempt.
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

// resume is the cursor to ask for.
func (s *Subscriber) resume() string {
	if s.cursor == nil {
		return ""
	}

	return s.cursor.Cursor()
}

// fold applies one window: decode every frame, hand it to the sink, and record the
// cursor.
//
// It runs on the goroutine reading the stream, so it does no I/O beyond the one cursor
// write and never waits on the sink finishing its work.
func (s *Subscriber) fold(window busapi.Window) error {
	s.mu.Lock()
	s.windows++
	s.mu.Unlock()

	if window.Resync {
		// Continuity is gone. The frames in this window are not news — they are what
		// nobody watched — so the walk is told to re-read what it can and the cursor
		// moves past them.
		s.logf("the event stream lost continuity; the walk re-reads the folders it holds rather than replaying frames")

		if s.sink != nil {
			s.sink(Change{Kind: FilesChanged, Folder: "", Reading: false, At: time.Now().UTC()})
		}
	}

	for _, frame := range window.Events {
		held, ok := decode(frame)
		if !ok {
			s.mu.Lock()
			s.dropped++
			s.mu.Unlock()

			continue
		}

		s.mu.Lock()
		s.frames++
		s.mu.Unlock()

		if s.sink != nil {
			s.sink(held)
		}
	}

	// The place is kept whenever the window carried something, whether or not this
	// module acted on it: a replayed window is still a window the next start should not
	// read again.
	if len(window.Events) > 0 || window.Resync || window.Cursor != "" {
		s.keep(window.Cursor)
	}

	return nil
}

// keep records where the stream has reached.
func (s *Subscriber) keep(cursor string) {
	if s.cursor == nil || cursor == "" || cursor == s.cursor.Cursor() {
		return
	}

	if err := s.cursor.SetCursor(cursor); err != nil {
		s.logf("the event cursor could not be saved: %v", err)
	}
}

// StreamCounts is what /status reports about this subscriber: how much of the stream it
// has read, where it resumes, and the last failure.
type StreamCounts struct {
	Windows   int    `json:"windows"`
	Frames    int    `json:"frames"`
	Dropped   int    `json:"dropped"`
	Cursor    string `json:"cursor,omitempty"`
	LastError string `json:"last_error,omitempty"`
}

// Counts is what /status reports about this subscriber.
func (s *Subscriber) Counts() StreamCounts {
	s.mu.Lock()
	defer s.mu.Unlock()

	return StreamCounts{
		Windows:   s.windows,
		Frames:    s.frames,
		Dropped:   s.dropped,
		Cursor:    s.resume(),
		LastError: s.lastErr,
	}
}

// envelope is the CloudEvents shell, with only the attributes this package reads.
type envelope struct {
	Source string          `json:"source"`
	Type   string          `json:"type"`
	Time   time.Time       `json:"time"`
	Data   json.RawMessage `json:"data"`
}

// decode reads one frame as far as its own type goes.
//
// A frame whose origin is not a device, whose type is not one of the five, or whose data
// will not decode is dropped: the subscription filter should have kept it out, and a
// frame this build cannot read is not a reason to fail the stream.
func decode(frame json.RawMessage) (Change, bool) {
	shell := envelope{}

	if err := json.Unmarshal(frame, &shell); err != nil {
		return Change{}, false
	}

	printerID, ok := deviceOf(shell.Source)
	if !ok {
		return Change{}, false
	}

	held := Change{PrinterID: printerID, At: shell.Time.UTC()}

	switch shell.Type {
	case event.TypeDeviceFilesChanged:
		held.Kind = FilesChanged

		var data struct {
			Path    string `json:"path"`
			Reading bool   `json:"reading"`
		}

		if err := json.Unmarshal(shell.Data, &data); err != nil {
			return Change{}, false
		}

		held.Folder, held.Reading = strings.TrimPrefix(data.Path, "/"), data.Reading
	case event.TypeDeviceStoragesChanged:
		held.Kind = StoragesChanged

		var data struct {
			Storages []deviceapi.Storage `json:"storages"`
		}

		if err := json.Unmarshal(shell.Data, &data); err != nil {
			return Change{}, false
		}

		held.Storages = data.Storages
	case event.TypeDeviceJobStarted:
		held.Kind = JobStarted

		var data event.JobStarted
		if err := json.Unmarshal(shell.Data, &data); err != nil {
			return Change{}, false
		}

		held.Job = &JobChange{
			JobID:       data.JobID,
			DeviceJobID: data.DeviceJobID,
			Path:        data.Path,
			DisplayName: data.DisplayName,
			Started:     data.Started.UTC(),
		}

		if !data.Started.IsZero() {
			held.At = data.Started.UTC()
		}
	case event.TypeDeviceJobSettled:
		held.Kind = JobSettled

		var data event.JobSettled
		if err := json.Unmarshal(shell.Data, &data); err != nil {
			return Change{}, false
		}

		held.Job = &JobChange{
			JobID:       data.JobID,
			DeviceJobID: data.DeviceJobID,
			Path:        data.Path,
			DisplayName: data.DisplayName,
			Outcome:     data.Outcome,
			MachineWord: data.MachineState,
			Started:     data.Started.UTC(),
			Ended:       data.Ended.UTC(),
		}
	case event.TypeDeviceRecordChanged:
		held.Kind = RecordChanged

		var data struct {
			Name      string   `json:"name"`
			Connected bool     `json:"connected"`
			Retired   bool     `json:"retired"`
			Changed   []string `json:"changed"`
			State     string   `json:"state"`
			LANIPv4   string   `json:"lan_ipv4"`
		}

		if err := json.Unmarshal(shell.Data, &data); err != nil {
			return Change{}, false
		}

		held.Record = &RecordChange{
			Name:      data.Name,
			Connected: data.Connected,
			Retired:   data.Retired,
			State:     data.State,
			LANIPv4:   data.LANIPv4,
			Changed:   data.Changed,
		}
	default:
		return Change{}, false
	}

	return held, true
}

// deviceOf reads the device id out of an event's source URN, which is
// "urn:prusa:site:<site>/device/<id>".
func deviceOf(source string) (string, bool) {
	site, origin, err := event.ParseSourceURN(strings.TrimSpace(source))
	if err != nil || site == "" {
		return "", false
	}

	if origin.Kind() != event.KindDevice {
		return "", false
	}

	return origin.ID(), true
}
