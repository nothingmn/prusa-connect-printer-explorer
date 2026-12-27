package main

// The Bridges surface: five slots, tolerant addresses, the prepopulate hint, the per-bridge
// preferences and the caller checks that stand in front of the one that changes them.

import (
	"net/http"
	"testing"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/bridge"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/enrich"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/prusalink"
)

// TestBridgesListsFiveSlotsWithThePrepopulateHint is FR-123: the five slots, the bound one
// carrying its printer, and an empty one carrying a visible printer's unused address.
func TestBridgesListsFiveSlotsWithThePrepopulateHint(t *testing.T) {
	held := newHarness(t)

	answer := decodeInto[bridgesAnswer](t, held.call(http.MethodGet, "/bridges", "", alice, nil))

	if answer.Count != bridge.Slots || len(answer.Slots) != bridge.Slots {
		t.Fatalf("the answer holds %d slots (count %d), want %d", len(answer.Slots), answer.Count, bridge.Slots)
	}

	first := answer.Slots[0]
	if first.State != bridge.StateBound || first.Printer == nil || first.Printer.ID != printerA {
		t.Fatalf("slot 1 = %+v, want it bound to the printer reporting its address", first)
	}

	if first.Host != "10.0.0.114" {
		t.Fatalf("slot 1 host = %q, want the sanitised address", first.Host)
	}

	if !first.PasswordSet {
		t.Fatal("slot 1 reports no password, and the harness set one")
	}

	if answer.Bound != 1 || answer.Configured != 1 {
		t.Fatalf("bound = %d, configured = %d, want one of each", answer.Bound, answer.Configured)
	}

	// The printer no slot holds is what an empty slot is offered.
	for _, slot := range answer.Slots[1:] {
		if slot.State != bridge.StateEmpty {
			t.Fatalf("slot %d = %+v, want the empty state", slot.Slot, slot)
		}

		if slot.SuggestedHost != "10.0.0.115" {
			t.Fatalf("slot %d hint = %q, want the free visible printer's address", slot.Slot, slot.SuggestedHost)
		}
	}
}

// TestBridgesCarriesARefusedAddressAsAValue is FR-125 and AC-20's shape on the new surface: a
// refused address is a state on its slot, named, and the other slots are unaffected.
func TestBridgesCarriesARefusedAddressAsAValue(t *testing.T) {
	held := newHarness(t)

	held.app.bridges = bridge.New(
		bridge.Defaults{HeadRead: true, DailyMB: 500},
		[]bridge.Spec{
			{Number: 1, URL: "https://10.0.0.114", User: "maker", Password: "secret"},
			{Number: 2, URL: "http://10.0.0.115:8080"},
			{Number: 3, URL: "http://10.0.0.116/usb/", User: "maker", Password: "secret"},
		},
		prusalink.Options{},
	)

	answer := decodeInto[bridgesAnswer](t, held.call(http.MethodGet, "/bridges", "", alice, nil))

	if got := answer.Slots[0].State; got != bridge.StateRefused {
		t.Fatalf("slot 1 = %q, want refused: https is refused rather than stripped", got)
	}

	if got := answer.Slots[1].Reason; got == nil || got.Code != prusalink.ReasonPort {
		t.Fatalf("slot 2 = %+v, want the port refusal by name", got)
	}

	// A path is dropped, not refused: the third slot is a working address whose host is
	// 10.0.0.116.
	if got := answer.Slots[2].State; got != bridge.StateUnbound {
		t.Fatalf("slot 3 = %q, want unbound: a path is dropped", got)
	}

	if got := answer.Slots[2].Host; got != "10.0.0.116" {
		t.Fatalf("slot 3 host = %q, want the sanitised form with the path gone", got)
	}
}

// TestBridgesCarriesTheCallersOwnAnswer is ui §8.5's first two rows: the four controls are drawn
// from `can_change`, which is the same `operate_resource` question `POST /bridges` asks. The
// field was answered as a constant `false`, so every operator's screen drew five slots of
// disabled controls for a route that would have accepted the change — a refusal in the safe
// direction is still a screen that says something untrue.
func TestBridgesCarriesTheCallersOwnAnswer(t *testing.T) {
	held := newHarness(t)

	for _, one := range []struct {
		who  string
		want bool
	}{
		{alice, true}, // may change this module
		{bob, false},  // a viewer
		{carol, true},
	} {
		answer := decodeInto[bridgesAnswer](t, held.call(http.MethodGet, "/bridges", "", one.who, nil))

		if answer.CanChange != one.want {
			t.Fatalf("%s: can_change = %v, want %v", one.who, answer.CanChange, one.want)
		}
	}
}

