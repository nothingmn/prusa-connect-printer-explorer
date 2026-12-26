package walk

import (
	"context"
	"testing"
	"time"
)

// TestAnUnspacedTurnPopsNothing is the defect the first live pass hid for an hour.
//
// `take` answers the next folder and **pops** it. The spacing rule was asked after that pop, so a
// turn that arrived inside the one-second window discarded the folder it had just taken off the
// queue — and the folder at the head, a fraction of a second after a root read set the clock, is the
// mount itself. On a fresh install the mount is the whole of the queue, so the pass ended having
// read nothing: `index completed … files=0` every five seconds on a stick holding 1,248 files, with
// every route answering and the module healthy.
func TestAnUnspacedTurnPopsNothing(t *testing.T) {
	held := newScheduler(t, printerA)
	held.mount(printerA, oneUSB())

	held.devices.answer(printerA, "usb", fileAt("usb/TOP.GCO", "TOP.GCO", 10))

	// The root read, which also starts the spacing clock.
	if !held.Tick(context.Background()) {
		t.Fatal("the root read did not run")
	}

	// The very next turn is inside the window, so it must do nothing — and lose nothing.
	if held.Tick(context.Background()) {
		t.Fatal("a second request was made inside the one-second spacing window")
	}

	held.advance(Spacing)

	if !held.Tick(context.Background()) {
		t.Fatal("the mount was never read: the unspaced turn took it off the queue and dropped it")
	}

	snapshot := held.snapshot(t, printerA)

	if len(snapshot.Files) != 1 {
		t.Fatalf("files = %d, want 1: the mount's own read never ran", len(snapshot.Files))
	}

	if snapshot.Folders != 1 {
		t.Fatalf("folders = %d, want 1 (usb)", snapshot.Folders)
	}
}

// TestTheSpacingRuleStillHolds keeps the rule the pop must not break: two requests are never closer
// together than Spacing, module-wide.
func TestTheSpacingRuleStillHolds(t *testing.T) {
	held := newScheduler(t, printerA)
	held.mount(printerA, oneUSB())

	held.devices.answer(printerA, "usb",
		fileAt("usb/TOP.GCO", "TOP.GCO", 10),
		fileAt("usb/SECOND.GCO", "SECOND.GCO", 20),
	)

	for step := 0; step < 3; step++ {
		if !held.Tick(context.Background()) {
			break
		}

		// Inside the window every turn must decline, and each of those declines must be free.
		if held.Tick(context.Background()) {
			t.Fatal("two requests were made back to back")
		}

		held.advance(Spacing - 1)
	}

	starts := held.devices.starts()

	for at := 1; at < len(starts); at++ {
		if gap := starts[at].Sub(starts[at-1]); gap < Spacing-50*time.Millisecond {
			t.Fatalf("requests %d and %d were %s apart", at-1, at, gap)
		}
	}
}
