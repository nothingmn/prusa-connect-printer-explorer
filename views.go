package main

// The answer shapes. Every one is the JSON the bundle reads, field for field with the
// design's §9, and every nullable field is a pointer so that "the file did not say" is
// distinguishable from zero: an empty material and a material nobody read are different
// answers, and a screen draws them differently (NFR-10, FR-79).

import (
	"time"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/search"
)

// printerList is GET /printers and POST /printers.
type printerList struct {
	Printers     []printerRow `json:"printers"`
	Count        int          `json:"count"`
	EnabledCount int          `json:"enabled_count"`
}

// printerRow is one printer in the list.
type printerRow struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Model     string    `json:"model,omitempty"`
	Firmware  string    `json:"firmware,omitempty"`
	State     string    `json:"state"`
	Connected bool      `json:"connected"`
	Enabled   bool      `json:"enabled"`
	Reason    *string   `json:"not_enabled_reason"`
	Index     indexLine `json:"index"`
	Storage   string    `json:"storage"`
	Grant     grantLine `json:"grant"`
	CanToggle bool      `json:"can_toggle"`
}

// indexLine is one printer's index in the list and in the grid's own index block.
type indexLine struct {
	State       string     `json:"state"`
	Files       int        `json:"files"`
	Folders     int        `json:"folders"`
	CompletedAt *time.Time `json:"completed_at"`
	Deferred    int        `json:"deferred_folders"`
	Building    bool       `json:"building"`
	// Generation is which build of this printer's index is live, FullPassAt when its last full
	// pass completed, and RebuildStaged whether a new one is being built beside it (PMC-06).
	Generation    int        `json:"generation"`
	FullPassAt    *time.Time `json:"full_pass_at"`
	RebuildStaged bool       `json:"rebuild_staged"`
}

// grantLine is this module's own grant on one printer. When it is missing the row also
// carries the paste-ready request, which is the one thing a person can act on (FR-74).
type grantLine struct {
	Held    bool    `json:"held"`
	Subject string  `json:"subject,omitempty"`
	Request *string `json:"request,omitempty"`
}

// filesAnswer is GET /files: the page of rows and everything the grid's own bands need.
type filesAnswer struct {
	Files     []fileRow     `json:"files"`
	Page      int           `json:"page"`
	Pages     int           `json:"pages"`
	PageSize  int           `json:"page_size"`
	Total     int           `json:"total"`
	Matched   int           `json:"matched"`
	Index     gridIndex     `json:"index"`
	Materials []string      `json:"materials"`
	Printers  []gridPrinter `json:"printers"`
}

// gridIndex is the count line's own block, served from /files rather than /status: one
// request draws the grid and its count, and /status stays the instrument it is (FR-96).
type gridIndex struct {
	Files       int        `json:"files"`
	Printers    int        `json:"printers"`
	Building    bool       `json:"building"`
	CompletedAt *time.Time `json:"completed_at"`
	Unmatched   int        `json:"unmatched_history"`
	Storage     string     `json:"storage"`
	Connection  string     `json:"connection"`
	// The two generation figures the count line states: which build is live, and whether a
	// rebuild is being built beside it (PMC-06, ui §3.4).
	Generation    int        `json:"generation"`
	FullPassAt    *time.Time `json:"full_pass_at"`
	RebuildStaged bool       `json:"rebuild_staged"`
}

// gridPrinter is one row of the grid's printer filter, computed over the caller's visible and
// enabled set.
type gridPrinter struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Files int    `json:"files"`
}

// fileRow is one grid row: the eight columns and the two decisions behind Start Print.
type fileRow struct {
	Path            string     `json:"path"`
	Folder          string     `json:"folder"`
	DisplayName     string     `json:"display_name"`
	PrinterID       string     `json:"printer_id"`
	PrinterName     string     `json:"printer_name"`
	Material        *string    `json:"material"`
	Modified        time.Time  `json:"modified"`
	LastPrintedAt   *time.Time `json:"last_printed_at"`
	DurationSeconds *int64     `json:"duration_seconds"`
	DurationSource  *string    `json:"duration_source"`
	TimesPrinted    int        `json:"times_printed"`
	PrintingNow     bool       `json:"printing_now"`
	Extension       string     `json:"extension"`
	Thumbnail       string     `json:"thumbnail"`
	Printable       printable  `json:"printable"`
	SizeBytes       int64      `json:"size_bytes"`
}

