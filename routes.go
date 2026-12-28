package main

import (
	"context"
	"net/http"

	"github.com/prusa3d/prusa-connect/sdk/accessapi"
	"github.com/prusa3d/prusa-connect/sdk/fault"
	"github.com/prusa3d/prusa-connect/sdk/routesapi"
)

// The two things an access question names.
//
// The action is spelled exactly as the host's vocabulary spells it, and the object is the
// resource *kind*: a module's question about its own instance is asked about the kind it is
// declared under, because a per-instance question is not one the API has. The per-printer
// question is a different object and a different action — `operate` on `device` — and it is asked
// beside this one, never instead of it.
const (
	actionOperateResource = "operate_resource"

	objectTypeResourceKind = "resource_kind"
	objectKind             = "sink"
)

// handlerFunc is one route's handler. It is the standard signature under a name, so a table can
// hold it.
type handlerFunc func(http.ResponseWriter, *http.Request)

// route is one registration: a method, the path relative to the mount, the action a mutating route
// declares, and its handler.
//
// It is a table rather than a run of mux.HandleFunc calls because three things are checked against
// it: openapi.json must describe every route, every non-GET route must reach the one wrapper that
// asks the host about the caller, and a route with no action must be a GET. Each check is a test,
// so a route added without one fails the gate rather than the review.
type route struct {
	method  string
	pattern string
	// action is the action this route asks the host about, and empty for a read. A non-GET route
	// with no action is a defect the table test refuses.
	action  string
	handler handlerFunc
}

// table is every route, in the order a reader of openapi.json sees them: ten paths and twelve
// registrations, because /printers and /bridges each carry both the read and the mutation.
func table() []route {
	return []route{
		{http.MethodGet, "/printers", "", listPrintersRoute},
		{http.MethodPost, "/printers", actionOperateResource, setPrinterEnabledRoute},
		{http.MethodGet, "/bridges", "", listBridgesRoute},
		{http.MethodPost, "/bridges", actionOperateResource, setBridgeRoute},
		{http.MethodGet, "/files", "", listFilesRoute},
		{http.MethodGet, "/file", "", getFileRoute},
		{http.MethodGet, "/live", "", getLiveRoute},
		{http.MethodGet, "/printer-state", "", getPrinterStateRoute},
		{http.MethodGet, "/thumbnail", "", getThumbnailRoute},
		{http.MethodPost, "/print", actionOperateResource, startPrintRoute},
		{http.MethodPost, "/reindex", actionOperateResource, reindexRoute},
		{http.MethodGet, "/status", "", getStatusRoute},
	}
}

// routes is the surface this module serves, written as any Go program writes one.
//
// The paths carry no prefix: /files here is <mount>/files to a caller. No catch-all is registered,
// so a request that matches none of the twelve gets the host's own 404, and the bundle's two screens
// are hash routes inside the page rather than registrations.
func routes() http.Handler {
	mux := http.NewServeMux()

	for _, held := range table() {
		pattern := held.method + " " + held.pattern
		if held.method == http.MethodGet {
			mux.HandleFunc(pattern, held.handler)

			continue
		}

		mutating(mux, pattern, held.action, held.handler)
	}

	return mux
}

// mutating registers one non-GET pattern behind the one caller check, and declares the action it
// asks about.
//
// Every non-GET route goes through this function, so a grep for mux.HandleFunc outside routes.go
// finds nothing and a new registration cannot quietly skip the check. The check itself is the
// host's answer to `operate_resource` on resource_kind: sink — what `checks:` declares — and, for
// the three routes that name a printer, a second question asked inside the handler: `operate` on
// that device, with the caller as the subject.
//
// The refusal is written here, before the handler runs, and a host that cannot answer is a
// refusal rather than a pass: the host not answering is not permission, and a route that treated
// it as one would be a route that a slow moment turns into an open door (FR-70, R12).
func mutating(mux *http.ServeMux, pattern, action string, h handlerFunc) {
	if action == "" {
		// A mutating route that declares no action is a programming error rather than a request
		// problem: it would be registered and never checked. Registration is the only place that
		// can catch it before a request does.
		panic("routes: " + pattern + " is not a GET and declares no action")
	}

	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		if !asks(w, r, action) {
			return
		}

		h(w, r)
	})
}

// asks is the one resource question every mutating route asks: may this caller act on this module
// at all.
//
// It answers false and has written the refusal when it may not, and it answers false when the
// question could not be asked — a failed question is never a pass.
func asks(w http.ResponseWriter, r *http.Request, action string) bool {
	principal := routesapi.PrincipalOf(r)
	if principal == "" {
		refuse(w, r, NoPrincipal.New("this route changes something and the request named no caller"))

		return false
	}

	current := runningApp()
	if current == nil || current.fleet == nil {
		refuse(w, r, NotConfigured.New("the host has not sent this module its settings yet"))

		return false
	}

	ctx, cancel := context.WithTimeout(r.Context(), fleetReadTimeout)
	defer cancel()

	decision, err := current.access.Check(ctx, accessapi.CheckParams{
		// The person, never empty: an empty subject is the module asking about itself, and the
		// module's own grant is not what somebody else's request is decided by.
		Subject:    principal,
		Action:     action,
		ObjectType: objectTypeResourceKind,
		ObjectID:   objectKind,
	})
	if err != nil {
		refuse(w, r, AccessUnknown.New(err.Error()))

		return false
	}

	if !decision.Allowed {
		refuse(w, r, NotPermitted.New(
			"the host answered that this account may not change this extension; ask an administrator for the operator permission"))

		return false
	}

	return true
}

// notBuilt is gone: every route in this release answers its own behaviour, and a declared route
// that answered a refusal instead would be the wave that shipped a table and no module.

var _ = fault.RetryNever
