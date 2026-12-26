package index

import (
	"encoding/json"
	"testing"
	"time"
)

// TestSnapshotImmutable is FR-97: a request's snapshot is unchanged while a new one
// is published, so a page is never drawn half from one pass and half from the next.
func TestSnapshotImmutable(t *testing.T) {
	t.Parallel()

	doc := NewDocument(PrinterRef{ID: "p1", Name: "Hermes MK4"})
	doc.Files["usb/a/A~1.GCO"] = FileRecord{PrinterID: "p1", Path: "usb/a/A~1.GCO", DisplayName: "a.gcode"}
	doc.BuiltAt = time.Date(2026, 12, 26, 13, 0, 0, 0, time.UTC)

	publisher := NewPublisher()
	publisher.Set([]string{"p1"})

	first := NewSnapshot(doc, NewEnrichDocument().EnrichState)
	publisher.Publish("p1", first)

	held, present := publisher.Get("p1")
	if !present || len(held.Files) != 1 {
		t.Fatalf("the first snapshot is not readable: %v", present)
	}

	// The walk's next publish replaces the printer's snapshot wholesale.
	doc.Files["usb/a/B~1.GCO"] = FileRecord{PrinterID: "p1", Path: "usb/a/B~1.GCO", DisplayName: "b.gcode"}
	second := NewSnapshot(doc, NewEnrichDocument().EnrichState)
	publisher.Publish("p1", second)

	if len(first.Files) != 1 {
		t.Fatalf("the snapshot a request already holds changed to %d files", len(first.Files))
	}

	if _, found := first.File("usb/a/B~1.GCO"); found {
		t.Fatal("a file published after the request started appeared inside its snapshot")
	}

	current, _ := publisher.Get("p1")
	if len(current.Files) != 2 {
		t.Fatalf("the published snapshot holds %d files, want 2", len(current.Files))
	}
}

// TestPublisherSetIsTheEnabledSet holds Set to the enabled printers only: it is never
// handed one request's visible set, and dropping a printer drops its snapshot.
func TestPublisherSetIsTheEnabledSet(t *testing.T) {
	t.Parallel()

	publisher := NewPublisher()
	publisher.Set([]string{"p1", "p2"})

	if got := publisher.IDs(); len(got) != 2 {
		t.Fatalf("IDs = %v, want two printers", got)
	}

	publisher.Publish("p1", NewSnapshot(NewDocument(PrinterRef{ID: "p1"}), EnrichState{}))

	publisher.Set([]string{"p2"})

	if _, present := publisher.Get("p1"); present {
		t.Fatal("a printer switched off still answers")
	}

	if _, present := publisher.Get("p2"); present {
		t.Fatal("a printer that never published answered a snapshot")
	}

	if got := publisher.IDs(); len(got) != 1 || got[0] != "p2" {
		t.Fatalf("IDs = %v, want the enabled set only", got)
	}
}

// TestSnapshotSortsFilesByPath holds the published order: the files are sorted once,
// so the search table built over them is stable between requests.
func TestSnapshotSortsFilesByPath(t *testing.T) {
	t.Parallel()

	doc := NewDocument(PrinterRef{ID: "p1"})
	doc.Files["usb/b/B~1.GCO"] = FileRecord{Path: "usb/b/B~1.GCO"}
	doc.Files["usb/a/A~1.GCO"] = FileRecord{Path: "usb/a/A~1.GCO"}
	doc.Files["usb/a0/A~1.GCO"] = FileRecord{Path: "usb/a0/A~1.GCO"}

	snapshot := NewSnapshot(doc, EnrichState{})

	want := []string{"usb/a/A~1.GCO", "usb/a0/A~1.GCO", "usb/b/B~1.GCO"}
	for at, path := range want {
		if snapshot.Files[at].Path != path {
			t.Fatalf("files[%d] = %q, want %q", at, snapshot.Files[at].Path, path)
		}
	}
}

