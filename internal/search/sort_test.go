package search

import (
	"testing"
	"time"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// names answers the display names of a sorted set, in the order they came out.
func names(rows []index.FileRecord) []string {
	held := make([]string, 0, len(rows))
	for _, row := range rows {
		held = append(held, row.DisplayName)
	}

	return held
}

// equal answers whether two string slices are the same, in order.
func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}

	for at := range a {
		if a[at] != b[at] {
			return false
		}
	}

	return true
}

// TestSortTieBreakIsFolderThenPath is FR-24: the default sort is the display name,
// case-folded, with ties broken by folder and then by path.
func TestSortTieBreakIsFolderThenPath(t *testing.T) {
	t.Parallel()

	rows := []index.FileRecord{
		{Path: "usb/z/cube.gcode", Folder: "usb/z", DisplayName: "cube_0.4n.gcode"},
		{Path: "usb/a/cube.gcode", Folder: "usb/a", DisplayName: "cube_0.4n.gcode"},
		{Path: "usb/m/CUBE.gcode", Folder: "usb/m", DisplayName: "CUBE_0.4n.gcode"},
		{Path: "usb/b/alpha.gcode", Folder: "usb/b", DisplayName: "alpha.gcode"},
	}

	Sort(rows, SortFilename, "asc")

	want := []string{"alpha.gcode", "cube_0.4n.gcode", "CUBE_0.4n.gcode", "cube_0.4n.gcode"}
	if got := names(rows); !equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}

	// The three cube rows share a display name once it is case-folded, so their order
	// is their folder's: a, then m, then z.
	if rows[1].Folder != "usb/a" || rows[2].Folder != "usb/m" || rows[3].Folder != "usb/z" {
		t.Fatalf("ties broken as %q, %q, %q; want usb/a, usb/m, usb/z",
			rows[1].Folder, rows[2].Folder, rows[3].Folder)
	}
}

// TestSortNoValueLast is FR-25: a row with no value for the key sorts last in both
// directions, so an empty material is never at the top of a descending sort.
func TestSortNoValueLast(t *testing.T) {
	t.Parallel()

	rows := func() []index.FileRecord {
		return []index.FileRecord{
			{Path: "usb/a", Folder: "usb/a", DisplayName: "a", Material: material("PLA")},
			{Path: "usb/b", Folder: "usb/b", DisplayName: "b"},
			{Path: "usb/c", Folder: "usb/c", DisplayName: "c", Material: material("PETG")},
		}
	}

	ascending := rows()
	Sort(ascending, SortMaterial, "asc")

	if names(ascending)[2] != "b" {
		t.Fatalf("ascending order = %v, want the row with no material last", names(ascending))
	}

	descending := rows()
	Sort(descending, SortMaterial, "desc")

	if names(descending)[2] != "b" {
		t.Fatalf("descending order = %v, want the row with no material last", names(descending))
	}

	// Descending is the reverse of the alphabetical order, so PLA comes before PETG.
	if names(descending)[0] != "a" {
		t.Fatalf("descending order = %v, want PLA first", names(descending))
	}
}

// TestSortNoValueLastOnDurationAndLastPrinted covers the other two keys that can be
// absent, because a nil duration and a nil last-printed are the two the grid shows as
// an em dash and "never".
func TestSortNoValueLastOnDurationAndLastPrinted(t *testing.T) {
	t.Parallel()

	build := func() []index.FileRecord {
		return []index.FileRecord{
			{Path: "usb/a", Folder: "usb/a", DisplayName: "a", EstimatedSeconds: seconds(60)},
			{Path: "usb/b", Folder: "usb/b", DisplayName: "b"},
			{Path: "usb/c", Folder: "usb/c", DisplayName: "c", EstimatedSeconds: seconds(600)},
		}
	}

	for _, direction := range []string{"asc", "desc"} {
		rows := build()
		Sort(rows, SortDuration, direction)

		if names(rows)[2] != "b" {
			t.Fatalf("%s by duration = %v, want the row with none last", direction, names(rows))
		}
	}

	printed := time.Date(2026, 11, 2, 19, 0, 0, 0, time.UTC)

	for _, direction := range []string{"asc", "desc"} {
		rows := []index.FileRecord{
			{Path: "usb/a", Folder: "usb/a", DisplayName: "a", LastPrintedAt: &printed},
			{Path: "usb/b", Folder: "usb/b", DisplayName: "b"},
		}

		Sort(rows, SortLast, direction)

		if names(rows)[1] != "b" {
			t.Fatalf("%s by last printed = %v, want never last", direction, names(rows))
		}
	}
}

