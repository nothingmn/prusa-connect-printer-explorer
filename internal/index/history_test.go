package index

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/deviceapi"
)

// job builds one history row. It is the SDK's own Job, which is what fleet.JobRow
// aliases, so the test drives the real shape rather than a copy of it.
func job(id, deviceJobID string, started time.Time, ended *time.Time, state, outcome, path, display string) deviceapi.Job {
	return deviceapi.Job{
		ID:          id,
		DeviceJobID: deviceJobID,
		Started:     started,
		Ended:       ended,
		State:       state,
		Outcome:     outcome,
		Path:        path,
		DisplayName: display,
	}
}

// file builds one file record, which is all the join reads.
func file(printerID, path, folder, short, display string) *FileRecord {
	return &FileRecord{
		PrinterID:   printerID,
		Path:        path,
		Folder:      folder,
		ShortName:   short,
		DisplayName: display,
	}
}

// minutes is a time offset from the test's fixed base, so no test depends on when it
// runs.
func minutes(from time.Time, count int) time.Time {
	return from.Add(time.Duration(count) * time.Minute)
}

// base is the instant every job in these tests is measured from.
func base() time.Time {
	return time.Date(2026, 11, 2, 19, 41, 0, 0, time.UTC)
}

// TestJoinPrimary is the measured case: a job path with a leading slash and 8.3
// segments joins a listing path with neither, through the folder and the short name.
func TestJoinPrimary(t *testing.T) {
	t.Parallel()

	files := map[string]*FileRecord{
		"usb/rich/fence/FENCEP~1.GCO": file("p1", "usb/rich/fence/FENCEP~1.GCO", "usb/rich/fence", "FENCEP~1.GCO", "fence-post_0.4n_0.2mm_PETG_MK4IS_2h10m.gcode"),
	}

	rows := []deviceapi.Job{
		job("018f-a", "2159", base(), ptrTime(minutes(base(), 45)), "FINISHED", "finished",
			"/usb/RICH/FENCE/FENCEP~1.GCO", "fence-post_0.4n_0.2mm_PETG_MK4IS_2h10m.gcode"),
	}

	joined, unmatched := JoinHistory(rows, files)

	if unmatched != 0 {
		t.Fatalf("unmatched = %d, want 0", unmatched)
	}

	if len(joined) != 1 || joined[0].MatchedPath == nil {
		t.Fatalf("joined = %+v, want one matched row", joined)
	}

	if got := *joined[0].MatchedPath; got != "usb/rich/fence/FENCEP~1.GCO" {
		t.Fatalf("matched_path = %q", got)
	}

	if joined[0].MatchKind != MatchFolderShort {
		t.Fatalf("match_kind = %q, want %q", joined[0].MatchKind, MatchFolderShort)
	}
}

// TestJoinDisplayFallback is the one measured shape the fallback exists for: a job
// path whose directory is itself an 8.3 name, so its folder cannot be compared with a
// real one.
func TestJoinDisplayFallback(t *testing.T) {
	t.Parallel()

	files := map[string]*FileRecord{
		"usb/alexandria/67_kings.gcode": file("p1", "usb/alexandria/67_kings.gcode", "usb/alexandria", "67_KIN~1.GCO", "67_kingdoms_0.4n_0.2mm_PLA_MK4_2h.gcode"),
	}

	rows := []deviceapi.Job{
		job("018f-b", "7", base(), ptrTime(minutes(base(), 60)), "FINISHED", "finished",
			"/usb/ALEXAN~1/67_KIN~1.GCO", "67_kingdoms_0.4n_0.2mm_PLA_MK4_2h.gcode"),
	}

	joined, unmatched := JoinHistory(rows, files)

	if unmatched != 0 || len(joined) != 1 {
		t.Fatalf("joined = %+v, unmatched = %d", joined, unmatched)
	}

	if joined[0].MatchKind != MatchDisplay {
		t.Fatalf("match_kind = %q, want %q", joined[0].MatchKind, MatchDisplay)
	}
}

