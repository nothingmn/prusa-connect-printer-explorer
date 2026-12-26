package index

import (
	"context"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/prusa3d/prusa-connect/sdk/deviceapi"
)

// MaxHistoryPages bounds the cursor loop a history read makes. At the contract's
// 200 rows a page that is 10,000 rows, which is more history than any retention
// window this module was measured against holds. A cursor loop with no bound is a
// hung walk, so the bound is stated rather than assumed.
const MaxHistoryPages = 50

// HistoryReader is the one call the pager makes: deviceapi.Client satisfies it,
// and so does a test's fake.
type HistoryReader interface {
	JobHistory(ctx context.Context, params deviceapi.JobHistoryParams) (deviceapi.JobPage, error)
}

// HistoryRead is a complete history: every row the pager saw, how many pages it
// took, and whether the bound stopped it before the cursor ran out.
type HistoryRead struct {
	Rows     []deviceapi.Job
	Pages    int
	BoundHit bool
}

// ReadHistory reads one printer's job history completely, page by page.
//
// The contract answers fifty rows by default and carries no total, so a single
// call would dedupe — and aggregate — over a fraction of a printer's history.
// Every page is read until the cursor comes back empty, and the bound is
// MaxHistoryPages.
func ReadHistory(ctx context.Context, reader HistoryReader, printerID string) (HistoryRead, error) {
	return ReadHistoryAs(ctx, reader, "", printerID)
}

// ReadHistoryAs is ReadHistory made as one person: principal is who the rows are
// read for, and empty is this module's own work. The walk and the enrichment worker
// read as the module; a route refresh of one printer's snapshot reads as the person
// whose request asked for it, because a row they may not observe must not reach a
// page they can.
func ReadHistoryAs(ctx context.Context, reader HistoryReader, principal, printerID string) (HistoryRead, error) {
	var held HistoryRead

	cursor := ""

	for {
		page, err := reader.JobHistory(ctx, deviceapi.JobHistoryParams{
			Principal: principal,
			ID:        printerID,
			Limit:     deviceapi.MaxPageLimit,
			Cursor:    cursor,
		})
		if err != nil {
			return HistoryRead{}, fmt.Errorf("index: read the job history of %s: %w", printerID, err)
		}

		held.Rows = append(held.Rows, page.Items...)
		held.Pages++

		if page.Cursor == "" {
			return held, nil
		}

		if held.Pages >= MaxHistoryPages {
			held.BoundHit = true

			return held, nil
		}

		cursor = page.Cursor
	}
}

// JoinHistory dedupes one printer's job rows and joins them to that printer's
// files.
//
// files is one printer's records by path, which is what keeps the join from ever
// crossing printers: a row is matched only against the printer it was listed for.
// The answer is newest first, and unmatched counts the rows that matched no file —
// a legal state, not a failure, because a job whose file was deleted or renamed
// after the print still belongs in the history.
func JoinHistory(rows []deviceapi.Job, files map[string]*FileRecord) (joined []HistoryRecord, unmatched int) {
	held := newFileIndex(files)

	joined = Dedupe(rows)

	for at := range joined {
		record := &joined[at]

		if matched, kind := held.match(*record); matched != nil {
			record.MatchedPath = matched
			record.MatchKind = kind

			continue
		}

		record.MatchKind = MatchNone
		unmatched++
	}

	return joined, unmatched
}

// fileIndex is one printer's files, indexed the two ways the join asks about them:
// by folder and short name, and by display name.
type fileIndex struct {
	byFolderShort map[string][]string
	byDisplay     map[string][]string
}

// newFileIndex builds the two indexes once per join.
func newFileIndex(files map[string]*FileRecord) fileIndex {
	held := fileIndex{
		byFolderShort: map[string][]string{},
		byDisplay:     map[string][]string{},
	}

	for _, file := range files {
		if file == nil {
			continue
		}

		primary := fold(file.Folder) + "\x00" + fold(file.ShortName)
		held.byFolderShort[primary] = append(held.byFolderShort[primary], file.Path)

		display := fold(file.DisplayName)
		held.byDisplay[display] = append(held.byDisplay[display], file.Path)
	}

	return held
}

// match applies the two rules in their order: folder plus short name first, then
// a display name that exactly one file holds.
func (i fileIndex) match(record HistoryRecord) (*string, string) {
	dir := strings.TrimPrefix(path.Dir(record.PrinterPath), "/")
	short := path.Base(record.PrinterPath)

	primary := fold(dir) + "\x00" + fold(short)
	if paths := i.byFolderShort[primary]; len(paths) == 1 {
		matched := paths[0]

		return &matched, MatchFolderShort
	}

	// The fallback exists for one measured shape: a job path whose directory is
	// itself an 8.3 name, so it cannot be compared with a real folder name. It is
	// never the primary rule, and a display name two files share is left
	// unmatched rather than assigned to the first.
	if paths := i.byDisplay[fold(record.DisplayName)]; len(paths) == 1 {
		matched := paths[0]

		return &matched, MatchDisplay
	}

	return nil, MatchNone
}

