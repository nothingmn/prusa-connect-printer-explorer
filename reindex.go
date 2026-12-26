package main

import (
	"net/http"
	"strings"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/fault"
)

// reindexRoute is POST /reindex: the operator's rebuild trigger.
//
// Behind `operate_resource` (asked by `mutating`, before this handler runs), it queues a full
// pass for every enabled printer the caller can see, or for the one named — resolved as the
// caller, so a printer they cannot see answers exactly as one that does not exist. It writes
// nothing to a printer (FR-71, FR-72), and its answer is a read of the enabled set it queued.
func reindexRoute(w http.ResponseWriter, r *http.Request) {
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
	}

	// An empty body is every printer, which is the question this route exists to ask.
	if r.ContentLength != 0 {
		if err := decode(w, r, &body); err != nil {
			refuse(w, r, BadRequest.New(err.Error()))

			return
		}
	}

	now := time.Now().UTC()

	queued := make([]queuedPrinter, 0, 4)

	if named := strings.TrimSpace(body.Printer); named != "" {
		printer, ok := current.resolvePrinter(w, r, principal, named, "")
		if !ok {
			return
		}

		enabled, _ := current.enabledFor(printer.ID)
		if !enabled || !current.walk.Queue(printer.ID) {
			refuse(w, r, PrinterNotEnabled.New("that printer is not enabled for this extension, so nothing was queued").
				With(fault.StringParam("printer", printer.ID)))

			return
		}

		queued = append(queued, queuedPrinter{ID: printer.ID, Name: printer.Name, QueuedAt: now})
	} else {
		scoped, ok := current.scoped(w, r, principal)
		if !ok {
			return
		}

		for _, printer := range scoped {
			if !current.walk.Queue(printer.ID) {
				continue
			}

			queued = append(queued, queuedPrinter{ID: printer.ID, Name: printer.Name, QueuedAt: now})
		}
	}

	answer(w, http.StatusOK, reindexAnswer{Queued: queued, Count: len(queued)})
}
