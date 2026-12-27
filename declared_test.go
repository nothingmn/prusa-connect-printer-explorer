package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEveryDialIsDeclared is R3 and R4: the only package that opens a socket is internal/prusalink,
// and the one egress entry in module.yaml is the option that address comes from. A second dial site
// would be a connection the operator never approved.
func TestEveryDialIsDeclared(t *testing.T) {
	held := newHarness(t)
	_ = held

	dials := []string{"http.Client{", ".Do(request)", "net.Dial", "net.DialTimeout"}

	violations := map[string][]string{}

	err := filepath.WalkDir(".", func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			// The SDK checkout, the browser bundle and the module cache are not this module's code.
			if entry.Name() == ".core" || entry.Name() == "node_modules" || entry.Name() == "ui" || entry.Name() == ".git" {
				return filepath.SkipDir
			}

			return nil
		}

		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		source, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}

		for _, dial := range dials {
			if strings.Contains(string(source), dial) {
				violations[dial] = append(violations[dial], path)
			}
		}

		return nil
	})
	if err != nil {
		t.Fatalf("walk the tree: %v", err)
	}

	for dial, files := range violations {
		for _, path := range files {
			if strings.HasPrefix(path, "internal/prusalink/") {
				continue
			}

			t.Errorf("%s dials (%q), and internal/prusalink is the only package that may", path, dial)
		}
	}

	// The dial site is declared: one egress entry per slot, each naming the option that
	// slot's address comes from. Five slots, five declarations, no sixth entry.
	held2 := parsedManifest(t)

	want := []string{"prusalink_url", "prusalink2_url", "prusalink3_url", "prusalink4_url", "prusalink5_url"}

	if len(held2.Egress) != len(want) {
		t.Fatalf("egress has %d entries, want one per PrusaLink slot (%d)", len(held2.Egress), len(want))
	}

	for at, option := range want {
		if held2.Egress[at].Option != option {
			t.Fatalf("egress entry %d names %q, want %q", at+1, held2.Egress[at].Option, option)
		}
	}
}

// TestManifestDeclarationsResolve is MR-4 and R16: every option key, permission, check and egress
// option appears in the code, so the manifest's prose is a claim about behaviour rather than a
// description of an intention.
func TestManifestDeclarationsResolve(t *testing.T) {
	held := parsedManifest(t)

	code := treeOf(t)

	for _, option := range held.Options {
		if !strings.Contains(code, "`json:\""+option.Key+"\"`") {
			t.Errorf("option %q is declared and no struct field carries it", option.Key)
		}
	}

	for _, permission := range held.Permissions {
		switch permission {
		case "observe":
			if !strings.Contains(code, "deviceapi.NewClient") {
				t.Error("the observe permission is declared and nothing reads the fleet")
			}
		case "operate":
			if !strings.Contains(code, "ActionOperate") || !strings.Contains(code, "Print(") {
				t.Error("the operate permission is declared and nothing acts on a printer")
			}
		}
	}

	for _, check := range held.Checks {
		if !strings.Contains(code, `actionOperateResource = "`+check+`"`) {
			t.Errorf("check %q is declared and routes.go asks about another action", check)
		}
	}

	for _, egress := range held.Egress {
		if !strings.Contains(code, "`json:\""+egress.Option+"\"`") {
			t.Errorf("the egress entry names %q, and no field reads that option", egress.Option)
		}
	}
}

// TestNoEventsPublished holds the publication-only rule: this module subscribes to four types and
// the fifth, and publishes none, so no call emits an event and the manifest carries no events key.
func TestNoEventsPublished(t *testing.T) {
	code := treeOf(t)

	for _, publish := range []string{"bus.emit", "bus.Emit", "eventsapi.Publish", "busapi.Publish"} {
		if strings.Contains(code, publish) {
			t.Errorf("the tree calls %q, and this module publishes no event", publish)
		}
	}

	if strings.Contains(manifestText(t), "\nevents:") {
		t.Fatal("module.yaml declares events, and this module publishes none")
	}

	// And the five types it does subscribe to are asked for in one list.
	for _, wanted := range []string{
		"event.TypeDeviceFilesChanged",
		"event.TypeDeviceStoragesChanged",
		"event.TypeDeviceJobStarted",
		"event.TypeDeviceJobSettled",
		"event.TypeDeviceRecordChanged",
	} {
		if !strings.Contains(code, wanted) {
			t.Errorf("nothing subscribes to %s", wanted)
		}
	}
}

