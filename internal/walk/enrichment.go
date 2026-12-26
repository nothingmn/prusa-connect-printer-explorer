package walk

import (
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/enrich"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// ApplyEnrichment puts one finished metadata read on the record it belongs to and publishes.
//
// It exists because the walk is the only writer of a printer's index document: the enrichment
// worker writes `printers/<id>/enrich.json` and the raw document under `meta/`, and tells this
// function what it found. Two whole-document writers on one file would have no defined winner,
// which is the defect that split the two documents in the first place (§5.2, §6.4).
//
// The version is checked before anything is applied: a file re-uploaded while it was being read
// is a different file, and its record must not be given the old file's settings.
func (s *Scheduler) ApplyEnrichment(applied enrich.Applied) {
	s.mu.Lock()
	work, known := s.printers[applied.PrinterID]
	if !known {
		s.mu.Unlock()

		return
	}

	record, present := work.doc.Files[applied.Path]
	if !present || record.Version != applied.Version {
		s.mu.Unlock()

		return
	}

	record.ConfigState = applied.State
	record.ConfigKeys = applied.Keys

	if applied.SHA256 != nil {
		sum := *applied.SHA256
		record.SHA256 = &sum
	}

	record.ToolsUsed = applied.Tools
	record.ToolChanges = applied.ToolChanges

	// The raw document's name is derived from the version, and this pointer is the one field that
	// says a document exists for it: the details page reads the document itself on demand.
	if applied.State != index.ConfigNone {
		key := index.VersionKey(record)
		record.RawDoc = &key
	}

	work.doc.Files[applied.Path] = record
	s.mu.Unlock()

	s.publish(work, true)
}