// printable is FR-44's answer: whether Start Print is drawn, and the one reason it is not.
//
// Every reason has a source, and reasons 3 and 4 come from the last-known record rather than
// from a device read — which is why /files still honours FR-8. The row carries the record's
// age, a fresh record may refuse it, and a stale one stays permissive because the send-time
// re-read is the authority and it always runs.
type printable struct {
	Allowed      bool    `json:"allowed"`
	Reason       *string `json:"reason"`
	RecordAgeSec *int    `json:"device_record_age_seconds"`
}

// The five refusal reasons of FR-44, in the order the row checks them.
const (
	reasonNotPermitted = "not-permitted"
	reasonNoGrant      = "grant-missing"
	reasonNotConnected = "not-connected"
	reasonPrinterBusy  = "printer-not-ready"
	reasonNotAJob      = "not-a-print-job"
)

// fileAnswer is GET /file: the record, its slicer configuration and its history.
type fileAnswer struct {
	File       fileDetail    `json:"file"`
	Slicer     slicerAnswer  `json:"slicer"`
	History    []historyRow  `json:"history"`
	GroupsNote groupsNote    `json:"groups_note"`
	Printable  filePrintable `json:"printable"`
}

// fileDetail is one file with its folder rendered for display.
type fileDetail struct {
	Path                string     `json:"path"`
	Folder              string     `json:"folder"`
	ShortName           string     `json:"short_name"`
	DisplayName         string     `json:"display_name"`
	PrinterID           string     `json:"printer_id"`
	PrinterName         string     `json:"printer_name"`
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

// slicerAnswer is the configuration block, its eight sections and the rest.
type slicerAnswer struct {
	State          string                       `json:"state"`
	Keys           int                          `json:"keys"`
	ReadAt         *time.Time                   `json:"read_at"`
	Source         string                       `json:"source"`
	Complete       bool                         `json:"complete"`
	Sections       map[string]map[string]string `json:"sections"`
	EverythingElse map[string]string            `json:"everything_else"`
	Duplicates     map[string]int               `json:"duplicates,omitempty"`
}

// historyRow is one print of one file, as the details page lists it.
type historyRow struct {
	JobID           string     `json:"job_id"`
	DeviceJobID     string     `json:"device_job_id"`
	Started         time.Time  `json:"started"`
	Ended           *time.Time `json:"ended"`
	DurationSeconds *int64     `json:"duration_seconds"`
	Outcome         string     `json:"outcome"`
	State           string     `json:"state"`
}

// groupsNote is the one line the details page prints about the file's hash.
type groupsNote struct {
	SHA256 string `json:"sha256"`
}

// filePrintable is the details page's Start Print answer, with the confirmation it carries.
type filePrintable struct {
	Allowed      bool          `json:"allowed"`
	Reason       *string       `json:"reason"`
	Confirmation *confirmation `json:"confirmation,omitempty"`
}

// confirmation is the nonce and the moment it lapses.
type confirmation struct {
	Nonce     string    `json:"nonce"`
	ExpiresAt time.Time `json:"expires_at"`
}

// liveAnswer is GET /live: band B only — the printer, the running job, and the identity of the
// file the job names.
type liveAnswer struct {
	Printer livePrinter `json:"printer"`
	Job     *liveJob    `json:"job"`
	File    *liveFile   `json:"file"`
}

// livePrinter is one printer as the host reports it now.
type livePrinter struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Model     string    `json:"model,omitempty"`
	Firmware  string    `json:"firmware,omitempty"`
	State     string    `json:"state"`
	Connected bool      `json:"connected"`
	Storage   string    `json:"storage"`
	Index     indexLine `json:"index"`
	Grant     grantLine `json:"grant"`
}

