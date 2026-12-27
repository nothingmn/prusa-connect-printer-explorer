package bridge

import (
	"strings"
	"testing"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/prusalink"
)

const (
	printerA = "0f0e6671-0000-4000-8000-00000000000a"
	printerB = "0f0e6671-0000-4000-8000-00000000000b"
	nameA    = "Hermes MK4"
	nameB    = "Workshop MK3"
)

// defaults is what module.yaml publishes, as the settings decode hands it over.
func defaults() Defaults {
	return Defaults{HeadRead: true, FullRead: false, DailyMB: 500}
}

// specs builds one spec per slot number given, with an address and a credential.
func specs(pairs ...any) []Spec {
	held := make([]Spec, 0, len(pairs)/2)

	for at := 0; at+1 < len(pairs); at += 2 {
		number, ok := pairs[at].(int)
		if !ok {
			panic("specs takes slot number, address pairs")
		}

		held = append(held, Spec{
			Number:   number,
			URL:      pairs[at+1].(string),
			User:     "maker",
			Password: "secret",
		})
	}

	return held
}

// reported is one fleet answer: two printers, each reporting its own address.
func reported() map[string]string {
	return map[string]string{printerA: "10.0.0.114", printerB: "10.0.0.115"}
}

// names is the same answer's display names.
func names() map[string]string {
	return map[string]string{printerA: nameA, printerB: nameB}
}

// TestFiveSlotsExist holds PMC-03's shape: five slots, slots 2 to 5 empty on a fresh
// install, and slot 1 carrying the operator's saved key.
func TestFiveSlotsExist(t *testing.T) {
	t.Parallel()

	held := New(defaults(), specs(1, "http://10.0.0.114"), prusalink.Options{})

	views := held.Views(nil, nil)
	if len(views) != Slots {
		t.Fatalf("slots = %d, want %d", len(views), Slots)
	}

	if views[0].Host != "10.0.0.114" || views[0].State != StateUnbound {
		t.Fatalf("slot 1 = %+v, want the operator's address and the unbound state", views[0])
	}

	for at := 1; at < Slots; at++ {
		if views[at].Configured || views[at].State != StateEmpty {
			t.Fatalf("slot %d = %+v, and a fresh install leaves it empty", at+1, views[at])
		}
	}
}

// TestSlotOneKeepsTheSavedKeys is the requirement that made the migration free: slot 1's
// keys are the ones an existing install already holds, so a saved address and credential
// keep working, and only slots 2 to 5 are new.
func TestSlotOneKeepsTheSavedKeys(t *testing.T) {
	t.Parallel()

	old := Spec{Number: 1, URL: "http://10.0.0.114/", User: "maker", Password: "secret"}
	held := New(defaults(), []Spec{old}, prusalink.Options{})

	view := held.Views(nil, nil)[0]

	if view.Host != "10.0.0.114" {
		t.Fatalf("slot 1 host = %q, and the saved address is the one the operator already wrote", view.Host)
	}

	if !view.PasswordSet || view.User != "maker" {
		t.Fatalf("slot 1 = %+v, and the saved credential is what the upgrade must not lose", view)
	}

	// And the password is never part of the answer.
	if strings.Contains(view.Status, "secret") {
		t.Fatal("the answer carries the password")
	}
}

// TestBindMatchesTheReportedAddress is FR-124's first half: a slot binds to the printer
// whose own reported address it names.
func TestBindMatchesTheReportedAddress(t *testing.T) {
	t.Parallel()

	held := New(defaults(), specs(1, "http://10.0.0.114", 2, "http://10.0.0.115"), prusalink.Options{})
	held.Bind(reported(), names())

	views := held.Views(nil, nil)

	if views[0].State != StateBound || views[0].Printer == nil || views[0].Printer.ID != printerA {
		t.Fatalf("slot 1 = %+v, want the printer reporting 10.0.0.114", views[0])
	}

	if views[1].Printer == nil || views[1].Printer.ID != printerB {
		t.Fatalf("slot 2 = %+v, want the printer reporting 10.0.0.115", views[1])
	}

	if client, ok := held.ClientFor(printerA); !ok || client == nil {
		t.Fatal("a bound printer has no client")
	}
}

