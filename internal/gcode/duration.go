package gcode

import "strings"

// ParseDHMS reads the slicer's own time strings: "8h 44m 12s", "37s", "1d 2h",
// "2m 31s". It answers seconds, and 0 for anything it cannot read.
//
// It is deliberately a different function from the name parser's grammar: one
// reads a single token of a file name, the other a sentence a person reads in the
// statistics block. A fixed HH:MM:SS would read neither.
func ParseDHMS(text string) int64 {
	var total int64

	at, components := 0, 0

	for at < len(text) {
		if text[at] == ' ' || text[at] == '\t' {
			at++

			continue
		}

		start := at
		for at < len(text) && text[at] >= '0' && text[at] <= '9' {
			at++
		}

		if at == start || at >= len(text) {
			return 0
		}

		unit := text[at]
		at++

		seconds, known := unitSeconds(unit)
		if !known {
			return 0
		}

		var count int64

		for _, digit := range []byte(text[start : at-1]) {
			count = count*10 + int64(digit-'0')
			if count > 1_000_000 {
				return 0
			}
		}

		total += count * seconds
		components++
	}

	if components == 0 {
		return 0
	}

	return total
}

// unitSeconds is what one unit letter is worth.
func unitSeconds(unit byte) (int64, bool) {
	switch unit {
	case 'd':
		return 24 * 60 * 60, true
	case 'h':
		return 60 * 60, true
	case 'm':
		return 60, true
	case 's':
		return 1, true
	default:
		return 0, false
	}
}

// splitList splits a per-extruder value such as "PLA;PETG" into its entries. The
// raw string is kept as written beside the split, so a multi-material file's
// per-tool figures survive.
func splitList(value string) []string {
	held := strings.Split(value, ";")

	trimmed := make([]string, 0, len(held))

	for _, entry := range held {
		trimmed = append(trimmed, strings.TrimSpace(entry))
	}

	return trimmed
}