// TestThumbnailLeavesTheIndexAlone is FR-97 and §5.5: the hint is learned in memory,
// and 25 answers leave the document — and the published snapshot — byte for byte as
// they were. A read route that rewrote the published record up to 25 times per page
// view would both break the immutable snapshot and race the walk.
//
// The store-level half of the design's test (the digest and mtime of index.json
// unchanged across 25 requests) is the same claim one layer down, and it lands with
// the store in the next wave; this is the layer that decides it.
func TestThumbnailLeavesTheIndexAlone(t *testing.T) {
	t.Parallel()

	doc := NewDocument(PrinterRef{ID: "p1", Name: "Hermes MK4"})
	doc.Files["usb/a/SKULL-~1.GCO"] = FileRecord{
		PrinterID:    "p1",
		Path:         "usb/a/SKULL-~1.GCO",
		DisplayName:  "skull_0.4n_0.2mm_PLA_MK4_2h.gcode",
		HasThumbnail: HintUnknown,
		Version:      "usb/a/SKULL-~1.GCO\x002048\x002026-11-02T19:41:00Z",
	}

	before, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("marshal the document: %v", err)
	}

	snapshot := NewSnapshot(doc, EnrichState{})
	beforeSnapshot, err := json.Marshal(snapshot.Files)
	if err != nil {
		t.Fatalf("marshal the snapshot: %v", err)
	}

	hints := NewHints()

	for range 25 {
		hints.Set(HintKey("p1", doc.Files["usb/a/SKULL-~1.GCO"].Version), HintPresent)
	}

	if hints.Len() != 1 {
		t.Fatalf("hints = %d, want one key for one file version", hints.Len())
	}

	after, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("marshal the document again: %v", err)
	}

	afterSnapshot, err := json.Marshal(snapshot.Files)
	if err != nil {
		t.Fatalf("marshal the snapshot again: %v", err)
	}

	if string(before) != string(after) {
		t.Fatal("25 thumbnail answers changed the index document")
	}

	if string(beforeSnapshot) != string(afterSnapshot) {
		t.Fatal("25 thumbnail answers changed the published snapshot")
	}

	if got := doc.Files["usb/a/SKULL-~1.GCO"].HasThumbnail; got != HintUnknown {
		t.Fatalf("the document's has_thumbnail = %q, and it is always unknown on disk", got)
	}

	if got := hints.HasThumbnail("p1", doc.Files["usb/a/SKULL-~1.GCO"].Version); got != HintPresent {
		t.Fatalf("the answer's has_thumbnail = %q, want present", got)
	}

	if got := hints.HasThumbnail("p1", "another version"); got != HintUnknown {
		t.Fatalf("a file version nobody asked about reads %q, want unknown", got)
	}
}

// TestEnrichStateIsCopied holds the snapshot's copy of the queue: the worker keeps
// writing its own document, so a request reading the queue must not see it move
// under the answer.
func TestEnrichStateIsCopied(t *testing.T) {
	t.Parallel()

	state := EnrichState{
		Queue:      []EnrichItem{{Path: "usb/a/A~1.GCO", Kind: KindHead}},
		SpentToday: map[string]int64{"2026-12-26": 64 << 10},
		Completed:  []string{"abc"},
	}

	snapshot := NewSnapshot(NewDocument(PrinterRef{ID: "p1"}), state)

	state.Queue[0].Path = "changed"
	state.SpentToday["2026-12-26"] = 0
	state.Completed[0] = "changed"

	if snapshot.Enrich.Queue[0].Path != "usb/a/A~1.GCO" {
		t.Fatal("the snapshot's queue moved with the worker's")
	}

	if snapshot.Enrich.SpentToday["2026-12-26"] != 64<<10 {
		t.Fatal("the snapshot's day spend moved with the worker's")
	}

	if snapshot.Enrich.Completed[0] != "abc" {
		t.Fatal("the snapshot's completed list moved with the worker's")
	}
}