// TestBridgeMutationIsRefusedForAViewer is the change a viewer's screen draws as disabled.
func TestBridgeMutationIsRefusedForAViewer(t *testing.T) {
	held := newHarness(t)

	recorded := held.call(http.MethodPost, "/bridges", "", bob, `{"slot":1,"enabled":false}`)

	if recorded.Code != http.StatusForbidden {
		t.Fatalf("a viewer's change answered %d, want 403", recorded.Code)
	}

	if got, _ := held.app.bridges.Prefs(1); !got.Enabled {
		t.Fatal("a refused change was applied")
	}
}

// TestBridgeMutationRefusesACallerWithoutThatPrinter is the second question: the module-level
// grant is not a grant on somebody's printer (DSG-03). Carol may change this module and may not
// operate printer A, and her change to the bridge bound to it is refused.
func TestBridgeMutationRefusesACallerWithoutThatPrinter(t *testing.T) {
	held := newHarness(t)

	recorded := held.call(http.MethodPost, "/bridges", "", carol, `{"slot":1,"head_read":false}`)

	if recorded.Code != http.StatusForbidden {
		t.Fatalf("a caller without operate on the printer answered %d, want 403", recorded.Code)
	}

	if got, _ := held.app.bridges.Prefs(1); !got.HeadRead {
		t.Fatal("a refused change was applied")
	}
}

// TestBridgePreferencesAreStoredAndAnswered is FR-126 end to end: an operator's four values
// replace the defaults, the store keeps them, and the answer is the same read GET answers.
func TestBridgePreferencesAreStoredAndAnswered(t *testing.T) {
	held := newHarness(t)

	recorded := held.call(http.MethodPost, "/bridges", "", alice,
		`{"slot":1,"enabled":true,"head_read":false,"full_read":true,"daily_mb":40}`)

	if recorded.Code != http.StatusOK {
		t.Fatalf("the change answered %d: %s", recorded.Code, recorded.Body.String())
	}

	answer := decodeInto[bridgesAnswer](t, recorded)

	want := bridge.Prefs{Enabled: true, HeadRead: false, FullRead: true, DailyMB: 40}

	if answer.Slots[0].Prefs != want {
		t.Fatalf("the answer's slot 1 prefs = %+v, want %+v", answer.Slots[0].Prefs, want)
	}

	stored, err := held.store.Bridges()
	if err != nil {
		t.Fatalf("read the bridge document: %v", err)
	}

	if stored[1] != want {
		t.Fatalf("the store holds %+v, want %+v", stored[1], want)
	}

	// And a later read answers the stored values, which is what a restart does.
	held.app.bridges.Restore(stored, enrich.ClampDailyMB)

	if got, _ := held.app.bridgePrefs(printerA); got.FullRead != true || got.HeadRead != false || got.DailyMB != 40 {
		t.Fatalf("the restored preferences for the printer = %+v", got)
	}
}

// TestAnEmptySlotCannotBeSwitchedOnThroughTheRoute holds the one refusal the route makes: there
// is nothing to read on a slot with no address, and the reason is named.
func TestAnEmptySlotCannotBeSwitchedOnThroughTheRoute(t *testing.T) {
	held := newHarness(t)

	recorded := held.call(http.MethodPost, "/bridges", "", alice, `{"slot":3,"enabled":true}`)

	if recorded.Code != http.StatusBadRequest {
		t.Fatalf("switching on an empty slot answered %d, want 400", recorded.Code)
	}

	if got, _ := held.app.bridges.Prefs(3); got.Enabled {
		t.Fatal("an empty slot was switched on")
	}
}

// TestTheBridgeBudgetIsClamped is FR-126's bound: a budget outside 1 to 10240 becomes the
// nearest bound, and the answer states the value that was used.
func TestTheBridgeBudgetIsClamped(t *testing.T) {
	held := newHarness(t)

	answer := decodeInto[bridgesAnswer](t, held.call(http.MethodPost, "/bridges", "", alice,
		`{"slot":1,"enabled":true,"head_read":true,"full_read":false,"daily_mb":999999}`))

	if got := answer.Slots[0].Prefs.DailyMB; got != enrich.MaxDailyMB {
		t.Fatalf("the budget answered %d, want the ceiling %d", got, enrich.MaxDailyMB)
	}
}