// TestUnmatchedSlotSaysSoAndBindsLater is the state the operator asked for: a host no
// visible printer reports is not an error, and it binds the moment one does.
func TestUnmatchedSlotSaysSoAndBindsLater(t *testing.T) {
	t.Parallel()

	held := New(defaults(), specs(1, "http://10.0.0.200"), prusalink.Options{})
	held.Bind(reported(), names())

	view := held.Views(nil, nil)[0]
	if view.State != StateUnbound || view.Status != StatusUnbound {
		t.Fatalf("slot 1 = %+v, want the unbound state with its sentence", view)
	}

	if _, ok := held.ClientFor(printerA); ok {
		t.Fatal("an unbound slot answers a client")
	}

	// The printer starts reporting the address the slot names.
	held.Bind(map[string]string{printerA: "10.0.0.200"}, names())

	if again := held.Views(nil, nil)[0]; again.State != StateBound || again.Printer.ID != printerA {
		t.Fatalf("the slot did not bind when the printer reported its address: %+v", again)
	}
}

// TestDuplicateHostRefusesTheLaterSlot is PMC-03's rule: one address serves one printer, so
// a second slot naming the same host is refused by name, and the first keeps working.
func TestDuplicateHostRefusesTheLaterSlot(t *testing.T) {
	t.Parallel()

	held := New(defaults(), specs(1, "http://10.0.0.114", 3, "HTTP://10.0.0.114/"), prusalink.Options{})
	held.Bind(reported(), names())

	views := held.Views(nil, nil)

	if views[0].State != StateBound {
		t.Fatalf("slot 1 = %+v, want it bound: the earlier slot keeps the address", views[0])
	}

	later := views[2]
	if later.State != StateRefused || later.Reason == nil || later.Reason.Code != prusalink.ReasonDuplicate {
		t.Fatalf("slot 3 = %+v, want a duplicate refusal", later)
	}

	if !strings.Contains(later.Reason.Sentence, "slot 1") {
		t.Fatalf("the refusal is %q, and it must name the slot that holds the address", later.Reason.Sentence)
	}

	// A refused duplicate never dials.
	if _, ok := held.ClientFor(printerB); ok {
		t.Fatal("a printer no slot names answers a client")
	}
}

// TestRefusedAddressIsASlotState is FR-125: a refused address is a value on its slot, and
// the module still holds five of them.
func TestRefusedAddressIsASlotState(t *testing.T) {
	t.Parallel()

	held := New(defaults(),
		specs(1, "https://10.0.0.114", 2, "http://10.0.0.115:8080", 3, "http://10.0.0.116?x=1", 4, "http://user@10.0.0.117", 5, "http://printer_.local"),
		prusalink.Options{},
	)

	views := held.Views(nil, nil)

	want := map[int]string{
		1: prusalink.ReasonScheme,
		2: prusalink.ReasonPort,
		3: prusalink.ReasonQuery,
		4: prusalink.ReasonUserinfo,
		5: prusalink.ReasonHost,
	}

	for _, view := range views {
		if view.State != StateRefused || view.Reason == nil {
			t.Errorf("slot %d = %+v, want a refusal", view.Slot, view)
			continue
		}

		if view.Reason.Code != want[view.Slot] {
			t.Errorf("slot %d refused with %s, want %s", view.Slot, view.Reason.Code, want[view.Slot])
		}

		if view.Prefs.Enabled {
			t.Errorf("slot %d is enabled and its address is refused", view.Slot)
		}
	}

	if reason := held.OffReason(); reason == nil {
		t.Fatal("five refused slots answer no module-level reason")
	}
}

// TestPrepHintIsAnUnusedVisibleAddress is the prepopulate hint of FR-123: an empty slot is
// offered a visible printer's reported address that no slot holds, and never one that is
// already taken.
func TestPrepHintIsAnUnusedVisibleAddress(t *testing.T) {
	t.Parallel()

	held := New(defaults(), specs(1, "http://10.0.0.114"), prusalink.Options{})
	held.Bind(reported(), names())

	visible := []PrinterRef{{ID: printerA, Name: nameA}, {ID: printerB, Name: nameB}}
	views := held.Views(visible, reported())

	if views[0].SuggestedHost != "" {
		t.Fatalf("a configured slot carries a hint (%q)", views[0].SuggestedHost)
	}

	// 10.0.0.114 is held by slot 1, so the only free address is the other printer's.
	for _, view := range views[1:] {
		if view.State != StateEmpty {
			t.Fatalf("slot %d = %+v", view.Slot, view)
		}

		if view.SuggestedHost != "10.0.0.115" {
			t.Fatalf("slot %d hint = %q, want the visible printer's unused address", view.Slot, view.SuggestedHost)
		}
	}

	// With every visible address taken, there is nothing honest to suggest.
	full := New(defaults(), specs(1, "http://10.0.0.114", 2, "http://10.0.0.115"), prusalink.Options{})
	full.Bind(reported(), names())

	for _, view := range full.Views(visible, reported())[2:] {
		if view.SuggestedHost != "" {
			t.Fatalf("slot %d suggests %q, and every visible address is already held", view.Slot, view.SuggestedHost)
		}
	}
}

