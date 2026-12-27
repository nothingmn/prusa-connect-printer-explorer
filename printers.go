package main

import (
	"errors"
	"net/http"
	"strings"

	"github.com/prusa3d/prusa-connect/sdk/fault"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/fleet"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/walk"
)

// errNoStore is a start with no data directory: nothing can be kept, so every write refuses.
var errNoStore = errors.New("this instance was granted no data directory, so nothing can be kept")

// listPrintersRoute is GET /printers: the caller's printer list, each with its enabled flag,
// state word, connection and index line.
//
// A caller who can see no printer gets an empty list and a count of zero, which is an answer
// and not an error (FR-104).
func listPrintersRoute(w http.ResponseWriter, r *http.Request) {
	current := runningApp()
	if current == nil {
		refuse(w, r, NotConfigured.New("the host has not sent this module its settings yet"))

		return
	}

	principal, ok := principalOf(w, r)
	if !ok {
		return
	}

	visible, ok := current.visible(w, r, principal)
	if !ok {
		return
	}

	list, ok := current.printers(w, r, principal, visible)
	if !ok {
		return
	}

	answer(w, http.StatusOK, list)
}

// setPrinterEnabledRoute is POST /printers: switch one printer's indexing on or off.
//
// The order is the one that costs nothing to get right and everything to get wrong: the
// resource gate (which `mutating` asked before this handler ran), the per-printer question,
// the resolve, the store write, and only then the scheduler. A store that cannot be written
// refuses and nothing changes.
func setPrinterEnabledRoute(w http.ResponseWriter, r *http.Request) {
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
		ID      string `json:"id"`
		Enabled *bool  `json:"enabled"`
	}

	if err := decode(w, r, &body); err != nil {
		refuse(w, r, BadRequest.New(err.Error()))

		return
	}

	if strings.TrimSpace(body.ID) == "" || body.Enabled == nil {
		refuse(w, r, BadRequest.New("this route reads id and enabled, such as {\"id\":\"<device id>\",\"enabled\":false}"))

		return
	}

	printer, ok := current.resolvePrinter(w, r, principal, strings.TrimSpace(body.ID), "")
	if !ok {
		return
	}

	// The resource gate alone would let any caller who holds operate_resource on this module
	// switch on a printer they cannot act on, so the per-printer question is asked as well.
	if !current.mayOperate(w, r, principal, printer.ID) {
		return
	}

	if *body.Enabled {
		if setting := strings.TrimSpace(current.settings.Printer); setting != "" && setting != printer.ID {
			refuse(w, r, SettingExcludesPrinter.New(
				"the printer setting names another printer, so this one cannot be switched on").
				With(fault.StringParam("printer", printer.ID)))

			return
		}
	}

	if err := current.setEnabled(printer.ID, *body.Enabled); err != nil {
		refuse(w, r, StoreFailed.New(err.Error()))

		return
	}

	// The answer is the caller's own list, filtered: a mutation's body is a read (R11).
	visible, ok := current.visible(w, r, principal)
	if !ok {
		return
	}

	list, ok := current.printers(w, r, principal, visible)
	if !ok {
		return
	}

	answer(w, http.StatusOK, list)
}

// setEnabled writes one printer's switch, and only then starts or stops that printer.
func (a *app) setEnabled(printerID string, on bool) error {
	if a.store == nil {
		return errNoStore
	}

	if err := a.store.SetEnabled(printerID, on); err != nil {
		return err
	}

	// The store was written first, so a refusal above changed nothing at all.
	a.reconcile()

	return nil
}

// printers renders the caller's list, with every question one row asks answered from the
// caches of §9.2.
func (a *app) printers(
	w http.ResponseWriter, r *http.Request, principal string, visible []fleet.Printer,
) (printerList, bool) {
	held := printerList{Printers: make([]printerRow, 0, len(visible)), Count: len(visible)}

	for _, printer := range visible {
		row, ok := a.printerRow(w, r, principal, printer)
		if !ok {
			return printerList{}, false
		}

		if row.Enabled {
			held.EnabledCount++
		}

		held.Printers = append(held.Printers, row)
	}

	return held, true
}

