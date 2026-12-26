package index

import (
	"testing"
)

// nameCase is one row of the 40-name table: a display name, and what the slicer's
// convention says about it.
type nameCase struct {
	name     string
	material string // "" is nil
	nozzle   float64
	layer    float64
	model    string // "" is nil
	seconds  int64
	noTime   bool // the name carries no duration-shaped token
}

// TestParseName is the 40-name table of §15.1: the day grammar, two duration tokens,
// a suffix after the duration, MK4IS, MK3.9, MK3.5, FLEX, PLA+, no duration, an 8.3
// name pasted as a display name, a `_` inside the model, and the files whose names
// carry no material.
func TestParseName(t *testing.T) {
	t.Parallel()

	cases := []nameCase{
		// The measured shapes, one per column of the grid.
		{"skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode", "PLA", 0.4, 0.2, "MK4", 31440, false},
		{"fence-post_0.4n_0.2mm_PETG_MK4IS_2h10m.gcode", "PETG", 0.4, 0.2, "MK4", 7800, false},
		{"MECCA_full_bed_0.4n_0.1mm_PLA_MK4IS_3d3h43m.gcode", "PLA", 0.4, 0.1, "MK4", 272580, false},

		// A suffix after the duration, and two duration-shaped tokens: the one nearest
		// the end is the estimate and the earlier one stays name text.
		{"part_0.4n_0.2mm_PLA_MK4IS_11h41m_bed1.bgcode", "PLA", 0.4, 0.2, "MK4", 42060, false},
		{"part_0.4n_0.2mm_PLA_MK4_8h44m_8h45m.gcode", "PLA", 0.4, 0.2, "MK4", 31500, false},

		// The two models that are their own entries, and the input-shaper suffix.
		{"cube_0.4n_0.2mm_PLA_MK3.9_1d2h.gcode", "PLA", 0.4, 0.2, "MK3.9", 93600, false},
		{"cube_0.4n_0.2mm_PLA_MK3.5_2h.gcode", "PLA", 0.4, 0.2, "MK3.5", 7200, false},
		{"part_0.4n_0.2mm_PLA_MK4IS+_2h.gcode", "PLA", 0.4, 0.2, "MK4", 7200, false},
		{"part_0.4n_0.2mm_PLA_MK4_IS_2h.gcode", "PLA", 0.4, 0.2, "MK4", 7200, false},

		// The materials that were read as an em dash before the list carried them.
		{"thing_0.4n_0.2mm_FLEX_MK4_45m.gcode", "FLEX", 0.4, 0.2, "MK4", 2700, false},
		{"thing_0.4n_0.2mm_PLA+_MK4_3h.gcode", "PLA+", 0.4, 0.2, "MK4", 10800, false},
		{"part_0.4n_0.2mm_ASA_COREONE_2d.gcode", "ASA", 0.4, 0.2, "COREONE", 172800, false},
		{"part_0.4n_0.2mm_TPU_XL_5h.gcode", "TPU", 0.4, 0.2, "XL", 18000, false},
		{"part_0.4n_0.2mm_PC_MK3S_37m.gcode", "PC", 0.4, 0.2, "MK3S", 2220, false},
		{"part_0.4n_0.2mm_PVB_MK4_1h.gcode", "PVB", 0.4, 0.2, "MK4", 3600, false},
		{"part_0.4n_0.2mm_HIPS_MK4_0h30m.gcode", "HIPS", 0.4, 0.2, "MK4", 1800, false},
		{"part_0.4n_0.2mm_PVA_MINI_36h.gcode", "PVA", 0.4, 0.2, "MINI", 129600, false},

		// Lower case in the name is the list's spelling in the record: the filter's
		// distinct values must be one set of words.
		{"part_0.4n_0.2mm_pla_mk4_2h.gcode", "PLA", 0.4, 0.2, "MK4", 7200, false},

		// The traps.
		{"part_0.4n_0.2mm_;;;_MK4_2h.gcode", "", 0.4, 0.2, "MK4", 7200, false},
		{"part_0.4n_0.2mm_PLA_2h.gcode", "PLA", 0.4, 0.2, "", 7200, false},
		{"part_0.4n_0.2mm_MK4_2h.gcode", "", 0.4, 0.2, "MK4", 7200, false},
		{"part_0.2mm_PLA_MK4_2h.gcode", "PLA", 0, 0.2, "MK4", 7200, false},
		{"part_0.4n_PLA_MK4_2h.gcode", "PLA", 0.4, 0, "MK4", 7200, false},
		{"part_0.5n_0.25mm_PETG_MK4S_2h.gcode", "PETG", 0.5, 0.25, "MK4S", 7200, false},
		{"SKULL-~1.GCO", "", 0, 0, "", 0, true},
		{"BOOT.BIN", "", 0, 0, "", 0, true},
		{"firmware_4.7.2.bbf", "", 0, 0, "", 0, true},
		{"part_0.4n_0.2mm_PLA_MK4IS_8H44M.gcode", "PLA", 0.4, 0.2, "MK4", 0, true},
		{"part_0.4n_0.2mm_PLA_MK4_2024.11.02.gcode", "PLA", 0.4, 0.2, "MK4", 0, true},
		{"part_0.4n_0.2mm_PLA_NOZZLE_2h.gcode", "PLA", 0.4, 0.2, "", 7200, false},

		// Each unit of the grammar on its own, and the seconds case inside a longer one.
		{"part_0.4n_0.2mm_PLA_MK4_45s.gcode", "PLA", 0.4, 0.2, "MK4", 45, false},
		{"part_0.4n_0.2mm_PLA_MINI_1h15m51s.gcode", "PLA", 0.4, 0.2, "MINI", 4551, false},
		{"part_0.4n_0.2mm_PLA_MK4_12m30s.gcode", "PLA", 0.4, 0.2, "MK4", 750, false},
		{"part_0.4n_0.2mm_PLA_MK4_90m.gcode", "PLA", 0.4, 0.2, "MK4", 5400, false},
		{"part_0.4n_0.2mm_PLA_MK4_1d.gcode", "PLA", 0.4, 0.2, "MK4", 86400, false},
		{"part_0.4n_0.2mm_PLA_MK4_0m.gcode", "PLA", 0.4, 0.2, "MK4", 0, false},

		// Other nozzles and layers, and a path pasted as a display name.
		{"part_0.6n_0.3mm_PETG_MK4_8h.gcode", "PETG", 0.6, 0.3, "MK4", 28800, false},
		{"part_1.0n_0.05mm_ABS_MK4_2h.gcode", "ABS", 1, 0.05, "MK4", 7200, false},
		{"usb/taran/thing_0.4n_0.2mm_PLA_MK4_2h.gcode", "PLA", 0.4, 0.2, "MK4", 7200, false},
		{"spool_0.4n_0.2mm_TPU_MK3S_30m.gcode", "TPU", 0.4, 0.2, "MK3S", 1800, false},
	}

	if len(cases) != 40 {
		t.Fatalf("the table holds %d names, and §15.1 names 40", len(cases))
	}

	for _, held := range cases {
		t.Run(held.name, func(t *testing.T) {
			t.Parallel()

			fields := ParseName(held.name, DefaultMaterials, DefaultModels)

			if got := text(fields.Material); got != held.material {
				t.Errorf("material = %q, want %q", got, held.material)
			}

			if got := number(fields.NozzleMM); got != held.nozzle {
				t.Errorf("nozzle = %v, want %v", got, held.nozzle)
			}

			if got := number(fields.LayerMM); got != held.layer {
				t.Errorf("layer = %v, want %v", got, held.layer)
			}

			if got := text(fields.Model); got != held.model {
				t.Errorf("model = %q, want %q", got, held.model)
			}

			switch {
			case held.noTime && fields.Seconds != nil:
				t.Errorf("seconds = %d, want nil: the name carries no duration-shaped token", *fields.Seconds)
			case !held.noTime && fields.Seconds == nil:
				t.Errorf("seconds = nil, want %d", held.seconds)
			case !held.noTime && *fields.Seconds != held.seconds:
				t.Errorf("seconds = %d, want %d", *fields.Seconds, held.seconds)
			}
		})
	}
}

