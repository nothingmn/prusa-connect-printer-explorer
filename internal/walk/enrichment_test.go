package walk

import (
	"testing"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/enrich"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// TestADerivedFieldSurvivesTheFolderRead is the defect the acceptance run recorded: a folder read
// carried `config_state`, `config_keys`, `raw_doc` and `sha256` forward into the file record but not
// the fields a header answers, so a file whose block holds `filament used [g] = 581.15` answered
// `filament_g: null` on its record — and the grid's grams column was empty — while the stored
// document sat on disk with the value.
//
// Two halves, because the two are separate paths: a head read applies its answer to the record
// (`ApplyEnrichment`), and the folder read that follows rebuilds the record from the listing and the
// name (`replace`). The first half is what the second had to stop throwing away.
func TestADerivedFieldSurvivesTheFolderRead(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())

	// The name carries nothing at all: no material, no nozzle, no layer height, no model and no
	// duration — and it never carries grams, which only a header answers.
	held.devices.answer(printerA, "usb", fileAt("usb/a.bgcode", "a.bgcode", 10))

	held.tick(t)
	held.tick(t)

	record, present := held.snapshot(t, printerA).File("usb/a.bgcode")
	if !present {
		t.Fatal("the file is not in the snapshot")
	}

	if record.Material != nil || record.PrinterModel != nil || record.FilamentG != nil {
		t.Fatalf("the fixture's name carries a value, so the test proves nothing: %+v", record)
	}

	model := "MK4IS"
	material := "PETG"
	nozzle := 0.4
	height := 0.2
	grams := 581.15
	seconds := int64(20*3600 + 42*60 + 21)
	sum := "abc123"

	held.ApplyEnrichment(enrich.Applied{
		PrinterID: printerA,
		Path:      record.Path,
		Version:   record.Version,
		State:     index.ConfigHead,
		Keys:      388,
		SHA256:    &sum,
		Derived: enrich.Fields{
			PrinterModel: &model, Material: &material, NozzleMM: &nozzle,
			LayerHeightMM: &height, FilamentGrams: &grams, EstimatedSeconds: &seconds,
		},
	})

	read, present := held.snapshot(t, printerA).File("usb/a.bgcode")
	if !present {
		t.Fatal("the file left the snapshot after its head read")
	}

	carried(t, "after the head read", read)

	// The pass over an unchanged tree: the folder is read again, its row is rebuilt from the listing
	// and the name, and what the head said has to survive that rebuild.
	held.QueueFolder(printerA, "usb")
	held.tick(t)

	merged, present := held.snapshot(t, printerA).File("usb/a.bgcode")
	if !present {
		t.Fatal("the file left the snapshot after its folder was read again")
	}

	carried(t, "after the folder read", merged)
}

// TestTheFolderReadKeepsTheNamesValueOverTheHeaders is FR-86 on the same path: the merge fills the
// blanks and nothing else, so a header that disagrees with the name never replaces what the operator
// reads in the grid.
func TestTheFolderReadKeepsTheNamesValueOverTheHeaders(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb",
		fileAt("usb/tower_0.4n_0.2mm_PLA_MK4IS_1h.gcode", "tower_0.4n_0.2mm_PLA_MK4IS_1h.gcode", 10))

	held.tick(t)
	held.tick(t)

	record, present := held.snapshot(t, printerA).File("usb/tower_0.4n_0.2mm_PLA_MK4IS_1h.gcode")
	if !present {
		t.Fatal("the file is not in the snapshot")
	}

	if record.Material == nil || *record.Material != "PLA" {
		t.Fatalf("the fixture's name does not carry PLA: %+v", record)
	}

	material := "PETG"
	grams := 12.5

	held.ApplyEnrichment(enrich.Applied{
		PrinterID: printerA, Path: record.Path, Version: record.Version,
		State: index.ConfigHead, Keys: 4,
		Derived: enrich.Fields{Material: &material, FilamentGrams: &grams},
	})

	held.QueueFolder(printerA, "usb")
	held.tick(t)

	merged, present := held.snapshot(t, printerA).File("usb/tower_0.4n_0.2mm_PLA_MK4IS_1h.gcode")
	if !present {
		t.Fatal("the file left the snapshot")
	}

	if merged.Material == nil || *merged.Material != "PLA" {
		t.Fatalf("material = %v, want the name's PLA kept over the header's PETG", merged.Material)
	}

	if merged.FilamentG == nil || *merged.FilamentG != grams {
		t.Fatalf("filament = %v, want the header's %v grams beside the name's material", merged.FilamentG, grams)
	}
}

// carried asserts every field the head read answered, and the read state around it, on one record.
func carried(t *testing.T, when string, record *index.FileRecord) {
	t.Helper()

	if record.ConfigState != index.ConfigHead || record.ConfigKeys != 388 {
		t.Fatalf("%s: config = %q/%d, want the head read's own state and 388 keys",
			when, record.ConfigState, record.ConfigKeys)
	}

	if record.RawDoc == nil || *record.RawDoc != index.VersionKey(*record) {
		t.Fatalf("%s: the raw document's name is %v, want the record's version key", when, record.RawDoc)
	}

	if record.PrinterModel == nil || *record.PrinterModel != "MK4IS" {
		t.Fatalf("%s: printer_model = %v, want the header's MK4IS", when, record.PrinterModel)
	}

	if record.Material == nil || *record.Material != "PETG" {
		t.Fatalf("%s: material = %v, want the header's PETG", when, record.Material)
	}

	if record.NozzleMM == nil || *record.NozzleMM != 0.4 {
		t.Fatalf("%s: nozzle = %v, want the header's 0.4", when, record.NozzleMM)
	}

	if record.LayerHeightMM == nil || *record.LayerHeightMM != 0.2 {
		t.Fatalf("%s: layer height = %v, want the header's 0.2", when, record.LayerHeightMM)
	}

	if record.FilamentG == nil || *record.FilamentG != 581.15 {
		t.Fatalf("%s: filament_g = %v, want the header's 581.15 grams", when, record.FilamentG)
	}

	if record.EstimatedSeconds == nil || *record.EstimatedSeconds != 20*3600+42*60+21 {
		t.Fatalf("%s: estimated_seconds = %v, want the header's 20h 42m 21s", when, record.EstimatedSeconds)
	}
}
