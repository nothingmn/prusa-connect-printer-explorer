package index

import (
	"strconv"
	"strings"
)

// DefaultMaterials is the seed of materials.json: the materials the file-name
// reader looks for. It is data, not code — the store writes this list on first
// open and the reader is handed whatever the document then holds, so a material
// missing from it needs no release to add.
//
// FLEX is in the seed because 83 files on the reference tree state it. Compound
// forms such as PLA+ are matched as the token the slicer wrote, not by a prefix
// rule: a name that says PLA+ is that material, not PLA.
//
//nolint:gochecknoglobals // a seed list, read once and copied into the store.
var DefaultMaterials = []string{
	"PLA", "PETG", "ASA", "ABS", "TPU", "PC", "PVB", "HIPS", "PVA", "FLEX", "PLA+",
}

// DefaultModels is the seed of printer-models.json: the printer models the
// reader looks for, on the same footing. MK3.9 and MK3.5 are their own entries
// and are never folded into MK3, and XL is present because a closed list is what
// left it out before.
//
//nolint:gochecknoglobals // a seed list, read once and copied into the store.
var DefaultModels = []string{
	"MK3", "MK3S", "MK3.9", "MK3.5", "MK4", "MK4S", "MINI", "COREONE", "XL",
}

// modelSuffixes are the input-shaper suffixes a name may append to a model the
// list holds. MK4IS is MK4 with the input shaper on; it is one model to a person
// reading the grid, and two printers to a slicer.
//
//nolint:gochecknoglobals // a fixed set read by one function.
var modelSuffixes = []string{"IS+", "IS"}

// NameFields is what a display name can say. Every field is a pointer or nil
// because a name that does not say something must read as unknown rather than as
// zero.
type NameFields struct {
	Material *string
	NozzleMM *float64
	LayerMM  *float64
	Model    *string
	Seconds  *int64
}

// ParseName reads the slicer's convention out of a display name:
//
//	skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode
//
// The rules are data-model §3's, in its order, and nothing else is inferred: no
// size, no history, and no guess at a duration a name does not carry.
//
//  1. the lower-cased extension is stripped and the stem split on "_"
//  2. a token matching ^[0-9.]+n$ is the nozzle, one matching ^[0-9.]+mm$ is the
//     layer height; each is the first token that matches
//  3. any token may be the duration, and when more than one is, the one nearest
//     the end wins
//  4. the token after the layer height is tried as the material first, then the
//     first token in the list wins
//  5. a token in the model list is the model, and a model plus IS or IS+ is that
//     model
func ParseName(displayName string, materials, models []string) NameFields {
	var held NameFields

	stem := stemOf(displayName)
	if stem == "" {
		return held
	}

	tokens := strings.Split(stem, "_")

	layerAt := -1

	for at, token := range tokens {
		if held.NozzleMM == nil {
			if mm, ok := numberWithSuffix(token, "n"); ok {
				held.NozzleMM = &mm
			}
		}

		if layerAt < 0 {
			if mm, ok := numberWithSuffix(token, "mm"); ok {
				held.LayerMM = &mm
				layerAt = at
			}
		}
	}

	// Any token may be the duration, and the nearest the end is the estimate:
	// …_0.1mm_PLA_MK4IS_11h41m_bed1.bgcode is why the suffix rule exists.
	for _, token := range tokens {
		if seconds, ok := DurationToken(token); ok {
			value := seconds
			held.Seconds = &value
		}
	}

	if layerAt >= 0 && layerAt+1 < len(tokens) {
		if material, ok := InList(tokens[layerAt+1], materials); ok {
			held.Material = &material
		}
	}

	if held.Material == nil {
		for _, token := range tokens {
			if material, ok := InList(token, materials); ok {
				held.Material = &material

				break
			}
		}
	}

	for _, token := range tokens {
		if model, ok := ModelOf(token, models); ok {
			held.Model = &model

			break
		}
	}

	return held
}

// stemOf strips the extension from a display name. The extension is text after
// the last "." and is not required to be one: a name with no dot is all stem.
func stemOf(name string) string {
	trimmed := strings.TrimSpace(name)

	if at := strings.LastIndexByte(trimmed, '.'); at > 0 {
		return trimmed[:at]
	}

	return trimmed
}

// numberWithSuffix reads a token such as 0.4n or 0.2mm. The suffix is required
// and the number before it must be digits and dots only, so a name like
// 2024.11.02 is not read as a nozzle.
func numberWithSuffix(token, suffix string) (float64, bool) {
	if !strings.HasSuffix(token, suffix) || len(token) == len(suffix) {
		return 0, false
	}

	digits := token[:len(token)-len(suffix)]
	for _, char := range digits {
		if (char < '0' || char > '9') && char != '.' {
			return 0, false
		}
	}

	value, err := strconv.ParseFloat(digits, 64)
	if err != nil {
		return 0, false
	}

	return value, true
}

// DurationToken reads one duration-shaped token: a run of components in the order
// days, hours, minutes, seconds, each a whole number and a unit letter, with at
// least one component. Days are part of the grammar because the reference tree's
// largest files state three of them and the hours-only grammar read them as nil.
func DurationToken(token string) (int64, bool) {
	if token == "" {
		return 0, false
	}

	var total int64

	at, components := 0, 0

	for _, unit := range []struct {
		letter  byte
		seconds int64
	}{
		{'d', 24 * 60 * 60},
		{'h', 60 * 60},
		{'m', 60},
		{'s', 1},
	} {
		start := at
		for at < len(token) && token[at] >= '0' && token[at] <= '9' {
			at++
		}

		if at == start {
			// This component is absent, which the grammar allows for every one of them.
			continue
		}

		if at >= len(token) || token[at] != unit.letter {
			// Digits that belong to a later component: put them back and try the next
			// unit, because "0h30m" has no day component and is not a malformed token.
			at = start

			continue
		}

		count, err := strconv.ParseInt(token[start:at], 10, 64)
		if err != nil || count > 1_000_000 {
			return 0, false
		}

		total += count * unit.seconds

		at++
		components++
	}

	if at != len(token) || components == 0 {
		return 0, false
	}

	return total, true
}

// InList answers the list's own spelling of a token, case-insensitively, and
// false when the token is not in the list. Returning the list's spelling is what
// makes the material filter's distinct values one set of words rather than two.
func InList(token string, list []string) (string, bool) {
	for _, entry := range list {
		if strings.EqualFold(strings.TrimSpace(token), entry) {
			return entry, true
		}
	}

	return "", false
}

// ModelOf answers the model a token names: an entry of the list, or one of those
// entries with an input-shaper suffix on it. A token in the list always wins over
// a token with a suffix, which is what keeps MK3.9 from being folded into MK3.
func ModelOf(token string, models []string) (string, bool) {
	if model, ok := InList(token, models); ok {
		return model, true
	}

	for _, model := range models {
		if len(token) <= len(model) || !strings.EqualFold(token[:len(model)], model) {
			continue
		}

		rest := token[len(model):]
		for _, suffix := range modelSuffixes {
			if strings.EqualFold(rest, suffix) {
				return model, true
			}
		}
	}

	return "", false
}