// TestPrefsDefaultsComeFromTheManifest is FR-126's first half: a bridge starts on the
// manifest's values.
func TestPrefsDefaultsComeFromTheManifest(t *testing.T) {
	t.Parallel()

	held := New(Defaults{HeadRead: true, FullRead: false, DailyMB: 500}, specs(1, "http://10.0.0.114"), prusalink.Options{})
	held.Bind(reported(), names())

	want := Prefs{Enabled: true, HeadRead: true, FullRead: false, DailyMB: 500}

	if got, ok := held.PrefsFor(printerA); !ok || got != want {
		t.Fatalf("prefs = %+v (present %t), want %+v", got, ok, want)
	}
}

// TestPrefsOverrideAndPersist is FR-126's second half: an operator's four values replace the
// defaults, and they are what the next answer reports.
func TestPrefsOverrideAndPersist(t *testing.T) {
	t.Parallel()

	held := New(defaults(), specs(1, "http://10.0.0.114"), prusalink.Options{})
	held.Bind(reported(), names())

	want := Prefs{Enabled: true, HeadRead: false, FullRead: true, DailyMB: 40}

	if got, ok, err := held.SetPrefs(1, want, nil); !ok || err != nil || got != want {
		t.Fatalf("SetPrefs = %+v (present %t), want %+v", got, ok, want)
	}

	if got, _ := held.PrefsFor(printerA); got != want {
		t.Fatalf("prefs after the change = %+v, want %+v", got, want)
	}

	// A switched-off bridge answers no client, which is the whole of what "off" means.
	if _, ok, err := held.SetPrefs(1, Prefs{Enabled: false, DailyMB: 40}, nil); !ok || err != nil {
		t.Fatalf("slot 1 could not be switched off: present=%t err=%v", ok, err)
	}

	if _, ok := held.ClientFor(printerA); ok {
		t.Fatal("a switched-off bridge answers a client")
	}
}

// TestAnEmptySlotCannotBeSwitchedOn holds the one refusal SetPrefs makes: there is nothing
// to read on a slot with no address.
func TestAnEmptySlotCannotBeSwitchedOn(t *testing.T) {
	t.Parallel()

	held := New(defaults(), nil, prusalink.Options{})

	got, ok, err := held.SetPrefs(2, Prefs{Enabled: true, HeadRead: true, DailyMB: 500}, nil)
	if !ok {
		t.Fatal("slot 2 is not a slot")
	}

	if err == nil {
		t.Fatal("switching on a slot with no address was accepted")
	}

	if got.Enabled {
		t.Fatal("an empty slot was switched on")
	}
}

// TestBudgetIsClampedOnRestoreAndChange holds the clamp the settings decode applies: a stored
// or submitted budget outside 1 to 10240 becomes the nearest bound rather than being refused.
func TestBudgetIsClampedOnRestoreAndChange(t *testing.T) {
	t.Parallel()

	clamp := func(mb int) (int, bool) {
		switch {
		case mb < 1:
			return 1, true
		case mb > 10240:
			return 10240, true
		}

		return mb, false
	}

	held := New(defaults(), specs(1, "http://10.0.0.114"), prusalink.Options{})

	held.Restore(map[int]Prefs{1: {Enabled: true, HeadRead: true, DailyMB: 999999}}, clamp)

	if got, _ := held.Prefs(1); got.DailyMB != 10240 {
		t.Fatalf("restored budget = %d, want the ceiling", got.DailyMB)
	}

	if _, _, err := held.SetPrefs(1, Prefs{Enabled: true, DailyMB: 0}, clamp); err != nil {
		t.Fatalf("the change was refused: %v", err)
	}

	if got, _ := held.Prefs(1); got.DailyMB != 1 {
		t.Fatalf("changed budget = %d, want the floor", got.DailyMB)
	}
}

// TestOnePrinterTakesOneSlot holds the binding's own guard: two slots cannot both be bound to
// one printer, because a printer reports one address.
func TestOnePrinterTakesOneSlot(t *testing.T) {
	t.Parallel()

	held := New(defaults(), specs(1, "http://10.0.0.114", 2, "http://printer-a.lan"), prusalink.Options{})

	held.Bind(map[string]string{printerA: "10.0.0.114"}, names())

	bound := 0

	for _, view := range held.Views(nil, nil) {
		if view.State == StateBound {
			bound++
		}
	}

	if bound != 1 {
		t.Fatalf("%d slots are bound to one printer", bound)
	}
}
