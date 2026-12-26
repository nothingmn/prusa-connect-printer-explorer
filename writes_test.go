package main

import (
	"net/http"
	"os"
	"testing"
)

// TestEveryMutatingRouteAsks is MR-9 and R7 by shape, not by name: every non-GET registration
// refuses a caller who may not change this module, with the one code, and the module's own
// documents are byte-identical afterwards.
func TestEveryMutatingRouteAsks(t *testing.T) {
	held := newHarness(t)

	before := held.digest()

	for _, one := range table() {
		if one.method == http.MethodGet {
			continue
		}

		recorded := held.call(one.method, one.pattern, "", bob, `{"id":"`+printerA+`","enabled":false}`)

		if recorded.Code != http.StatusForbidden {
			t.Errorf("%s %s answered %d for a viewer, want 403", one.method, one.pattern, recorded.Code)
		}

		if got := faultCode(t, recorded); got != "NOT_PERMITTED" {
			t.Errorf("%s %s answered %q, want NOT_PERMITTED", one.method, one.pattern, got)
		}
	}

	if after := held.digest(); after != before {
		t.Fatalf("a refused write changed the data directory: %s then %s", before, after)
	}

	if held.fleet.printed() != 0 {
		t.Fatalf("a command reached the printer from a refused request")
	}
}