// TestFileAnswerCarriesTheHeadReadsFields is the criterion the live defect blocked: after a head
// read, the details answer states the model, the material, the nozzle, the layer height, the
// filament used and the estimated time — and a name-derived value is not replaced (FR-86).
func TestFileAnswerCarriesTheHeadReadsFields(t *testing.T) {
	held := newHarness(t)

	// A file whose name carries nothing: no material, no model, no nozzle, no layer height, no
	// estimate. This is the file a head read exists for, and the page must state what the read
	// found rather than six blanks.
	held.seed(printerA, []testFile{
		{"usb/rich/fence/FENCEP~1.GCO", "fence-post.gcode", 1024, testModified()},
	}, nil)

	record, present := held.app.publisher.Get(printerA)
	if !present {
		t.Fatal("printer A has no snapshot")
	}

	file, ok := record.File("usb/rich/fence/FENCEP~1.GCO")
	if !ok {
		t.Fatal("the seeded file is not in the index")
	}

	if file.Material != nil || file.PrinterModel != nil {
		t.Fatalf("the fixture's name carries a value: %+v", file)
	}

	model := "MK4IS"
	material := "PETG"
	nozzle := 0.4
	height := 0.2
	grams := 3.12
	seconds := int64(8*3600 + 44*60 + 12)

	held.app.walk.ApplyEnrichment(enrich.Applied{
		PrinterID: printerA,
		Path:      file.Path,
		Version:   file.Version,
		State:     index.ConfigHead,
		Keys:      18,
		Derived: enrich.Fields{
			PrinterModel: &model, Material: &material, NozzleMM: &nozzle,
			LayerHeightMM: &height, FilamentGrams: &grams, EstimatedSeconds: &seconds,
		},
	})

	answer := decodeInto[fileAnswer](t, held.call(http.MethodGet, "/file",
		"printer="+printerA+"&path="+file.Path, alice, nil))

	if answer.File.PrinterModel == nil || *answer.File.PrinterModel != "MK4IS" {
		t.Fatalf("printer_model = %v, want the head read's model", answer.File.PrinterModel)
	}

	if answer.File.NozzleMM == nil || *answer.File.NozzleMM != 0.4 {
		t.Fatalf("nozzle = %v, want the head read's nozzle", answer.File.NozzleMM)
	}

	if answer.File.LayerHeightMM == nil || *answer.File.LayerHeightMM != 0.2 {
		t.Fatalf("layer height = %v, want the head read's height", answer.File.LayerHeightMM)
	}

	if answer.File.FilamentG == nil || *answer.File.FilamentG != 3.12 {
		t.Fatalf("filament = %v, want the head read's grams", answer.File.FilamentG)
	}

	if answer.File.EstimatedSeconds == nil || *answer.File.EstimatedSeconds != seconds {
		t.Fatalf("estimate = %v, want the head read's 8h 44m 12s", answer.File.EstimatedSeconds)
	}

	// The header's material fills the gap the name left, which is the same rule in the other
	// direction.
	if answer.File.Material == nil || *answer.File.Material != "PETG" {
		t.Fatalf("material = %v, want the head read's PETG", answer.File.Material)
	}
}

// TestANameDerivedValueIsNeverReplaced is FR-86's precedence on the same path: the name is what
// the operator reads in the grid, so a header that disagrees with it fills nothing.
func TestANameDerivedValueIsNeverReplaced(t *testing.T) {
	held := newHarness(t)

	record, present := held.app.publisher.Get(printerA)
	if !present {
		t.Fatal("printer A has no snapshot")
	}

	file, ok := record.File("usb/rich/fence/FENCEP~1.GCO")
	if !ok || file.Material == nil || *file.Material != "PLA" {
		t.Fatalf("the fixture's name does not carry PLA: %+v", file)
	}

	material := "PETG"

	held.app.walk.ApplyEnrichment(enrich.Applied{
		PrinterID: printerA, Path: file.Path, Version: file.Version,
		State: index.ConfigHead, Keys: 4,
		Derived: enrich.Fields{Material: &material},
	})

	answer := decodeInto[fileAnswer](t, held.call(http.MethodGet, "/file",
		"printer="+printerA+"&path="+file.Path, alice, nil))

	if answer.File.Material == nil || *answer.File.Material != "PLA" {
		t.Fatalf("material = %v, want the name's PLA kept over the header's PETG", answer.File.Material)
	}
}

// TestFilesAndStatusCarryTheGeneration is PMC-06's surface: the grid's index block and /status
// both state which generation is live, when its full pass completed and whether a rebuild is
// staged.
func TestFilesAndStatusCarryTheGeneration(t *testing.T) {
	held := newHarness(t)

	files := decodeInto[filesAnswer](t, held.call(http.MethodGet, "/files", "", alice, nil))

	if files.Index.Generation != 1 {
		t.Fatalf("the grid's generation is %d, want the first generation", files.Index.Generation)
	}

	if files.Index.RebuildStaged {
		t.Fatal("the grid says a rebuild is staged, and none was started")
	}

	status := decodeInto[statusAnswer](t, held.call(http.MethodGet, "/status", "", alice, nil))

	for _, row := range status.Printers {
		if row.Generation != 1 {
			t.Errorf("printer %s reports generation %d, want 1", row.ID, row.Generation)
		}
	}
}

// TestPrinterRowCarriesItsGeneration is the same figure on the printer list, which is where the
// landing page's left pane reads it.
func TestPrinterRowCarriesItsGeneration(t *testing.T) {
	held := newHarness(t)

	list := decodeInto[printerList](t, held.call(http.MethodGet, "/printers", "", alice, nil))

	for _, row := range list.Printers {
		if row.Index.Generation != 1 {
			t.Fatalf("printer %s reports generation %d, want 1", row.ID, row.Index.Generation)
		}
	}
}