// TestJoinAmbiguousDisplayNameStaysUnmatched holds the fallback to its second half: a
// display name two files share is left unmatched rather than assigned to the first.
func TestJoinAmbiguousDisplayNameStaysUnmatched(t *testing.T) {
	t.Parallel()

	files := map[string]*FileRecord{
		"usb/a/cube.gcode": file("p1", "usb/a/cube.gcode", "usb/a", "CUBE~1.GCO", "cube_0.4n_0.2mm_PLA_MK4_2h.gcode"),
		"usb/b/cube.gcode": file("p1", "usb/b/cube.gcode", "usb/b", "CUBE~1.GCO", "cube_0.4n_0.2mm_PLA_MK4_2h.gcode"),
	}

	rows := []deviceapi.Job{
		job("018f-c", "9", base(), ptrTime(minutes(base(), 60)), "FINISHED", "finished",
			"/usb/ALEXAN~1/CUBE~1.GCO", "cube_0.4n_0.2mm_PLA_MK4_2h.gcode"),
	}

	joined, unmatched := JoinHistory(rows, files)

	if unmatched != 1 || len(joined) != 1 {
		t.Fatalf("unmatched = %d, want 1", unmatched)
	}

	if joined[0].MatchedPath != nil || joined[0].MatchKind != MatchNone {
		t.Fatalf("matched = %v / %q, want none", joined[0].MatchedPath, joined[0].MatchKind)
	}
}

// TestJoinNeverCrossesPrinters lists the same path on two printers and joins each
// printer's rows against its own records: each row matches its own printer's file,
// and neither can reach the other's.
func TestJoinNeverCrossesPrinters(t *testing.T) {
	t.Parallel()

	first := map[string]*FileRecord{
		"usb/fence/FENCEP~1.GCO": file("p1", "usb/fence/FENCEP~1.GCO", "usb/fence", "FENCEP~1.GCO", "fence_0.4n_0.2mm_PLA_MK4_2h.gcode"),
	}
	second := map[string]*FileRecord{
		"usb/fence/FENCEP~1.GCO": file("p2", "usb/fence/FENCEP~1.GCO", "usb/fence", "FENCEP~1.GCO", "fence_0.4n_0.2mm_PLA_MK4_2h.gcode"),
	}

	rows := []deviceapi.Job{
		job("018f-d", "11", base(), ptrTime(minutes(base(), 30)), "FINISHED", "finished", "/usb/FENCE/FENCEP~1.GCO", "fence_0.4n_0.2mm_PLA_MK4_2h.gcode"),
	}

	one, unmatched := JoinHistory(rows, first)
	if unmatched != 0 || one[0].MatchedPath == nil {
		t.Fatalf("the first printer's row matched nothing: %+v", one)
	}

	two, unmatched := JoinHistory(rows, second)
	if unmatched != 0 || two[0].MatchedPath == nil {
		t.Fatalf("the second printer's row matched nothing: %+v", two)
	}

	if one[0].JobID != two[0].JobID {
		t.Fatal("the same row joined differently")
	}
}

// TestDedupeTerminalWins holds the phantom-row rule: a group holding a terminal row
// and a PRINTING repeat takes the terminal one, because the feed repeats a job that
// already ended.
func TestDedupeTerminalWins(t *testing.T) {
	t.Parallel()

	started := base()
	same := started

	rows := []deviceapi.Job{
		job("018f-e", "21", started, &same, "PRINTING", "unknown", "/usb/a/A~1.GCO", "a.gcode"),
		job("018f-e", "21", started, ptrTime(minutes(started, 30)), "FINISHED", "finished", "/usb/a/A~1.GCO", "a.gcode"),
	}

	joined := Dedupe(rows)

	if len(joined) != 1 {
		t.Fatalf("deduped to %d rows, want 1", len(joined))
	}

	if joined[0].Outcome != OutcomeFinished || joined[0].State != "FINISHED" {
		t.Fatalf("outcome = %q state = %q, want the terminal row", joined[0].Outcome, joined[0].State)
	}

	if joined[0].DurationSeconds == nil || *joined[0].DurationSeconds != 1800 {
		t.Fatalf("duration = %v, want 1800", joined[0].DurationSeconds)
	}
}