// digest is one digest over every document in the data directory, so a test can prove a refused
// request changed nothing at all.
func (h *harness) digest() string {
	sum := ""

	entries, err := os.ReadDir(h.dir)
	if err != nil {
		h.t.Fatalf("read the data directory: %v", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		sum += entry.Name() + sha256Of(h.t, h.dir+"/"+entry.Name())
	}

	printers, err := os.ReadDir(h.dir + "/printers")
	if err != nil {
		h.t.Fatalf("read the printers directory: %v", err)
	}

	for _, printer := range printers {
		for _, name := range []string{"index.json", "enrich.json", "doc.json"} {
			path := h.dir + "/printers/" + printer.Name() + "/" + name
			if _, statErr := os.Stat(path); statErr == nil {
				sum += path + sha256Of(h.t, path)
			}
		}
	}

	return sum
}

// TestToggleSwitchesOnePrinterOffAndSurvives is §9.4: a toggle writes the store first, the row
// says why it is off, and the answer is the caller's own list.
func TestToggleSwitchesOnePrinterOffAndSurvives(t *testing.T) {
	held := newHarness(t)

	recorded := held.call(http.MethodPost, "/printers", "", alice, `{"id":"`+printerB+`","enabled":false}`)
	if recorded.Code != http.StatusOK {
		t.Fatalf("the toggle answered %d: %s", recorded.Code, recorded.Body.String())
	}

	list := decodeInto[printerList](t, recorded)

	if list.Count != 2 || list.EnabledCount != 1 {
		t.Fatalf("the answer holds %d printers and %d enabled, want two and one", list.Count, list.EnabledCount)
	}

	for _, row := range list.Printers {
		if row.ID != printerB {
			continue
		}

		if row.Enabled {
			t.Fatal("the printer was switched off and its row says enabled")
		}

		if row.Reason == nil || *row.Reason != reasonOperator {
			t.Fatalf("the row's reason is %v, want %q", row.Reason, reasonOperator)
		}
	}

	// Off is stored as an absence of "on", which is what makes it survive a restart.
	off, err := held.store.Enabled()
	if err != nil {
		t.Fatalf("read the enabled set: %v", err)
	}

	if !off[printerB] {
		t.Fatal("the printer is off and the stored set does not say so")
	}

	if !held.app.walk.Enabled(printerA) || held.app.walk.Enabled(printerB) {
		t.Fatalf("the scheduler holds %v, and only the switched-on printer belongs in it", held.app.walk.Printers())
	}

	// Switching it back on removes the entry rather than storing true.
	recorded = held.call(http.MethodPost, "/printers", "", alice, `{"id":"`+printerB+`","enabled":true}`)
	if recorded.Code != http.StatusOK {
		t.Fatalf("switching back on answered %d: %s", recorded.Code, recorded.Body.String())
	}

	off, err = held.store.Enabled()
	if err != nil {
		t.Fatalf("read the enabled set: %v", err)
	}

	if off[printerB] {
		t.Fatal("the printer is on and the stored set still says it is off")
	}
}

// TestToggleOnlyVisible is R14: a write touches only a visible target, and an invisible one answers
// exactly as a printer that does not exist — with nothing written.
func TestToggleOnlyVisible(t *testing.T) {
	held := newHarness(t)

	enabledBefore := held.digestOf("enabled.json")

	invisible := held.call(http.MethodPost, "/printers", "", bob, `{"id":"`+printerB+`","enabled":true}`)
	if invisible.Code != http.StatusForbidden && invisible.Code != http.StatusNotFound {
		t.Fatalf("a viewer toggling an invisible printer answered %d, want 403 or 404", invisible.Code)
	}

	// carol may change this module, so the resolve is what decides.
	nowhere := held.call(http.MethodPost, "/printers", "", carol, `{"id":"0f0e6671-0000-4000-8000-00000000ffff","enabled":true}`)
	if nowhere.Code != http.StatusNotFound {
		t.Fatalf("a nonexistent printer answered %d, want 404", nowhere.Code)
	}

	held.access.mu.Lock()
	held.access.may[carol] = map[string]bool{printerA: true}
	held.access.mu.Unlock()

	hidden := held.call(http.MethodPost, "/printers", "", carol, `{"id":"`+printerB+`","enabled":true}`)
	if hidden.Code != http.StatusNotFound {
		t.Fatalf("an invisible printer answered %d, want 404", hidden.Code)
	}

	if after := held.digestOf("enabled.json"); after != enabledBefore {
		t.Fatalf("a refused toggle changed enabled.json: %s then %s", enabledBefore, after)
	}
}

// digestOf answers one document's digest, or an empty string for one that is not there.
func (h *harness) digestOf(name string) string {
	path := h.dir + "/" + name

	if _, err := os.Stat(path); err != nil {
		return ""
	}

	return sha256Of(h.t, path)
}

// TestReindexOnlyVisible is R14: a named printer the caller cannot see answers as a nonexistent
// one, and nothing is queued.
func TestReindexOnlyVisible(t *testing.T) {
	held := newHarness(t)

	invisible := held.call(http.MethodPost, "/reindex", "", carol, `{"printer":"`+printerB+`"}`)
	if invisible.Code != http.StatusNotFound {
		t.Fatalf("reindex of an invisible printer answered %d, want 404", invisible.Code)
	}

	// alice can see it, so the same request queues it.
	held.access.mu.Lock()
	held.access.may[carol] = map[string]bool{printerA: true}
	held.access.mu.Unlock()

	visible := held.call(http.MethodPost, "/reindex", "", alice, `{"printer":"`+printerB+`"}`)
	if visible.Code != http.StatusOK {
		t.Fatalf("reindex of a visible printer answered %d: %s", visible.Code, visible.Body.String())
	}

	queued := decodeInto[reindexAnswer](t, visible)

	if queued.Count != 1 || queued.Queued[0].ID != printerB {
		t.Fatalf("reindex queued %+v, want the one printer", queued.Queued)
	}
}

// TestReindexNotEnabled is §9.11: a printer that is not enabled answers PRINTER_NOT_ENABLED and
// queues nothing.
func TestReindexNotEnabled(t *testing.T) {
	held := newHarness(t)

	if err := held.app.setEnabled(printerB, false); err != nil {
		t.Fatalf("switch the printer off: %v", err)
	}

	recorded := held.call(http.MethodPost, "/reindex", "", alice, `{"printer":"`+printerB+`"}`)

	if recorded.Code != http.StatusConflict {
		t.Fatalf("reindex of a disabled printer answered %d, want 409", recorded.Code)
	}

	if got := faultCode(t, recorded); got != "PRINTER_NOT_ENABLED" {
		t.Fatalf("reindex of a disabled printer answered %q, want PRINTER_NOT_ENABLED", got)
	}
}

// TestEnabledSetByAbsence is FR-108 and FR-78: with no enabled.json at all, every printer the
// module can see is enabled, indexed and served. A fresh install indexes everything.
func TestEnabledSetByAbsence(t *testing.T) {
	held := newHarness(t)

	if _, err := os.Stat(held.dir + "/enabled.json"); err == nil {
		t.Fatal("the harness wrote an enabled.json, and an absent one is the default state")
	}

	for _, printer := range held.app.walk.Printers() {
		if !held.app.walk.Enabled(printer) {
			t.Fatalf("printer %s is not in the rotation, and an absent enabled.json means on", printer)
		}
	}

	list := decodeInto[printerList](t, held.call(http.MethodGet, "/printers", "", alice, nil))
	if list.EnabledCount != 2 {
		t.Fatalf("enabled count is %d, want both printers on", list.EnabledCount)
	}
}

// TestSettingExcludesPrinter is §9.4 step 3: a printer the `printer` setting excludes cannot be
// switched on, and its row says so.
func TestSettingExcludesPrinter(t *testing.T) {
	held := newHarness(t)

	held.app.settings.Printer = printerA

	recorded := held.call(http.MethodPost, "/printers", "", alice, `{"id":"`+printerB+`","enabled":true}`)

	if recorded.Code != http.StatusConflict {
		t.Fatalf("switching on an excluded printer answered %d, want 409", recorded.Code)
	}

	if got := faultCode(t, recorded); got != "SETTING_EXCLUDES_PRINTER" {
		t.Fatalf("the refusal is %q, want SETTING_EXCLUDES_PRINTER", got)
	}

	list := decodeInto[printerList](t, held.call(http.MethodGet, "/printers", "", alice, nil))

	for _, row := range list.Printers {
		if row.ID == printerB && (row.Reason == nil || *row.Reason != reasonSetting) {
			t.Fatalf("the excluded printer's reason is %v, want %q", row.Reason, reasonSetting)
		}
	}
}
