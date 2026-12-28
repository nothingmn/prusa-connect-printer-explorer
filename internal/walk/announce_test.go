package walk

import (
	"context"
	"testing"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/deviceapi"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// TestAPassEndsWhenTheHostKeepsAnnouncing is what the live instance did at 341 folders.
//
// This core announces a `device.files.changed` frame for every folder **its own** walk reads, so a
// module that re-queues whatever a frame names re-reads folders it read seconds ago, and the pass it
// is in never ends: the index reached 1,248 files and 341 folders and still said `building` twenty
// minutes later, because the queue was being fed as fast as it drained.
//
// A frame naming a folder this pass has already read is the echo of a read newer than the
// announcement. It is remembered for the pass that follows, which starts the moment this one ends.
func TestAPassEndsWhenTheHostKeepsAnnouncing(t *testing.T) {
	held := newScheduler(t, printerA)
	held.mount(printerA, oneUSB())

	held.devices.answer(printerA, "usb",
		fileAt("usb/TOP.GCO", "TOP.GCO", 10),
		deviceapi.File{Path: "usb/rich", Name: "RICH", DisplayName: "rich", Folder: true},
	)
	held.devices.answer(printerA, "usb/rich", fileAt("usb/rich/FENCE.GCO", "FENCE.GCO", 20))

	// The host announces the mount while its own walk reads it — the frame that used to keep the pass
	// open for ever.
	held.QueueFolder(printerA, "usb")

	done := 0

	for step := 0; step < 40; step++ {
		if !held.tick(t) {
			break
		}

		done++

		// Every read provokes the announcement of the folder just read.
		held.QueueFolder(printerA, "usb")
	}

	if done == 0 {
		t.Fatal("the walk did nothing at all")
	}

	if held.snapshot(t, printerA).Walk.State != "idle" {
		t.Fatalf("walk state = %q, want idle: the pass never ended", held.snapshot(t, printerA).Walk.State)
	}

	if got := held.snapshot(t, printerA).Folders; got != 2 {
		t.Fatalf("folders = %d, want 2", got)
	}

	// An announcement outside the echo window is not dropped: the pass that follows
	// reads the folder again.
	held.advance(EchoWindow + time.Second)
	held.QueueFolder(printerA, "usb")

	if !held.tick(t) {
		t.Fatal("the announced folder was never read by the following pass")
	}
}

// TestAFrameForAnUnreadFolderIsQueued: the rule above must not swallow real work. A folder this pass
// has not read is queued and read like any other.
func TestAFrameForAnUnreadFolderIsQueued(t *testing.T) {
	held := newScheduler(t, printerA)
	held.mount(printerA, oneUSB())

	held.devices.answer(printerA, "usb", fileAt("usb/TOP.GCO", "TOP.GCO", 10))
	held.devices.answer(printerA, "usb/late", fileAt("usb/late/LATE.GCO", "LATE.GCO", 20))

	// The root read and the mount read.
	for step := 0; step < 2; step++ {
		if !held.tick(t) {
			t.Fatalf("step %d did nothing", step)
		}
	}

	// A folder nobody has read yet is announced, and it must be read in this pass.
	held.QueueFolder(printerA, "usb/late")

	if !held.tick(t) {
		t.Fatal("a folder announced before this pass read it was not queued")
	}

	snapshot := held.snapshot(t, printerA)

	if len(snapshot.Files) != 2 {
		t.Fatalf("files = %d, want 2: the announced folder's file is missing", len(snapshot.Files))
	}
}

// TestTheFollowingPassReadsWhatWasAnnounced: nothing an announcement named is lost.
func TestTheFollowingPassReadsWhatWasAnnounced(t *testing.T) {
	held := newScheduler(t, printerA)
	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/TOP.GCO", "TOP.GCO", 10))

	// Root, then the mount.
	if !held.Tick(context.Background()) {
		t.Fatal("the root read did not run")
	}

	held.advance(Spacing)

	if !held.Tick(context.Background()) {
		t.Fatal("the mount read did not run")
	}

	// The mount has now been read in this pass, and later the host says it changed: an
	// announcement outside the echo window is a change worth a read.
	held.advance(EchoWindow + time.Second)
	held.QueueFolder(printerA, "usb")

	held.advance(Spacing)

	reads := len(held.devices.starts())

	if !held.Tick(context.Background()) {
		t.Fatal("the announcement produced no work at all")
	}

	if len(held.devices.starts()) != reads+1 {
		t.Fatal("the following pass did not read the announced folder")
	}
}

// TestAPassWithNothingLeftToReadEnds is the other half of the same defect: a queue can empty without a
// folder read completing, and the pass then has nothing left to end it. The live instance sat at
// `walking` beside a complete index of 1,248 files while every caller was told the index was building.
func TestAPassWithNothingLeftToReadEnds(t *testing.T) {
	held := newScheduler(t, printerA)
	held.mount(printerA, oneUSB())
	held.devices.answer(printerA, "usb", fileAt("usb/TOP.GCO", "TOP.GCO", 10))

	// The root read and the mount read complete a pass.
	for step := 0; step < 2; step++ {
		if !held.tick(t) {
			t.Fatalf("step %d did nothing", step)
		}
	}

	if held.snapshot(t, printerA).Walk.State != "idle" {
		t.Fatal("the pass did not end")
	}

	// Now put the printer's document back into `walking` with nothing queued, which is the state the
	// live instance was left in, and ask the loop for work.
	held.mu.Lock()
	work := held.printers[printerA]
	work.doc.Walk = index.WalkState{State: index.WalkWalking}
	work.queue = nil
	held.mu.Unlock()

	if held.tick(t) {
		t.Fatal("a request was made with nothing queued")
	}

	if got := held.snapshot(t, printerA).Walk.State; got != "idle" {
		t.Fatalf("walk state = %q, want idle: nothing left to read and the pass did not end", got)
	}
}
