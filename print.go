package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/deviceapi"
	"github.com/prusa3d/prusa-connect/sdk/fault"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/guard"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// guardVerb is the one verb this module sends, and the one the gate asks about. It is a const
// here so the gate and the send cannot drift apart: `deviceapi.Print` on a file already on the
// printer sends `core.command.start_print`, and the test that pins that is
// TestGateAndSendAskTheSameVerb.
const guardVerb = string(guard.Verb)

// startPrintRoute is POST /print: start one print, behind a confirmation.
//
// The order is the design's §10.1, and every step of it exists because skipping it was a defect
// somewhere:
//
//  1. operate_resource      the caller may act on this module at all — asked by `mutating`
//  2. resolvePrinter        invisible == nonexistent
//  3. moduleOperates        409 GRANT_MISSING, the paste-ready request on the page
//  4. mayOperate            403 NOT_PERMITTED
//  5. the nonce             409 CONFIRMATION_STALE, burned **before** the send
//  6. device.get            502 PRINTER_UNREACHABLE — the state re-read at the send
//  7. the guard             409 PRINT_REFUSED, quoting the printer's own word
//  8. device.print          no retry, ever
//  9. device.jobs           the read-back the answer is made of
func startPrintRoute(w http.ResponseWriter, r *http.Request) {
	current := runningApp()
	if current == nil {
		refuse(w, r, NotConfigured.New("the host has not sent this module its settings yet"))

		return
	}

	principal, ok := principalOf(w, r)
	if !ok {
		return
	}

	var body struct {
		Printer string `json:"printer"`
		Path    string `json:"path"`
		Nonce   string `json:"nonce"`
	}

	if err := decode(w, r, &body); err != nil {
		refuse(w, r, BadRequest.New(err.Error()))

		return
	}

	if strings.TrimSpace(body.Path) == "" || strings.TrimSpace(body.Nonce) == "" {
		refuse(w, r, BadRequest.New("this route reads printer, path and nonce; open the file again for a fresh confirmation"))

		return
	}

	printer, ok := current.resolvePrinter(w, r, principal, strings.TrimSpace(body.Printer), strings.TrimSpace(body.Path))
	if !ok {
		return
	}

	// 3. The module's own grant: a module without operate on that device would be refused by
	// the host, and the page would have offered a button that cannot work.
	granted, ok := current.moduleOperates(w, r, printer.ID)
	if !ok {
		return
	}

	if !granted {
		refuse(w, r, GrantMissing.New("this module has no operator grant on that printer yet").
			With(fault.StringParam("printer", printer.ID)))

		return
	}

	// 4. The caller's own right, which is a different question from the module's.
	if !current.mayOperate(w, r, principal, printer.ID) {
		return
	}

	snapshot, present := current.publisher.Get(printer.ID)
	if !present || snapshot == nil {
		refuse(w, r, FileNotFound.New("there is no file at that path on a printer this account can see").
			With(fieldPath(body.Path)))

		return
	}

	record, present := snapshot.File(strings.TrimSpace(body.Path))
	if !present {
		refuse(w, r, FileNotFound.New("there is no file at that path on a printer this account can see").
			With(fieldPath(body.Path)))

		return
	}

	// 5. The confirmation, burned first and atomically: one confirmation yields at most one
	// command, and a double press cannot produce a second.
	if err := current.nonces.Spend(body.Nonce, nonceFields{
		Principal: principal,
		PrinterID: printer.ID,
		Path:      record.Path,
		Version:   record.Version,
	}); err != nil {
		refuse(w, r, ConfirmationStale.New(
			"that confirmation is spent, has lapsed, or was issued for another caller, printer or file version"))

		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), fleetReadTimeout)
	defer cancel()

	// 6. The state re-read at the send, not at the open: what the printer says now is the only
	// word the guard may act on (FR-54, FR-56).
	device, err := current.fleet.Get(ctx, principal, printer.ID)
	if err != nil {
		refuse(w, r, PrinterUnreachable.New(err.Error()).
			With(fault.StringParam("printer", printer.ID)))

		return
	}

	current.fleet.RememberDevice(device, nil, time.Now().UTC())

	// 7. The guard: the capability must be declared, and the state must accept the verb.
	if !current.guard.Allows(device.Capabilities, device.Driver, device.State, guardVerb) {
		refuse(w, r, PrintRefused.New("Not sent. The printer reports "+wordOr(device.State)+".").
			With(fault.StringParam("printer_word", wordOr(device.State))))

		return
	}

	// 8. The one command. No retry: a refusal ends it, and the answer says which refusal.
	started, err := current.fleet.Print(ctx, printer.ID, record.Path)
	if err != nil {
		current.refusePrint(w, r, ctx, printer.ID, *record, err)

		return
	}

	_ = started

	// 9. The read-back: the state and the job the host reports after the send, which is what the
	// answer is made of (R11).
	after, err := current.fleet.Get(ctx, principal, printer.ID)
	if err != nil {
		refuse(w, r, PrinterUnreachable.New(err.Error()).
			With(fault.StringParam("printer", printer.ID)))

		return
	}

	jobs, err := current.fleet.Jobs(ctx, principal, printer.ID)
	if err != nil {
		refuse(w, r, PrinterUnreachable.New(err.Error()).
			With(fault.StringParam("printer", printer.ID)))

		return
	}

	current.fleet.RememberDevice(after, jobs.Current, time.Now().UTC())
	current.walk.SetPrinting(printer.ID, jobs.Current != nil)

	held := printAnswer{Outcome: "sent", PrinterState: after.State, ReadAt: time.Now().UTC()}

	if jobs.Current != nil {
		// The host's own UUID for the print, which is the key the history dedupes on, and the
		// printer's own number beside it — the number on the printer's screen.
		held.JobID = pointerOf(jobs.Current.ID)
		held.DeviceJobID = pointerOf(jobs.Current.DeviceJobID)
	}

	answer(w, http.StatusOK, held)
}

