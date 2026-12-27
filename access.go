package main

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/accessapi"
	"github.com/prusa3d/prusa-connect/sdk/fault"
	"github.com/prusa3d/prusa-connect/sdk/routesapi"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/fleet"
)

// fleetReadTimeout bounds every host call a route makes. The host's own deadline on a call
// into this module is ten seconds, and a route that answers also has to have room to write
// its body.
const fleetReadTimeout = 5 * time.Second

// principalOf answers who the host authorized for this request, and false when it named
// nobody.
//
// An empty principal is a refusal, never a widened read: an answer built for nobody is one
// that might name a printer that nobody may see, so every route here refuses it (FR-70,
// R12). It is one helper so no route can differ.
func principalOf(w http.ResponseWriter, r *http.Request) (string, bool) {
	principal := strings.TrimSpace(routesapi.PrincipalOf(r))
	if principal == "" {
		refuse(w, r, NoPrincipal.New("this route answers a signed-in person and the request named none"))

		return "", false
	}

	return principal, true
}

// visible answers the printers one person may see, as that person.
//
// It makes no answer of its own: a failed read is `FLEET_UNAVAILABLE`, because "I could not
// find out" and "you may see nothing" are different sentences and only one of them is true.
func (a *app) visible(w http.ResponseWriter, r *http.Request, principal string) ([]fleet.Printer, bool) {
	ctx, cancel := context.WithTimeout(r.Context(), fleetReadTimeout)
	defer cancel()

	held, err := a.fleet.List(ctx, principal)
	if err != nil {
		refuse(w, r, FleetUnavailable.New(err.Error()))

		return nil, false
	}

	return held, true
}

// enabledFor answers whether this module is indexing one printer, and why not when it is
// not.
//
// The enabled set is the enabled set: a printer the operator switched off, a printer the
// `printer` setting excludes, and a printer this module cannot see at all are all "not
// indexed", and the two reasons a person can act on are `operator` and `setting`.
func (a *app) enabledFor(printerID string) (bool, string) {
	if setting := strings.TrimSpace(a.settings.Printer); setting != "" && setting != printerID {
		return false, reasonSetting
	}

	if !a.walk.Enabled(printerID) {
		return false, reasonOperator
	}

	return true, ""
}

// The two words `not_enabled_reason` may carry (§9.3).
const (
	reasonOperator = "operator"
	reasonSetting  = "setting"
)

// moduleOperates answers whether this instance itself holds operate on one printer, and
// refuses the request when the host could not answer.
func (a *app) moduleOperates(w http.ResponseWriter, r *http.Request, printerID string) (bool, bool) {
	ctx, cancel := context.WithTimeout(r.Context(), fleetReadTimeout)
	defer cancel()

	held, err := a.fleet.ModuleOperates(ctx, printerID)
	if err != nil {
		refuse(w, r, AccessUnknown.New(err.Error()))

		return false, false
	}

	a.walk.SetGrant(printerID, held)

	return held, true
}

// mayOperate answers whether the caller of r may act on this printer now, and writes the
// refusal itself when it may not.
//
// The question is `operate` on the device by its id — a device action, not a resource
// action: `accessapi`'s object types are a device by its id or a resource kind by name, and
// asking `operate_resource` on a device is a question the API does not define, which answers
// false for everybody.
func (a *app) mayOperate(w http.ResponseWriter, r *http.Request, principal, printerID string) bool {
	allowed, ok := a.operateAnswer(w, r, principal, printerID)
	if !ok {
		return false
	}

	if !allowed {
		refuse(w, r, NotPermitted.New(
			"the host answered that this account may not start a print or switch indexing on for that printer"))

		return false
	}

	return true
}

// operateAnswer is mayOperate without the refusal: it answers the caller's own operate answer for
// one printer, and false when the question could not be asked — in which case it has written
// ACCESS_UNKNOWN.
//
// The read routes use it to draw `can_toggle` and a row's Start Print state, which is the same
// question a print start asks. It is one function so a read and a write cannot disagree about
// whether a person may act.
func (a *app) operateAnswer(w http.ResponseWriter, r *http.Request, principal, printerID string) (bool, bool) {
	ctx, cancel := context.WithTimeout(r.Context(), fleetReadTimeout)
	defer cancel()

	allowed, err := a.fleet.MayOperate(ctx, principal, printerID)
	if err != nil {
		refuse(w, r, AccessUnknown.New(err.Error()))

		return false, false
	}

	return allowed, true
}

