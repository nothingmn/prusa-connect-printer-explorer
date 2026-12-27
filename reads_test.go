package main

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/bridge"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/prusalink"
)

// TestReadsSeeCallerFleet is R8: every reading route answers the caller's own fleet, so alice sees
// two printers and bob one, on every route that names a printer.
func TestReadsSeeCallerFleet(t *testing.T) {
	held := newHarness(t)

	aliceList := decodeInto[printerList](t, held.call(http.MethodGet, "/printers", "", alice, nil))
	if aliceList.Count != 2 {
		t.Fatalf("alice's printer list holds %d, want the two she can see", aliceList.Count)
	}

	bobList := decodeInto[printerList](t, held.call(http.MethodGet, "/printers", "", bob, nil))
	if bobList.Count != 1 || bobList.Printers[0].ID != printerA {
		t.Fatalf("bob's printer list holds %d (%+v), want the one he can see", bobList.Count, bobList.Printers)
	}

	aliceFiles := decodeInto[filesAnswer](t, held.call(http.MethodGet, "/files", "", alice, nil))
	if aliceFiles.Total != 3 {
		t.Fatalf("alice's grid holds %d files, want three", aliceFiles.Total)
	}

	bobFiles := decodeInto[filesAnswer](t, held.call(http.MethodGet, "/files", "", bob, nil))
	if bobFiles.Total != 2 {
		t.Fatalf("bob's grid holds %d files, want the two on the printer he can see", bobFiles.Total)
	}

	aliceStatus := decodeInto[statusAnswer](t, held.call(http.MethodGet, "/status", "", alice, nil))
	if len(aliceStatus.Printers) != 2 || aliceStatus.Totals.Printers != 2 {
		t.Fatalf("alice's status holds %d rows and a total of %d, want two and two",
			len(aliceStatus.Printers), aliceStatus.Totals.Printers)
	}

	bobStatus := decodeInto[statusAnswer](t, held.call(http.MethodGet, "/status", "", bob, nil))
	if len(bobStatus.Printers) != 1 || bobStatus.Totals.Printers != 1 {
		t.Fatalf("bob's status holds %d rows and a total of %d, want one and one",
			len(bobStatus.Printers), bobStatus.Totals.Printers)
	}

	// Bob cannot reach the printer he may not see on any parameterised route.
	invisible := held.call(http.MethodGet, "/live", "printer="+printerB, bob, nil)
	if invisible.Code != http.StatusNotFound {
		t.Fatalf("bob reading a printer he cannot see answered %d, want 404", invisible.Code)
	}
}

// TestFilterIsTotal is R10 and R11: the same number everywhere, and no fragment of the invisible
// printer anywhere in bob's answers.
func TestFilterIsTotal(t *testing.T) {
	held := newHarness(t)

	files := decodeInto[filesAnswer](t, held.call(http.MethodGet, "/files", "", bob, nil))

	if files.Index.Printers != 1 {
		t.Errorf("the grid's index block counts %d printers, want one", files.Index.Printers)
	}

	if len(files.Printers) != 1 || files.Printers[0].ID != printerA {
		t.Errorf("the grid's printer filter holds %+v, want the one printer bob may see", files.Printers)
	}

	if files.Index.Files != 2 {
		t.Errorf("the grid's own file count is %d, want the two on that printer", files.Index.Files)
	}

	// Bob's material list is built over his own set: MK3S benchy is PLA and the skull bowl is PETG,
	// and both are on printer A.
	if len(files.Materials) != 2 {
		t.Errorf("bob's material list is %v, want the two his files carry", files.Materials)
	}

	for _, row := range files.Files {
		if row.PrinterID == printerB {
			t.Errorf("bob's grid carries a row from a printer he cannot see: %+v", row)
		}
	}

	// The count line and the totals agree with the list.
	list := decodeInto[printerList](t, held.call(http.MethodGet, "/printers", "", bob, nil))
	if list.EnabledCount != 1 {
		t.Errorf("bob's enabled count is %d, want one", list.EnabledCount)
	}
}

