package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/deviceapi"
)

// const fileA is the file every print test starts from.
const fileA = "usb/rich/fence/FENCEP~1.GCO"

// nonceFor reads the confirmation GET /file issues for one file, which is the only way a print
// starts.
func nonceFor(t *testing.T, held *harness, principal, printerID, path string) string {
	t.Helper()

	answer := decodeInto[fileAnswer](t, held.call(http.MethodGet, "/file",
		"printer="+printerID+"&path="+path, principal, nil))

	if answer.Printable.Confirmation == nil || answer.Printable.Confirmation.Nonce == "" {
		t.Fatalf("GET /file issued no confirmation: %+v", answer.Printable)
	}

	return answer.Printable.Confirmation.Nonce
}

// press sends one print request and answers the recorder its refusal or its answer was written to.
func (held *harness) press(principal, printerID, path, nonce string) *httptest.ResponseRecorder {
	body, err := json.Marshal(map[string]string{"printer": printerID, "path": path, "nonce": nonce})
	if err != nil {
		held.t.Fatalf("encode the body: %v", err)
	}

	return held.call(http.MethodPost, "/print", "", principal, string(body))
}

// TestPrintNeedsConfirmation is FR-57's five refusals: no nonce, a stale one, one issued for
// another caller, another printer, and another file version. In every case the fake print sink
// records nothing.
func TestPrintNeedsConfirmation(t *testing.T) {
	held := newHarness(t)

	// 1. No nonce at all.
	recorded := held.press(alice, printerA, fileA, "")
	code, body := recorded.Code, recorded.Body.String()
	if code != http.StatusBadRequest {
		t.Fatalf("a press with no nonce answered %d: %s", code, body)
	}

	// 2. A nonce that was never issued.
	recorded = held.press(alice, printerA, fileA, "not-a-nonce")
	code, body = recorded.Code, recorded.Body.String()
	if code != http.StatusConflict || !strings.Contains(body, "CONFIRMATION_STALE") {
		t.Fatalf("a press with a made-up nonce answered %d: %s", code, body)
	}

	// 3. A nonce issued to another caller. dave may change this module and may operate printer A,
	// so the confirmation is the only thing that decides.
	aliceNonce := nonceFor(t, held, alice, printerA, fileA)
	recorded = held.press(dave, printerA, fileA, aliceNonce)
	code, body = recorded.Code, recorded.Body.String()
	if code != http.StatusConflict || !strings.Contains(body, "CONFIRMATION_STALE") {
		t.Fatalf("a press by another caller answered %d: %s", code, body)
	}

	// 4. A nonce issued for another printer.
	bNonce := nonceFor(t, held, alice, printerB, "usb/models/benchy.gcode")
	recorded = held.press(alice, printerA, fileA, bNonce)
	code, body = recorded.Code, recorded.Body.String()
	if code != http.StatusConflict || !strings.Contains(body, "CONFIRMATION_STALE") {
		t.Fatalf("a press for another printer answered %d: %s", code, body)
	}

	// 5. A nonce issued for an older version of the file: the same path, a new size.
	stale := nonceFor(t, held, alice, printerA, fileA)

	doc, err := held.store.Read(printerA)
	if err != nil {
		t.Fatalf("read the document: %v", err)
	}

	record := doc.Files[fileA]
	record.SizeBytes++
	record.Version = ""
	doc.Files[fileA] = record

	if err = held.store.Write(printerA, doc); err != nil {
		t.Fatalf("write the document: %v", err)
	}

	if err = held.app.walk.Reload(printerA); err != nil {
		t.Fatalf("reload the printer: %v", err)
	}

	recorded = held.press(alice, printerA, fileA, stale)
	code, body = recorded.Code, recorded.Body.String()
	if code != http.StatusConflict || !strings.Contains(body, "CONFIRMATION_STALE") {
		t.Fatalf("a press for an older version answered %d: %s", code, body)
	}

	if got := held.fleet.printed(); got != 0 {
		t.Fatalf("%d commands reached the printer, want none", got)
	}
}

