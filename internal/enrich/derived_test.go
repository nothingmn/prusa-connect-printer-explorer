package enrich

// The tests for what a read puts on the record, and for the two questions the rest of the
// module asks the worker: is this printer's deep tier allowed to run yet, and has a rebuilt
// generation had the reads it waits for.

import (
	"context"
	"testing"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/gcode"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// measuredDocument is one raw document carrying the key set the measured files carry
// (data-model §7.1): what a real head read yields.
func measuredDocument() gcode.RawDocument {
	doc := gcode.NewRawDocument(printerA, "usb/part.bgcode", "v1")
	doc.Source = gcode.SourceHead

	doc.Config["printer_model"] = "MK4IS"
	doc.Config["filament_type"] = "PETG"
	doc.Config["nozzle_diameter"] = "0.4"
	doc.Config["layer_height"] = "0.2"
	doc.Config["filament used [g]"] = "3.12"
	doc.Config["estimated printing time (normal mode)"] = "8h 44m 12s"

	return doc
}

// TestDerivedFieldsComeFromOneHeadRead is the mapping the details page depends on: the six
// fields the record carries are read out of the document's own keys.
func TestDerivedFieldsComeFromOneHeadRead(t *testing.T) {
	t.Parallel()

	held := derivedFrom(measuredDocument())

	if held.PrinterModel == nil || *held.PrinterModel != "MK4IS" {
		t.Fatalf("printer_model = %v", held.PrinterModel)
	}

	if held.Material == nil || *held.Material != "PETG" {
		t.Fatalf("material = %v", held.Material)
	}

	if held.NozzleMM == nil || *held.NozzleMM != 0.4 {
		t.Fatalf("nozzle = %v", held.NozzleMM)
	}

	if held.LayerHeightMM == nil || *held.LayerHeightMM != 0.2 {
		t.Fatalf("layer height = %v", held.LayerHeightMM)
	}

	if held.FilamentGrams == nil || *held.FilamentGrams != 3.12 {
		t.Fatalf("filament = %v", held.FilamentGrams)
	}

	want := int64(8*3600 + 44*60 + 12)

	if held.EstimatedSeconds == nil || *held.EstimatedSeconds != want {
		t.Fatalf("estimate = %v, want %d seconds", held.EstimatedSeconds, want)
	}
}

// TestDerivedFieldsTakeTheFirstExtruder holds the multi-material shape: a `;`-separated list is
// a list, and the record's single field takes its first part while the list stays in the
// document.
func TestDerivedFieldsTakeTheFirstExtruder(t *testing.T) {
	t.Parallel()

	doc := gcode.NewRawDocument(printerA, "usb/part.bgcode", "v1")
	doc.Config["filament_type"] = "PLA;PETG"
	doc.Config["nozzle_diameter"] = "0.4;0.6"

	held := derivedFrom(doc)

	if held.Material == nil || *held.Material != "PLA" {
		t.Fatalf("material = %v, want the first extruder's", held.Material)
	}

	if held.NozzleMM == nil || *held.NozzleMM != 0.4 {
		t.Fatalf("nozzle = %v, want the first extruder's", held.NozzleMM)
	}
}

// TestDerivedFieldsKeepUnknownKeysOut is FR-79's other half: a key this build does not know is
// not guessed into a field, and it stays in the document.
func TestDerivedFieldsKeepUnknownKeysOut(t *testing.T) {
	t.Parallel()

	doc := gcode.NewRawDocument(printerA, "usb/part.bgcode", "v1")
	doc.Config["some_future_setting"] = "42"

	held := derivedFrom(doc)

	if held.PrinterModel != nil || held.Material != nil || held.EstimatedSeconds != nil {
		t.Fatalf("an unknown key produced a field: %+v", held)
	}
}

// TestALightPassUnlocksTheDeepTier is PMC-05: with the gate supplied, no read happens until the
// printer's light pass has completed, and the read happens as soon as it has.
func TestALightPassUnlocksTheDeepTier(t *testing.T) {
	printer := newPrinter(t)
	store := newMemory(t)
	snapshot := newSnapshots(bgcode(512))

	lightDone := false

	held := New(printer.client(t), store, snapshot, Options{
		Logf:      func(string, ...any) {},
		HeadRead:  true,
		DailyMB:   500,
		LightDone: func(string) bool { return lightDone },
	})
	held.Bind(map[string]string{printerA: "10.0.0.114"})

	if held.Tick(context.Background()) {
		t.Fatal("a deep read ran before the light pass completed")
	}

	if got := printer.reads("/usb/part.bgcode"); got != 0 {
		t.Fatalf("%d reads reached the printer before the light pass completed", got)
	}

	lightDone = true

	if !held.Tick(context.Background()) {
		t.Fatal("the deep tier did not start once the light pass had completed")
	}
}

// TestCompleteWaitsOnlyForTheHeadReads is PMC-07's third condition: a rebuilt generation waits on
// every eligible `.bgcode` version's head read, and never on the opportunistic whole-file read.
func TestCompleteWaitsOnlyForTheHeadReads(t *testing.T) {
	printer := newPrinter(t)
	store := newMemory(t)
	snapshot := newSnapshots(bgcode(512), gcodeFile(4096))

	held := New(printer.client(t), store, snapshot, Options{
		Logf:     func(string, ...any) {},
		HeadRead: true,
		FullRead: true,
		DailyMB:  500,
	})
	held.Bind(map[string]string{printerA: "10.0.0.114"})

	bgcodeVersion := index.VersionKey(bgcode(512))
	gcodeVersion := index.VersionKey(gcodeFile(4096))

	versions := []string{bgcodeVersion, gcodeVersion}

	if held.Complete(printerA, versions) {
		t.Fatal("a generation whose head reads have not run is reported complete")
	}

	// One head read, and the generation is complete: the whole-file read is not waited on.
	if !held.Tick(context.Background()) {
		t.Fatal("the head read did not run")
	}

	if !held.Complete(printerA, versions) {
		t.Fatal("a generation whose head reads have all landed is not reported complete")
	}
}

// TestASkippedVersionCountsAsRead holds the other lawful answer: a file larger than a whole day's
// budget is never read, and a generation must not wait for ever on it (FR-83).
func TestASkippedVersionCountsAsRead(t *testing.T) {
	printer := newPrinter(t)
	store := newMemory(t)
	snapshot := newSnapshots(bgcode(512))

	held := New(printer.client(t), store, snapshot, Options{
		Logf:     func(string, ...any) {},
		HeadRead: true,
		DailyMB:  500,
	})
	held.Bind(map[string]string{printerA: "10.0.0.114"})

	doc := index.NewEnrichDocument()
	doc.Skipped[index.VersionKey(bgcode(512))] = "this file is larger than the deep read's whole daily budget"

	if err := store.WriteEnrich(printerA, doc); err != nil {
		t.Fatalf("write the enrichment document: %v", err)
	}

	if !held.Complete(printerA, []string{index.VersionKey(bgcode(512))}) {
		t.Fatal("a version no read will ever touch holds a generation open")
	}
}

// TestPerBridgePreferencesDecideTheReads is FR-126 at the read site: the same file wants a read
// or wants none depending on the bridge's own switches, and the whole-file read is only ever
// wanted when that bridge turned it on.
func TestPerBridgePreferencesDecideTheReads(t *testing.T) {
	t.Parallel()

	cases := []struct {
		prefs  Prefs
		file   index.FileRecord
		kind   string
		wanted bool
	}{
		{Prefs{DailyMB: 500}, bgcode(512), "", false},
		{Prefs{HeadRead: true, DailyMB: 500}, bgcode(512), index.KindHead, true},
		{Prefs{DailyMB: 500}, gcodeFile(4096), "", false},
		{Prefs{FullRead: true, DailyMB: 500}, gcodeFile(4096), index.KindFull, true},
		{Prefs{HeadRead: false, FullRead: false}, gcodeFile(4096), "", false},
	}

	for _, held := range cases {
		kind, wanted := kindOf(held.file, held.prefs)

		if wanted != held.wanted || kind != held.kind {
			t.Errorf("kindOf(%s, %+v) = %q (wanted %t), want %q (%t)",
				held.file.Extension, held.prefs, kind, wanted, held.kind, held.wanted)
		}
	}
}