// liveJob is the print on the bed.
type liveJob struct {
	ID                   string    `json:"id"`
	DeviceJobID          string    `json:"device_job_id"`
	State                string    `json:"state"`
	Progress             float64   `json:"progress"`
	TimeRemainingSeconds int64     `json:"time_remaining_seconds"`
	Started              time.Time `json:"started"`
	Path                 string    `json:"path"`
	DisplayName          string    `json:"display_name"`
}

// liveFile is an identity, not the file: band C is fetched once from GET /file and re-fetched
// only when this version changes.
type liveFile struct {
	PrinterID string `json:"printer_id"`
	Path      string `json:"path"`
	Version   string `json:"version"`
	Present   bool   `json:"present"`
}

// stateAnswer is GET /printer-state.
type stateAnswer struct {
	State  string    `json:"state"`
	ReadAt time.Time `json:"read_at"`
}

// printAnswer is POST /print. `outcome` is one of sent, not_sent.
type printAnswer struct {
	Outcome      string    `json:"outcome"`
	PrinterState string    `json:"printer_state"`
	ReadAt       time.Time `json:"read_at"`
	JobID        *string   `json:"job_id"`
	DeviceJobID  *string   `json:"device_job_id"`
}

// reindexAnswer is POST /reindex: the enabled set it queued, as a read of that set.
type reindexAnswer struct {
	Queued []queuedPrinter `json:"queued"`
	Count  int             `json:"count"`
}

// queuedPrinter is one printer a reindex pass was queued for.
type queuedPrinter struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	QueuedAt time.Time `json:"queued_at"`
}

// statusAnswer is GET /status: counters per printer and module-wide.
type statusAnswer struct {
	Build    buildLine       `json:"build"`
	Printers []statusPrinter `json:"printers"`
	Totals   statusTotals    `json:"totals"`
}

// buildLine is what this process is, which is the first thing a person reads on /status.
type buildLine struct {
	Version     string `json:"version"`
	Contract    int    `json:"contract"`
	StoreSchema int    `json:"store_schema"`
	Repository  string `json:"repository"`
}

// statusPrinter is one printer's counters.
type statusPrinter struct {
	ID                 string     `json:"id"`
	Name               string     `json:"name"`
	Files              int        `json:"files"`
	Folders            int        `json:"folders"`
	Deferred           int        `json:"deferred_folders"`
	LastCompletedRead  *time.Time `json:"last_completed_read"`
	LastCompletedSweep *time.Time `json:"last_completed_sweep"`
	Generation         int        `json:"generation"`
	FullPassAt         *time.Time `json:"full_pass_at"`
	RebuildStaged      bool       `json:"rebuild_staged"`
	Enrich             enrichLine `json:"enrich"`
	Storage            string     `json:"storage"`
	Connection         string     `json:"connection"`
	Grant              grantLine  `json:"grant"`
}

// enrichLine is one printer's deep-read counters.
type enrichLine struct {
	Head             sourceLine `json:"head"`
	Full             sourceLine `json:"full"`
	QueueDepth       int        `json:"queue_depth"`
	OffReason        *string    `json:"off_reason"`
	BudgetDayUTC     string     `json:"budget_day_utc"`
	SpentTodayBytes  int64      `json:"spent_today_bytes"`
	DailyBudgetBytes int64      `json:"daily_budget_bytes"`
	Skipped          int        `json:"skipped"`
}

// sourceLine is one read's own counters.
type sourceLine struct {
	Requests int   `json:"requests"`
	Bytes    int64 `json:"bytes"`
}

// statusTotals is the module-wide line, computed over the caller's visible and enabled set.
type statusTotals struct {
	Printers     int     `json:"printers"`
	Files        int     `json:"files"`
	RawDocuments int     `json:"raw_documents"`
	Requests     int     `json:"requests"`
	Bytes        int64   `json:"bytes"`
	EnrichOn     bool    `json:"enrich_on"`
	OffReason    *string `json:"off_reason"`
}