// resolvePrinter answers which printer a request means: the `printer` parameter when it is
// there, else the one visible printer holding `path`. Invisible is not found (FR-68).
//
// It takes the principal as a parameter on purpose: there is no resolver without one, so no
// route can reach a printer the caller may not see by forgetting to pass the caller.
//
// The four rules, in one place so no route can differ (§9.2):
//
//  1. `printer` present → that printer, resolved as the caller; invisible answers
//     PRINTER_NOT_FOUND.
//  2. `printer` absent and exactly one visible printer holds `path` → that one.
//  3. `printer` absent and two or more visible printers hold `path` → AMBIGUOUS_PATH.
//  4. `printer` absent and no visible printer holds `path` → FILE_NOT_FOUND, one body for
//     invisible and nonexistent.
func (a *app) resolvePrinter(w http.ResponseWriter, r *http.Request, principal, printerID, path string) (fleet.Printer, bool) {
	visible, ok := a.visible(w, r, principal)
	if !ok {
		return fleet.Printer{}, false
	}

	if printerID != "" {
		for _, one := range visible {
			if one.ID == printerID {
				return one, true
			}
		}

		refuse(w, r, PrinterNotFound.New("there is no printer by that id that this account can see").
			With(fault.StringParam("printer", printerID)))

		return fleet.Printer{}, false
	}

	if path == "" {
		refuse(w, r, BadRequest.New("this route needs printer=<device id> and path=<path>"))

		return fleet.Printer{}, false
	}

	held := make([]fleet.Printer, 0, 1)

	for _, one := range visible {
		snapshot, present := a.publisher.Get(one.ID)
		if !present {
			continue
		}

		if _, holds := snapshot.File(path); holds {
			held = append(held, one)
		}
	}

	switch len(held) {
	case 1:
		return held[0], true
	case 0:
		refuse(w, r, FileNotFound.New("there is no file at that path on a printer this account can see").
			With(fault.StringParam("path", path)))

		return fleet.Printer{}, false
	default:
		refuse(w, r, AmbiguousPath.New("that path exists on more than one printer, so the printer must be named").
			With(fault.StringParam("path", path)))

		return fleet.Printer{}, false
	}
}

// scoped answers the printers a route computes totals over: the caller's visible set
// intersected with the enabled set, in name order.
//
// Every count, every material list, every printer row and every total is computed over this
// one set, so a viewer cannot learn from an arithmetic difference that a third printer
// exists (R10).
func (a *app) scoped(w http.ResponseWriter, r *http.Request, principal string) ([]fleet.Printer, bool) {
	visible, ok := a.visible(w, r, principal)
	if !ok {
		return nil, false
	}

	held := make([]fleet.Printer, 0, len(visible))

	for _, one := range visible {
		if on, _ := a.enabledFor(one.ID); on {
			held = append(held, one)
		}
	}

	return held, true
}

// subject is this instance's principal, as the paste-ready grant request spells it.
//
// The host resolves a module's own work against the instance's principal, and that principal
// is `sink:<instance>`. The module is not told the instance name it was installed under, so it
// prints the one identity it does carry — its own namespace, the name the host mounts it at —
// and the page says so: an operator whose install named the instance differently substitutes
// that name in the one place FR-74's request carries it. The alternative is a request with a
// blank in it, which is the thing FR-74 exists to prevent.
const subject = "sink:" + namespace

// grantRequest is FR-74's paste-ready request for one printer, with both substitutions made:
// the device id and the instance's subject. It is one block per printer whose grant is
// missing, and the golden string is asserted by a test so a rewording is a red build rather
// than a page that prints something nobody can paste.
func grantRequest(base, printerID string) string {
	return "curl -s -X POST \"" + base + "/api/v1/grants/device/" + printerID + "\" \\\n" +
		"  -H 'content-type: application/json' \\\n" +
		"  -d '{\"relation\":\"operator\",\"subject\":\"" + subject + "\"}'"
}

// resourceMayChange answers whether the caller of r may act on this module at all: the same
// `operate_resource` question every mutating route's gate asks, asked once more so a read can
// say what it would be held to.
//
// The Bridges screen draws its four controls from this answer (ui §8.5): a control that cannot
// be used is shown with its reason beside it rather than hidden, and the reason has to be the
// one the route would answer with. A question the host cannot answer is a refusal here exactly
// as it is at the gate — never a pass (FR-70, R12).
func (a *app) resourceMayChange(w http.ResponseWriter, r *http.Request, principal string) (bool, bool) {
	ctx, cancel := context.WithTimeout(r.Context(), fleetReadTimeout)
	defer cancel()

	decision, err := a.access.Check(ctx, accessapi.CheckParams{
		Subject:    principal,
		Action:     actionOperateResource,
		ObjectType: objectTypeResourceKind,
		ObjectID:   objectKind,
	})
	if err != nil {
		refuse(w, r, AccessUnknown.New(err.Error()))

		return false, false
	}

	return decision.Allowed, true
}
