package main

import (
	"net/http"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/bridge"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/enrich"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/fleet"
)

// bridgesAnswer is GET /bridges and POST /bridges: the five slots, each with the state it is
// in, the printer it is bound to, and the four preferences an operator changes.
//
// The password is never part of it — only whether one is set (FR-76). The empty slots carry
// the prepopulate hint the screen offers with a copy button: a visible printer's reported
// address that no slot holds (FR-123).
type bridgesAnswer struct {
	Slots []bridge.View `json:"slots"`
	Count int           `json:"count"`
	// Bound is how many slots are reading a printer, and Configured how many carry an address:
	// the two figures the screen states in its one line.
	Bound      int `json:"bound"`
	Configured int `json:"configured"`
	// CanChange is the caller's own operator answer on the module, which is the same question
	// POST /bridges asks. The screen draws the controls from it, and the route refuses
	// regardless.
	CanChange bool `json:"can_change"`
}

// listBridgesRoute is GET /bridges: the five slots as the caller's own view.
//
// It resolves the caller, so a visible-set question is asked once, and it makes no device read
// beyond the fleet answer every reading route makes (FR-8): the binding comes from the last
// fleet answer the module holds.
func listBridgesRoute(w http.ResponseWriter, r *http.Request) {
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

	// The addresses the slots bind against are read as the module, which is the set it indexes.
	current.bindBridges(current.reportedAddresses())

	// The answer carries the caller's own `operate_resource` decision, which is what
	// `POST /bridges` asks first, so the screen can draw a control it would be refused for
	// rather than discovering it on the press (FR-117, ui §8.5).
	canChange, ok := current.resourceMayChange(w, r, principal)
	if !ok {
		return
	}

	held := current.bridgesAnswer(visible)
	held.CanChange = canChange

	answer(w, http.StatusOK, held)
}

// setBridgeRoute is POST /bridges: one bridge's four preferences.
//
// The order is the one the other mutating routes follow: the resource gate (`mutating` asked it
// before this handler ran), then — when the slot is bound to a printer — the caller's own
// operator answer on that printer, then the store write, then the answer as a read.
func setBridgeRoute(w http.ResponseWriter, r *http.Request) {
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
		Slot     *int  `json:"slot"`
		Enabled  *bool `json:"enabled"`
		HeadRead *bool `json:"head_read"`
		FullRead *bool `json:"full_read"`
		DailyMB  *int  `json:"daily_mb"`
	}

	if err := decode(w, r, &body); err != nil {
		refuse(w, r, BadRequest.New(err.Error()))

		return
	}

	if body.Slot == nil || *body.Slot < 1 || *body.Slot > bridge.Slots {
		refuse(w, r, BadRequest.New("this route reads slot (1 to 5) and any of enabled, head_read, full_read, daily_mb"))

		return
	}

	current.prefsMu.Lock()
	defer current.prefsMu.Unlock()

	wanted, present := current.bridges.Prefs(*body.Slot)
	if !present {
		refuse(w, r, BadRequest.New("this route reads slot (1 to 5) and any of enabled, head_read, full_read, daily_mb"))

		return
	}

	// A question about the printer this slot reads is asked as the caller: a module-level
	// operator grant is not a grant on somebody's printer (DSG-03).
	if printerID, bound := current.bridges.PrinterOf(*body.Slot); bound {
		if !current.mayOperate(w, r, principal, printerID) {
			return
		}
	}

	if body.Enabled != nil {
		wanted.Enabled = *body.Enabled
	}

	if body.HeadRead != nil {
		wanted.HeadRead = *body.HeadRead
	}

	if body.FullRead != nil {
		wanted.FullRead = *body.FullRead
	}

	if body.DailyMB != nil {
		wanted.DailyMB = *body.DailyMB
	}

	stored, present, refusal := current.bridges.SetPrefs(*body.Slot, wanted, enrich.ClampDailyMB)
	if !present {
		refuse(w, r, BadRequest.New("this route reads slot (1 to 5) and any of enabled, head_read, full_read, daily_mb"))

		return
	}

	if refusal != nil {
		refuse(w, r, BadRequest.New(refusal.Error()))

		return
	}

	if current.store == nil {
		refuse(w, r, StoreFailed.New(errNoStore.Error()))

		return
	}

	if err := current.store.SetBridgePrefs(*body.Slot, stored); err != nil {
		refuse(w, r, StoreFailed.New(err.Error()))

		return
	}

	current.bindBridges(current.reportedAddresses())

	visible, ok := current.visible(w, r, principal)
	if !ok {
		return
	}

	// The change landed, so the caller may change this module; the answer still carries the
	// question's own answer rather than a constant, so a read and its write cannot disagree.
	canChange, ok := current.resourceMayChange(w, r, principal)
	if !ok {
		return
	}

	held := current.bridgesAnswer(visible)
	held.CanChange = canChange

	answer(w, http.StatusOK, held)
}

// bridgesAnswer renders the five slots over one caller's visible printers.
func (a *app) bridgesAnswer(visible []fleet.Printer) bridgesAnswer {
	refs := make([]bridge.PrinterRef, 0, len(visible))
	reported := make(map[string]string, len(visible))

	for _, printer := range visible {
		refs = append(refs, bridge.PrinterRef{ID: printer.ID, Name: printer.Name})

		if printer.LANIPv4 != "" {
			reported[printer.ID] = printer.LANIPv4
		}
	}

	held := bridgesAnswer{Slots: a.bridges.Views(refs, reported), Count: bridge.Slots}

	for _, slot := range held.Slots {
		if slot.Configured {
			held.Configured++
		}

		if slot.State == bridge.StateBound {
			held.Bound++
		}
	}

	return held
}
