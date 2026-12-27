// Package bridge is the five PrusaLink slots: which printer each one addresses, whether a
// credential is set, and the four preferences an operator can change per bridge.
//
// # Why five, and why slot 1 keeps its keys (PMC-03)
//
// A printer's own web interface is reached at the address Connect reports for it, and a
// farm has more than one printer. The five slots are declared as `prusalink_url`,
// `prusalink_user` and `prusalink_password` for the first — the keys an existing install
// already carries, so a saved credential survives the upgrade — and
// `prusalink2_url` … `prusalink5_url` for the rest.
//
// # The address, and the printer it belongs to
//
// A slot's address is sanitised (prusalink.Sanitise) before it is used, and then bound to
// the printer whose reported `lan_ipv4` equals it. Two slots naming one host is a refusal
// of the later slot, because one address serves one printer. A slot whose host matches no
// visible printer is not a failure: it says `no printer reports this address` and binds on
// the first device answer that does match (FR-124).
//
// # The preferences, and where they live
//
// Bridge enabled, head read, full gcode read and the daily megabyte budget are per bridge
// and are kept in the module's own store, with the manifest option values as their
// defaults. Nothing here writes to a printer.
package bridge

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/prusalink"
)

// Slots is how many PrusaLink addresses this module holds.
const Slots = 5

// The states one slot's answer carries. They are words rather than sentences so a screen
// can decide what to draw, and the sentence travels beside them.
const (
	// StateEmpty is a slot with no address: the normal state of slots 2 to 5.
	StateEmpty = "empty"
	// StateBound is a slot whose host is the address a visible printer reports.
	StateBound = "bound"
	// StateUnbound is a slot whose host no visible printer reports yet.
	StateUnbound = "unbound"
	// StateRefused is a slot whose address cannot be used, for a named reason.
	StateRefused = "refused"
)

// The sentences a slot's status carries, one per state.
const (
	StatusEmpty   = "no address is set for this slot"
	StatusUnbound = "no printer reports this address"
	StatusBound   = "bound to the printer reporting this address"
)

// Defaults are the manifest option values a bridge starts from: enrich_from_prusalink,
// enrich_gcode_full_read and enrich_gcode_daily_mb, already parsed and clamped.
type Defaults struct {
	HeadRead bool
	FullRead bool
	DailyMB  int
}

// Spec is one slot as the settings hold it: the operator's address, and the credential
// that goes with it.
type Spec struct {
	Number   int
	URL      string
	User     string
	Password string
}

// Prefs is one bridge's own preferences.
type Prefs struct {
	// Enabled is whether this bridge is read at all. A slot with an address starts
	// enabled, and an operator can switch it off without clearing the address.
	Enabled bool `json:"enabled"`
	// HeadRead is the .bgcode head read for this bridge.
	HeadRead bool `json:"head_read"`
	// FullRead is the whole-file .gcode read for this bridge.
	FullRead bool `json:"full_read"`
	// DailyMB is this bridge's daily transfer budget.
	DailyMB int `json:"daily_mb"`
}

// PrinterRef is the printer one slot is bound to.
type PrinterRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// View is one slot as GET /bridges answers it. The password is never part of it: the
// answer says whether one is set and never what it is.
type View struct {
	Slot        int                  `json:"slot"`
	Host        string               `json:"host,omitempty"`
	Configured  bool                 `json:"configured"`
	User        string               `json:"user,omitempty"`
	PasswordSet bool                 `json:"password_set"`
	State       string               `json:"state"`
	Status      string               `json:"status"`
	Reason      *prusalink.OffReason `json:"reason"`
	Printer     *PrinterRef          `json:"printer"`
	Prefs       Prefs                `json:"prefs"`
	// SuggestedHost is the prepopulate hint: the reported address of a visible printer
	// that no slot holds, offered for a slot that has none.
	SuggestedHost string `json:"suggested_host,omitempty"`
}

// slot is one slot after sanitisation and binding.
type slot struct {
	number   int
	address  prusalink.Address
	user     string
	password string
	refusal  *prusalink.OffReason
	client   *prusalink.Client

	printerID   string
	printerName string
}