// TestParseNameNeedsNoCodeChangeForANewValue is the point of the two lists being
// data: a material or a model nobody has seen is read as soon as the list carries it,
// and nothing in this package changes.
func TestParseNameNeedsNoCodeChangeForANewValue(t *testing.T) {
	t.Parallel()

	name := "part_0.4n_0.2mm_PA6CF_MK5_2h.gcode"

	if fields := ParseName(name, DefaultMaterials, DefaultModels); fields.Material != nil || fields.Model != nil {
		t.Fatalf("a name carrying PA6CF and MK5 read %v / %v, and neither is in the seed", text(fields.Material), text(fields.Model))
	}

	materials := append(append([]string{}, DefaultMaterials...), "PA6CF")
	models := append(append([]string{}, DefaultModels...), "MK5")

	fields := ParseName(name, materials, models)
	if got := text(fields.Material); got != "PA6CF" {
		t.Fatalf("material = %q, want PA6CF once the list carries it", got)
	}

	if got := text(fields.Model); got != "MK5" {
		t.Fatalf("model = %q, want MK5 once the list carries it", got)
	}
}

// TestDefaultSeedCarriesFlex pins the one addition review 1 made for a reason: 83
// files on the reference tree state FLEX and read an em dash before it was there.
func TestDefaultSeedCarriesFlex(t *testing.T) {
	t.Parallel()

	for _, wanted := range []string{"FLEX", "PLA+", "XL", "MK3.9", "MK3.5", "COREONE"} {
		found := false

		for _, entry := range append(append([]string{}, DefaultMaterials...), DefaultModels...) {
			if entry == wanted {
				found = true

				break
			}
		}

		if !found {
			t.Errorf("the seed lists do not carry %q", wanted)
		}
	}
}

// TestModelSuffixIsNotANewModel holds MK4IS to MK4 and MK3.9 to itself, in both
// directions: the suffix rule must not fold a model the list carries.
func TestModelSuffixIsNotANewModel(t *testing.T) {
	t.Parallel()

	for token, want := range map[string]string{
		"MK4IS": "MK4", "MK4IS+": "MK4", "MK4": "MK4",
		"MK3.9": "MK3.9", "MK3.5": "MK3.5", "MK3S": "MK3S", "MK3": "MK3",
		"XL": "XL", "COREONE": "COREONE", "MINI": "MINI",
	} {
		got, ok := ModelOf(token, DefaultModels)
		if !ok || got != want {
			t.Errorf("ModelOf(%q) = %q, %v; want %q", token, got, ok, want)
		}
	}

	for _, token := range []string{"MK4X", "MK3.9S", "ZZZ"} {
		if got, ok := ModelOf(token, DefaultModels); ok {
			t.Errorf("ModelOf(%q) = %q, and that is not a model", token, got)
		}
	}
}

// text answers a pointer's value or the empty string.
func text(held *string) string {
	if held == nil {
		return ""
	}

	return *held
}

// number answers a pointer's value or zero.
func number(held *float64) float64 {
	if held == nil {
		return 0
	}

	return *held
}
