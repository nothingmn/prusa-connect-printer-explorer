package main

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/fault"
)

// getPrinterStateRoute is GET /printer-state: one device.get as the caller, of the printer that
// file belongs to.
//
// It never touches the index and never stores what it read (data-model §11.1). A host that does
// not answer is PRINTER_UNREACHABLE, and the page prints *the printer did not answer, so its
// state is unknown* (FR-92) rather than a stale word.
func getPrinterStateRoute(w http.ResponseWriter, r *http.Request) {
	current := runningApp()
	if current == nil {
		refuse(w, r, NotConfigured.New("the host has not sent this module its settings yet"))

		return
	}

	principal, ok := principalOf(w, r)
	if !ok {
		return
	}

	query := r.URL.Query()

	printer, ok := current.resolvePrinter(w, r, principal,
		strings.TrimSpace(query.Get("printer")), strings.TrimSpace(query.Get("path")))
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), fleetReadTimeout)
	defer cancel()

	device, err := current.fleet.Get(ctx, principal, printer.ID)
	if err != nil {
		refuse(w, r, PrinterUnreachable.New(err.Error()).
			With(fault.StringParam("printer", printer.ID)))

		return
	}

	answer(w, http.StatusOK, stateAnswer{State: device.State, ReadAt: time.Now().UTC()})
}
