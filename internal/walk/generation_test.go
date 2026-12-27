package walk

// The generation tests: a rebuild built beside the live index, swapped in whole, and the
// three conditions the swap waits on (PMC-06, PMC-07).

import (
	"context"
	"testing"

	"github.com/prusa3d/prusa-connect/sdk/deviceapi"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/fleet"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// buildUntil drives the loop until the condition holds, and fails after a bounded number of
// turns rather than hanging on a scheduler that never gets there.
func buildUntil(t *testing.T, held *scheduler, what string, condition func() bool) {
	t.Helper()

	for at := 0; at < 30; at++ {
		if condition() {
			return
		}

		held.tick(t)
	}

	if !condition() {
		t.Fatalf("the walk never reached %s", what)
	}
}

// firstPass runs one complete light pass over the mounted tree.
func firstPass(t *testing.T, held *scheduler) {
	t.Helper()

	buildUntil(t, held, "the end of its first pass", func() bool {
		return held.snapshot(t, printerA).Walk.State == index.WalkIdle &&
			!held.snapshot(t, printerA).CompletedAt.IsZero()
	})
}

// TestARebuildIsANewGenerationAndTheLiveOneKeepsServing is PMC-06's first property: the
// rebuild does not touch the index a request is answered from, and the swap replaces it whole.
func TestARebuildIsANewGenerationAndTheLiveOneKeepsServing(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.gcode", "a.gcode", 10))

	firstPass(t, held)

	if got := held.GenerationOf(printerA).Generation; got != 1 {
		t.Fatalf("the first pass lives in generation %d, want 1", got)
	}

	// The tree changes and the operator asks for a rebuild.
	held.devices.answer(printerA, "usb",
		fileAt("usb/a.gcode", "a.gcode", 10),
		fileAt("usb/b.gcode", "b.gcode", 20),
	)

	if !held.Queue(printerA) {
		t.Fatal("the rebuild was not queued")
	}

	if report, building := held.StagedOf(printerA); !building || report.Generation != 2 {
		t.Fatalf("the rebuild is %+v (building %t), want generation 2", report, building)
	}

	// The live index still answers the tree it walked, one file.
	if got := len(held.snapshot(t, printerA).Files); got != 1 {
		t.Fatalf("the live index answered %d files while a rebuild ran, want 1", got)
	}

	buildUntil(t, held, "the swap", func() bool {
		return !held.GenerationOf(printerA).Staged
	})

	if got := len(held.snapshot(t, printerA).Files); got != 2 {
		t.Fatalf("after the swap the index holds %d files, want 2", got)
	}

	generation := held.GenerationOf(printerA)

	if generation.Generation != 2 {
		t.Fatalf("the live generation is %d, want 2", generation.Generation)
	}

	if generation.FullPassAt.IsZero() {
		t.Fatal("the swap recorded no full pass time")
	}

	// The generation it replaced is kept, and it is the one with the older tree in it.
	previous, err := held.store.ReadAt(printerA, 1)
	if err != nil {
		t.Fatalf("the previous generation was not kept: %v", err)
	}

	if _, present := previous.Files["usb/b.gcode"]; present {
		t.Fatal("the previous generation was edited by the rebuild")
	}
}

// TestARebuildWaitsForItsDeepReads is PMC-07's third condition: the swap waits until every
// eligible file version has had the read it asks for, and the rebuild keeps filling until then.
func TestARebuildWaitsForItsDeepReads(t *testing.T) {
	deep := false

	held := newSchedulerWith(t, Options{
		DeepDone: func(string, []string) bool { return deep },
	}, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/part.bgcode", "part.bgcode", 10))

	firstPass(t, held)

	if !held.Queue(printerA) {
		t.Fatal("the rebuild was not queued")
	}

	buildUntil(t, held, "the end of the rebuild's walk", func() bool {
		report, building := held.StagedOf(printerA)

		return building && report.LightComplete && report.HistoryDone
	})

	// Ten more turns with the deep reads unanswered: the generation must not be swapped in.
	for at := 0; at < 10; at++ {
		held.tick(t)
	}

	if generation := held.GenerationOf(printerA); generation.Generation != 1 || !generation.Staged {
		t.Fatalf("the generation was swapped before its head reads: %+v", generation)
	}

	deep = true

	buildUntil(t, held, "the swap after the head reads", func() bool {
		return !held.GenerationOf(printerA).Staged
	})

	if got := held.GenerationOf(printerA).Generation; got != 2 {
		t.Fatalf("the live generation is %d, want 2", got)
	}
}

// TestAnAnnouncementDuringARebuildReachesBothGenerations is the carry-over rule: the live
// generation takes the update while the build runs, and the staged generation takes the same
// version's read state — so a print's own changes are not lost by the swap.
func TestAnAnnouncementDuringARebuildReachesBothGenerations(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.gcode", "a.gcode", 10))

	firstPass(t, held)

	// The live generation has read this file's settings.
	held.mu.Lock()
	record := held.printers[printerA].doc.Files["usb/a.gcode"]
	record.ConfigState = index.ConfigHead
	record.ConfigKeys = 12
	held.printers[printerA].doc.Files["usb/a.gcode"] = record
	held.mu.Unlock()

	if !held.Queue(printerA) {
		t.Fatal("the rebuild was not queued")
	}

	// A folder the build has not read yet is announced with a new file in it.
	held.devices.answer(printerA, "usb",
		fileAt("usb/a.gcode", "a.gcode", 10),
		fileAt("usb/fresh.gcode", "fresh.gcode", 30),
	)

	held.QueueFolder(printerA, "usb")

	buildUntil(t, held, "the swap", func() bool {
		return !held.GenerationOf(printerA).Staged
	})

	// The live index took the announcement before the swap, and the generation built from it
	// carries both files.
	if got := len(held.snapshot(t, printerA).Files); got != 2 {
		t.Fatalf("after the swap the index holds %d files, want 2", got)
	}

	swapped, err := held.store.ReadAt(printerA, 2)
	if err != nil {
		t.Fatalf("read the swapped generation: %v", err)
	}

	carried, present := swapped.Files["usb/a.gcode"]

	if !present {
		t.Fatal("the swapped generation lost the file the live one held")
	}

	if carried.ConfigState != index.ConfigHead || carried.ConfigKeys != 12 {
		t.Fatalf("the swap lost the read state of an unchanged version: %+v", carried)
	}
}

// TestLightCompleteUnlocksTheDeepTier is PMC-05: a printer's deep reads start once its light
// pass has completed, and not before.
func TestLightCompleteUnlocksTheDeepTier(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.gcode", "a.gcode", 10))

	if held.LightComplete(printerA) {
		t.Fatal("a printer whose first pass has not run reports its light tier complete")
	}

	firstPass(t, held)

	if !held.LightComplete(printerA) {
		t.Fatal("a completed pass did not unlock the deep tier")
	}
}

// TestTheDailySweepDoesNotHoldTheIndexOpen is the defect's own shape, one level up: the host
// announces every folder of a rebuild's own walk, and the rebuild still finishes.
func TestTheDailySweepDoesNotHoldTheIndexOpen(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())

	held.devices.answer(printerA, "usb",
		fileAt("usb/TOP.GCO", "TOP.GCO", 10),
		deviceapi.File{Path: "usb/rich", Name: "RICH", DisplayName: "rich", Folder: true},
	)
	held.devices.answer(printerA, "usb/rich", fileAt("usb/rich/FENCE.GCO", "FENCE.GCO", 20))

	firstPass(t, held)

	if !held.Queue(printerA) {
		t.Fatal("the rebuild was not queued")
	}

	// Every turn announces the two folders the walk has been reading, which is exactly what
	// this core does while a walk runs: one frame per folder read.
	for at := 0; at < 30; at++ {
		if _, building := held.StagedOf(printerA); !building {
			break
		}

		for _, folder := range []string{"usb", "usb/rich"} {
			held.QueueFolder(printerA, folder)
		}

		held.tick(t)
	}

	if _, building := held.StagedOf(printerA); building {
		t.Fatal("the rebuild never finished while the host kept announcing its own walk")
	}

	if at := held.GenerationOf(printerA).Generation; at != 2 {
		t.Fatalf("the rebuild swapped to generation %d, want 2", at)
	}
}

// TestAnEventWhileTheLivePassReadsIsNotPartOfThePass is the rule in its smallest form: an
// announcement is queued, read, and never counted as a folder the pass has to read.
func TestAnEventWhileTheLivePassReadsIsNotPartOfThePass(t *testing.T) {
	held := newScheduler(t, printerA)

	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/a.gcode", "a.gcode", 10))

	if !held.Tick(context.Background()) {
		t.Fatal("the root read did not run")
	}

	held.Apply(context.Background(), fleet.Change{
		Kind: fleet.FilesChanged, PrinterID: printerA, Folder: "usb", At: held.clock(),
	})

	firstPass(t, held)

	if got := held.snapshot(t, printerA).Walk.State; got != index.WalkIdle {
		t.Fatalf("walk state = %q after a pass the host announced into", got)
	}
}