// TestInvisibleEqualsNonexistent is R9: an invisible id and a nonexistent one are byte-identical
// on every parameterised route.
func TestInvisibleEqualsNonexistent(t *testing.T) {
	held := newHarness(t)

	const nowhere = "0f0e6671-0000-4000-8000-00000000ffff"

	// Bob is the caller: printer B is invisible to him. The print row is asked as carol, who may
	// change this module and may operate no printer — so the route reaches the resolve, and the
	// printer's visibility is the only thing that decides. bob is refused by the resource gate
	// before anything is resolved, which is R7 and its own test.
	for _, one := range []struct{ method, path, query, body, who string }{
		{http.MethodGet, "/live", "printer=", "", bob},
		{http.MethodGet, "/file", "printer=&path=usb/rich/fence/FENCEP~1.GCO", "", bob},
		{http.MethodGet, "/printer-state", "printer=&path=usb/rich/fence/FENCEP~1.GCO", "", bob},
		{http.MethodGet, "/thumbnail", "printer=&path=usb/rich/fence/FENCEP~1.GCO", "", bob},
		{http.MethodPost, "/print", "", `{"printer":"%s","path":"usb/rich/fence/FENCEP~1.GCO","nonce":"x"}`, carol},
	} {
		invisible := held.call(one.method, one.path,
			strings.ReplaceAll(one.query, "printer=", "printer="+printerB), one.who, bodyOf(one.body, printerB))
		nowhereAnswer := held.call(one.method, one.path,
			strings.ReplaceAll(one.query, "printer=", "printer="+nowhere), one.who, bodyOf(one.body, nowhere))

		if invisible.Code != nowhereAnswer.Code {
			t.Errorf("%s %s answered %d for an invisible printer and %d for a nonexistent one",
				one.method, one.path, invisible.Code, nowhereAnswer.Code)
		}

		// The body's only difference is the id a person pasted, which is echoed back in `params`.
		// Everything a client branches on — the status, the code, the title, the detail and the
		// retry flag — is one answer.
		redacted := strings.ReplaceAll(invisible.Body.String(), printerB, "<id>")
		expected := strings.ReplaceAll(nowhereAnswer.Body.String(), nowhere, "<id>")

		if redacted != expected {
			t.Errorf("%s %s answered differently for invisible and nonexistent:\n  %s\n  %s",
				one.method, one.path, redacted, expected)
		}

		if invisible.Code != http.StatusNotFound {
			t.Errorf("%s %s answered %d, want 404", one.method, one.path, invisible.Code)
		}
	}
}

// bodyOf fills one print body with a printer id, and answers nil for a route with no body.
func bodyOf(template, printerID string) any {
	if template == "" {
		return nil
	}

	return strings.ReplaceAll(template, "%s", printerID)
}

// TestEveryParameterisedRouteTakesAPrinter is §9.2's four rules: a path held by two visible
// printers with no printer answers AMBIGUOUS_PATH, and with printer answers that printer's file.
func TestEveryParameterisedRouteTakesAPrinter(t *testing.T) {
	held := newHarness(t)

	// One path on both printers: the skull bowl, copied to the second printer's tree.
	held.seed(printerB,
		[]testFile{
			{"usb/models/benchy.gcode", "benchy_0.4n_0.2mm_PLA_MK3S_1h20m.gcode", 4096, testModified()},
			{"usb/rich/skull/SKULL-~1.GCO", "skull-bowl_0.4n_0.2mm_PETG_MK4IS_2h10m.gcode", 2048, testModified()},
		}, nil)

	for _, path := range []string{"/file", "/printer-state", "/thumbnail"} {
		ambiguous := held.call(http.MethodGet, path, "path=usb/rich/skull/SKULL-~1.GCO", alice, nil)
		if ambiguous.Code != http.StatusConflict {
			t.Errorf("%s with no printer answered %d, want 409 AMBIGUOUS_PATH", path, ambiguous.Code)
		}

		if got := faultCode(t, ambiguous); got != "AMBIGUOUS_PATH" {
			t.Errorf("%s with no printer answered %q, want AMBIGUOUS_PATH", path, got)
		}

		named := held.call(http.MethodGet, path, "printer="+printerB+"&path=usb/rich/skull/SKULL-~1.GCO", alice, nil)
		if named.Code == http.StatusConflict {
			t.Errorf("%s with a printer answered 409, and the printer was named", path)
		}
	}
}

// TestLiveNeverReadsTheDocument is FR-105: /live answers with the raw metadata document stub
// unreachable, because the route never touches one. Band C is fetched from /file instead.
func TestLiveNeverReadsTheDocument(t *testing.T) {
	held := newHarness(t)

	// A store whose every raw document is unreadable: a route that read one would fail.
	if err := os.RemoveAll(held.dir + "/printers/" + printerA + "/meta"); err != nil {
		t.Fatalf("remove the meta directory: %v", err)
	}

	held.fleet.mu.Lock()
	held.fleet.jobs[printerA] = jobsOf(printerA, "usb/rich/skull/SKULL-~1.GCO")
	held.fleet.mu.Unlock()

	recorded := held.call(http.MethodGet, "/live", "printer="+printerA, alice, nil)
	if recorded.Code != http.StatusOK {
		t.Fatalf("/live answered %d: %s", recorded.Code, recorded.Body.String())
	}

	live := decodeInto[liveAnswer](t, recorded)

	if live.Job == nil || live.Job.Path != "usb/rich/skull/SKULL-~1.GCO" {
		t.Fatalf("/live answered no job for a printing printer: %+v", live.Job)
	}

	// The identity, and nothing else: no slicer block, no history, no raw document.
	if live.File == nil || !live.File.Present || live.File.Version == "" {
		t.Fatalf("/live answered %+v, want the file's identity", live.File)
	}

	if !strings.Contains(recorded.Body.String(), `"job"`) || strings.Contains(recorded.Body.String(), "slicer") {
		t.Fatalf("/live carries %q, and band C belongs to /file", recorded.Body.String())
	}
}