// printerRow renders one printer, and answers false when a question it asks could not be
// answered: a row whose grant or toggle state is unknown is not drawn as though it were known.
func (a *app) printerRow(
	w http.ResponseWriter, r *http.Request, principal string, printer fleet.Printer,
) (printerRow, bool) {
	grant, ok := a.grantOf(w, r, printer.ID)
	if !ok {
		return printerRow{}, false
	}

	canToggle, ok := a.operateAnswer(w, r, principal, printer.ID)
	if !ok {
		return printerRow{}, false
	}

	enabled, reason := a.enabledFor(printer.ID)

	row := printerRow{
		ID:        printer.ID,
		Name:      printer.Name,
		Model:     printer.Model,
		Firmware:  printer.Firmware,
		State:     a.stateWord(printer),
		Connected: printer.Connected,
		Enabled:   enabled,
		Index:     a.indexLine(printer.ID),
		Storage:   a.storageOf(printer.ID),
		Grant:     grant,
		CanToggle: canToggle,
	}

	if !enabled {
		row.Reason = pointerOf(reason)
	}

	return row, true
}

// grantOf answers this module's own grant on one printer, with the paste-ready request when it
// is missing (FR-74).
func (a *app) grantOf(w http.ResponseWriter, r *http.Request, printerID string) (grantLine, bool) {
	held, ok := a.moduleOperates(w, r, printerID)
	if !ok {
		return grantLine{}, false
	}

	return a.grantLineFor(printerID, held), true
}

// grantLineFor renders one grant answer.
func (a *app) grantLineFor(printerID string, held bool) grantLine {
	line := grantLine{Held: held}

	if held {
		return line
	}

	line.Subject = subject
	line.Request = pointerOf(grantRequest(connectBase, printerID))

	return line
}

// stateWord is the printer's own word: the last-known record's when this module has observed
// one, and the device listing's own reading otherwise. It is quoted, never interpreted.
func (a *app) stateWord(printer fleet.Printer) string {
	if known, present := a.fleet.Record(printer.ID); present && known.State != "" {
		return known.State
	}

	return printer.State
}

// storageOf is one printer's storage state as the scheduler holds it.
func (a *app) storageOf(printerID string) string {
	if state, known := a.walk.StateOf(printerID); known && state.Storage != "" {
		return state.Storage
	}

	return index.StorageMounted
}

// indexLine is one printer's index, from the snapshot a request reads.
//
// `building` is the snapshot's own walk state, which the walk sets from the pass's two sets:
// a pass is walking while a folder it discovered is unread, and idle the moment every one has
// been read (PMC-07). A generation's figures travel beside it.
func (a *app) indexLine(printerID string) indexLine {
	generation := walk.Generation{}

	if a.walk != nil {
		generation = a.walk.GenerationOf(printerID)
	}

	snapshot, present := a.publisher.Get(printerID)
	if !present || snapshot == nil {
		return indexLine{
			State:         index.WalkIdle,
			Generation:    generation.Generation,
			FullPassAt:    utcOf(&generation.FullPassAt),
			RebuildStaged: generation.Staged,
		}
	}

	held := indexLine{
		State:         snapshot.Walk.State,
		Files:         len(snapshot.Files),
		Folders:       snapshot.Folders,
		Deferred:      snapshot.Deferred,
		Building:      snapshot.Walk.State == index.WalkWalking,
		Generation:    generation.Generation,
		FullPassAt:    utcOf(&generation.FullPassAt),
		RebuildStaged: generation.Staged,
	}

	if !snapshot.CompletedAt.IsZero() {
		at := snapshot.CompletedAt.UTC()
		held.CompletedAt = &at
	}

	if held.FullPassAt != nil && held.FullPassAt.IsZero() {
		held.FullPassAt = nil
	}

	return held
}
