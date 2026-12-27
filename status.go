package main

import (
	"net/http"
	"time"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/enrich"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/prusalink"
)

// contractMajor is the contract version this module speaks, which is module.yaml's
// contract_major and the handshake's own number held together by a test.
const contractMajor = 1

// getStatusRoute is GET /status: counters per printer and module-wide (FR-96, FR-111).
//
// It carries no file content, no path and no credential, and every figure is computed over the
// caller's visible **and enabled** set: a viewer who sees one of two printers gets one row and a
// total of one (R10). This is the route that answers *did it download my files*.
func getStatusRoute(w http.ResponseWriter, r *http.Request) {
	current := runningApp()
	if current == nil {
		refuse(w, r, NotConfigured.New("the host has not sent this module its settings yet"))

		return
	}

	principal, ok := principalOf(w, r)
	if !ok {
		return
	}

	scoped, ok := current.scoped(w, r, principal)
	if !ok {
		return
	}

	held := statusAnswer{
		Build: buildLine{
			Version:     string(release),
			Contract:    contractMajor,
			StoreSchema: index.SchemaVersion,
			Repository:  repository,
		},
		Printers: make([]statusPrinter, 0, len(scoped)),
		Totals:   statusTotals{Printers: len(scoped)},
	}

	off := current.enrichOff()
	if off != nil {
		held.Totals.OffReason = pointerOf(off.Sentence)
	}

	held.Totals.EnrichOn = off == nil

	for _, printer := range scoped {
		row, ok := current.statusRow(w, r, printer.ID, printer.Name)
		if !ok {
			return
		}

		held.Printers = append(held.Printers, row)

		held.Totals.Files += row.Files
		held.Totals.RawDocuments += row.Enrich.Head.Requests + row.Enrich.Full.Requests
		held.Totals.Requests += row.Enrich.Head.Requests + row.Enrich.Full.Requests
		held.Totals.Bytes += row.Enrich.Head.Bytes + row.Enrich.Full.Bytes
	}

	answer(w, http.StatusOK, held)
}

// statusRow renders one printer's counters, and answers false when a question it asks could not
// be answered — in which case it has written the refusal.
func (a *app) statusRow(w http.ResponseWriter, r *http.Request, printerID, name string) (statusPrinter, bool) {
	grant, ok := a.grantOf(w, r, printerID)
	if !ok {
		return statusPrinter{}, false
	}

	row := statusPrinter{
		ID:         printerID,
		Name:       name,
		Storage:    a.storageOf(printerID),
		Connection: index.ConnectionConnected,
		Grant:      grant,
	}

	// The generation: which build is live, when its full pass completed, and whether a rebuild
	// is being built beside it (PMC-06).
	if a.walk != nil {
		generation := a.walk.GenerationOf(printerID)

		row.Generation = generation.Generation
		row.RebuildStaged = generation.Staged

		if !generation.FullPassAt.IsZero() {
			at := generation.FullPassAt.UTC()
			row.FullPassAt = &at
		}
	}

	if snapshot, present := a.publisher.Get(printerID); present && snapshot != nil {
		row.Files = len(snapshot.Files)
		row.Folders = snapshot.Folders
		row.Deferred = snapshot.Deferred
		row.Connection = snapshot.Connection

		if !snapshot.CompletedAt.IsZero() {
			at := snapshot.CompletedAt.UTC()
			row.LastCompletedRead = &at
		}

		row.Enrich.SpentTodayBytes = snapshot.Enrich.SpentToday[enrich.DayKey(time.Now())]
	}

	// The sweep's own instant lives in the scheduler's record, not in the snapshot: it is the one
	// figure /status reads from the data directory.
	if a.store != nil {
		if walked, err := a.store.ReadWalk(printerID); err == nil && !walked.LastSweep.IsZero() {
			at := walked.LastSweep.UTC()
			row.LastCompletedSweep = &at
		}
	}

	row.Enrich.BudgetDayUTC = enrich.DayKey(time.Now())
	row.Enrich.DailyBudgetBytes = int64(a.settings.dailyMiB()) * 1024 * 1024

	if a.enrich != nil {
		counters := a.enrich.Counters(printerID)

		row.Enrich.Head = sourceLine{Requests: counters.Head.Requests, Bytes: counters.Head.Bytes}
		row.Enrich.Full = sourceLine{Requests: counters.Full.Requests, Bytes: counters.Full.Bytes}
		row.Enrich.QueueDepth = counters.QueueDepth
		row.Enrich.Skipped = counters.Skipped
	}

	if off := a.enrichOff(); off != nil {
		row.Enrich.OffReason = pointerOf(off.Sentence)
	}

	return row, true
}

// enrichOff is why enrichment is not reading, and nil when it is.
func (a *app) enrichOff() *prusalink.OffReason {
	if a.enrich == nil {
		return nil
	}

	return a.enrich.OffReason()
}