// rowOf renders one grid row from one record.
func rowOf(record index.FileRecord, printable printable) fileRow {
	seconds, hasDuration := search.CellDuration(record)
	source := search.DurationSource(record)

	held := fileRow{
		Path:            record.Path,
		Folder:          renderFolder(record.Folder),
		DisplayName:     record.DisplayName,
		PrinterID:       record.PrinterID,
		PrinterName:     record.PrinterName,
		Material:        record.Material,
		Modified:        record.Modified.UTC(),
		LastPrintedAt:   utcOf(record.LastPrintedAt),
		DurationSeconds: nil,
		DurationSource:  nil,
		TimesPrinted:    record.TimesPrinted,
		Extension:       record.Extension,
		Thumbnail:       record.Path,
		Printable:       printable,
		SizeBytes:       record.SizeBytes,
	}

	if hasDuration {
		held.DurationSeconds = &seconds
	}

	if source != "" {
		held.DurationSource = &source
	}

	return held
}

// detailOf renders the details page's file block from one record.
func detailOf(record index.FileRecord) fileDetail {
	return fileDetail{
		Path:                record.Path,
		Folder:              renderFolder(record.Folder),
		ShortName:           record.ShortName,
		DisplayName:         record.DisplayName,
		PrinterID:           record.PrinterID,
		PrinterName:         record.PrinterName,
		SizeBytes:           record.SizeBytes,
		Modified:            record.Modified.UTC(),
		ReadOnly:            record.ReadOnly,
		Extension:           record.Extension,
		Material:            record.Material,
		NozzleMM:            record.NozzleMM,
		LayerHeightMM:       record.LayerHeightMM,
		PrinterModel:        record.PrinterModel,
		EstimatedSeconds:    record.EstimatedSeconds,
		FilamentG:           record.FilamentG,
		ConfigState:         record.ConfigState,
		ConfigKeys:          record.ConfigKeys,
		ToolChanges:         record.ToolChanges,
		ToolsUsed:           append([]int(nil), record.ToolsUsed...),
		SHA256:              record.SHA256,
		HasThumbnail:        record.HasThumbnail,
		TimesPrinted:        record.TimesPrinted,
		LastPrintedAt:       utcOf(record.LastPrintedAt),
		LastOutcome:         record.LastOutcome,
		LastDurationSeconds: record.LastDurationSeconds,
		TotalPrintSeconds:   record.TotalPrintSeconds,
		FolderReadAt:        record.FolderReadAt.UTC(),
		Version:             record.Version,
	}
}

// historyOf renders one deduped history row for the details page.
func historyOf(record index.HistoryRecord) historyRow {
	return historyRow{
		JobID:           record.JobID,
		DeviceJobID:     record.DeviceJobID,
		Started:         record.Started.UTC(),
		Ended:           utcOf(record.Ended),
		DurationSeconds: record.DurationSeconds,
		Outcome:         record.Outcome,
		State:           record.State,
	}
}

// renderFolder is one folder for display: "/" at the mount root, "/rich/skull" otherwise.
// The record's own path is what the routes take, so this is presentation only (REV-02).
func renderFolder(folder string) string {
	if folder == "" {
		return "/"
	}

	// The mount is the record's first path segment and the folder above the file, so the
	// rendered folder is the part a person reads: /rich/skull for usb/rich/skull.
	if at := indexOfSlash(folder); at >= 0 {
		return "/" + folder[at+1:]
	}

	return "/"
}

// indexOfSlash answers the first slash in one string, or -1.
func indexOfSlash(held string) int {
	for at := range len(held) {
		if held[at] == '/' {
			return at
		}
	}

	return -1
}

// utcOf answers one instant in UTC, and nil for an absent one.
func utcOf(held *time.Time) *time.Time {
	if held == nil {
		return nil
	}

	at := held.UTC()

	return &at
}

// pointerOf answers a pointer to one string, which every nullable answer field needs.
func pointerOf(held string) *string { return &held }