// TestGrantRequestIsRenderedVerbatim is FR-74: the paste-ready request for one printer, with the
// device id and this instance's subject substituted. The golden string is here so a rewording is a
// red test rather than a page printing something nobody can paste.
func TestGrantRequestIsRenderedVerbatim(t *testing.T) {
	held := newHarness(t)

	want := `curl -s -X POST "http://localhost:8080/api/v1/grants/device/` + printerA + `" \` + "\n" +
		`  -H 'content-type: application/json' \` + "\n" +
		`  -d '{"relation":"operator","subject":"sink:` + namespace + `"}'`

	held.access.mu.Lock()
	held.access.module[printerA] = false
	held.access.mu.Unlock()

	list := decodeInto[printerList](t, held.call(http.MethodGet, "/printers", "", alice, nil))

	for _, row := range list.Printers {
		if row.ID != printerA {
			continue
		}

		if row.Grant.Held {
			t.Fatal("the grant is missing and the row says it is held")
		}

		if row.Grant.Request == nil {
			t.Fatal("the row carries no request, and a missing grant is the one thing a person acts on")
		}

		if *row.Grant.Request != want {
			t.Fatalf("the request is\n%s\nwant\n%s", *row.Grant.Request, want)
		}

		if row.Grant.Subject != subject {
			t.Fatalf("the subject is %q, want %q", row.Grant.Subject, subject)
		}

		return
	}

	t.Fatalf("the row for %s is not in the list", printerA)
}

// TestGateAndSendAskTheSameVerb is §10.3: the verb the guard asks about is the verb
// deviceapi.Print sends for a file already on the printer — `core.command.start_print`.
func TestGateAndSendAskTheSameVerb(t *testing.T) {
	if guardVerb != "core.command.start_print" {
		t.Fatalf("the gate asks about %q, and deviceapi.Print on a file already on the printer sends core.command.start_print", guardVerb)
	}

	held := newHarness(t)

	if !held.app.guard.Allows([]string{guardVerb}, driverXBuddy, "FINISHED", guardVerb) {
		t.Fatal("the shipped capture refuses start_print from FINISHED, which is the reference printer's resting state")
	}

	if held.app.guard.Allows([]string{guardVerb}, driverXBuddy, "BUSY", guardVerb) {
		t.Fatal("the shipped capture accepts start_print in BUSY")
	}
}

// treeOf answers every Go file of this module's own code, joined, for the source-walking gates.
func treeOf(t *testing.T) string {
	t.Helper()

	var held strings.Builder

	err := filepath.WalkDir(".", func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			if entry.Name() == ".core" || entry.Name() == "node_modules" || entry.Name() == "ui" || entry.Name() == ".git" {
				return filepath.SkipDir
			}

			return nil
		}

		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			// This module's own code, and not the tests of it: a test that names a forbidden call in
			// its own assertion would otherwise match itself.
			return nil
		}

		source, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}

		held.Write(source)
		held.WriteByte('\n')

		return nil
	})
	if err != nil {
		t.Fatalf("walk the tree: %v", err)
	}

	return held.String()
}

// TestTheSwapWaitsForTheDeepReads is FR-121's third condition, and the wiring it depends on: a
// staged generation is swapped in only when every eligible `.bgcode` version in it has been read.
//
// The walk asks one question — `DeepDone` — and the enrichment worker answers it. A scheduler
// built without it answers itself yes (`internal/walk/pass.go`: a nil gate returns true), so a
// rebuild goes live with none of its files opened and every page draws a file whose settings were
// never read. That is what this build did until this test existed: the gate was never passed in.
func TestTheSwapWaitsForTheDeepReads(t *testing.T) {
	source, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatalf("read main.go: %v", err)
	}

	for _, wanted := range []string{"DeepDone:", "next.enrich.Complete"} {
		if !strings.Contains(string(source), wanted) {
			t.Fatalf("main.go does not carry %q: a staged generation would swap in before its deep reads landed", wanted)
		}
	}
}
