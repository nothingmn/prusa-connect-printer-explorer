package main

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/search"
)

// The two extensions this module prints, and the only two a Start Print offer is ever drawn for.
const (
	extensionGCode  = "gcode"
	extensionBGCode = "bgcode"
)

// listFilesRoute is GET /files: the grid, and everything its own bands need.
//
// Nothing here makes a device read (FR-8): the rows come from the snapshots this module holds,
// and the two facts a Start Print decision needs — connected and busy — come from the
// last-known record, whose age travels beside them. The send-time re-read is what actually
// decides, and it always runs.
func listFilesRoute(w http.ResponseWriter, r *http.Request) {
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

	// One table over exactly the caller's visible and enabled set: a viewer cannot learn from
	// an arithmetic difference that a third printer exists (R10).
	var records []index.FileRecord

	filesByPrinter := make(map[string]int, len(scoped))
	namesByPrinter := make(map[string]string, len(scoped))

	var (
		building   bool
		completed  *time.Time
		unmatched  int
		storage    = index.StorageMounted
		connection = index.ConnectionConnected

		// The generation figures for the count line: the newest build any printer is serving,
		// the oldest full pass among them (so the figure reads "every printer was rebuilt at or
		// after this"), and whether any printer has a rebuild in flight (PMC-06).
		generation    int
		fullPassAt    *time.Time
		rebuildStaged bool
	)

	for _, printer := range scoped {
		snapshot, present := current.publisher.Get(printer.ID)
		if !present || snapshot == nil {
			filesByPrinter[printer.ID] = 0
			namesByPrinter[printer.ID] = printer.Name

			continue
		}

		records = append(records, snapshot.Files...)

		filesByPrinter[printer.ID] = len(snapshot.Files)
		namesByPrinter[printer.ID] = printer.Name
		unmatched += snapshot.Unmatched

		if snapshot.Walk.State == index.WalkWalking {
			building = true
		}

		if completed == nil && !snapshot.CompletedAt.IsZero() {
			at := snapshot.CompletedAt.UTC()
			completed = &at
		}

		if snapshot.Storage == index.StorageAbsent {
			storage = index.StorageAbsent
		}

		if snapshot.Connection == index.ConnectionNotAnswering {
			connection = index.ConnectionNotAnswering
		}
	}

	for _, printer := range scoped {
		if current.walk == nil {
			break
		}

		held := current.walk.GenerationOf(printer.ID)

		if held.Generation > generation {
			generation = held.Generation
		}

		if held.Staged {
			rebuildStaged = true
		}

		if held.FullPassAt.IsZero() {
			continue
		}

		at := held.FullPassAt.UTC()

		if fullPassAt == nil || at.Before(*fullPassAt) {
			fullPassAt = &at
		}
	}

	table := search.NewTable(records)
	filter := filterOf(r)

	matched := search.Apply(table, filter)
	rows := table.RowsOf(matched)

	search.Sort(rows, sortKeyOf(r), r.URL.Query().Get("dir"))

	page := pageOf(r)
	pages := search.Pages(len(rows), search.PageSize)
	lo, hi := search.Page(len(rows), page, search.PageSize)

	if page > pages {
		page = pages
	}

	drivers := make(map[string]string, len(scoped))
	for _, printer := range scoped {
		drivers[printer.ID] = printer.Driver
	}

	printables := current.printables(w, r, principal, rows[lo:hi], drivers)
	if printables == nil {
		return
	}

	shown := make([]fileRow, 0, hi-lo)

	for at, record := range rows[lo:hi] {
		row := rowOf(record, printables[at])

		// printing_now comes from the last-known record, which is what the live pane refreshes: a
		// grid request may not make a device read, and a row that asked would be the read FR-8
		// forbids.
		if known, present := current.fleet.Record(record.PrinterID); present {
			row.PrintingNow = known.JobPath != "" && strings.TrimPrefix(known.JobPath, "/") == record.Path
		}

		shown = append(shown, row)
	}

	materials := make([]string, 0, 12)

	seen := map[string]bool{}

	for _, record := range records {
		if record.Material == nil || strings.TrimSpace(*record.Material) == "" {
			continue
		}

		folded := strings.ToUpper(*record.Material)
		if seen[folded] {
			continue
		}

		seen[folded] = true

		materials = append(materials, folded)
	}

	sort.Strings(materials)

	printers := make([]gridPrinter, 0, len(scoped))

	for _, printer := range scoped {
		printers = append(printers, gridPrinter{
			ID:    printer.ID,
			Name:  namesByPrinter[printer.ID],
			Files: filesByPrinter[printer.ID],
		})
	}

	answer(w, http.StatusOK, filesAnswer{
		Files:    shown,
		Page:     page,
		Pages:    pages,
		PageSize: search.PageSize,
		Total:    len(records),
		Matched:  len(matched),
		Index: gridIndex{
			Files: len(records), Printers: len(scoped), Building: building, CompletedAt: completed,
			Unmatched: unmatched, Storage: storage, Connection: connection,
			Generation: generation, FullPassAt: fullPassAt, RebuildStaged: rebuildStaged,
		},
		Materials: materials,
		Printers:  printers,
	})
}