// configured reports whether this slot carries an address at all.
func (s *slot) configured() bool { return !s.address.IsZero() }

// usable reports whether this slot can dial: an address, no refusal, and a credential.
func (s *slot) usable() bool {
	return s.configured() && s.refusal == nil && s.client != nil
}

// Set is the five slots, their bindings and their preferences.
type Set struct {
	mu       sync.RWMutex
	slots    []*slot
	prefs    []Prefs
	defaults Defaults
	// reported is the last fleet answer's printer id to its own reported address, which is
	// what a slot binds against.
	reported map[string]string
	// names is the last fleet answer's printer id to its display name.
	names map[string]string
}

// New builds the five slots from the operator's settings, sanitises each address, and
// applies the default preferences. A refused address is a value on its slot, never an
// error: the module starts and serves with any of them refused (FR-94, FR-125).
func New(defaults Defaults, specs []Spec, opts prusalink.Options) *Set {
	held := &Set{
		slots:    make([]*slot, 0, Slots),
		prefs:    make([]Prefs, 0, Slots),
		defaults: defaults,
		reported: map[string]string{},
		names:    map[string]string{},
	}

	byNumber := make(map[int]Spec, len(specs))
	for _, one := range specs {
		byNumber[one.Number] = one
	}

	for number := 1; number <= Slots; number++ {
		spec := byNumber[number]

		one := &slot{number: number, user: spec.User, password: spec.Password}

		// An empty slot is the normal state of slots 2 to 5, not a refusal: there is
		// nothing wrong with a slot nobody has filled in yet.
		address, refusal := prusalink.Sanitise(spec.URL)
		if strings.TrimSpace(spec.URL) == "" {
			refusal = nil
		}

		one.address, one.refusal = address, refusal

		if refusal == nil && !one.address.IsZero() {
			client, err := prusalink.New(address.Base(), spec.User, spec.Password, opts)
			if err != nil {
				one.refusal = refusalOf(err)
			} else {
				one.client = client
			}
		}

		// An address another slot already holds is refused here, in slot order, so it is
		// always the later slot that is refused and the earlier one that keeps working.
		if one.refusal == nil && !one.address.IsZero() {
			for _, earlier := range held.slots {
				if earlier.configured() && earlier.address.Host() == one.address.Host() {
					one.refusal = &prusalink.OffReason{
						Code:     prusalink.ReasonDuplicate,
						Sentence: fmt.Sprintf("%s — slot %d", duplicateSentence, earlier.number),
					}
					one.client = nil
				}
			}
		}

		held.slots = append(held.slots, one)
		held.prefs = append(held.prefs, held.defaultPrefs(one))
	}

	return held
}

// duplicateSentence is the sentence a later slot carries when an earlier one holds the
// same host.
const duplicateSentence = "another slot already holds this address, and one address serves one printer"

// defaultPrefs is what one slot starts with: enabled when it has an address, and the
// manifest's three enrichment values otherwise.
func (s *Set) defaultPrefs(one *slot) Prefs {
	return Prefs{
		Enabled:  one.configured() && one.refusal == nil,
		HeadRead: s.defaults.HeadRead,
		FullRead: s.defaults.FullRead,
		DailyMB:  s.defaults.DailyMB,
	}
}

// refusalOf reads one client error as a refusal a person can act on.
func refusalOf(err error) *prusalink.OffReason {
	var reason *prusalink.OffReason
	if errors.As(err, &reason) {
		return reason
	}

	return &prusalink.OffReason{Code: prusalink.ReasonHost, Sentence: err.Error()}
}

// Prefs answers one slot's preferences, and false for a slot number this module does not
// hold.
func (s *Set) Prefs(slotNumber int) (Prefs, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if slotNumber < 1 || slotNumber > len(s.prefs) {
		return Prefs{}, false
	}

	return s.prefs[slotNumber-1], true
}

