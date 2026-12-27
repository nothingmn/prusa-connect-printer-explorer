package main

import (
	"errors"
	"net/http"
	"strings"

	"github.com/prusa3d/prusa-connect/sdk/fault"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/prusalink"
)

// getThumbnailRoute is GET /thumbnail: the preview the printer renders from one file, relayed
// from PrusaLink, or a named refusal when PrusaLink is not configured for that printer
// (PMC-02).
//
// # Two sources, and only one of them is this route
//
// When PrusaLink is configured for this printer and answering, this route fetches
// `/thumb/l/{storage}/{name}` with the module's own Digest credentials and relays the PNG to a
// caller who may view that printer. When it is not, the answer is 503 `PREVIEW_UNAVAILABLE`
// with the sentence naming both ways forward, and the **bundle's image element then requests
// the host's own device thumbnail route** with the caller's own session: an operator sees the
// picture, a viewer sees the placeholder naming the reason.
//
// # A 404 is the only signal of *no picture*, and only after a successful resolve
//
// On a 404 the route makes the printer's own resolve call and fetches the path the printer
// names, so a wrong guess becomes a corrected picture rather than a wrong absence. A resolve
// that fails is `PREVIEW_UNAVAILABLE`, never `NO_THUMBNAIL` (FR-91, R-2).
//
// # Nothing is stored
//
// Not in the index, not on disk, not in a log: the picture exists only for the in-flight
// response. The `has_thumbnail` hint lives in memory beside the publisher, keyed by printer and
// version, and never enters the snapshot (TestThumbnailLeavesTheIndexAlone).
func getThumbnailRoute(w http.ResponseWriter, r *http.Request) {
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

	filePath := strings.TrimSpace(query.Get("path"))

	printer, ok := current.resolvePrinter(w, r, principal, strings.TrimSpace(query.Get("printer")), filePath)
	if !ok {
		return
	}

	snapshot, present := current.publisher.Get(printer.ID)
	if !present || snapshot == nil {
		refuse(w, r, FileNotFound.New("there is no file at that path on a printer this account can see").
			With(fieldPath(filePath)))

		return
	}

	record, present := snapshot.File(filePath)
	if !present {
		refuse(w, r, FileNotFound.New("there is no file at that path on a printer this account can see").
			With(fieldPath(filePath)))

		return
	}

	if !current.previewFor(printer.ID) {
		refuse(w, r, PreviewUnavailable.New(previewSentence).
			With(fault.StringParam("printer", printer.ID)))

		return
	}

	storage, inside, err := prusalink.StoragePath(record.Path)
	if err != nil {
		refuse(w, r, PreviewUnavailable.New(previewSentence).
			With(fault.StringParam("printer", printer.ID)))

		return
	}

	// The folder part of the path, and the printer's own name for the file, which is what a
	// thumbnail path takes.
	folder := folderPart(inside)
	guessed := prusalink.ThumbnailPath(storage, folder, record.ShortName)

	contentType, err := current.picture(r, printer.ID, guessed, storage, record.ShortName, w)
	switch {
	case err == nil:
		current.hints.Set(index.HintKey(printer.ID, record.Version), index.HintPresent)

		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
	case errors.Is(err, prusalink.ErrNotFound):
		// The resolve: the printer's own name for the picture, fetched rather than guessed.
		client, bound := current.bridges.ClientFor(printer.ID)
		if !bound {
			refuse(w, r, PreviewUnavailable.New(previewSentence).
				With(fault.StringParam("printer", printer.ID)))

			return
		}

		named, resolveErr := client.Resolve(r.Context(), storage, record.ShortName)
		if resolveErr != nil {
			refuse(w, r, PreviewUnavailable.New(previewSentence).
				With(fault.StringParam("printer", printer.ID)))

			return
		}

		contentType, err = current.picture(r, printer.ID, named, storage, record.ShortName, w)
		if err != nil {
			if errors.Is(err, prusalink.ErrNotFound) {
				current.hints.Set(index.HintKey(printer.ID, record.Version), index.HintAbsent)

				refuse(w, r, NoThumbnail.New("this file has no preview").
					With(fieldPath(record.Path)))

				return
			}

			refuse(w, r, PreviewUnavailable.New(previewSentence).
				With(fault.StringParam("printer", printer.ID)))

			return
		}

		current.hints.Set(index.HintKey(printer.ID, record.Version), index.HintPresent)

		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
	default:
		refuse(w, r, PreviewUnavailable.New(previewSentence).
			With(fault.StringParam("printer", printer.ID)))
	}
}

// previewSentence names both routes, so the bundle can fall back to the host's device route
// and a person reading the body knows why the box is empty.
const previewSentence = "the preview needs PrusaLink configured for this printer, or the operator permission on it; " +
	"without PrusaLink the page asks the host's own device thumbnail route with your session"

// previewFor reports whether an enabled bridge is bound to this printer, which is the whole of
// whether this route can relay: the preview comes from the printer's own PrusaLink, and a
// printer no bridge addresses has none to relay (PMC-03, FR-91).
func (a *app) previewFor(printerID string) bool {
	if a.bridges == nil || a.enrich == nil {
		return false
	}

	return a.bridges.Bound(printerID)
}

// picture streams one thumbnail path into a buffer, so a failure can still become a named
// refusal: the bytes are written to the response only when the printer answered.
func (a *app) picture(r *http.Request, printerID, thumbnailPath, storage, name string, w http.ResponseWriter) (string, error) {
	client, bound := a.bridges.ClientFor(printerID)
	if !bound {
		return "", prusalink.ErrOffline
	}

	held := &bufferWriter{}

	contentType, err := client.Picture(r.Context(), thumbnailPath, held)
	if err != nil {
		return "", err
	}

	if _, err = w.Write(held.Bytes()); err != nil {
		return "", err
	}

	return contentType, nil
}

// folderPart is the part of a storage-internal path before its last segment.
func folderPart(inside string) string {
	at := strings.LastIndexByte(inside, '/')
	if at < 0 {
		return ""
	}

	return inside[:at]
}

// bufferWriter collects a picture's bytes so a relayed response can be written whole: a
// printer that answers half a picture and then fails must not leave a truncated image in a
// caller's browser.
type bufferWriter struct{ held []byte }

// Write appends one chunk.
func (b *bufferWriter) Write(chunk []byte) (int, error) {
	b.held = append(b.held, chunk...)

	return len(chunk), nil
}

// Bytes is the picture.
func (b *bufferWriter) Bytes() []byte { return b.held }