// printables answers one Start Print decision per row of the page, and nil when a question it
// asks could not be answered — in which case it has already written the refusal.
func (a *app) printables(
	w http.ResponseWriter, r *http.Request, principal string, rows []index.FileRecord, drivers map[string]string,
) []printable {
	held := make([]printable, 0, len(rows))

	now := time.Now().UTC()

	for _, record := range rows {
		one, ok := a.printableOf(w, r, principal, record, now, drivers[record.PrinterID])
		if !ok {
			return nil
		}

		held = append(held, one)
	}

	return held
}

// printableOf answers FR-44's five reasons for one row, in their order, each from a source.
//
// The row is allowed unless one of them refuses it, and reasons 3 and 4 come from a **record**
// rather than from a device read — which is why /files still honours FR-8. A fresh record (60 s)
// may refuse a row, and a stale one stays permissive: the send-time re-read is the authority and it
// always runs.
func (a *app) printableOf(
	w http.ResponseWriter, r *http.Request, principal string, record index.FileRecord, now time.Time, driver string,
) (printable, bool) {
	refuse := printable{Reason: new(string)}

	// 5. Not a print job: the record's own lowercased extension.
	if record.Extension != extensionGCode && record.Extension != extensionBGCode {
		refuse.Reason = pointerOf(reasonNotAJob)

		return refuse, true
	}

	// 1. The caller may not operate that printer: the 60 s per-principal answer of §9.2.
	allowed, ok := a.operateAnswer(w, r, principal, record.PrinterID)
	if !ok {
		return printable{}, false
	}

	if !allowed {
		refuse.Reason = pointerOf(reasonNotPermitted)

		return refuse, true
	}

	// 2. The module's own grant on that printer.
	grant, ok := a.moduleOperates(w, r, record.PrinterID)
	if !ok {
		return printable{}, false
	}

	if !grant {
		refuse.Reason = pointerOf(reasonNoGrant)

		return refuse, true
	}

	held := printable{Allowed: true}

	// 3 and 4 come from the last-known record.
	known, present := a.fleet.Record(record.PrinterID)
	if !present {
		return held, true
	}

	age := int(known.Age(now).Seconds())
	held.RecordAgeSec = &age

	if !known.Fresh(now) {
		return held, true
	}

	if !known.Connected {
		held.Allowed = false
		held.Reason = pointerOf(reasonNotConnected)

		return held, true
	}

	if known.Printing() || !a.guard.Accepts(driver, known.State, guardVerb) {
		// A job in progress, or a state the printer's own guard would refuse: both are the same
		// sentence on the row, and the send-time re-read is the authority either way.
		held.Allowed = false
		held.Reason = pointerOf(reasonPrinterBusy)

		return held, true
	}

	return held, true
}

// filterOf reads the five filters, the printer narrowing and the query out of one request.
//
// An unknown value falls back to its default rather than refusing: a hand-edited URL must not
// break the screen (ui §3.11).
func filterOf(r *http.Request) search.Filter {
	query := r.URL.Query()

	return search.Filter{
		Query:     query.Get("q"),
		Materials: commaList(query.Get("material")),
		Modified:  query.Get("modified"),
		Last:      query.Get("last"),
		Duration:  query.Get("duration"),
		Count:     query.Get("count"),
		Printers:  commaList(query.Get("printer_filter")),
	}
}

// commaList reads a comma list, dropping empties and the word `all`, which means every visible
// printer and is what an absent value means too.
func commaList(held string) []string {
	out := make([]string, 0, 4)

	for _, part := range strings.Split(held, ",") {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" || strings.EqualFold(trimmed, "all") {
			continue
		}

		out = append(out, trimmed)
	}

	return out
}

// sortKeyOf reads the sort key and answers the default — filename, FR-24's case-folded display
// name — for anything it does not know.
func sortKeyOf(r *http.Request) string {
	switch key := r.URL.Query().Get("sort"); key {
	case search.SortMaterial, search.SortModified, search.SortLast, search.SortDuration, search.SortCount:
		return key
	default:
		return search.SortFilename
	}
}

// pageOf reads the page number, answering 1 for a missing, zero, negative or unreadable one.
func pageOf(r *http.Request) int {
	page, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("page")))
	if err != nil || page < 1 {
		return 1
	}

	return page
}
