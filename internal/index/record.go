// Package index holds one printer's index: the records a listing, a name and a
// job history produce, the readers that build them, and the immutable snapshot a
// request reads.
//
// Nothing here touches a file or a socket. The walk reads a printer and writes
// documents through internal/store; this package decides what a record means.
package index

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/deviceapi"
)

// SchemaVersion is the shape of every document this package defines: the
// printer's index, its enrichment queue and a raw metadata document. It is
// raised when a field changes meaning, and a document written by a newer build is
// refused by name rather than half-read (NFR-9, FR-109).
const SchemaVersion = 1

// The states a record's own enums use. They are written into the document as
// words, so a reader of index.json sees the same vocabulary the page does.
const (
	// ConfigNone means no read of this file's settings has happened.
	ConfigNone = "none"
	// ConfigHead means a .bgcode metadata block was read: the file's own header,
	// not the slicer configuration at its end.
	ConfigHead = "head"
	// ConfigFull means a whole-file read completed.
	ConfigFull = "full"
	// ConfigFailed means the last attempt failed. It is distinct from ConfigNone
	// because "not read yet" and "tried and failed" are two different sentences
	// on the page.
	ConfigFailed = "failed"

	// StorageMounted and StorageAbsent are the two answers a printer's storage has.
	StorageMounted = "mounted"
	StorageAbsent  = "absent"

	// ConnectionConnected and ConnectionNotAnswering are the two answers the
	// host's device record has.
	ConnectionConnected    = "connected"
	ConnectionNotAnswering = "not answering"

	// WalkIdle, WalkWalking and WalkBackoff are the scheduler's own states.
	WalkIdle    = "idle"
	WalkWalking = "walking"
	WalkBackoff = "backoff"

	// The three match kinds of a history row (data-model §4).
	MatchFolderShort = "folder+short"
	MatchDisplay     = "display"
	MatchNone        = "none"

	// The four outcomes a job row normalises to. Unknown means the server does
	// not know how it ended, and it is never rendered as a failure.
	OutcomeFinished  = "finished"
	OutcomeFailed    = "failed"
	OutcomeCancelled = "cancelled"
	OutcomeUnknown   = "unknown"
)

// Document is one printer's index, exactly data-model §11's table. It is written
// by the walk alone; the enrichment queue lives beside it in EnrichDocument, so
// two whole-document writers never own one file.
type Document struct {
	SchemaVersion    int                     `json:"schema_version"`
	Printer          PrinterRef              `json:"printer"`
	Walk             WalkState               `json:"walk_state"`
	BuiltAt          time.Time               `json:"built_at"`
	CompletedAt      time.Time               `json:"completed_at"`
	Folders          map[string]FolderRecord `json:"folders"`
	Files            map[string]FileRecord   `json:"files"`
	History          []HistoryRecord         `json:"history"`
	HistoryUnmatched int                     `json:"history_unmatched"`
	Storage          string                  `json:"storage_state"`
	Connection       string                  `json:"connection_state"`
}

// PrinterRef is which printer a document or a record belongs to. The id is the
// host's device id; the name is display only and a rename never changes an
// identity.
type PrinterRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// WalkState is the scheduler's own record for one printer (FR-110).
type WalkState struct {
	State    string    `json:"state"`
	Attempts int       `json:"attempts"`
	Last     time.Time `json:"last_attempt"`
	Reason   string    `json:"reason,omitempty"`
}

// FolderRecord is one folder this printer has been read at, or tried to read
// (data-model §10). Complete describes the current attempt and never the stored
// rows: a folder that completed once and is re-reading keeps its rows.
type FolderRecord struct {
	Path     string    `json:"path"`
	ReadAt   time.Time `json:"read_at"`
	Entries  int       `json:"entries_seen"`
	Complete bool      `json:"complete"`
	Attempts int       `json:"attempts_this_pass"`
	Deferred bool      `json:"deferred,omitempty"`
}

