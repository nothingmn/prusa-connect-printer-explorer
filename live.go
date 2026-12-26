package main

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/deviceapi"
	"github.com/prusa3d/prusa-connect/sdk/fault"
)

// getLiveRoute is GET /live: band B only — the printer record, the running job, and the
// *identity* of the file the job names.
//
// One device.get and one device.jobs as the caller, then the index. No folder read, no
// enrichment, and **no raw metadata document**: band C is fetched once from GET /file and
// re-fetched only when the version here changes (FR-105, §9.7).
func getLiveRoute(w http.ResponseWriter, r *http.Request) {
	current := runningApp()
	if current == nil {
		refuse(w, r, NotConfigured.New("the host has not sent this module its settings yet"))

		return
	}

	principal, ok := principalOf(w, r)
	if !ok {
		return
	}

	printerID := strings.TrimSpace(r.URL.Query().Get("printer"))

	printer, ok := current.resolvePrinter(w, r, principal, printerID, "")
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

	jobs, err := current.fleet.Jobs(ctx, principal, printer.ID)
	if err != nil {
		refuse(w, r, PrinterUnreachable.New(err.Error()).
			With(fault.StringParam("printer", printer.ID)))

		return
	}

	// The refresh also updates the last-known record, which is how /files stays a record read.
	current.fleet.RememberDevice(device, jobs.Current, time.Now().UTC())
	current.walk.SetPrinting(printer.ID, jobs.Current != nil)

	grant, ok := current.grantOf(w, r, printer.ID)
	if !ok {
		return
	}

	held := liveAnswer{
		Printer: livePrinter{
			ID:        device.ID,
			Name:      device.Name,
			Model:     device.Model,
			Firmware:  device.Firmware,
			State:     device.State,
			Connected: device.Connected,
			Storage:   current.storageOf(printer.ID),
			Index:     current.indexLine(printer.ID),
			Grant:     grant,
		},
	}

	if jobs.Current == nil {
		// Not printing: the pane draws band B alone and no file group at all (FR-103).
		answer(w, http.StatusOK, held)

		return
	}

	held.Job = liveJobOf(*jobs.Current)

	if snapshot, present := current.publisher.Get(printer.ID); present && snapshot != nil {
		filePath := strings.TrimPrefix(jobs.Current.Path, "/")

		held.File = &liveFile{PrinterID: printer.ID, Path: filePath}
		held.Job.Path = filePath

		if record, found := snapshot.File(filePath); found {
			held.File.Version = record.Version
			held.File.Present = true
		}
	}

	answer(w, http.StatusOK, held)
}

// liveJobOf renders the print on the bed.
func liveJobOf(job deviceapi.Job) *liveJob {
	return &liveJob{
		ID:                   job.ID,
		DeviceJobID:          job.DeviceJobID,
		State:                job.State,
		Progress:             job.Progress,
		TimeRemainingSeconds: job.TimeRemaining,
		Started:              job.Started.UTC(),
		Path:                 strings.TrimPrefix(job.Path, "/"),
		DisplayName:          job.DisplayName,
	}
}
