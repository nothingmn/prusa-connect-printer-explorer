// The codes this module refuses a caller with.
//
// A refusal a person or a client can see is a registered code, never a bare
// English sentence. The code is what a client switches on, and the English sentence
// travels beside it so a log line and an untranslated screen still read.
//
// Registering a code takes its documentation with it: what went wrong, what the
// caller should do, whether the same request can work again, and the parameters the
// sentence names. The sdk refuses a registration without them.
package main

import (
	"net/http"

	"github.com/prusa3d/prusa-connect/sdk/fault"
)

// faultDomain is the first half of every code below. It is this module's namespace,
// which the host derived from the Go module path, so no other author can register a
// code under it. The sdk refuses the core namespace, which keeps this module's codes
// apart from the server's.
//
//nolint:gochecknoglobals // a domain built once at start-up; a const cannot hold one.
var faultDomain = mustDomain(namespace)

// mustDomain builds one domain or stops the process: a module whose codes cannot be
// registered cannot answer a caller at all, and finding that out at start beats
// finding it out at the first refusal.
func mustDomain(name string) fault.Domain {
	held, err := fault.NewDomain(name)
	if err != nil {
		panic(err)
	}

	return held
}

// The codes this module raises. Add a code here, and nowhere else, so the list a
// client branches on is one file.
//
//nolint:gochecknoglobals // definitions built once at start-up.
var (
	// RouteNotFound is a path this module does not serve. There is no catch-all
	// registration, so this is answered by the host's mux only if one is ever added;
	// it stays registered because a refusal with no code is not a refusal.
	RouteNotFound = fault.Register(faultDomain, "ROUTE_NOT_FOUND", http.StatusNotFound, fault.Document(
		"This module does not serve that path",
		"Read openapi.json. Every path in it is relative to the mount the operator gave this module.",
		fault.RetryNever,
		fault.ShowDetail,
		"path",
	))

	// NotConfigured is a route reached before the host has sent this module its settings. It is
	// a state and not a fault: the process is up, the manifest is installed, and the one call
	// that carries the operator's config block has not arrived yet.
	NotConfigured = fault.Register(faultDomain, "NOT_CONFIGURED", http.StatusServiceUnavailable, fault.Document(
		"the host has not sent this module its settings yet",
		"Send the request again once the module has started. If it keeps answering this, the module was installed without its config block.",
		fault.RetryAllowed,
		fault.ShowDetail,
	))

	// StoreFailed is a document the module's own data directory would not take. It is a
	// refusal of the request and never a silent success: a route that changed its answer in
	// memory and answered 2xx would look right until the next restart undid it.
	StoreFailed = fault.Register(faultDomain, "STORE_FAILED", http.StatusInternalServerError, fault.Document(
		"This module's data directory would not take the change",
		"Read the module's log for the document that failed. Nothing was changed.",
		fault.RetryAllowed,
		fault.ShowDetail,
		"reason",
	))

	// NoPrincipal is a route reached without the host naming who is calling. Every
	// route here answers a person, and an answer built for nobody is one that might
	// name a printer that person may not see, so it is refused.
	NoPrincipal = fault.Register(faultDomain, "NO_PRINCIPAL", http.StatusUnauthorized, fault.Document(
		"This route answers a signed-in person and the request named none",
		"Call it through the Prusa Connect server, which resolves the caller before it makes the call.",
		fault.RetryNever,
		fault.ShowDetail,
	))

	// NotPermitted is a caller the host says may not act: on this module, or on that
	// printer. Both are one refusal because the person reading it is told the same
	// thing.
	NotPermitted = fault.Register(faultDomain, "NOT_PERMITTED", http.StatusForbidden, fault.Document(
		"This account may not make that change",
		"Ask an administrator for the operator permission on this printer, which is the class that starts prints and switches indexing on.",
		fault.RetryNever,
		fault.ShowDetail,
	))

	// AccessUnknown is a question about the caller the host could not answer. A
	// question with no answer is a refusal, never a pass (FR-70).
	AccessUnknown = fault.Register(faultDomain, "ACCESS_UNKNOWN", http.StatusServiceUnavailable, fault.Document(
		"This module could not ask the server what this account may do",
		"Send the request again. If it keeps answering this, the Connect server is not answering access.check.",
		fault.RetryAllowed,
		fault.ShowDetail,
	))

	// FleetUnavailable is a read the host could not answer, in a route whose answer
	// would otherwise be built from this module's own memory. It is a refusal rather
	// than a widened read: a failed question cannot become "show everything".
	FleetUnavailable = fault.Register(faultDomain, "FLEET_UNAVAILABLE", http.StatusServiceUnavailable, fault.Document(
		"The printer list this account may see could not be read from the server",
		"Send the request again. If it keeps answering this, the Connect server is not answering device.list.",
		fault.RetryAllowed,
		fault.ShowDetail,
	))

	// PrinterNotFound is a printer that does not exist or that this caller may not
	// see. The two are deliberately one code and one body (FR-68).
	PrinterNotFound = fault.Register(faultDomain, "PRINTER_NOT_FOUND", http.StatusNotFound, fault.Document(
		"There is no printer by that id that this account can see",
		"Read GET /printers for the printers this account can see.",
		fault.RetryNever,
		fault.ShowDetail,
		"printer",
	))

	// FileNotFound is a path held by no printer this caller can see: unknown and
	// invisible answer identically.
	FileNotFound = fault.Register(faultDomain, "FILE_NOT_FOUND", http.StatusNotFound, fault.Document(
		"There is no file at that path on a printer this account can see",
		"The path is the listing's own, without a leading slash. Read GET /files for the files this account can see.",
		fault.RetryNever,
		fault.ShowDetail,
		"path",
	))

	// AmbiguousPath is a path two visible printers both hold and no printer given.
	AmbiguousPath = fault.Register(faultDomain, "AMBIGUOUS_PATH", http.StatusConflict, fault.Document(
		"That path exists on more than one printer, so the printer must be named",
		"Send printer=<device id> beside path. The page always does.",
		fault.RetryNever,
		fault.ShowDetail,
		"path",
	))

	// GrantMissing is this module's own missing grant on one printer. It is the
	// paste-ready request on the page, and no amount of retrying clears it.
	GrantMissing = fault.Register(faultDomain, "GRANT_MISSING", http.StatusConflict, fault.Document(
		"This module has no operator grant on that printer yet",
		"An administrator writes the grant once per printer; the page prints the request with the printer's id and this instance's subject already substituted.",
		fault.RetryNever,
		fault.ShowDetail,
		"printer",
	))

	// PrintRefused is the printer's own guard refusing the state it reports. The
	// body carries the printer's own word and never a paraphrase of it.
	PrintRefused = fault.Register(faultDomain, "PRINT_REFUSED", http.StatusConflict, fault.Document(
		"The printer did not accept the print command",
		"Nothing was sent twice. Read the state word in the detail: a print can be started only from a state the printer's own guard accepts.",
		fault.RetryNever,
		fault.ShowDetail,
		"printer_word",
	))

	// FileGone is a file that left the stick between the index and the press. It is
	// reported as that rather than as the printer's fault (FR-98).
	FileGone = fault.Register(faultDomain, "FILE_GONE", http.StatusConflict, fault.Document(
		"That file is no longer on the printer's stick",
		"The row goes at the next completed read of its folder. Nothing is wrong with the printer.",
		fault.RetryNever,
		fault.ShowDetail,
		"path",
	))

	// ConfirmationStale is a confirmation that is spent, expired, or was issued for
	// another caller, printer or file version.
	ConfirmationStale = fault.Register(faultDomain, "CONFIRMATION_STALE", http.StatusConflict, fault.Document(
		"That confirmation is no longer usable",
		"Open the file again and start the print from the confirmation it gives you. A confirmation lasts five minutes and can be spent once.",
		fault.RetryNever,
		fault.ShowDetail,
	))

	// PrinterUnreachable is a printer that did not answer, so what it is doing is
	// unknown. It is never answered from a stale word.
	PrinterUnreachable = fault.Register(faultDomain, "PRINTER_UNREACHABLE", http.StatusBadGateway, fault.Document(
		"The printer did not answer, so its state is unknown",
		"Send the request again in a moment. The module retries its own reads on its own schedule.",
		fault.RetryAllowed,
		fault.ShowDetail,
		"printer",
	))

	// PrinterNotEnabled is a pass asked for on a printer this extension is switched
	// off for. Nothing is queued.
	PrinterNotEnabled = fault.Register(faultDomain, "PRINTER_NOT_ENABLED", http.StatusConflict, fault.Document(
		"That printer is not enabled for this extension, so nothing was queued",
		"Switch it on in the printer list, which starts its first pass.",
		fault.RetryNever,
		fault.ShowDetail,
		"printer",
	))

	// SettingExcludesPrinter is a printer the `printer` setting names another
	// printer's way, so it cannot be switched on.
	SettingExcludesPrinter = fault.Register(faultDomain, "SETTING_EXCLUDES_PRINTER", http.StatusConflict, fault.Document(
		"The printer setting names another printer, so this one cannot be switched on",
		"Clear the printer setting to index every printer this account can see, or name this one.",
		fault.RetryNever,
		fault.ShowDetail,
		"printer",
	))

	// NoThumbnail is a printer that answered that this file carries no picture. Only
	// a 404 after a successful resolve means this; every other failure is
	// PreviewUnavailable.
	NoThumbnail = fault.Register(faultDomain, "NO_THUMBNAIL", http.StatusNotFound, fault.Document(
		"This file has no preview",
		"Nothing to do: a firmware file or a file sliced without a thumbnail has none.",
		fault.RetryNever,
		fault.ShowDetail,
		"path",
	))

	// PreviewUnavailable is a preview this module cannot fetch: PrusaLink is not
	// configured for that printer, or the resolve failed. The page asks the host's
	// own device route with the caller's session and names this reason.
	PreviewUnavailable = fault.Register(faultDomain, "PREVIEW_UNAVAILABLE", http.StatusServiceUnavailable, fault.Document(
		"The preview needs PrusaLink configured for this printer, or the operator permission on it",
		"Configure the PrusaLink address, or open the file as an operator, who can read the host's own thumbnail route.",
		fault.RetryNever,
		fault.ShowDetail,
		"printer",
	))

	// BadRequest is a body this module cannot read.
	BadRequest = fault.Register(faultDomain, "BAD_REQUEST", http.StatusBadRequest, fault.Document(
		"The body is not what this route reads",
		"Read openapi.json for the body of this route.",
		fault.RetryNever,
		fault.ShowDetail,
		"reason",
	))
)