// Dedupe folds one printer's rows into one record per job, newest first.
//
// Rows are grouped by the job's own identity, Job.ID — the host's version 7 UUID
// for the print — and never by DeviceJobID: the SDK says of the printer's number
// that it is not unique, because a machine reuses its numbers after a reset, so
// keying on it would merge two different prints into one row and make the count,
// the last print, its duration and the total wrong at once.
func Dedupe(rows []deviceapi.Job) []HistoryRecord {
	type group struct {
		rows []deviceapi.Job
	}

	order := make([]string, 0, len(rows))
	groups := make(map[string]*group, len(rows))

	for at, row := range rows {
		key := row.ID
		if key == "" {
			// A row with no id cannot be deduped against anything, so it is kept as
			// its own group rather than dropped: a print the host did not name is
			// still a print that happened.
			key = fmt.Sprintf("\x00%d", at)
		}

		held, seen := groups[key]
		if !seen {
			held = &group{}
			groups[key] = held
			order = append(order, key)
		}

		held.rows = append(held.rows, row)
	}

	joined := make([]HistoryRecord, 0, len(groups))

	for _, key := range order {
		joined = append(joined, recordOf(groups[key].rows))
	}

	sort.SliceStable(joined, func(a, b int) bool {
		if !joined[a].Started.Equal(joined[b].Started) {
			return joined[a].Started.After(joined[b].Started)
		}

		return joined[a].JobID > joined[b].JobID
	})

	return joined
}

// recordOf is one group's record: the terminal row wins, because a phantom repeat
// of a job that already ended must not hide how it ended.
func recordOf(rows []deviceapi.Job) HistoryRecord {
	winner := rows[0]

	for _, row := range rows[1:] {
		switch {
		case Terminal(row) && !Terminal(winner):
			winner = row
		case Terminal(row) == Terminal(winner) && known(OutcomeOf(row)) && !known(OutcomeOf(winner)):
			winner = row
		case Terminal(row) == Terminal(winner) && known(OutcomeOf(row)) == known(OutcomeOf(winner)) && row.Started.After(winner.Started):
			winner = row
		}
	}

	record := HistoryRecord{
		JobID:       winner.ID,
		Started:     winner.Started.UTC(),
		State:       winner.State,
		Outcome:     OutcomeOf(winner),
		PrinterPath: winner.Path,
		DisplayName: winner.DisplayName,
		DeviceJobID: winner.DeviceJobID,
		MatchKind:   MatchNone,
	}

	if winner.Ended != nil {
		ended := winner.Ended.UTC()
		record.Ended = &ended
	}

	record.DurationSeconds = durationOf(record.Started, record.Ended)

	return record
}

// known reports whether an outcome is one the server decided, as opposed to the
// unknown it answers when it does not know how a print ended.
func known(outcome string) bool {
	return outcome == OutcomeFinished || outcome == OutcomeFailed || outcome == OutcomeCancelled
}

// durationOf is ended − started, and nil when either is absent or when they are
// equal: a zero-length row carries no duration (NFR-10), because the feed repeats
// that shape for a job that already ended.
func durationOf(started time.Time, ended *time.Time) *int64 {
	if ended == nil || started.IsZero() || ended.IsZero() || ended.Equal(started) {
		return nil
	}

	seconds := int64(ended.Sub(started).Seconds())
	if seconds <= 0 {
		return nil
	}

	return &seconds
}

// TerminalRecord reports whether one deduped record is a print that ended. It
// reads the record's own words, so a record kept with outcome unknown because its
// only rows read PRINTING stays a print in progress and never counts.
func TerminalRecord(record HistoryRecord) bool {
	if known(record.Outcome) {
		return true
	}

	switch state := strings.ToUpper(strings.TrimSpace(record.State)); {
	case state != "" && state != "PRINTING":
		return true
	case record.Ended != nil:
		return true
	}

	return false
}

// Recompute fills every file record's five aggregates from the document's history.
// It is run once per build, never at render time, and it resets the aggregates
// first so a file whose prints all went away reads as never printed rather than as
// its last state.
func (d *Document) Recompute() {
	ApplyAggregates(d.Files, d.History)
}

// ApplyAggregates computes times_printed, last_printed_at, last_outcome,
// last_duration_seconds and total_print_seconds over a deduped, joined history
// (data-model §5).
//
// times_printed counts terminal jobs only, so a running job does not increment it
// and moves the number when it settles. last_printed_at and last_outcome come from
// the newest terminal job; last_duration_seconds prefers the newest job that
// carries a duration, so a phantom row at the top of a file's history does not
// blank the print that ended before it; and total_print_seconds sums only the
// durations that exist.
func ApplyAggregates(files map[string]FileRecord, history []HistoryRecord) {
	for at, file := range files {
		file.TimesPrinted = 0
		file.LastPrintedAt = nil
		file.LastOutcome = nil
		file.LastDurationSeconds = nil
		file.TotalPrintSeconds = 0

		files[at] = file
	}

	newest := make(map[string]bool, len(files))

	for _, record := range history {
		if record.MatchedPath == nil {
			continue
		}

		file, present := files[*record.MatchedPath]
		if !present {
			continue
		}

		if record.DurationSeconds != nil {
			file.TotalPrintSeconds += *record.DurationSeconds

			// Newest first, so the first record carrying a duration is the newest one
			// that has one.
			if file.LastDurationSeconds == nil {
				seconds := *record.DurationSeconds
				file.LastDurationSeconds = &seconds
			}
		}

		if TerminalRecord(record) {
			// The history is newest first, so the first terminal row a file meets is
			// its newest print.
			if !newest[*record.MatchedPath] {
				newest[*record.MatchedPath] = true
				file.TimesPrinted = 1

				printed := record.Started
				file.LastPrintedAt = &printed

				outcome := record.Outcome
				file.LastOutcome = &outcome
			} else {
				file.TimesPrinted++
			}
		}

		files[*record.MatchedPath] = file
	}
}

// fold is the case-folding the join and the search both use: lower case, with the
// whitespace a path never carries trimmed.
func fold(text string) string {
	return strings.ToLower(strings.TrimSpace(text))
}
