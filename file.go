package main

import (
	"net/http"
	"strings"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/fault"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/fleet"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/gcode"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// getFileRoute is GET /file: one file, its slicer configuration and its history — index only,
// no device read (FR-8, FR-92, REV-15).
//
// The raw metadata document is loaded on demand from the store for this one version and is
// never held resident (FR-84). A missing document with `config_state: head` is reported as head
// with its key count, because the record already knows it.
func getFileRoute(w http.ResponseWriter, r *http.Request) {
	current := runningApp()
	if current == nil {
		refuse(w, r, NotConfigured.New("the host has not sent this module its settings yet"))

		return
	}

	principal, ok := principalOf(w, r)
	if !ok {
		return
	}

	query := r.URL.Query()

	printerID := strings.TrimSpace(query.Get("printer"))
	filePath := strings.TrimSpace(query.Get("path"))

	printer, ok := current.resolvePrinter(w, r, principal, printerID, filePath)
	if !ok {
		return
	}

	snapshot, present := current.publisher.Get(printer.ID)
	if !present || snapshot == nil {
		refuse(w, r, FileNotFound.New("there is no file at that path on a printer this account can see").
			With(fieldPath(filePath)))

		return
	}

	record, present := snapshot.File(filePath)
	if !present {
		refuse(w, r, FileNotFound.New("there is no file at that path on a printer this account can see").
			With(fieldPath(filePath)))

		return
	}

	raw, readAt, ok := current.rawOf(printer.ID, *record)
	if !ok {
		return
	}

	history := make([]historyRow, 0, 8)

	for _, row := range snapshot.History {
		if row.MatchedPath == nil || *row.MatchedPath != record.Path {
			continue
		}

		history = append(history, historyOf(row))
	}

	answer(w, http.StatusOK, fileAnswer{
		File:       detailOf(*record),
		Slicer:     slicerOf(*record, raw, readAt),
		History:    history,
		GroupsNote: noteOf(*record),
		Printable:  current.filePrintable(w, r, principal, printer, *record),
	})
}

// fieldPath is one refusal's path parameter, so the body names the path a person pasted.
func fieldPath(path string) fault.Param { return fault.StringParam("path", path) }

// rawOf loads one file version's raw document, and answers the moment it was read. A document
// that is not there is not an error: the record's own config_state is what the page draws.
func (a *app) rawOf(printerID string, record index.FileRecord) (gcode.RawDocument, *time.Time, bool) {
	if a.store == nil {
		return gcode.RawDocument{}, nil, true
	}

	held, present, err := a.store.ReadDoc(printerID, index.VersionKey(record))
	if err != nil {
		return gcode.RawDocument{}, nil, true
	}

	if !present {
		return gcode.RawDocument{}, nil, true
	}

	at := held.ReadAt.UTC()

	return held, &at, true
}

// The eight sections the slicer configuration is grouped into, in the order the details page
// draws them. A key is placed by its name, case-insensitively, and a key this build does not
// know lands in `everything_else` rather than being guessed into the wrong section (ui §4.5).
//
//nolint:gochecknoglobals // a fixed table both the answer and its test read.
var sectionKeys = []struct {
	name string
	keys []string
}{
	{"filament", []string{
		"filament_type", "filament used [g]", "filament used [mm]", "filament used [cm3]",
		"filament_colour", "filament_diameter", "filament_density", "filament_cost",
		"filament_settings_id", "filament_max_volumetric_speed",
	}},
	{"layers", []string{
		"layer_height", "first_layer_height", "perimeters", "top_solid_layers",
		"bottom_solid_layers", "fill_density", "fill_pattern", "external_perimeters_first",
	}},
	{"supports", []string{
		"support_material", "support_material_type", "support_material_threshold",
		"support_material_xy_spacing", "support_material_angle", "raft_layers",
	}},
	{"adhesion", []string{
		"brim_width", "brim_type", "skirt_loops", "skirt_distance", "raft_contact_distance",
	}},
	{"surface", []string{
		"fuzzy_skin", "fuzzy_skin_thickness", "ironing", "ironing_type", "seam_position",
	}},
	{"speed", []string{
		"max_volumetric_speed", "perimeter_speed", "infill_speed", "solid_infill_speed",
		"travel_speed", "first_layer_speed", "external_perimeter_speed",
	}},
	{"temperatures", []string{
		"temperature", "first_layer_temperature", "bed_temperature",
		"first_layer_bed_temperature", "chamber_temperature", "chamber_minimal_temperature",
	}},
	{"multi", []string{
		"tool_changes", "tools_used", "single_extruder_multi_material",
		"wipe_tower", "ooze_prevention", "purge_into_infill",
	}},
}

// slicerOf renders one file's slicer configuration in its four states.
func slicerOf(record index.FileRecord, raw gcode.RawDocument, readAt *time.Time) slicerAnswer {
	held := slicerAnswer{
		State:          record.ConfigState,
		Keys:           record.ConfigKeys,
		ReadAt:         readAt,
		Source:         raw.Source,
		Complete:       raw.Complete,
		Sections:       map[string]map[string]string{},
		EverythingElse: map[string]string{},
		Duplicates:     raw.Duplicates,
	}

	if record.ConfigState == index.ConfigNone || record.ConfigState == "" {
		return held
	}

	placed := make(map[string]bool, len(raw.Config))

	for _, section := range sectionKeys {
		keys := map[string]string{}

		for _, wanted := range section.keys {
			for key, value := range raw.Config {
				if !strings.EqualFold(key, wanted) {
					continue
				}

				keys[key] = value
				placed[key] = true
			}
		}

		if len(keys) > 0 {
			held.Sections[section.name] = keys
		}
	}

	for key, value := range raw.Config {
		if !placed[key] {
			held.EverythingElse[key] = value
		}
	}

	// The comments are the file's own header — what it was sliced by, what it estimates — and
	// they belong with the rest of what the file said rather than in a section of their own.
	for key, value := range raw.Comments {
		if _, taken := held.EverythingElse[key]; !taken {
			held.EverythingElse[key] = value
		}
	}

	return held
}

// noteOf is the one line the details page prints about the file's hash: a hash exists only
// when the file was read to its end, and a page that showed a blank would look like a failure.
func noteOf(record index.FileRecord) groupsNote {
	if record.SHA256 != nil && *record.SHA256 != "" {
		return groupsNote{}
	}

	return groupsNote{SHA256: "not computed: the file has not been read to the end"}
}

// filePrintable is the details page's Start Print answer, and the confirmation it carries. A
// confirmation is issued on every read of a file the caller may print (§10.2).
func (a *app) filePrintable(
	w http.ResponseWriter, r *http.Request, principal string, printer fleet.Printer, record index.FileRecord,
) filePrintable {
	held := filePrintable{}

	one, ok := a.printableOf(w, r, principal, record, time.Now().UTC(), printer.Driver)
	if !ok {
		return held
	}

	held.Allowed = one.Allowed
	held.Reason = one.Reason

	if !held.Allowed {
		return held
	}

	issued := time.Now().UTC()
	nonce := a.nonces.Issue(nonceFields{
		Principal: principal,
		PrinterID: printer.ID,
		Path:      record.Path,
		Version:   record.Version,
		Issued:    issued,
	})

	held.Confirmation = &confirmation{Nonce: nonce, ExpiresAt: expiresAt(issued)}

	return held
}
