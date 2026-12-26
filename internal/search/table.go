package search

import (
	"strings"
	"time"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// Table is one built searchable set: every enabled file with its haystack. The
// caller's visible set is applied to it per request, never built into it.
type Table struct {
	rows     []index.FileRecord
	haystack []string
}

// NewTable builds the table once: one lower-cased display name per row, and the
// rows in the order the snapshot already holds them (path ascending), so two
// requests over the same snapshot page identically.
func NewTable(rows []index.FileRecord) *Table {
	held := &Table{
		rows:     append([]index.FileRecord(nil), rows...),
		haystack: make([]string, len(rows)),
	}

	for at, row := range held.rows {
		held.haystack[at] = strings.ToLower(row.DisplayName)
	}

	return held
}

// Len is how many records the table holds.
func (t *Table) Len() int {
	if t == nil {
		return 0
	}

	return len(t.rows)
}

// Rows is the table's records, in snapshot order.
func (t *Table) Rows() []index.FileRecord {
	if t == nil {
		return nil
	}

	return t.rows
}

// Row answers one record by index.
func (t *Table) Row(at int) (index.FileRecord, bool) {
	if t == nil || at < 0 || at >= len(t.rows) {
		return index.FileRecord{}, false
	}

	return t.rows[at], true
}

// Match answers the indices of the rows whose display name satisfies the query,
// in table order. It is the plain query alone, with no filter: FR-9's "with an
// empty query the whole index is listed" is the empty answer here.
func (t *Table) Match(query string) []int {
	if t == nil {
		return nil
	}

	folded := strings.ToLower(query)
	held := make([]int, 0, len(t.rows))

	for at, haystack := range t.haystack {
		if matchLowered(haystack, folded) {
			held = append(held, at)
		}
	}

	return held
}

// RowsOf answers the records at the given indices, in the order given.
func (t *Table) RowsOf(indices []int) []index.FileRecord {
	if t == nil {
		return nil
	}

	held := make([]index.FileRecord, 0, len(indices))

	for _, at := range indices {
		if record, present := t.Row(at); present {
			held = append(held, record)
		}
	}

	return held
}

// Filter is the five per-column filters, the printer narrowing and the query.
//
// An empty string on any of them is "Any", and an unknown value falls back to it
// rather than refusing: a hand-edited URL must not break the screen.
type Filter struct {
	// Materials is case-folded. "none" is the bucket of files whose name carries
	// no material from the list.
	Materials []string
	// Modified is "", 7d, 30d, 12m or older.
	Modified string
	// Last is "", never, printed, 7d, 30d or 12m.
	Last string
	// Duration is "", none, lt30, 30to120, 120to360 or gt360.
	Duration string
	// Count is "", never, once or 2plus.
	Count string
	// Printers is printer_filter as a comma list of device ids; empty is every
	// visible printer.
	Printers []string
	// Query is the search box.
	Query string
	// Now is the instant the date and duration buckets are measured from. The zero
	// value means time.Now; a test sets it, so a bucket is not a moving target.
	Now time.Time
}

// Apply answers the indices a filter selects, in table order.
//
// Filters combine with AND, each on its own, and the query is matched first
// because it is the cheapest rejection.
func Apply(t *Table, f Filter) []int {
	if t == nil {
		return nil
	}

	now := f.Now
	if now.IsZero() {
		now = time.Now()
	}

	printers := make(map[string]bool, len(f.Printers))
	for _, id := range f.Printers {
		printers[id] = true
	}

	materials := make(map[string]bool, len(f.Materials))
	wantNoMaterial := false

	for _, material := range f.Materials {
		folded := strings.ToLower(strings.TrimSpace(material))
		if folded == "none" {
			wantNoMaterial = true

			continue
		}

		if folded != "" {
			materials[folded] = true
		}
	}

	held := make([]int, 0, len(t.rows))

	for at, row := range t.rows {
		if !matchLowered(t.haystack[at], strings.ToLower(f.Query)) {
			continue
		}

		if len(printers) > 0 && !printers[row.PrinterID] {
			continue
		}

		if !materialFits(row, materials, wantNoMaterial) {
			continue
		}

		if !modifiedFits(row, f.Modified, now) {
			continue
		}

		if !lastFits(row, f.Last, now) {
			continue
		}

		if !durationFits(row, f.Duration) {
			continue
		}

		if !countFits(row, f.Count) {
			continue
		}

		held = append(held, at)
	}

	return held
}

// materialFits answers the material column's filter.
func materialFits(row index.FileRecord, wanted map[string]bool, wantNone bool) bool {
	if len(wanted) == 0 && !wantNone {
		return true
	}

	if row.Material == nil || strings.TrimSpace(*row.Material) == "" {
		return wantNone
	}

	return wanted[strings.ToLower(*row.Material)]
}

// modifiedFits answers the modified column's filter, measured backwards from now.
func modifiedFits(row index.FileRecord, bucket string, now time.Time) bool {
	switch bucket {
	case "7d":
		return !row.Modified.Before(now.AddDate(0, 0, -7))
	case "30d":
		return !row.Modified.Before(now.AddDate(0, 0, -30))
	case "12m":
		return !row.Modified.Before(now.AddDate(-1, 0, 0))
	case "older":
		return row.Modified.Before(now.AddDate(-1, 0, 0))
	default:
		return true
	}
}

// lastFits answers the last-printed column's filter. "never" is a file with no
// recorded print, "printed" is one with any, and the three windows measure the
// newest print backwards from now.
func lastFits(row index.FileRecord, bucket string, now time.Time) bool {
	switch bucket {
	case "never":
		return row.LastPrintedAt == nil && row.TimesPrinted == 0
	case "printed":
		return row.LastPrintedAt != nil
	case "7d":
		return row.LastPrintedAt != nil && !row.LastPrintedAt.Before(now.AddDate(0, 0, -7))
	case "30d":
		return row.LastPrintedAt != nil && !row.LastPrintedAt.Before(now.AddDate(0, 0, -30))
	case "12m":
		return row.LastPrintedAt != nil && !row.LastPrintedAt.Before(now.AddDate(-1, 0, 0))
	default:
		return true
	}
}

// durationFits answers the duration column's filter, on exactly the value the cell
// shows: the estimate from the name, falling back to the last actual duration. A
// row whose cell is an em dash is the "none" bucket.
func durationFits(row index.FileRecord, bucket string) bool {
	seconds, present := CellDuration(row)

	switch bucket {
	case "none":
		return !present
	case "lt30":
		return present && seconds < 30*60
	case "30to120":
		return present && seconds >= 30*60 && seconds < 120*60
	case "120to360":
		return present && seconds >= 120*60 && seconds < 360*60
	case "gt360":
		return present && seconds >= 360*60
	default:
		return true
	}
}

// countFits answers the count column's filter. A running print does not increment
// the count, so a file printing for the first time is "never" until it settles.
func countFits(row index.FileRecord, bucket string) bool {
	switch bucket {
	case "never":
		return row.TimesPrinted == 0
	case "once":
		return row.TimesPrinted == 1
	case "2plus":
		return row.TimesPrinted >= 2
	default:
		return true
	}
}

// CellDuration is the number the duration cell shows: the name-derived estimate
// when there is one, else the last actual duration. The filter buckets on this
// value and the cell formats it, so the two can never disagree (FR-19, REV-38).
func CellDuration(row index.FileRecord) (int64, bool) {
	switch {
	case row.EstimatedSeconds != nil:
		return *row.EstimatedSeconds, true
	case row.LastDurationSeconds != nil:
		return *row.LastDurationSeconds, true
	default:
		return 0, false
	}
}

// DurationSource is the word the cell appends after an actual duration, and empty
// for an estimate: duration_source is "estimate", "printed" or null.
func DurationSource(row index.FileRecord) string {
	switch {
	case row.EstimatedSeconds != nil:
		return "estimate"
	case row.LastDurationSeconds != nil:
		return "printed"
	default:
		return ""
	}
}
