package search

import (
	"testing"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// TestMatchTable is FR-11 read literally: a substring when the query carries no
// wildcard, one glob over the whole name when it carries either, and every
// malformed-looking character taken as itself.
func TestMatchTable(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		query string
		want  bool
		why   string
	}{
		{"skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode", "", true, "an empty query lists everything"},
		{"skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode", "*", true, "a query of only '*' matches every row"},
		{"skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode", "skull", true, "a substring of the name"},
		{"skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode", "SKULL", true, "case-insensitive"},
		{"skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode", "bowl.skull", false, "a substring is characters in order"},
		{"rich/fence-post.gcode", "fence", true, "a substring crosses the folder separator"},
		{"rich/fence-post.gcode", "fence*", false, "a glob is anchored at the beginning of the whole name"},
		{"rich/fence-post.gcode", "*fence*", true, "a leading star reaches the middle of the whole name"},
		{"rich/fence-post.gcode", "*post*", true, "a trailing star reaches the end of the whole name"},
		{"skull-bowl.gcode", "skull*", true, "abc* is a prefix over the whole name"},
		{"skull-bowl.gcode", "*bowl.gcode", true, "*abc is a suffix over the whole name"},
		{"skull-bowl.gcode", "*bowl", false, "*abc is a suffix, and the name does not end there"},
		{"skull-bowl.gcode", "sk?ll*", true, "? matches exactly one character"},
		{"skull-bowl.gcode", "sk???l", false, "three ? between k and l is one character too many"},
		{"skull-bowl.gcode", "mid*term", false, "a literal prefix with a star does not reach the middle"},
		{"skull-bowl.gcode", "*k*b*", true, "a star on each side of two characters"},
		{"a[1].gcode", "[1]", true, "[ is a literal character and so is ]"},
		{"a1.gcode", "[1]", false, "there is no set syntax, so [1] is the three characters"},
		{"a[1].gcode", "a[1]*", true, "an unclosed-looking [ is still a literal"},
		{"a\\b.gcode", "a\\b*", true, "a backslash is a literal character"},
		{"a\\b.gcode", "*\\b*", true, "and it is matched as itself inside a glob"},
		{"fence-post.gcode", "fence post", false, "a space is part of the one glob, never an AND"},
		{"fence post.gcode", "fence post", true, "a name that carries the space matches it"},
		{"fence-post.gcode", "fence*post*", true, "one star spans the hyphen, and the trailing star reaches the extension"},
		{"fence-post.gcode", "*fence*post*", true, "three stars still span it"},
	}

	for _, held := range cases {
		if got := Match(held.name, held.query); got != held.want {
			t.Errorf("Match(%q, %q) = %v, want %v: %s", held.name, held.query, got, held.want, held.why)
		}
	}
}

// TestGlobIsWholeName is the finding DSG-10 settled: fence* does not match
// rich/fence-post, because FR-11 says the glob is over the whole display name, and
// *fence* does.
func TestGlobIsWholeName(t *testing.T) {
	t.Parallel()

	name := "rich/fence-post.gcode"

	if Match(name, "fence*") {
		t.Fatal("fence* matched rich/fence-post, and a glob is anchored at the whole name's start")
	}

	if !Match(name, "*fence*") {
		t.Fatal("*fence* did not match rich/fence-post")
	}

	// The same claim on the table, so the rule holds where the grid asks it.
	table := NewTable([]index.FileRecord{{DisplayName: name}})

	if got := len(table.Match("fence*")); got != 0 {
		t.Fatalf("the table matched %d rows for fence*, want 0", got)
	}

	if got := len(table.Match("*fence*")); got != 1 {
		t.Fatalf("the table matched %d rows for *fence*, want 1", got)
	}
}

// TestFastPathsEquivalent holds the two fast paths to the backtracking matcher: the
// same answer for every record and every query, which is what makes a fast path a
// fast path rather than a second rule.
func TestFastPathsEquivalent(t *testing.T) {
	t.Parallel()

	names := []string{
		"skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode",
		"rich/fence-post.gcode",
		"fence-post_0.4n_0.2mm_PETG_MK4IS_2h10m.gcode",
		"a[1].gcode",
		"a\\b.gcode",
		"fence post.gcode",
		"",
	}

	queries := []string{
		"", "*", "fence", "skull", "skull*", "*gcode", "*fence*", "fence*", "*post",
		"sk?ll*", "*k*b*", "a[1]*", "*[1]*", "a\\b*", "fence post", "zzz*", "*zzz",
	}

	for _, name := range names {
		for _, query := range queries {
			if got, want := Match(name, query), WithoutFastPaths(name, query); got != want {
				t.Errorf("Match(%q, %q) = %v and the matcher without fast paths = %v", name, query, got, want)
			}
		}
	}
}

// TestTableMatchIsTheMatcher holds the table to the matcher: the haystack is folded
// once at build, and the answer must be the same as calling Match per row.
func TestTableMatchIsTheMatcher(t *testing.T) {
	t.Parallel()

	rows := []index.FileRecord{
		{Path: "usb/a/A~1.GCO", DisplayName: "skull-bowl_0.4n_0.2mm_PLA_MK4_8h44m.gcode"},
		{Path: "usb/b/B~1.GCO", DisplayName: "fence-post_0.4n_0.2mm_PETG_MK4_2h10m.gcode"},
		{Path: "usb/c/C~1.GCO", DisplayName: "BOOT.BIN"},
	}

	table := NewTable(rows)

	for _, query := range []string{"skull", "FENCE", "*BIN", "gcode", "zzz"} {
		want := 0

		for _, row := range rows {
			if Match(row.DisplayName, query) {
				want++
			}
		}

		if got := len(table.Match(query)); got != want {
			t.Errorf("the table matched %d rows for %q, the matcher %d", got, query, want)
		}
	}
}

// BenchmarkMatch is the measurement the design's 83 µs is about: one query over
// 1,250 records.
func BenchmarkMatch(b *testing.B) {
	rows := make([]index.FileRecord, 0, 1250)

	for at := range 1250 {
		rows = append(rows, index.FileRecord{
			Path:        "usb/folder" + string(rune('a'+at%26)) + "/FILE" + string(rune('A'+at%26)) + "~1.GCO",
			DisplayName: "part-" + string(rune('a'+at%26)) + "_0.4n_0.2mm_PLA_MK4_8h44m.gcode",
		})
	}

	table := NewTable(rows)

	b.ResetTimer()

	for range b.N {
		_ = table.Match("part*")
	}
}