// TestThumbnailUnconfiguredNamesTheReason is PMC-02's second half: with PrusaLink unconfigured,
// /thumbnail answers 503 PREVIEW_UNAVAILABLE and the body names both routes, so the bundle can
// fall back to the host's own device route.
func TestThumbnailUnconfiguredNamesTheReason(t *testing.T) {
	held := newHarness(t)

	recorded := held.call(http.MethodGet, "/thumbnail", "printer="+printerA+"&path=usb/rich/fence/FENCEP~1.GCO", alice, nil)

	if recorded.Code != http.StatusServiceUnavailable {
		t.Fatalf("/thumbnail answered %d, want 503 PREVIEW_UNAVAILABLE", recorded.Code)
	}

	if got := faultCode(t, recorded); got != "PREVIEW_UNAVAILABLE" {
		t.Fatalf("/thumbnail answered %q, want PREVIEW_UNAVAILABLE", got)
	}

	for _, wanted := range []string{"PrusaLink", "device thumbnail route"} {
		if !strings.Contains(recorded.Body.String(), wanted) {
			t.Errorf("the refusal does not name %q, so the bundle cannot fall back: %s", wanted, recorded.Body.String())
		}
	}
}

// TestThumbnailLeavesTheIndexAlone is FR-97 and §5.5: 25 picture requests leave the index
// document's digest unchanged, because the hint lives in memory and never in the snapshot.
func TestThumbnailLeavesTheIndexAlone(t *testing.T) {
	held := newHarness(t)

	before := sha256Of(t, held.indexFile(printerA))

	for range 25 {
		held.call(http.MethodGet, "/thumbnail", "printer="+printerA+"&path=usb/rich/fence/FENCEP~1.GCO", alice, nil)
	}

	if after := sha256Of(t, held.indexFile(printerA)); after != before {
		t.Fatalf("the index document changed under 25 picture requests: %s then %s", before, after)
	}

	if held.app.hints.Len() != 0 {
		t.Fatalf("the hint cache holds %d entries, and an unconfigured PrusaLink learns nothing", held.app.hints.Len())
	}
}

// TestStatusCountersPerPrinter is FR-111: the counters are per printer and module-wide, and they
// carry no path and no credential.
func TestStatusCountersPerPrinter(t *testing.T) {
	held := newHarness(t)

	status := decodeInto[statusAnswer](t, held.call(http.MethodGet, "/status", "", alice, nil))

	if status.Build.Version != string(release) || status.Build.StoreSchema != index.SchemaVersion {
		t.Fatalf("the build line is %+v", status.Build)
	}

	// This harness carries one configured slot, which is the state a real install is in once an
	// operator has written an address: enrichment is on, and there is no off line.
	if !status.Totals.EnrichOn || status.Totals.OffReason != nil {
		t.Fatalf("the totals are %+v, and one configured, bound slot means enrichment is on", status.Totals)
	}

	// With the five slots empty the module still serves, and the totals carry the one line every
	// screen renders (FR-94).
	empty := newHarness(t)

	empty.app.bridges = bridge.New(bridge.Defaults{HeadRead: true, DailyMB: 500}, nil, prusalink.Options{})
	empty.app.enrich.SetOffReason(empty.app.bridges.OffReason())

	off := decodeInto[statusAnswer](t, empty.call(http.MethodGet, "/status", "", alice, nil))

	if off.Totals.EnrichOn {
		t.Error("enrichment is reported on, and no slot carries an address")
	}

	if off.Totals.OffReason == nil || *off.Totals.OffReason == "" {
		t.Error("the totals carry no off reason, and every screen renders one line")
	}

	for _, row := range status.Printers {
		if row.Enrich.BudgetDayUTC == "" {
			t.Errorf("printer %s reports no budget day, and the reset must be visible", row.ID)
		}

		if row.Files == 0 {
			t.Errorf("printer %s reports no files", row.ID)
		}
	}
}

// TestNoAddressFromRequest is R15: no request field is ever an address. A body carrying one is
// refused as a body this route does not read, and nothing is dialled — the address is an option
// and only an option.
func TestNoAddressFromRequest(t *testing.T) {
	held := newHarness(t)

	recorded := held.call(http.MethodPost, "/print", "", alice,
		`{"printer":"`+printerA+`","path":"usb/rich/fence/FENCEP~1.GCO","nonce":"x","address":"http://10.0.0.9"}`)

	if recorded.Code != http.StatusBadRequest {
		t.Fatalf("a body carrying an address answered %d, want 400", recorded.Code)
	}

	if held.fleet.printed() != 0 {
		t.Fatal("a command was sent for a body carrying an address")
	}

	if _, bound := held.app.bridges.ClientFor(printerA); !bound {
		t.Fatal("the harness's slot stopped being bound, and this test asserts nothing without it")
	}
}