// Restore applies the preferences a previous run stored, over the defaults. A slot the
// document does not name keeps its default; a value outside the budget's bounds is clamped
// rather than refused.
func (s *Set) Restore(stored map[int]Prefs, clamp func(int) (int, bool)) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for number, held := range stored {
		if number < 1 || number > len(s.prefs) {
			continue
		}

		if clamp != nil {
			if clamped, changed := clamp(held.DailyMB); changed {
				held.DailyMB = clamped
			}
		}

		s.prefs[number-1] = held
	}
}

// SetPrefs replaces one slot's preferences. It answers the stored values, whether the slot
// exists, and a named refusal when the change cannot be made.
//
// A bridge with no address, or one whose address is refused, cannot be switched on: there is
// nothing to read, and an enabled slot that dials nothing would be a promise the module cannot
// keep. The refusal is a value, so the answer still carries the slot's state.
func (s *Set) SetPrefs(slotNumber int, wanted Prefs, clamp func(int) (int, bool)) (Prefs, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if slotNumber < 1 || slotNumber > len(s.prefs) {
		return Prefs{}, false, nil
	}

	one := s.slots[slotNumber-1]

	if wanted.Enabled && !one.usable() {
		s.prefs[slotNumber-1].Enabled = false

		if one.refusal != nil {
			return s.prefs[slotNumber-1], true, fmt.Errorf("slot %d cannot be switched on: %s", slotNumber, one.refusal.Sentence)
		}

		return s.prefs[slotNumber-1], true, fmt.Errorf("slot %d cannot be switched on: %s", slotNumber, StatusEmpty)
	}

	if clamp != nil {
		if clamped, changed := clamp(wanted.DailyMB); changed {
			wanted.DailyMB = clamped
		}
	}

	s.prefs[slotNumber-1] = wanted

	return wanted, true, nil
}

// PrinterOf answers the printer one slot is bound to, and false for a slot bound to none.
func (s *Set) PrinterOf(slotNumber int) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if slotNumber < 1 || slotNumber > len(s.slots) {
		return "", false
	}

	one := s.slots[slotNumber-1]
	if one.printerID == "" {
		return "", false
	}

	return one.printerID, true
}

// Bind matches every usable slot to the printer whose reported address equals its host.
//
// It runs on the first fleet answer, again before every pass, and on every
// device.record.changed — so a slot refused because nothing had answered starts working as
// soon as a printer reports the address it names (FR-124).
func (s *Set) Bind(reported map[string]string, names map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.reported = make(map[string]string, len(reported))
	for id, host := range reported {
		s.reported[id] = host
	}

	if names != nil {
		s.names = make(map[string]string, len(names))
		for id, name := range names {
			s.names[id] = name
		}
	}

	// A printer id to the slot that claimed it, so two slots cannot both be bound to one
	// printer even if a device answers two addresses.
	claimed := make(map[string]int, len(s.slots))

	for _, one := range s.slots {
		one.printerID, one.printerName = "", ""

		if !one.usable() {
			continue
		}

		held := matchingPrinter(reported, one.address.Host())
		if held == "" {
			continue
		}

		if _, taken := claimed[held]; taken {
			continue
		}

		claimed[held] = one.number
		one.printerID = held
		one.printerName = names[held]
	}
}

// matchingPrinter answers the printer whose own reported address is one host, in id order so
// two answers cannot make the binding depend on map iteration.
func matchingPrinter(reported map[string]string, host string) string {
	held := make([]string, 0, len(reported))

	for id, address := range reported {
		if equalFold(address, host) {
			held = append(held, id)
		}
	}

	sort.Strings(held)

	if len(held) == 0 {
		return ""
	}

	return held[0]
}

// ClientFor answers the PrusaLink client bound to one printer, and false when no enabled
// bridge addresses it. It is the one question every read asks, so the same rule decides
// the head read, the deep read and the preview relay.
func (s *Set) ClientFor(printerID string) (*prusalink.Client, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for at, one := range s.slots {
		if one.printerID != printerID || !one.usable() || !s.prefs[at].Enabled {
			continue
		}

		return one.client, true
	}

	return nil, false
}

