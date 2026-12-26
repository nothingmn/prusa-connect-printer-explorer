package guard

import (
	"testing"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/connectorapi"
)

// TestCaptureValidates is §10.3's first gate: the shipped capture passes the SDK's own
// StateSet.Problems(), so a state nothing reaches, a verb the state it leaves does not accept, or a
// missing guard list is refused at start rather than becoming a wrong button.
func TestCaptureValidates(t *testing.T) {
	held, err := Load()
	if err != nil {
		t.Fatalf("the shipped capture does not validate: %v", err)
	}

	capture := held.Capture()

	if problems := capture.Set().Problems(); len(problems) > 0 {
		t.Fatalf("the capture reports %d problems: %v", len(problems), problems)
	}

	if !capture.Guarded {
		t.Fatal("the capture is not guarded, so every state would accept every verb")
	}
}

// TestCaptureIsPinned pins the date the capture carries (R-3): a stale table is a visible date in a
// failing test rather than an assumption nobody checked.
func TestCaptureIsPinned(t *testing.T) {
	held, err := Load()
	if err != nil {
		t.Fatalf("load the capture: %v", err)
	}

	capture := held.Capture()

	if capture.CapturedAt == "" {
		t.Fatal("the capture carries no captured_at")
	}

	at, err := time.Parse("2006-01-02", capture.CapturedAt)
	if err != nil {
		t.Fatalf("captured_at %q is not a date: %v", capture.CapturedAt, err)
	}

	// The floor is the day this build's capture was written. A capture older than it means the file
	// was not refreshed when the build changed, which is exactly what R-3 is about.
	floor := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)

	if at.Before(floor) {
		t.Fatalf("the capture is dated %s and this build's is %s: re-take it with scripts/refresh-states.sh",
			capture.CapturedAt, floor.Format("2006-01-02"))
	}

	if capture.Connector != "xbuddy" {
		t.Fatalf("the capture names the connector %q, and the reference printer's driver is xbuddy", capture.Connector)
	}
}

// TestFinishedAcceptsStartPrint is the design's own recorded fact: FINISHED accepts start_print in
// that table, which is why the reference printer's resting state starts a print.
func TestFinishedAcceptsStartPrint(t *testing.T) {
	held := mustLoad(t)

	if !held.Accepts("xbuddy", "FINISHED", string(Verb)) {
		t.Fatal("the capture refuses start_print in FINISHED, and that is the reference printer's resting state")
	}

	if !held.Accepts("XBuddy", "finished", string(Verb)) {
		t.Fatal("the driver and the state are matched case-sensitively, and a printer's own spelling varies")
	}
}

// TestBusyRefusesStartPrint is the other half: a busy printer accepts nothing this module sends.
func TestBusyRefusesStartPrint(t *testing.T) {
	held := mustLoad(t)

	if held.Accepts("xbuddy", "BUSY", string(Verb)) {
		t.Fatal("the capture accepts start_print in BUSY")
	}
}

// TestUnknownDriverAcceptsNothing is §10.3's rule: a driver with no captured row answers no for
// every verb, and does not fall back to a state list.
func TestUnknownDriverAcceptsNothing(t *testing.T) {
	held := mustLoad(t)

	if held.Accepts("some-other-driver", "IDLE", string(Verb)) {
		t.Fatal("a driver with no captured row accepted a verb")
	}

	if held.Allows([]string{string(Verb)}, "some-other-driver", "IDLE", string(Verb)) {
		t.Fatal("the whole gate passed for a driver with no captured row")
	}
}

// TestUnknownStateAcceptsNothing holds the safe side for a word this build has never seen.
func TestUnknownStateAcceptsNothing(t *testing.T) {
	held := mustLoad(t)

	for _, state := range []string{"", "WARMING_UP", "idle-ish"} {
		if held.Accepts("xbuddy", state, string(Verb)) {
			t.Fatalf("the capture accepted start_print in the unknown state %q", state)
		}
	}
}

// TestCapabilityGate is §10.3's second question: a verb absent from the printer's capabilities is
// refused even when the state accepts it.
func TestCapabilityGate(t *testing.T) {
	held := mustLoad(t)

	if held.Allows(nil, "xbuddy", "FINISHED", string(Verb)) {
		t.Fatal("a printer that never declared start_print was allowed to start one")
	}

	if !held.Allows([]string{string(Verb)}, "xbuddy", "FINISHED", string(Verb)) {
		t.Fatal("a printer that declared start_print in a state that accepts it was refused")
	}
}

// TestGateAndSendAskTheSameVerb is §10.3's own test: the verb the gate asks about is the one
// deviceapi.Print sends for a file already on the printer.
func TestGateAndSendAskTheSameVerb(t *testing.T) {
	if string(Verb) != "core.command.start_print" {
		t.Fatalf("the gate asks about %q, want core.command.start_print", Verb)
	}

	if _, ok := connectorapi.Capability(Verb).Argument(); ok {
		t.Fatalf("%q is an argument key, and a transition names a verb", Verb)
	}

	if !connectorapi.Capability(Verb).Valid() {
		t.Fatalf("%q is not a capability key", Verb)
	}
}

// TestNoneAcceptsNothing is the start whose capture did not validate: the module still serves, and
// no state is offered a print.
func TestNoneAcceptsNothing(t *testing.T) {
	held := None()

	if held.Accepts("xbuddy", "FINISHED", string(Verb)) {
		t.Fatal("a guard with no table accepted a verb")
	}

	if held.Allows([]string{string(Verb)}, "xbuddy", "FINISHED", string(Verb)) {
		t.Fatal("a guard with no table passed the whole gate")
	}
}

// TestStatesAccepting names the states the capture lets a print start from, which is what a log line
// and a document say instead of "the printer refused".
//
// The set is **data**: the live capture of this core's vocabulary answers IDLE, READY, FINISHED and
// STOPPED, and the earlier transcription held two of those. So the test asserts the rule that must
// hold whatever the table says — a machine at rest offers a start, a machine in the middle of a job
// does not — rather than counting the rows, which would make every firmware that adds a resting state
// a red gate and a captured table a thing nobody dares refresh.
func TestStatesAccepting(t *testing.T) {
	held := mustLoad(t)

	accepting := map[string]bool{}
	for _, state := range held.StatesAccepting("xbuddy", string(Verb)) {
		accepting[state] = true
	}

	if len(accepting) == 0 {
		t.Fatal("the capture lets no state start a print, so the button can never work")
	}

	for _, resting := range []string{"IDLE", "FINISHED"} {
		if !accepting[resting] {
			t.Errorf("%s does not accept start_print, and an MK4 at rest reports FINISHED", resting)
		}
	}

	for _, busy := range []string{"PRINTING", "PAUSED", "BUSY", "ATTENTION"} {
		if accepting[busy] {
			t.Errorf("%s accepts start_print, and a printer in that state is not offering a start", busy)
		}
	}
}

// mustLoad answers the shipped guard or fails the test.
func mustLoad(t *testing.T) *Guard {
	t.Helper()

	held, err := Load()
	if err != nil {
		t.Fatalf("load the capture: %v", err)
	}

	return held
}
