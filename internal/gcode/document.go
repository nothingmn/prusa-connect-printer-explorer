// Package gcode reads the metadata a sliced file carries: the comment scanner and
// the two configuration blocks of an ASCII .gcode file, and the block walker of a
// .bgcode file.
//
// It reads bytes it is given and opens nothing. Deciding when a file is worth
// reading, and fetching it, is internal/prusalink's and internal/enrich's job.
//
// No line here is copied from libbgcode (AGPL-3.0), PrusaSlicer (AGPL-3.0) or the
// Connect core's own metadata reader. The formats are public specifications and
// the structures are facts; the readers are written from the specification and
// checked against real files.
package gcode

import (
	"sort"
	"strings"
	"time"
)

// SchemaVersion is the shape of a raw metadata document. A document written by a
// newer release is refused by name (NFR-9).
const SchemaVersion = 1

// The two sources a raw document records: a .bgcode head read, or a whole-file
// .gcode read. They are the only two ways a document comes into being.
const (
	SourceHead = "prusalink-head"
	SourceFile = "prusalink-file"
)

// The key bounds. One pathological file must not exhaust a 64 MiB budget, so a
// retained value is capped and the one line that is expected to be long —
// objects_info — gets a larger cap of its own.
const (
	MaxValueBytes   = 4 << 10
	MaxObjectsBytes = 16 << 10
	// ObjectsInfoKey is the comment key whose value is allowed the larger bound.
	ObjectsInfoKey = "objects_info"
)

// RawDocument is one file version's metadata, field for field data-model §7.4. It
// is written once per version by the store and read on demand by the details
// route, so it is never resident as a whole.
type RawDocument struct {
	SchemaVersion int       `json:"schema_version"`
	PrinterID     string    `json:"printer_id"`
	Path          string    `json:"path"`
	Version       string    `json:"version"`
	ReadAt        time.Time `json:"read_at"`
	ReadBytes     int64     `json:"read_bytes"`
	// Source is prusalink-head or prusalink-file. The reader leaves it to the
	// caller, because only the caller knows which read it performed.
	Source string `json:"source"`
	// Complete is false when the read was cut short: a configuration block whose
	// end marker never arrived, a block whose CRC did not match, or a payload that
	// would not decode. A partial document is kept and marked, never presented as
	// whole.
	Complete bool `json:"complete"`
	// Comments is the key-to-value map from `; key = value` lines outside the
	// configuration block.
	Comments map[string]string `json:"comments"`
	// Config is the key-to-value map from the configuration block: the INI block of
	// a .gcode file, or the merged metadata blocks of a .bgcode file.
	Config map[string]string `json:"config"`
	// JSONConfig is the 3.0 block's document, and nil for a file that carries none.
	JSONConfig map[string]any `json:"json_config,omitempty"`
	// Duplicates counts the keys written more than once, which keeps its last
	// value.
	Duplicates map[string]int `json:"duplicates,omitempty"`
	// SawGCode is the .bgcode walker's own answer that it reached the first G-code
	// block: everything before it has been read, so the metadata prefix is whole. It is
	// the flag a head read waits for, because a parse that ran out of bytes part-way
	// through the chain has keys too — it just does not have all of them.
	SawGCode bool `json:"saw_gcode,omitempty"`
	// PrefixWhole is the walker's answer that the metadata prefix is whole: it is set when
	// the walk reached the first block that is not metadata — a thumbnail, or the G-code
	// block. The four metadata types are written before the pictures, so a walk that got to
	// a picture has every setting the file carries; it is the marker a head read is counted
	// on (PMC-08), and it is why a picture's payload is not read: 64 KiB spent on an image is
	// 64 KiB that could not hold the settings.
	PrefixWhole bool `json:"prefix_whole,omitempty"`
	// ToolsUsed and ToolChanges exist only after a whole-file read.
	ToolsUsed   []int `json:"tools_used,omitempty"`
	ToolChanges *int  `json:"tool_changes,omitempty"`
	// SHA256 is the whole-file hash, and only a full read produces one.
	SHA256 *string `json:"sha256,omitempty"`
}

// NewRawDocument returns an empty document for one file version.
func NewRawDocument(printerID, path, version string) RawDocument {
	return RawDocument{
		SchemaVersion: SchemaVersion,
		PrinterID:     printerID,
		Path:          path,
		Version:       version,
		Complete:      true,
		Comments:      map[string]string{},
		Config:        map[string]string{},
	}
}

// Keys is how many keys the document holds: the comments and the configuration
// together. It is the number a file record's config_keys carries, so the page can
// say "312 settings" without loading the document.
func (d RawDocument) Keys() int {
	return len(d.Comments) + len(d.Config)
}

// ConfigKeys is how many keys the configuration block holds, which is the number
// the slicer-settings heading counts.
func (d RawDocument) ConfigKeys() int {
	return len(d.Config)
}

// Whole answers whether this document is the whole of the metadata it was read for, which is
// what "this version has been read" means (PMC-08).
//
// A head read is whole when the walk reached the first block that is not metadata, because the
// four metadata types are written before the pictures and nothing after a picture is metadata:
// `prefix_whole` is that answer, and `saw_gcode` is the same answer from the walk that went on to
// the G-code block. A whole-file `.gcode` read is whole when its configuration block closed, which
// is `complete`. A document that is not whole is kept and marked, never presented as the read, and
// never counted as one.
func (d RawDocument) Whole() bool {
	if d.Source == SourceHead {
		return d.PrefixWhole || d.SawGCode
	}

	return d.Complete
}

// ToolsUsedList answers the distinct tool numbers, sorted, as a copy. It is what a
// file record's tools_used carries after a full read.
func (d RawDocument) ToolsUsedList() []int {
	held := append([]int(nil), d.ToolsUsed...)
	sort.Ints(held)

	return held
}

// noteDuplicate records that a key was written more than once, and how many times it was
// written in total: "occurred more than once, with their count".
func (d *RawDocument) noteDuplicate(key string) {
	if d.Duplicates == nil {
		d.Duplicates = map[string]int{}
	}

	if _, seen := d.Duplicates[key]; seen {
		d.Duplicates[key]++

		return
	}

	d.Duplicates[key] = 2
}

// setComment keeps one comment key, honouring the key's own bound, recording a
// repetition, and keeping a per-extruder list's split form beside it.
func (d *RawDocument) setComment(key, value string) {
	if _, seen := d.Comments[key]; seen {
		d.noteDuplicate(key)
	}

	d.Comments[key] = bounded(key, value)
	d.splitList(key, value, d.Comments)
}

// setConfig keeps one configuration key, honouring the key's own bound, recording a
// repetition, and keeping a per-extruder list's split form beside it.
func (d *RawDocument) setConfig(key, value string) {
	if _, seen := d.Config[key]; seen {
		d.noteDuplicate(key)
	}

	d.Config[key] = bounded(key, value)
	d.splitList(key, value, d.Config)
}

// splitList keeps a per-extruder value's split form under a derived key, so a
// multi-material file's per-tool figures survive as data rather than as a string a
// reader has to split. The raw string is never replaced by it.
func (d *RawDocument) splitList(key, value string, into map[string]string) {
	if !strings.Contains(value, ";") {
		return
	}

	into[key+" [list]"] = strings.Join(splitList(value), ",")
}

// bounded caps a retained value, so one pathological line cannot fill the
// process's memory budget.
func bounded(key, value string) string {
	limit := MaxValueBytes
	if key == ObjectsInfoKey {
		limit = MaxObjectsBytes
	}

	if len(value) <= limit {
		return value
	}

	return value[:limit]
}