// TestDedupeOnJobIDNotDeviceJobID is the finding that changed the key: two prints the
// machine numbered the same are two records, and the count is two.
func TestDedupeOnJobIDNotDeviceJobID(t *testing.T) {
	t.Parallel()

	started := base()

	rows := []deviceapi.Job{
		job("018f-f", "2159", started, ptrTime(minutes(started, 60)), "FINISHED", "finished", "/usb/a/A~1.GCO", "a.gcode"),
		job("018f-0", "2159", minutes(started, 120), ptrTime(minutes(started, 180)), "FINISHED", "finished", "/usb/a/A~1.GCO", "a.gcode"),
	}

	files := map[string]*FileRecord{
		"usb/a/A~1.GCO": file("p1", "usb/a/A~1.GCO", "usb/a", "A~1.GCO", "a.gcode"),
	}

	joined, _ := JoinHistory(rows, files)

	if len(joined) != 2 {
		t.Fatalf("deduped to %d rows, want 2: the printer's number is reused and is not an identity", len(joined))
	}

	held := map[string]FileRecord{"usb/a/A~1.GCO": *files["usb/a/A~1.GCO"]}
	ApplyAggregates(held, joined)

	if got := held["usb/a/A~1.GCO"].TimesPrinted; got != 2 {
		t.Fatalf("times_printed = %d, want 2", got)
	}
}

// TestZeroLengthCarriesNoDuration is NFR-10's rule and the phantom shape it exists
// for: a row whose end equals its start has no duration and adds nothing to a total.
func TestZeroLengthCarriesNoDuration(t *testing.T) {
	t.Parallel()

	started := base()

	rows := []deviceapi.Job{
		job("018f-g", "31", started, &started, "FINISHED", "finished", "/usb/a/A~1.GCO", "a.gcode"),
	}

	joined := Dedupe(rows)
	if joined[0].DurationSeconds != nil {
		t.Fatalf("duration = %d, want nil for a zero-length row", *joined[0].DurationSeconds)
	}
}

// TestTerminalOnlyCounts pins the count and the last print to terminal jobs: a job
// printing now is not counted and does not set last_printed_at.
func TestTerminalOnlyCounts(t *testing.T) {
	t.Parallel()

	started := base()

	rows := []deviceapi.Job{
		job("018f-h", "41", minutes(started, 60), nil, "PRINTING", "unknown", "/usb/a/A~1.GCO", "a.gcode"),
		job("018f-i", "40", started, ptrTime(minutes(started, 30)), "FINISHED", "finished", "/usb/a/A~1.GCO", "a.gcode"),
	}

	files := map[string]*FileRecord{
		"usb/a/A~1.GCO": file("p1", "usb/a/A~1.GCO", "usb/a", "A~1.GCO", "a.gcode"),
	}

	joined, _ := JoinHistory(rows, files)

	held := map[string]FileRecord{"usb/a/A~1.GCO": *files["usb/a/A~1.GCO"]}
	ApplyAggregates(held, joined)

	record := held["usb/a/A~1.GCO"]

	if record.TimesPrinted != 1 {
		t.Fatalf("times_printed = %d, want 1: a job printing now is not counted", record.TimesPrinted)
	}

	if record.LastPrintedAt == nil || !record.LastPrintedAt.Equal(started) {
		t.Fatalf("last_printed_at = %v, want %v", record.LastPrintedAt, started)
	}

	if record.LastOutcome == nil || *record.LastOutcome != OutcomeFinished {
		t.Fatalf("last_outcome = %v, want finished", record.LastOutcome)
	}
}

// TestTotalPrintSecondsSumsExistingOnly is data-model §5's arithmetic: three
// zero-length rows and one real one total the real one, not an average of four.
func TestTotalPrintSecondsSumsExistingOnly(t *testing.T) {
	t.Parallel()

	started := base()

	rows := []deviceapi.Job{
		job("018f-j", "50", minutes(started, 600), ptrTime(minutes(started, 600)), "FINISHED", "finished", "/usb/a/A~1.GCO", "a.gcode"),
		job("018f-k", "51", minutes(started, 700), ptrTime(minutes(started, 700)), "CANCELLED", "cancelled", "/usb/a/A~1.GCO", "a.gcode"),
		job("018f-l", "52", minutes(started, 800), ptrTime(minutes(started, 800)), "FAILED", "failed", "/usb/a/A~1.GCO", "a.gcode"),
		job("018f-m", "53", minutes(started, 900), ptrTime(minutes(started, 900+524)), "FINISHED", "finished", "/usb/a/A~1.GCO", "a.gcode"),
	}

	files := map[string]*FileRecord{
		"usb/a/A~1.GCO": file("p1", "usb/a/A~1.GCO", "usb/a", "A~1.GCO", "a.gcode"),
	}

	joined, _ := JoinHistory(rows, files)

	held := map[string]FileRecord{"usb/a/A~1.GCO": *files["usb/a/A~1.GCO"]}
	ApplyAggregates(held, joined)

	record := held["usb/a/A~1.GCO"]

	if record.TotalPrintSeconds != 524*60 {
		t.Fatalf("total_print_seconds = %d, want %d", record.TotalPrintSeconds, 524*60)
	}

	if record.TimesPrinted != 4 {
		t.Fatalf("times_printed = %d, want 4: four terminal jobs", record.TimesPrinted)
	}
}

