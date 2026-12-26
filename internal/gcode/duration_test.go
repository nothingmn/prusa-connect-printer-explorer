package gcode

import "testing"

// TestDHMSParser is §15.1's table for the slicer's own time sentences, plus the shapes
// that must read as zero rather than as a guess.
func TestDHMSParser(t *testing.T) {
	t.Parallel()

	cases := []struct {
		text string
		want int64
	}{
		{"37s", 37},
		{"2m 31s", 151},
		{"1h 15m 51s", 4551},
		{"1d 2h", 93600},
		{"8h 44m 12s", 31452},
		{"3d3h43m", 272580},
		{"1m", 60},
		{"0s", 0},
		{"12h", 43200},

		// Anything that is not a run of number-and-unit pairs reads as zero: an em dash,
		// an empty value, a unit nobody has, a sentence with a comma in it.
		{"", 0},
		{"—", 0},
		{"8 hours 44 minutes", 0},
		{"1h, 2m", 0},
		{"h", 0},
		{"8", 0},
		{"8h44", 0},
	}

	for _, held := range cases {
		if got := ParseDHMS(held.text); got != held.want {
			t.Errorf("ParseDHMS(%q) = %d, want %d", held.text, got, held.want)
		}
	}
}
