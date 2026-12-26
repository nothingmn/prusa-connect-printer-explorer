package search

import (
	"sort"
	"strings"
	"time"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// PageSize is the one page size, and it is not configurable: 25 rows, no "show
// all" (FR-27).
const PageSize = 25

// The six sort keys, as the URL and the header controls spell them.
const (
	SortFilename = "filename"
	SortMaterial = "material"
	SortModified = "modified"
	SortLast     = "last"
	SortDuration = "duration"
	SortCount    = "count"
)

// Sort orders a filtered set in place, by one key and one direction.
//
// A row with no value for the key sorts **last in both directions**, so an empty
// material is never at the top of a descending sort. Ties break on folder and then
// on path, which is what makes the default order — display name, then folder, then
// path, case-folded — the stable order FR-24 asks for, and what keeps two files
// with one name on one printer from swapping places between requests.
func Sort(rows []index.FileRecord, key, dir string) {
	descending := strings.EqualFold(strings.TrimSpace(dir), "desc")

	sort.SliceStable(rows, func(a, b int) bool {
		return less(rows[a], rows[b], key, descending)
	})
}

// less is one comparison of the sort, including both rules that are not a simple
// "ascending or descending".
func less(a, b index.FileRecord, key string, descending bool) bool {
	order, aHas, bHas := compare(a, b, key)

	switch {
	case aHas != bHas:
		// A value sorts before no value, whichever way the key is pointing.
		return aHas
	case !aHas && !bHas:
		return tieLess(a, b)
	}

	if order == 0 {
		return tieLess(a, b)
	}

	if descending {
		return order > 0
	}

	return order < 0
}

// compare answers the two records' order on one key, and whether each has a value
// for it at all.
func compare(a, b index.FileRecord, key string) (order int, aHas, bHas bool) {
	switch key {
	case SortMaterial:
		aText, aOK := materialOf(a)
		bText, bOK := materialOf(b)

		order, _, _ := compareText(aText, bText)

		return order, aOK, bOK
	case SortModified:
		return compareTime(a.Modified, b.Modified, true, true)
	case SortLast:
		return compareTime(deref(a.LastPrintedAt), deref(b.LastPrintedAt), a.LastPrintedAt != nil, b.LastPrintedAt != nil)
	case SortDuration:
		aSeconds, aOK := CellDuration(a)
		bSeconds, bOK := CellDuration(b)

		return compareInt(aSeconds, bSeconds, aOK, bOK)
	case SortCount:
		return compareInt(int64(a.TimesPrinted), int64(b.TimesPrinted), true, true)
	default:
		// filename, and every key the module does not know: the default sort.
		return compareText(strings.ToLower(a.DisplayName), strings.ToLower(b.DisplayName))
	}
}

// tieLess is the tie-break every key shares: folder, then path, case-folded.
func tieLess(a, b index.FileRecord) bool {
	aFolder, bFolder := strings.ToLower(a.Folder), strings.ToLower(b.Folder)
	if aFolder != bFolder {
		return aFolder < bFolder
	}

	aPath, bPath := strings.ToLower(a.Path), strings.ToLower(b.Path)
	if aPath != bPath {
		return aPath < bPath
	}

	return a.Path < b.Path
}

// compareText orders two strings, and reports that both are present.
func compareText(a, b string) (int, bool, bool) {
	switch {
	case a < b:
		return -1, true, true
	case a > b:
		return 1, true, true
	default:
		return 0, true, true
	}
}

// compareTime orders two instants, with the presence of each stated by the caller
// so a nil pointer never becomes the zero instant.
func compareTime(a, b time.Time, aHas, bHas bool) (int, bool, bool) {
	switch {
	case a.Before(b):
		return -1, aHas, bHas
	case a.After(b):
		return 1, aHas, bHas
	default:
		return 0, aHas, bHas
	}
}

// compareInt orders two integers, with presence stated by the caller.
func compareInt(a, b int64, aHas, bHas bool) (int, bool, bool) {
	switch {
	case a < b:
		return -1, aHas, bHas
	case a > b:
		return 1, aHas, bHas
	default:
		return 0, aHas, bHas
	}
}

// materialOf answers the material a row sorts on, case-folded, and whether the row has
// one at all: an absent material is the "not in file name" bucket and sorts last.
func materialOf(row index.FileRecord) (string, bool) {
	if row.Material == nil || strings.TrimSpace(*row.Material) == "" {
		return "", false
	}

	return strings.ToLower(strings.TrimSpace(*row.Material)), true
}

// deref answers a pointer's value, and the zero time for nil.
func deref(held *time.Time) time.Time {
	if held == nil {
		return time.Time{}
	}

	return *held
}

// Pages is how many pages a set of n filtered rows makes, and never less than one:
// a set with no rows is one empty page rather than zero pages.
func Pages(n, size int) int {
	if size <= 0 {
		size = PageSize
	}

	if n <= 0 {
		return 1
	}

	return (n + size - 1) / size
}

// Page clamps a requested page into 1..last and answers the half-open slice it
// covers.
//
// A missing, zero, negative or unparseable page opens page 1, page=999999 opens
// the last page, and a snapshot that shrank after the request is clamped rather
// than answered with an error (FR-30, FR-97).
func Page(n, page, size int) (lo, hi int) {
	if size <= 0 {
		size = PageSize
	}

	if n <= 0 {
		return 0, 0
	}

	last := Pages(n, size)

	switch {
	case page < 1:
		page = 1
	case page > last:
		page = last
	}

	lo = (page - 1) * size
	hi = lo + size

	if hi > n {
		hi = n
	}

	return lo, hi
}