// refusePrint answers one refused send, and re-stats the file once (§10.5).
//
// The three outcomes are the table's, and each says one thing to the person: the file is still
// there and the printer would not take the command; the file is gone, so there is nothing to print
// and its folder is queued for a completed read; or the re-stat itself failed, in which case
// nothing is guessed about the file.
func (a *app) refusePrint(
	w http.ResponseWriter, r *http.Request, ctx context.Context, printerID string,
	record index.FileRecord, err error,
) {
	_, present, statErr := a.fleet.Stat(ctx, printerID, record.Path)

	switch {
	case statErr != nil:
		refuse(w, r, PrinterUnreachable.New(
			"Not sent. The printer did not answer, so this page cannot say whether the file is still there.").
			With(fault.StringParam("printer", printerID)))

		return
	case !present:
		// The folder is queued for a completed read, and the row goes then (FR-98, FR-23).
		a.walk.QueueFolder(printerID, record.Folder)

		refuse(w, r, FileGone.New("Not sent. That file is no longer on the stick, so there is nothing to print.").
			With(fieldPath(record.Path)))

		return
	}

	sentence := "Not sent. The printer did not accept the command."

	switch {
	case errors.Is(err, deviceapi.ErrPrintFailed):
		sentence = "Not sent. The printer took the command and could not start the print."
	case errors.Is(err, deviceapi.ErrPrintRefused):
		sentence = "Not sent. The printer did not accept the command."
	}

	refuse(w, r, PrintRefused.New(sentence).
		With(fault.StringParam("printer_word", printerWord(err))))
}

// printerWord is the printer's own words out of one refusal, and a plain sentence for a
// refusal that carried none.
func printerWord(err error) string {
	if err == nil {
		return "no reason given"
	}

	said := strings.TrimSpace(err.Error())

	if at := strings.LastIndex(said, ": "); at >= 0 && at+2 < len(said) {
		said = said[at+2:]
	}

	if said == "" {
		return "no reason given"
	}

	return said
}

// wordOr is one state word, and a phrase for a printer that reported none.
func wordOr(word string) string {
	if strings.TrimSpace(word) == "" {
		return "no state this build reads"
	}

	return word
}

// directoryOf is the folder one storage-prefixed path sits in, which is what a re-stat queues.
func directoryOf(filePath string) string {
	cleaned := strings.Trim(strings.TrimSpace(filePath), "/")

	at := strings.LastIndexByte(cleaned, '/')
	if at < 0 {
		return ""
	}

	return cleaned[:at]
}