// TestPrintOneCommandPerConfirmation is FR-57's single use: two presses with one nonce yield one
// command, and the second is refused.
func TestPrintOneCommandPerConfirmation(t *testing.T) {
	held := newHarness(t)

	nonce := nonceFor(t, held, alice, printerA, fileA)

	recorded := held.press(alice, printerA, fileA, nonce)
	code, body := recorded.Code, recorded.Body.String()
	if code != http.StatusOK {
		t.Fatalf("the first press answered %d: %s", code, body)
	}

	recorded = held.press(alice, printerA, fileA, nonce)
	code, body = recorded.Code, recorded.Body.String()
	if code != http.StatusConflict || !strings.Contains(body, "CONFIRMATION_STALE") {
		t.Fatalf("the second press answered %d: %s", code, body)
	}

	if got := held.fleet.printed(); got != 1 {
		t.Fatalf("%d commands reached the printer, want one", got)
	}
}

// TestPrintGuardRefusalNamesThePrinterWord is §10.3: the fake printer at BUSY is refused by the
// guard, the body carries the printer's own word, and no command is sent.
func TestPrintGuardRefusalNamesThePrinterWord(t *testing.T) {
	held := newHarness(t)

	nonce := nonceFor(t, held, alice, printerA, fileA)

	held.fleet.mu.Lock()
	device := held.fleet.devices[printerA]
	device.State["/state"] = json.RawMessage(`"BUSY"`)
	held.fleet.devices[printerA] = device
	held.fleet.mu.Unlock()

	recorded := held.press(alice, printerA, fileA, nonce)
	code, body := recorded.Code, recorded.Body.String()
	if code != http.StatusConflict {
		t.Fatalf("a press on a BUSY printer answered %d: %s", code, body)
	}

	if !strings.Contains(body, "PRINT_REFUSED") {
		t.Fatalf("the refusal is %s, want PRINT_REFUSED", body)
	}

	if !strings.Contains(body, `"printer_word":"BUSY"`) {
		t.Fatalf("the refusal does not quote the printer's own word: %s", body)
	}

	if got := held.fleet.printed(); got != 0 {
		t.Fatalf("%d commands reached a printer that would refuse them", got)
	}
}

// TestPrintFileGone is FR-98: a refusal whose re-stat answers no entry is FILE_GONE, and the
// folder is queued for a completed read.
func TestPrintFileGone(t *testing.T) {
	held := newHarness(t)

	nonce := nonceFor(t, held, alice, printerA, fileA)

	// The printer refuses the start, and the file is no longer on the stick when it is re-statted.
	held.fleet.mu.Lock()
	held.fleet.printErr = deviceapi.ErrPrintRefused
	held.fleet.listings[printerA+"|"+fileA] = deviceapi.Listing{}
	held.fleet.mu.Unlock()

	recorded := held.press(alice, printerA, fileA, nonce)
	code, body := recorded.Code, recorded.Body.String()
	if code != http.StatusConflict {
		t.Fatalf("the press answered %d: %s", code, body)
	}

	if !strings.Contains(body, "FILE_GONE") {
		t.Fatalf("the answer is %s, want FILE_GONE", body)
	}

	if got := held.app.walk.DirtyFolders(printerA); got != 0 {
		t.Fatalf("the print's folder was recorded as dirty, and no print ran: %d", got)
	}
}

// TestPrintReadBack is §9.10: the answer carries the state read **after** the send, and the job id
// comes from device.jobs rather than from the module.
func TestPrintReadBack(t *testing.T) {
	held := newHarness(t)

	nonce := nonceFor(t, held, alice, printerA, fileA)

	// The printer answers the command by starting a job and reporting PRINTING.
	held.fleet.mu.Lock()
	device := held.fleet.devices[printerA]
	device.State["/state"] = json.RawMessage(`"FINISHED"`)
	held.fleet.devices[printerA] = device
	held.fleet.jobs[printerA] = jobsOf(printerA, fileA)
	held.fleet.mu.Unlock()

	recorded := held.press(alice, printerA, fileA, nonce)
	code, body := recorded.Code, recorded.Body.String()
	if code != http.StatusOK {
		t.Fatalf("the press answered %d: %s", code, body)
	}

	printed := decodeInto[printAnswer](t, recorded)

	if printed.Outcome != "sent" {
		t.Fatalf("the outcome is %q, want sent", printed.Outcome)
	}

	if printed.PrinterState != "FINISHED" {
		t.Fatalf("the state is %q, want the one read back after the send", printed.PrinterState)
	}

	if printed.JobID == nil || *printed.JobID != "018f3a5e-0000-7000-8000-0000000000aa" {
		t.Fatalf("the job id is %v, want the host's own UUID from device.jobs", printed.JobID)
	}

	if printed.DeviceJobID == nil || *printed.DeviceJobID != "8891" {
		t.Fatalf("the device job id is %v, want the printer's own number", printed.DeviceJobID)
	}

	if printed.ReadAt.IsZero() || time.Since(printed.ReadAt) > time.Minute {
		t.Fatalf("the read_at is %v, want the moment of the read", printed.ReadAt)
	}
}