// SlotOf answers which slot is bound to one printer, and false for a printer no bridge
// addresses.
func (s *Set) SlotOf(printerID string) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, one := range s.slots {
		if one.printerID == printerID {
			return one.number, true
		}
	}

	return 0, false
}

// PrefsFor answers the preferences of the bridge bound to one printer, which is what the
// enrichment worker reads before every file.
func (s *Set) PrefsFor(printerID string) (Prefs, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for at, one := range s.slots {
		if one.printerID == printerID {
			return s.prefs[at], true
		}
	}

	return Prefs{}, false
}

// Bound reports whether one printer has an enabled, usable bridge.
func (s *Set) Bound(printerID string) bool {
	_, held := s.ClientFor(printerID)

	return held
}

// OffReason is the module-level answer to *why is nothing being read*: the first usable
// slot's state, and the no-address sentence when no slot is configured at all. A refusal on
// one slot never speaks for the others.
func (s *Set) OffReason() *prusalink.OffReason {
	s.mu.RLock()
	defer s.mu.RUnlock()

	configured := false

	for _, one := range s.slots {
		if one.configured() && one.refusal == nil && one.client != nil {
			return nil
		}

		if one.configured() {
			configured = true
		}
	}

	if configured {
		return &prusalink.OffReason{
			Code:     prusalink.ReasonHost,
			Sentence: "no configured PrusaLink address matches a printer this module can see",
		}
	}

	return &prusalink.OffReason{
		Code:     prusalink.ReasonNoAddress,
		Sentence: "no PrusaLink address, username and password are set, so the settings inside files are not read",
	}
}

// Views renders the five slots for one caller's visible printers, with the prepopulate hint
// on every empty slot: the reported address of a visible printer that no slot holds.
func (s *Set) Views(visible []PrinterRef, reported map[string]string) []View {
	s.mu.RLock()
	defer s.mu.RUnlock()

	held := make([]View, 0, len(s.slots))

	for at, one := range s.slots {
		view := View{
			Slot:        one.number,
			Host:        one.address.Host(),
			Configured:  one.configured(),
			User:        one.user,
			PasswordSet: one.password != "",
			Prefs:       s.prefs[at],
			Reason:      one.refusal,
		}

		switch {
		case one.refusal != nil:
			view.State = StateRefused
			view.Status = one.refusal.Sentence
		case !one.configured():
			view.State = StateEmpty
			view.Status = StatusEmpty
		case one.printerID != "":
			view.State = StateBound
			view.Status = StatusBound
			view.Printer = &PrinterRef{ID: one.printerID, Name: one.printerName}
		default:
			view.State = StateUnbound
			view.Status = StatusUnbound
		}

		if view.State == StateEmpty {
			view.SuggestedHost = s.suggestionLocked(visible, reported)
		}

		held = append(held, view)
	}

	return held
}

// suggestionLocked answers the prepopulate hint: the first visible printer's reported
// address, in name order, that no slot already holds.
//
// It is what the Bridges screen offers with a copy button beside it, so it is a hint and
// never an answer: the operator still writes it into the option.
func (s *Set) suggestionLocked(visible []PrinterRef, reported map[string]string) string {
	taken := make(map[string]bool, len(s.slots))
	for _, one := range s.slots {
		if one.configured() {
			taken[one.address.Host()] = true
		}
	}

	ordered := append([]PrinterRef(nil), visible...)
	sort.SliceStable(ordered, func(a, b int) bool {
		if ordered[a].Name != ordered[b].Name {
			return ordered[a].Name < ordered[b].Name
		}

		return ordered[a].ID < ordered[b].ID
	})

	for _, printer := range ordered {
		host := reported[printer.ID]
		if host == "" || taken[host] {
			continue
		}

		return host
	}

	return ""
}

// equalFold compares two hosts the way the address rule does.
func equalFold(left, right string) bool {
	if len(left) != len(right) {
		return false
	}

	for at := range len(left) {
		a, b := left[at], right[at]
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}

		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}

		if a != b {
			return false
		}
	}

	return true
}
