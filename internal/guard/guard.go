// Package guard holds the captured device-state vocabulary and the one question the
// print path asks of it: may this printer, in the state it reports now, be sent the
// verb this module sends?
//
// # Why a capture and not a call
//
// The printer's declared guard — which verbs a state accepts — is not on the module
// wire: `connectorapi.StateSet` is placed by a driver at install and is "not read from
// a running module". The documented route that publishes it,
// `GET /api/v1/vocabularies/device-states`, is a person's HTTP surface: a module has
// no address for it and no principal to ask with. So this module ships a capture of
// the published table as data, reads it with the SDK's own
// `connectorapi.StateSet.Accepted`, and `scripts/refresh-states.sh` re-takes it with
// one command.
//
// # The capture is checked, not trusted
//
// `Load` runs `StateSet.Problems()` over the shipped file, so a capture with a state
// nothing enters, a verb the state it leaves does not accept, or a missing guard list
// is refused at start rather than becoming a wrong button. `TestCaptureIsPinned` pins
// the date the capture carries, so a stale file is a visible date in a failing test
// rather than an assumption nobody checked.
package guard

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/prusa3d/prusa-connect/sdk/connectorapi"
)

// Verb is the one verb this module sends, and the one the gate asks about.
//
// It is not a happy coincidence to be assumed: `deviceapi.PrintParams{ID, Path}` with
// no storage and no source means "print the file already on the printer", and the
// host's own print path sends `core.command.start_print` for that. The gate and the
// send therefore ask about one verb, which is the whole point of the gate.
const Verb = connectorapi.Capability("core.command.start_print")

//go:embed device-states.json
var captured []byte

// Capture is one captured vocabulary entry: the states a connector type reports, the
// verbs each accepts, and the moves between them.
type Capture struct {
	Vocabulary  string                     `json:"vocabulary"`
	CapturedAt  string                     `json:"captured_at"`
	Source      string                     `json:"source"`
	Connector   string                     `json:"connector"`
	Guarded     bool                       `json:"guarded"`
	States      []connectorapi.DeviceState `json:"states"`
	Transitions []connectorapi.Transition  `json:"transitions"`
}

// Set is the capture as the SDK's own state model, which is what answers the
// question.
func (c Capture) Set() connectorapi.StateSet {
	held := connectorapi.StateSet{
		States:      slices.Clone(c.States),
		Transitions: slices.Clone(c.Transitions),
	}

	for at := range held.States {
		if held.States[at].Accepts != nil {
			held.States[at].Accepts = slices.Clone(held.States[at].Accepts)
		}
	}

	return held
}

// Guard is the shipped capture, validated once at start.
type Guard struct {
	capture  Capture
	set      connectorapi.StateSet
	byDriver map[string]connectorapi.StateSet
}

// Load reads the shipped capture, validates it and answers the guard.
//
// A capture the SDK refuses is an error and not a warning: a guard nobody validated
// is a table of words that could offer a print the printer will reject, and the
// module's whole print route rests on this one answer.
func Load() (*Guard, error) {
	held := Capture{}
	if err := json.Unmarshal(captured, &held); err != nil {
		return nil, fmt.Errorf("guard: read the shipped capture: %w", err)
	}

	return From(held)
}

// From validates one capture and answers the guard over it.
func From(held Capture) (*Guard, error) {
	if held.Connector == "" {
		return nil, fmt.Errorf("guard: the capture names no connector")
	}

	if held.CapturedAt == "" {
		return nil, fmt.Errorf("guard: the capture carries no captured_at, so a stale table cannot be seen")
	}

	set := held.Set()
	if problems := set.Problems(); len(problems) > 0 {
		said := make([]string, 0, len(problems))
		for _, problem := range problems {
			said = append(said, problem.Error())
		}

		return nil, fmt.Errorf("guard: the capture for %s does not validate: %s", held.Connector, strings.Join(said, "; "))
	}

	return &Guard{
		capture:  held,
		set:      set,
		byDriver: map[string]connectorapi.StateSet{strings.ToLower(held.Connector): set},
	}, nil
}

// None is a guard that accepts nothing, for a start whose capture did not validate: the module
// still serves, and the print route refuses with a named code rather than offering a button the
// module cannot stand behind.
func None() *Guard {
	return &Guard{byDriver: map[string]connectorapi.StateSet{}}
}

// Capture is the vocabulary this guard was built from, for `/status` and for a test
// that reads the date it carries.
func (g *Guard) Capture() Capture {
	if g == nil {
		return Capture{}
	}

	return g.capture
}

// Accepts reports whether a printer of this driver, in this state, may be sent verb.
//
// A driver with no captured row accepts nothing: it does not fall back to a state list,
// because a state list is not the guard and guessing one is the defect the guard exists
// to prevent. An unknown state accepts nothing either, which is what makes the answer
// safe for a word this build has never seen.
func (g *Guard) Accepts(driver, state, verb string) bool {
	if g == nil {
		return false
	}

	set, known := g.byDriver[strings.ToLower(strings.TrimSpace(driver))]
	if !known {
		return false
	}

	name := connectorapi.StateName(strings.ToUpper(strings.TrimSpace(state)))
	if name == "" {
		return false
	}

	return set.Accepted(name, connectorapi.Capability(verb))
}

// Allows is the whole gate a control must pass: the printer declares the capability and
// its guard accepts the verb in the state it reports now. A printer that never declared
// the verb cannot start a print whatever its state says.
func (g *Guard) Allows(capabilities []string, driver, state, verb string) bool {
	if !slices.Contains(capabilities, verb) {
		return false
	}

	return g.Accepts(driver, state, verb)
}

// StatesAccepting lists the states of that driver's capture that accept verb, sorted.
// It is what a log line and a document say instead of "the printer refused".
func (g *Guard) StatesAccepting(driver, verb string) []string {
	if g == nil {
		return nil
	}

	set, known := g.byDriver[strings.ToLower(strings.TrimSpace(driver))]
	if !known {
		return nil
	}

	held := make([]string, 0, len(set.States))

	for _, state := range set.States {
		if set.Accepted(state.Name, connectorapi.Capability(verb)) {
			held = append(held, string(state.Name))
		}
	}

	return held
}