// EnrichState is what the enrichment worker remembers about one printer.
type EnrichState struct {
	Queue      []EnrichItem     `json:"queue"`
	SpentToday map[string]int64 `json:"spent_today"`
	Completed  []string         `json:"completed"`
	Off        string           `json:"off_reason,omitempty"`
	// Skipped is the versions no read will ever touch, keyed by version key, with the
	// sentence the file's own page shows. A file larger than a whole day's budget is the
	// only thing that lands here (FR-83): it is not a failure and it is not retried, so it
	// is neither the queue nor the completed list.
	Skipped map[string]string `json:"skipped,omitempty"`
}

// EnrichDocument is printers/<id>/enrich.json: EnrichState plus its own schema
// version. The walk never opens it, and the enrichment worker never opens the
// index; the snapshot carries a copy so an answer reports both from one read.
type EnrichDocument struct {
	SchemaVersion int `json:"schema_version"`
	EnrichState
}

// EnrichItem is one file version waiting to be read.
type EnrichItem struct {
	Path       string `json:"path"`
	VersionKey string `json:"version_key"`
	SizeBytes  int64  `json:"size_bytes"`
	Kind       string `json:"kind"`
	Attempts   int    `json:"attempts"`
	LastError  string `json:"last_error,omitempty"`
}

// The two kinds of enrichment read.
const (
	KindHead = "head"
	KindFull = "full"
)

// FileRecord is one file on one printer, field for field data-model §2 with
// nothing added.
//
// Every nullable field is a pointer so that "the file did not say" is
// distinguishable from zero, which NFR-10 and FR-79 both require. HasThumbnail is
// a field of the answer and not of the document: it is filled from the in-memory
// hint at serialisation time and index.json always carries unknown.
type FileRecord struct {
	PrinterID           string     `json:"printer_id"`
	PrinterName         string     `json:"printer_name"`
	Path                string     `json:"path"`
	Folder              string     `json:"folder"`
	ShortName           string     `json:"short_name"`
	DisplayName         string     `json:"display_name"`
	SizeBytes           int64      `json:"size_bytes"`
	Modified            time.Time  `json:"modified"`
	ReadOnly            bool       `json:"read_only"`
	Extension           string     `json:"extension"`
	Material            *string    `json:"material"`
	NozzleMM            *float64   `json:"nozzle_mm"`
	LayerHeightMM       *float64   `json:"layer_height_mm"`
	PrinterModel        *string    `json:"printer_model"`
	EstimatedSeconds    *int64     `json:"estimated_seconds"`
	FilamentG           *float64   `json:"filament_g"`
	ConfigState         string     `json:"config_state"`
	ConfigKeys          int        `json:"config_keys"`
	ToolChanges         *int       `json:"tool_changes"`
	ToolsUsed           []int      `json:"tools_used"`
	RawDoc              *string    `json:"raw_doc"`
	SHA256              *string    `json:"sha256"`
	HasThumbnail        string     `json:"has_thumbnail"`
	TimesPrinted        int        `json:"times_printed"`
	LastPrintedAt       *time.Time `json:"last_printed_at"`
	LastOutcome         *string    `json:"last_outcome"`
	LastDurationSeconds *int64     `json:"last_duration_seconds"`
	TotalPrintSeconds   int64      `json:"total_print_seconds"`
	FolderReadAt        time.Time  `json:"folder_read_at"`
	Version             string     `json:"version"`
}

// HistoryRecord is one print job, after dedupe and after the join (data-model §4).
//
// JobID is the host's version 7 UUID for the print and is the dedupe key.
// DeviceJobID is the printer's own job number: it is displayed and never keyed
// on, because a machine reuses its numbers after a reset.
type HistoryRecord struct {
	JobID           string     `json:"job_id"`
	Started         time.Time  `json:"started"`
	Ended           *time.Time `json:"ended"`
	State           string     `json:"state"`
	Outcome         string     `json:"outcome"`
	DurationSeconds *int64     `json:"duration_seconds"`
	PrinterPath     string     `json:"printer_path"`
	DisplayName     string     `json:"display_name"`
	MatchedPath     *string    `json:"matched_path"`
	MatchKind       string     `json:"match_kind"`
	DeviceJobID     string     `json:"device_job_id"`
}