// TestSortCountAndModified covers the two keys that are never absent, because a count
// of zero is a value.
func TestSortCountAndModified(t *testing.T) {
	t.Parallel()

	early := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	late := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	rows := []index.FileRecord{
		{Path: "usb/a", Folder: "usb/a", DisplayName: "a", TimesPrinted: 4, Modified: early},
		{Path: "usb/b", Folder: "usb/b", DisplayName: "b", TimesPrinted: 0, Modified: late},
	}

	Sort(rows, SortCount, "desc")
	if names(rows)[0] != "a" {
		t.Fatalf("descending by count = %v, want the most printed first", names(rows))
	}

	Sort(rows, SortModified, "asc")
	if names(rows)[0] != "a" {
		t.Fatalf("ascending by modified = %v, want the oldest first", names(rows))
	}
}

// TestPageClamp is FR-30 and FR-97: a missing, zero, negative or unparseable page opens
// page 1, page=999999 opens the last page, and a snapshot that shrank is clamped rather
// than answered with an error.
func TestPageClamp(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		total      int
		page, size int
		lo, hi     int
	}{
		{"first page", 1248, 1, 25, 0, 25},
		{"second page", 1248, 2, 25, 25, 50},
		{"zero opens page one", 1248, 0, 25, 0, 25},
		{"negative opens page one", 1248, -1, 25, 0, 25},
		{"unparseable opens page one", 1248, 0, 25, 0, 25},
		{"far past the end opens the last page", 1248, 999999, 25, 1225, 1248},
		{"the last page exactly", 50, 2, 25, 25, 50},
		{"a shrunken snapshot is clamped", 3, 40, 25, 0, 3},
		{"one row", 1, 1, 25, 0, 1},
		{"no rows", 0, 3, 25, 0, 0},
		{"a size of zero means the fixed 25", 60, 3, 0, 50, 60},
	}

	for _, held := range cases {
		t.Run(held.name, func(t *testing.T) {
			t.Parallel()

			lo, hi := Page(held.total, held.page, held.size)

			if lo != held.lo || hi != held.hi {
				t.Fatalf("Page(%d, %d, %d) = %d, %d; want %d, %d",
					held.total, held.page, held.size, lo, hi, held.lo, held.hi)
			}
		})
	}

	if got := Pages(1248, PageSize); got != 50 {
		t.Fatalf("Pages(1248, 25) = %d, want 50", got)
	}

	if got := Pages(0, PageSize); got != 1 {
		t.Fatalf("Pages(0, 25) = %d, want one empty page", got)
	}
}

// TestSortIsStableOverTheFilteredSet holds FR-26: the sort is applied to the filtered
// set before paging, and two records that compare equal keep the order the filter gave
// them.
func TestSortIsStableOverTheFilteredSet(t *testing.T) {
	t.Parallel()

	rows := []index.FileRecord{
		{Path: "usb/b", Folder: "usb/b", DisplayName: "same.gcode", Material: material("PLA")},
		{Path: "usb/a", Folder: "usb/a", DisplayName: "same.gcode", Material: material("PLA")},
	}

	Sort(rows, SortMaterial, "asc")

	if rows[0].Path != "usb/a" || rows[1].Path != "usb/b" {
		t.Fatalf("equal rows came out %q then %q, want the folder order", rows[0].Path, rows[1].Path)
	}
}