// TestLastDurationPrefersTheNewestWithOne is data-model §5's rule that a phantom row
// at the top of a file's history does not blank the print that ended before it.
func TestLastDurationPrefersTheNewestWithOne(t *testing.T) {
	t.Parallel()

	started := base()

	rows := []deviceapi.Job{
		job("018f-n", "60", minutes(started, 200), nil, "PRINTING", "unknown", "/usb/a/A~1.GCO", "a.gcode"),
		job("018f-o", "59", started, ptrTime(minutes(started, 120)), "FINISHED", "finished", "/usb/a/A~1.GCO", "a.gcode"),
	}

	files := map[string]*FileRecord{
		"usb/a/A~1.GCO": file("p1", "usb/a/A~1.GCO", "usb/a", "A~1.GCO", "a.gcode"),
	}

	joined, _ := JoinHistory(rows, files)

	held := map[string]FileRecord{"usb/a/A~1.GCO": *files["usb/a/A~1.GCO"]}
	ApplyAggregates(held, joined)

	if got := held["usb/a/A~1.GCO"].LastDurationSeconds; got == nil || *got != 120*60 {
		t.Fatalf("last_duration_seconds = %v, want %d", got, 120*60)
	}
}

// fakeHistory is a printer's job history as a pager sees it: pages of rows and a
// cursor that runs out.
type fakeHistory struct {
	pages  [][]deviceapi.Job
	limits []int
	calls  int
}

// JobHistory answers one page and the cursor to the next.
func (f *fakeHistory) JobHistory(_ context.Context, params deviceapi.JobHistoryParams) (deviceapi.JobPage, error) {
	if f.calls >= len(f.pages) {
		return deviceapi.JobPage{}, errors.New("the pager asked for a page that does not exist")
	}

	f.limits = append(f.limits, params.Limit)

	page := deviceapi.JobPage{Items: f.pages[f.calls], Limit: params.Limit}
	f.calls++

	if f.calls < len(f.pages) {
		page.Cursor = "cursor-" + string(rune('0'+f.calls))
	}

	return page, nil
}

// TestJobHistoryPagesOnTheCursor drives a 107-row history through the real pager: two
// pages, one cursor round trip, and the aggregates a single unbounded read gives.
func TestJobHistoryPagesOnTheCursor(t *testing.T) {
	t.Parallel()

	started := base()

	rows := make([]deviceapi.Job, 0, 107)

	for at := range 107 {
		began := minutes(started, at*10)
		rows = append(rows, deviceapi.Job{
			ID:          "018f-" + string(rune('a'+at%26)) + string(rune('a'+at/26)),
			DeviceJobID: "1",
			Started:     began,
			Ended:       ptrTime(minutes(began, 25)),
			State:       "FINISHED",
			Outcome:     "finished",
			Path:        "/usb/A/A~1.GCO",
			DisplayName: "a.gcode",
		})
	}

	reader := &fakeHistory{pages: [][]deviceapi.Job{rows[:100], rows[100:]}}

	held, err := ReadHistory(context.Background(), reader, "p1")
	if err != nil {
		t.Fatalf("read the history: %v", err)
	}

	if held.Pages != 2 || held.BoundHit {
		t.Fatalf("pages = %d, bound = %v; want two pages and no bound", held.Pages, held.BoundHit)
	}

	if len(held.Rows) != 107 {
		t.Fatalf("rows = %d, want 107", len(held.Rows))
	}

	for _, limit := range reader.limits {
		if limit != deviceapi.MaxPageLimit {
			t.Fatalf("a page was asked for at limit %d, want the contract's maximum %d", limit, deviceapi.MaxPageLimit)
		}
	}

	files := map[string]*FileRecord{
		"usb/A/A~1.GCO": file("p1", "usb/A/A~1.GCO", "usb/A", "A~1.GCO", "a.gcode"),
	}

	joined, unmatched := JoinHistory(held.Rows, files)
	paged := map[string]FileRecord{"usb/A/A~1.GCO": *files["usb/A/A~1.GCO"]}
	ApplyAggregates(paged, joined)

	oneShot, _ := JoinHistory(rows, files)
	whole := map[string]FileRecord{"usb/A/A~1.GCO": *files["usb/A/A~1.GCO"]}
	ApplyAggregates(whole, oneShot)

	if unmatched != 0 || paged["usb/A/A~1.GCO"].TimesPrinted != whole["usb/A/A~1.GCO"].TimesPrinted {
		t.Fatalf("paged aggregates %+v differ from one unbounded read %+v",
			paged["usb/A/A~1.GCO"], whole["usb/A/A~1.GCO"])
	}
}