// ErrNewer is the refusal NFR-9 and FR-109 require: a document written by a newer
// release is refused by name, and refusing one printer's document never stops
// another's from loading.
type ErrNewer struct {
	// Found is the schema version the document carries.
	Found int
	// This is the version this build reads.
	This int
}

// Error names both versions, because a reader of the log has to know which build
// wrote the document and which one refused it.
func (e ErrNewer) Error() string {
	return fmt.Sprintf("index: schema version %d is newer than this build's %d", e.Found, e.This)
}

// Newer reports whether err is the refusal of a document from a newer release.
func Newer(err error) bool {
	var newer ErrNewer

	return errors.As(err, &newer)
}

// CheckSchemaVersion refuses a document from a newer release and accepts an older
// one, which is the reader's job to migrate.
func CheckSchemaVersion(found int) error {
	if found > SchemaVersion {
		return ErrNewer{Found: found, This: SchemaVersion}
	}

	return nil
}

// NewDocument returns an empty document for one printer, with the two maps a
// caller writes into already made so an absent map is never a nil dereference.
func NewDocument(printer PrinterRef) Document {
	return Document{
		SchemaVersion: SchemaVersion,
		Printer:       printer,
		Walk:          WalkState{State: WalkIdle},
		Folders:       map[string]FolderRecord{},
		Files:         map[string]FileRecord{},
		History:       []HistoryRecord{},
		Storage:       StorageMounted,
		Connection:    ConnectionConnected,
	}
}

// NewEnrichDocument returns an empty queue for one printer.
func NewEnrichDocument() EnrichDocument {
	return EnrichDocument{
		SchemaVersion: SchemaVersion,
		EnrichState: EnrichState{
			Queue:      []EnrichItem{},
			SpentToday: map[string]int64{},
			Completed:  []string{},
			Skipped:    map[string]string{},
		},
	}
}

// Paths lists the document's file paths, sorted, so a reader that must walk every
// record does so in one order.
func (d Document) Paths() []string {
	held := make([]string, 0, len(d.Files))
	for path := range d.Files {
		held = append(held, path)
	}

	sort.Strings(held)

	return held
}

// FolderPaths lists the document's folder paths, sorted.
func (d Document) FolderPaths() []string {
	held := make([]string, 0, len(d.Folders))
	for path := range d.Folders {
		held = append(held, path)
	}

	sort.Strings(held)

	return held
}

// DeferredFolders counts the folders queued for the next pass. It is the figure
// /status reports and the index line shows, so a deferral is visible rather than
// silent (§8.4).
func (d Document) DeferredFolders() int {
	deferred := 0

	for _, folder := range d.Folders {
		if folder.Deferred {
			deferred++
		}
	}

	return deferred
}

// Terminal reports whether one job row is a row of a print that has ended.
//
// A row whose outcome is finished, failed or cancelled is terminal; so is one
// whose state is a word other than PRINTING, and so is one that carries an end
// time, because a row with an end is a row that ended. That last clause is what
// makes the feed's phantom row — the same job repeated with ended == started —
// count as the terminal row it is.
func Terminal(row deviceapi.Job) bool {
	switch strings.ToLower(strings.TrimSpace(row.Outcome)) {
	case OutcomeFinished, OutcomeFailed, OutcomeCancelled:
		return true
	}

	switch state := strings.ToUpper(strings.TrimSpace(row.State)); {
	case state != "" && state != "PRINTING":
		return true
	case row.Ended != nil:
		return true
	}

	return false
}

// OutcomeOf normalises a job row's own words to the four the record holds.
func OutcomeOf(row deviceapi.Job) string {
	switch strings.ToLower(strings.TrimSpace(row.Outcome)) {
	case OutcomeFinished:
		return OutcomeFinished
	case OutcomeFailed:
		return OutcomeFailed
	case OutcomeCancelled:
		return OutcomeCancelled
	}

	return OutcomeUnknown
}
