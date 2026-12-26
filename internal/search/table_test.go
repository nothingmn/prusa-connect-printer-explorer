package search

import (
	"testing"
	"time"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// now is the instant every date and duration bucket in these tests is measured from.
func now() time.Time {
	return time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
}

// stamp is a pointer to the instant count days before now.
func stamp(days int) *time.Time {
	at := now().AddDate(0, 0, -days)

	return &at
}

// seconds is a pointer to one duration.
func seconds(value int64) *int64 { return &value }

// material is a pointer to one material.
func material(value string) *string { return &value }

// sample is the table the filter and sort tests share: six files that differ in every
// column the grid filters on.
func sample() *Table {
	return NewTable([]index.FileRecord{
		{
			PrinterID: "p1", PrinterName: "Hermes MK4", Path: "usb/a/SKULL-~1.GCO", Folder: "usb/a",
			DisplayName: "skull-bowl_0.4n_0.2mm_PLA_MK4_8h44m.gcode", Material: material("PLA"),
			Modified: *stamp(2), EstimatedSeconds: seconds(31440), LastPrintedAt: stamp(3), TimesPrinted: 4,
		},
		{
			PrinterID: "p1", PrinterName: "Hermes MK4", Path: "usb/b/FENCEP~1.GCO", Folder: "usb/b",
			DisplayName: "fence-post_0.4n_0.2mm_PETG_MK4_2h10m.gcode", Material: material("PETG"),
			Modified: *stamp(40), EstimatedSeconds: seconds(7800), LastPrintedAt: stamp(200), TimesPrinted: 1,
		},
		{
			PrinterID: "p2", PrinterName: "Garage MINI", Path: "usb/c/FIRMWA~1.BBF", Folder: "usb/c",
			DisplayName: "firmware_4.7.2.bbf", Modified: *stamp(400), TimesPrinted: 0,
		},
		{
			PrinterID: "p2", PrinterName: "Garage MINI", Path: "usb/d/CUBE~1.GCO", Folder: "usb/d",
			DisplayName: "cube_0.4n_0.2mm_ABS_MK4_1h.gcode", Material: material("ABS"),
			Modified: *stamp(20), EstimatedSeconds: seconds(3600), LastDurationSeconds: seconds(1260),
			LastPrintedAt: stamp(200), TimesPrinted: 2,
		},
		{
			PrinterID: "p2", PrinterName: "Garage MINI", Path: "usb/e/BIGPA~1.GCO", Folder: "usb/e",
			DisplayName: "big-part_0.4n_0.2mm_FLEX_MK4_3d.gcode", Material: material("FLEX"),
			Modified: *stamp(5), EstimatedSeconds: seconds(3 * 24 * 3600), LastPrintedAt: stamp(1), TimesPrinted: 1,
		},
		{
			PrinterID: "p1", PrinterName: "Hermes MK4", Path: "usb/f/PLAIN~1.GCO", Folder: "usb/f",
			DisplayName: "plain.gcode", Modified: *stamp(1), LastDurationSeconds: seconds(600),
			LastPrintedAt: stamp(10), TimesPrinted: 1,
		},
	})
}

// paths answers the display names a filter selected, sorted by path, which is the
// table's own order.
func paths(t *Table, f Filter) []string {
	rows := t.RowsOf(Apply(t, f))

	held := make([]string, 0, len(rows))
	for _, row := range rows {
		held = append(held, row.Path)
	}

	return held
}

// TestFilters is the five filters, each on its own and two combined: FR-15 to FR-21.
func TestFilters(t *testing.T) {
	t.Parallel()

	table := sample()

	cases := []struct {
		name   string
		filter Filter
		want   []string
	}{
		{"no filter", Filter{Now: now()}, []string{
			"usb/a/SKULL-~1.GCO", "usb/b/FENCEP~1.GCO", "usb/c/FIRMWA~1.BBF",
			"usb/d/CUBE~1.GCO", "usb/e/BIGPA~1.GCO", "usb/f/PLAIN~1.GCO",
		}},
		{"material PLA", Filter{Now: now(), Materials: []string{"PLA"}}, []string{"usb/a/SKULL-~1.GCO"}},
		{"material two", Filter{Now: now(), Materials: []string{"pla", "petg"}}, []string{"usb/a/SKULL-~1.GCO", "usb/b/FENCEP~1.GCO"}},
		{"material none", Filter{Now: now(), Materials: []string{"none"}}, []string{"usb/c/FIRMWA~1.BBF", "usb/f/PLAIN~1.GCO"}},
		{"modified 7d", Filter{Now: now(), Modified: "7d"}, []string{"usb/a/SKULL-~1.GCO", "usb/e/BIGPA~1.GCO", "usb/f/PLAIN~1.GCO"}},
		{"modified older", Filter{Now: now(), Modified: "older"}, []string{"usb/c/FIRMWA~1.BBF"}},
		{"last never", Filter{Now: now(), Last: "never"}, []string{"usb/c/FIRMWA~1.BBF"}},
		{"last printed", Filter{Now: now(), Last: "printed"}, []string{
			"usb/a/SKULL-~1.GCO", "usb/b/FENCEP~1.GCO", "usb/d/CUBE~1.GCO",
			"usb/e/BIGPA~1.GCO", "usb/f/PLAIN~1.GCO",
		}},
		{"last 30d", Filter{Now: now(), Last: "30d"}, []string{"usb/a/SKULL-~1.GCO", "usb/e/BIGPA~1.GCO", "usb/f/PLAIN~1.GCO"}},
		{"duration none", Filter{Now: now(), Duration: "none"}, []string{"usb/c/FIRMWA~1.BBF"}},
		{"duration lt30", Filter{Now: now(), Duration: "lt30"}, []string{"usb/f/PLAIN~1.GCO"}},
		{"duration 30to120", Filter{Now: now(), Duration: "30to120"}, []string{"usb/d/CUBE~1.GCO"}},
		{"duration 120to360", Filter{Now: now(), Duration: "120to360"}, []string{"usb/b/FENCEP~1.GCO"}},
		{"duration gt360", Filter{Now: now(), Duration: "gt360"}, []string{"usb/a/SKULL-~1.GCO", "usb/e/BIGPA~1.GCO"}},
		{"count never", Filter{Now: now(), Count: "never"}, []string{"usb/c/FIRMWA~1.BBF"}},
		{"count once", Filter{Now: now(), Count: "once"}, []string{"usb/b/FENCEP~1.GCO", "usb/e/BIGPA~1.GCO", "usb/f/PLAIN~1.GCO"}},
		{"count 2plus", Filter{Now: now(), Count: "2plus"}, []string{"usb/a/SKULL-~1.GCO", "usb/d/CUBE~1.GCO"}},
		{"query", Filter{Now: now(), Query: "fence"}, []string{"usb/b/FENCEP~1.GCO"}},
		{"query and material", Filter{Now: now(), Query: "*gcode", Materials: []string{"FLEX"}}, []string{"usb/e/BIGPA~1.GCO"}},
		{"modified and count", Filter{Now: now(), Modified: "30d", Count: "2plus"}, []string{"usb/a/SKULL-~1.GCO", "usb/d/CUBE~1.GCO"}},
		{"unknown bucket is Any", Filter{Now: now(), Modified: "yesterday", Last: "soon", Duration: "huge", Count: "many"}, []string{
			"usb/a/SKULL-~1.GCO", "usb/b/FENCEP~1.GCO", "usb/c/FIRMWA~1.BBF",
			"usb/d/CUBE~1.GCO", "usb/e/BIGPA~1.GCO", "usb/f/PLAIN~1.GCO",
		}},
		{"printer p1", Filter{Now: now(), Printers: []string{"p1"}}, []string{"usb/a/SKULL-~1.GCO", "usb/b/FENCEP~1.GCO", "usb/f/PLAIN~1.GCO"}},
		{"printers two", Filter{Now: now(), Printers: []string{"p1", "p2"}}, []string{
			"usb/a/SKULL-~1.GCO", "usb/b/FENCEP~1.GCO", "usb/c/FIRMWA~1.BBF",
			"usb/d/CUBE~1.GCO", "usb/e/BIGPA~1.GCO", "usb/f/PLAIN~1.GCO",
		}},
		{"printer nobody has", Filter{Now: now(), Printers: []string{"p9"}}, nil},
	}

	for _, held := range cases {
		t.Run(held.name, func(t *testing.T) {
			t.Parallel()

			got := paths(table, held.filter)
			if len(got) != len(held.want) {
				t.Fatalf("selected %v, want %v", got, held.want)
			}

			for at := range got {
				if got[at] != held.want[at] {
					t.Fatalf("selected %v, want %v", got, held.want)
				}
			}
		})
	}
}

// TestDurationBucketMatchesCell is REV-38: the filter buckets on exactly the value the
// cell shows — the estimate, falling back to the last actual duration — so the two can
// never disagree.
func TestDurationBucketMatchesCell(t *testing.T) {
	t.Parallel()

	rows := []index.FileRecord{
		{Path: "a", DisplayName: "a.gcode", EstimatedSeconds: seconds(31440)},
		{Path: "b", DisplayName: "b.gcode", LastDurationSeconds: seconds(31440)},
		{Path: "c", DisplayName: "c.gcode", EstimatedSeconds: seconds(2 * 3600), LastDurationSeconds: seconds(9 * 3600)},
		{Path: "d", DisplayName: "d.gcode"},
	}

	table := NewTable(rows)

	long := paths(table, Filter{Now: now(), Duration: "gt360"})
	if len(long) != 2 || long[0] != "a" || long[1] != "b" {
		t.Fatalf("gt360 selected %v, want the estimate and the actual duration", long)
	}

	if got := paths(table, Filter{Now: now(), Duration: "120to360"}); len(got) != 1 || got[0] != "c" {
		t.Fatalf("120to360 selected %v, want c: the estimate is the cell's value, not the longer actual", got)
	}

	if got := paths(table, Filter{Now: now(), Duration: "none"}); len(got) != 1 || got[0] != "d" {
		t.Fatalf("none selected %v, want d", got)
	}
}

// TestCellDurationAndSource holds the cell's number and the word beside it together:
// the estimate wins, the actual duration is marked "printed", and neither exists for a
// file that has none.
func TestCellDurationAndSource(t *testing.T) {
	t.Parallel()

	if got, ok := CellDuration(index.FileRecord{EstimatedSeconds: seconds(60)}); !ok || got != 60 {
		t.Fatalf("CellDuration = %d, %v; want the estimate", got, ok)
	}

	if got := DurationSource(index.FileRecord{EstimatedSeconds: seconds(60)}); got != "estimate" {
		t.Fatalf("source = %q, want estimate", got)
	}

	if got, ok := CellDuration(index.FileRecord{LastDurationSeconds: seconds(90)}); !ok || got != 90 {
		t.Fatalf("CellDuration = %d, %v; want the actual duration", got, ok)
	}

	if got := DurationSource(index.FileRecord{LastDurationSeconds: seconds(90)}); got != "printed" {
		t.Fatalf("source = %q, want printed", got)
	}

	if _, ok := CellDuration(index.FileRecord{}); ok {
		t.Fatal("a file with neither reads as having a duration")
	}

	if got := DurationSource(index.FileRecord{}); got != "" {
		t.Fatalf("source = %q, want empty", got)
	}
}