// TestPrintViewerIsRefused is §10.1's fourth step: the caller's own operate answer decides, and a
// person who may change the module but not that printer is refused.
func TestPrintViewerIsRefused(t *testing.T) {
	held := newHarness(t)

	// carol may not operate printer A, so GET /file issues her no confirmation at all.
	file := decodeInto[fileAnswer](t, held.call(http.MethodGet, "/file", "printer="+printerA+"&path="+fileA, carol, nil))

	if file.Printable.Allowed || file.Printable.Confirmation != nil {
		t.Fatalf("carol was offered a confirmation: %+v", file.Printable)
	}

	if file.Printable.Reason == nil || *file.Printable.Reason != reasonNotPermitted {
		t.Fatalf("carol's row reason is %v, want %q", file.Printable.Reason, reasonNotPermitted)
	}

	// alice's nonce, pressed by carol, is refused for the caller rather than for the module.
	nonce := nonceFor(t, held, alice, printerA, fileA)

	recorded := held.press(carol, printerA, fileA, nonce)
	code, body := recorded.Code, recorded.Body.String()
	if code != http.StatusForbidden {
		t.Fatalf("carol's press answered %d: %s", code, body)
	}

	if got := held.fleet.printed(); got != 0 {
		t.Fatalf("%d commands were sent for a refused press", got)
	}
}

// TestPrintMissingGrant is §10.1's third step: the module's own grant is checked before the
// caller's, because a module without operate would be refused by the host after the page offered
// the button.
func TestPrintMissingGrant(t *testing.T) {
	held := newHarness(t)

	// The grant answer is cached for sixty seconds by design, so this test asks the host every time
	// rather than waiting out a clock.
	held.app.fleet.SetTTL(0)

	nonce := nonceFor(t, held, alice, printerA, fileA)

	held.access.mu.Lock()
	held.access.module[printerA] = false
	held.access.mu.Unlock()

	recorded := held.press(alice, printerA, fileA, nonce)
	code, body := recorded.Code, recorded.Body.String()
	if code != http.StatusConflict || !strings.Contains(body, "GRANT_MISSING") {
		t.Fatalf("a press without the module's grant answered %d: %s", code, body)
	}
}

// nonceBindsEverything pins the four fields the nonce covers, one at a time: the caller, the
// printer, the path and the version.
func TestNonceBindsEverything(t *testing.T) {
	store, err := newNonceStore()
	if err != nil {
		t.Fatalf("build the nonce store: %v", err)
	}

	fields := nonceFields{Principal: alice, PrinterID: printerA, Path: fileA, Version: "v1"}
	token := store.Issue(fields)

	if token == "" {
		t.Fatal("no confirmation was issued")
	}

	// A copy of the same fields is accepted once.
	if err = store.Spend(token, fields); err != nil {
		t.Fatalf("the confirmation was refused: %v", err)
	}

	// And a second time is refused: single use.
	if err = store.Spend(token, fields); err == nil {
		t.Fatal("the same confirmation was spent twice")
	}

	for name, change := range map[string]nonceFields{
		"another caller":  {Principal: bob, PrinterID: printerA, Path: fileA, Version: "v1"},
		"another printer": {Principal: alice, PrinterID: printerB, Path: fileA, Version: "v1"},
		"another path":    {Principal: alice, PrinterID: printerA, Path: fileA + ".bak", Version: "v1"},
		"another version": {Principal: alice, PrinterID: printerA, Path: fileA, Version: "v2"},
	} {
		fresh := store.Issue(fields)

		if err = store.Spend(fresh, change); err == nil {
			t.Errorf("a confirmation was spent for %s", name)
		}
	}
}

// TestNonceExpires pins the five minutes: a confirmation older than that is stale, which is what the
// dialog says when it lapses.
func TestNonceExpires(t *testing.T) {
	store, err := newNonceStore()
	if err != nil {
		t.Fatalf("build the nonce store: %v", err)
	}

	fields := nonceFields{Principal: alice, PrinterID: printerA, Path: fileA, Version: "v1", Issued: time.Now().UTC().Add(-6 * time.Minute)}
	token := store.Issue(fields)

	if err = store.Spend(token, fields); err == nil {
		t.Fatal("a six-minute-old confirmation was accepted")
	}
}