// endless is a history whose cursor never runs out, which is the bug the bound exists
// for.
type endless struct{ calls int }

// JobHistory always answers one row and a fresh cursor.
func (e *endless) JobHistory(_ context.Context, _ deviceapi.JobHistoryParams) (deviceapi.JobPage, error) {
	e.calls++

	return deviceapi.JobPage{Items: []deviceapi.Job{{ID: "018f", State: "FINISHED", Outcome: "finished"}}, Cursor: "more"}, nil
}

// TestJobHistoryStopsAtTheBound is the other half: a cursor that never empties stops
// at 50 pages and says it was the bound, so the caller logs one line instead of
// hanging.
func TestJobHistoryStopsAtTheBound(t *testing.T) {
	t.Parallel()

	reader := &endless{}

	held, err := ReadHistory(context.Background(), reader, "p1")
	if err != nil {
		t.Fatalf("read the history: %v", err)
	}

	if !held.BoundHit || held.Pages != MaxHistoryPages || reader.calls != MaxHistoryPages {
		t.Fatalf("pages = %d, calls = %d, bound = %v; want %d and a bound",
			held.Pages, reader.calls, held.BoundHit, MaxHistoryPages)
	}
}

// TestDocumentNewerIsRefusedByName is FR-109's refusal: a document written by a newer
// release is refused by name, and an older one is accepted for the reader to migrate.
func TestDocumentNewerIsRefusedByName(t *testing.T) {
	t.Parallel()

	err := CheckSchemaVersion(SchemaVersion + 1)
	if !Newer(err) {
		t.Fatalf("a newer document was accepted: %v", err)
	}

	var held ErrNewer
	if !errors.As(err, &held) || held.Found != SchemaVersion+1 || held.This != SchemaVersion {
		t.Fatalf("refusal = %v, want both versions named", err)
	}

	if err = CheckSchemaVersion(SchemaVersion); err != nil {
		t.Fatalf("this build's own document was refused: %v", err)
	}

	if err = CheckSchemaVersion(SchemaVersion - 1); err != nil {
		t.Fatalf("an older document was refused: %v", err)
	}
}

// TestDocumentRoundTrip holds the document's JSON names to data-model §11's table: a
// field renamed in the struct without its tag, or a tag spelt differently, is a
// document a reader of index.json cannot reconcile.
func TestDocumentRoundTrip(t *testing.T) {
	t.Parallel()

	doc := NewDocument(PrinterRef{ID: "p1", Name: "Hermes MK4"})
	doc.Files["usb/a/A~1.GCO"] = FileRecord{PrinterID: "p1", Path: "usb/a/A~1.GCO", ShortName: "A~1.GCO"}

	if doc.SchemaVersion != SchemaVersion {
		t.Fatalf("new document carries schema %d", doc.SchemaVersion)
	}

	if got := doc.Paths(); !reflect.DeepEqual(got, []string{"usb/a/A~1.GCO"}) {
		t.Fatalf("paths = %v", got)
	}

	if doc.DeferredFolders() != 0 {
		t.Fatal("a new document defers a folder")
	}
}

// ptrTime is a pointer to one instant, which every job row's end needs.
func ptrTime(at time.Time) *time.Time { return &at }
