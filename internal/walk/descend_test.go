package walk

import (
	"testing"

	"github.com/prusa3d/prusa-connect/sdk/deviceapi"
)

// TestFirstPassDescendsIntoEveryFolder is AC-1's shape in miniature.
//
// The design's pass is a depth-first walk of every folder under the mount (§8.2), and this tree
// has four levels. The first live install read the mount's own level, indexed nothing, and then
// reported "index completed … files=0 folders=1" for ever, because a subfolder named by a listing
// was skipped and never queued: the walk stopped at the level it started on. The module answered
// every route, was healthy, and had indexed a tree of one folder.
func TestFirstPassDescendsIntoEveryFolder(t *testing.T) {
	held := newScheduler(t, printerA)
	held.mount(printerA, oneUSB())

	// The mount's own level: two files and two folders, in the shape the printer answers with.
	held.devices.answer(printerA, "usb",
		fileAt("usb/TOP.GCO", "TOP.GCO", 10),
		fileAt("usb/SECOND.GCO", "SECOND.GCO", 20),
		deviceapi.File{Path: "usb/rich", Name: "RICH", DisplayName: "rich", Folder: true},
		deviceapi.File{Path: "usb/lori", Name: "LORI", DisplayName: "lori", Folder: true},
	)

	// One level down, a file and another folder.
	held.devices.answer(printerA, "usb/rich",
		fileAt("usb/rich/FENCE.GCO", "FENCE.GCO", 30),
		deviceapi.File{Path: "usb/rich/fence", Name: "FENCE", DisplayName: "fence", Folder: true},
	)

	held.devices.answer(printerA, "usb/lori",
		fileAt("usb/lori/BOX.GCO", "BOX.GCO", 40),
	)

	// And the deepest folder, so the walk has to descend twice.
	held.devices.answer(printerA, "usb/rich/fence",
		fileAt("usb/rich/fence/TOP.GCO", "TOP.GCO", 50),
	)

	for step := 0; step < 20; step++ {
		if !held.tick(t) {
			break
		}
	}

	snapshot := held.snapshot(t, printerA)

	if got := len(snapshot.Files); got != 5 {
		paths := make([]string, 0, len(snapshot.Files))
		for _, record := range snapshot.Files {
			paths = append(paths, record.Path)
		}

		t.Fatalf("files = %d, want 5 (%v)", got, paths)
	}

	if got := snapshot.Folders; got != 4 {
		t.Fatalf("folders = %d, want 4 (usb, usb/rich, usb/lori, usb/rich/fence)", got)
	}

	// The record's folder is the one its own path sits in, which is what the grid's folder column
	// and the history join read.
	for _, record := range snapshot.Files {
		if record.Path != "usb/rich/fence/TOP.GCO" {
			continue
		}

		if record.Folder != "usb/rich/fence" {
			t.Fatalf("the deepest file's folder = %q, want usb/rich/fence", record.Folder)
		}
	}

	if snapshot.Walk.State != "idle" {
		t.Fatalf("walk state = %q, want idle once the pass ended", snapshot.Walk.State)
	}
}

// TestASubfolderIsQueuedOncePerPass: `seen` is what stops a listing that names a folder twice, or a
// link loop on the stick, from spinning the walk for ever.
func TestASubfolderIsQueuedOncePerPass(t *testing.T) {
	held := newScheduler(t, printerA)
	held.mount(printerA, oneUSB())

	held.devices.answer(printerA, "usb",
		deviceapi.File{Path: "usb/rich", Name: "RICH", DisplayName: "rich", Folder: true},
		deviceapi.File{Path: "usb/rich", Name: "RICH", DisplayName: "rich", Folder: true},
	)

	held.devices.answer(printerA, "usb/rich",
		fileAt("usb/rich/FENCE.GCO", "FENCE.GCO", 30),
	)

	read := 0

	for step := 0; step < 20; step++ {
		if !held.tick(t) {
			break
		}

		read++
	}

	// Root, usb, usb/rich: three reads, not one a repeat of the folder it just read.
	if read > 3 {
		t.Fatalf("reads = %d, want at most 3 for a tree of two folders", read)
	}

	if got := held.snapshot(t, printerA).Folders; got != 2 {
		t.Fatalf("folders = %d, want 2", got)
	}
}
