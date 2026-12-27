package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/gcode"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

const (
	printerA = "0f0e6671-0000-4000-8000-00000000000a"
	printerB = "0f0e6671-0000-4000-8000-00000000000b"
)

// open answers one store over a fresh directory.
func open(t *testing.T) *Store {
	t.Helper()

	held, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("open the store: %v", err)
	}

	return held
}

// TestAtomicWrite is the write rule: whole document, a temp file beside its target, a rename at
// 0600, and no `.tmp` left behind for a reader to find.
func TestAtomicWrite(t *testing.T) {
	held := open(t)

	doc := index.NewDocument(index.PrinterRef{ID: printerA, Name: "Hermes MK4"})
	doc.Files["usb/x.gcode"] = index.FileRecord{Path: "usb/x.gcode", DisplayName: "x.gcode"}

	if err := held.Write(printerA, doc); err != nil {
		t.Fatalf("write the document: %v", err)
	}

	read, err := held.Read(printerA)
	if err != nil {
		t.Fatalf("read the document: %v", err)
	}

	if read.SchemaVersion != index.SchemaVersion {
		t.Fatalf("the document carries schema version %d", read.SchemaVersion)
	}

	if read.Files["usb/x.gcode"].DisplayName != "x.gcode" {
		t.Fatalf("the document does not carry the record: %+v", read.Files)
	}

	info, err := os.Stat(held.IndexPath(printerA))
	if err != nil {
		t.Fatalf("stat the document: %v", err)
	}

	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("the document's mode is %o, want 600", mode)
	}

	entries, err := os.ReadDir(filepath.Dir(held.IndexPath(printerA)))
	if err != nil {
		t.Fatalf("read the printer's directory: %v", err)
	}

	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".json" {
			t.Fatalf("a temporary file was left behind: %s", entry.Name())
		}
	}
}

// TestEnabledAbsentMeansEnabled is FR-108: no enabled.json, and a file with no entry for a printer,
// both read as enabled — only an operator's "off" is ever stored.
func TestEnabledAbsentMeansEnabled(t *testing.T) {
	held := open(t)

	off, err := held.Enabled()
	if err != nil {
		t.Fatalf("read the enabled set: %v", err)
	}

	if len(off) != 0 {
		t.Fatalf("an absent enabled.json reads as %v, and every printer is on", off)
	}

	if !EnabledFor(off, printerA) {
		t.Fatal("a printer with no entry reads as off, and that would leave a fresh install indexing nothing")
	}

	// An entry for another printer does not touch this one.
	if err = held.SetEnabled(printerB, false); err != nil {
		t.Fatalf("switch a printer off: %v", err)
	}

	off, err = held.Enabled()
	if err != nil {
		t.Fatalf("read the enabled set: %v", err)
	}

	if !EnabledFor(off, printerA) || EnabledFor(off, printerB) {
		t.Fatalf("the enabled set is %v, want only B off", off)
	}
}

// TestEnabledSurvivesRestart: the switch is a document, so a new process reads it back.
func TestEnabledSurvivesRestart(t *testing.T) {
	dir := t.TempDir()

	first, err := Open(dir)
	if err != nil {
		t.Fatalf("open the store: %v", err)
	}

	if err = first.SetEnabled(printerA, false); err != nil {
		t.Fatalf("switch a printer off: %v", err)
	}

	second, err := Open(dir)
	if err != nil {
		t.Fatalf("re-open the store: %v", err)
	}

	off, err := second.Enabled()
	if err != nil {
		t.Fatalf("read the enabled set: %v", err)
	}

	if !off[printerA] {
		t.Fatal("the switch did not survive a restart")
	}

	// Switching it back on removes the entry rather than storing true.
	if err = second.SetEnabled(printerA, true); err != nil {
		t.Fatalf("switch it back on: %v", err)
	}

	body, err := os.ReadFile(filepath.Join(dir, enabledName))
	if err != nil {
		t.Fatalf("read enabled.json: %v", err)
	}

	if string(body) == "" || containsWord(string(body), `"`+printerA+`":true`) {
		t.Fatalf("enabled.json is %s, and an enabled printer is stored as an absence", body)
	}
}

// containsWord is strings.Contains under a name the assertion reads clearly.
func containsWord(held, wanted string) bool {
	for at := 0; at+len(wanted) <= len(held); at++ {
		if held[at:at+len(wanted)] == wanted {
			return true
		}
	}

	return false
}

// TestNewerDocumentRefusedOneOnly is FR-109: one printer's document from a newer release is refused
// by name, and the other printers load.
func TestNewerDocumentRefusedOneOnly(t *testing.T) {
	held := open(t)

	future := index.NewDocument(index.PrinterRef{ID: printerA})
	future.SchemaVersion = index.SchemaVersion + 1

	if err := held.Write(printerA, future); err != nil {
		t.Fatalf("write the future document: %v", err)
	}

	// Write stamps the schema version, so the file is edited afterwards: the point is a document a
	// newer build wrote, and only a hand edit can make one here.
	body, err := os.ReadFile(held.IndexPath(printerA))
	if err != nil {
		t.Fatalf("read the document: %v", err)
	}

	edited := replaceSchemaVersion(string(body), index.SchemaVersion+1)

	if err = os.WriteFile(held.IndexPath(printerA), []byte(edited), 0o600); err != nil {
		t.Fatalf("write the edited document: %v", err)
	}

	if err = held.Write(printerB, index.NewDocument(index.PrinterRef{ID: printerB})); err != nil {
		t.Fatalf("write the second document: %v", err)
	}

	if _, err = held.Read(printerA); !index.Newer(err) {
		t.Fatalf("a document from a newer release was read: %v", err)
	}

	if _, err = held.Read(printerB); err != nil {
		t.Fatalf("the other printer's document was refused: %v", err)
	}
}

// replaceSchemaVersion rewrites the schema version of one document as written.
func replaceSchemaVersion(body string, version int) string {
	out := make([]byte, 0, len(body))
	wanted := "schema_version"

	for at := 0; at < len(body); at++ {
		if at+len(wanted) <= len(body) && body[at:at+len(wanted)] == wanted {
			// Skip to the numbers and write the replacement.
			next := at + len(wanted)

			for next < len(body) && (body[next] == '"' || body[next] == ':') {
				next++
			}

			for next < len(body) && body[next] >= '0' && body[next] <= '9' {
				next++
			}

			out = append(out, body[at:at+len(wanted)]...)
			out = append(out, `":`...)
			out = append(out, []byte(itoa(version))...)
			at = next - 1

			continue
		}

		out = append(out, body[at])
	}

	return string(out)
}

// itoa renders one small number.
func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}

	return itoa(n/10) + itoa(n%10)
}

// TestSweepTemp is NFR-14: a download left behind by an interruption is removed at the next start.
func TestSweepTemp(t *testing.T) {
	held := open(t)

	leftover := filepath.Join(held.TempDir(), "download-1234.part")
	if err := os.WriteFile(leftover, []byte("half a file"), 0o600); err != nil {
		t.Fatalf("write a leftover: %v", err)
	}

	removed, err := held.SweepTemp()
	if err != nil {
		t.Fatalf("sweep the temp directory: %v", err)
	}

	if removed != 1 {
		t.Fatalf("the sweep removed %d files, want one", removed)
	}

	if _, err = os.Stat(leftover); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the leftover is still there: %v", err)
	}

	// And Open sweeps at start, which is the half a person never sees.
	second := filepath.Join(held.TempDir(), "download-5678.part")
	if err = os.WriteFile(second, []byte("another"), 0o600); err != nil {
		t.Fatalf("write a second leftover: %v", err)
	}

	if _, err = Open(held.Path()); err != nil {
		t.Fatalf("re-open the store: %v", err)
	}

	if _, err = os.Stat(second); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Open did not sweep the leftover: %v", err)
	}
}

// TestTempFileLifecycle is the one temporary download file: created inside tmp/, named as the design
// says, and removed by whoever made it.
func TestTempFileLifecycle(t *testing.T) {
	held := open(t)

	file, err := held.NewTempFile()
	if err != nil {
		t.Fatalf("create the temporary file: %v", err)
	}

	name := file.Name()

	if filepath.Dir(name) != held.TempDir() {
		t.Fatalf("the temporary file is %s, and it belongs in %s", name, held.TempDir())
	}

	if !containsWord(filepath.Base(name), DownloadPrefix) || !containsWord(filepath.Base(name), DownloadSuffix) {
		t.Fatalf("the temporary file is named %s, want download-<random>.part", filepath.Base(name))
	}

	_ = file.Close()

	if err = os.Remove(name); err != nil {
		t.Fatalf("remove the temporary file: %v", err)
	}

	if _, err = os.Stat(name); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the temporary file is still there: %v", err)
	}
}

// TestPruneDocs is §8.7's last step: a raw document whose version no longer exists goes.
func TestPruneDocs(t *testing.T) {
	held := open(t)

	live := gcode.NewRawDocument(printerA, "usb/keep.gcode", "v1")
	gone := gcode.NewRawDocument(printerA, "usb/gone.gcode", "v2")

	if err := held.WriteDoc(printerA, live); err != nil {
		t.Fatalf("write the live document: %v", err)
	}

	if err := held.WriteDoc(printerA, gone); err != nil {
		t.Fatalf("write the stale document: %v", err)
	}

	removed, err := held.PruneDocs(printerA, map[string]bool{index.VersionKeyOfVersion("v1"): true})
	if err != nil {
		t.Fatalf("prune: %v", err)
	}

	if removed != 1 {
		t.Fatalf("the prune removed %d documents, want one", removed)
	}

	if _, present, err := held.ReadDoc(printerA, index.VersionKeyOfVersion("v1")); err != nil || !present {
		t.Fatalf("the live document went: present=%v err=%v", present, err)
	}

	if _, present, _ := held.ReadDoc(printerA, index.VersionKeyOfVersion("v2")); present {
		t.Fatal("the stale document stayed")
	}
}

// TestPruneExcludedDocuments is FR-77: two documents on disk and a `printer` setting naming one — the
// excluded printer's directory is gone, its documents are named for the log, and the other printer is
// untouched.
func TestPruneExcludedDocuments(t *testing.T) {
	held := open(t)

	for _, id := range []string{printerA, printerB} {
		if err := held.Write(id, index.NewDocument(index.PrinterRef{ID: id})); err != nil {
			t.Fatalf("write %s: %v", id, err)
		}

		if err := held.WriteDoc(id, gcode.NewRawDocument(id, "usb/x.gcode", "v1")); err != nil {
			t.Fatalf("write a raw document for %s: %v", id, err)
		}
	}

	removed, err := held.PruneExcluded(printerA, nil)
	if err != nil {
		t.Fatalf("prune the excluded printers: %v", err)
	}

	if len(removed) != 2 {
		t.Fatalf("the prune removed %d documents, want the excluded printer's two: %v", len(removed), removed)
	}

	if _, err = os.Stat(held.PrinterDir(printerB)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the excluded printer's directory is still there: %v", err)
	}

	if _, err = held.Read(printerA); err != nil {
		t.Fatalf("the kept printer's document went: %v", err)
	}

	// An empty setting excludes nothing, and nothing is removed.
	if removed, err = held.PruneExcluded("", nil); err != nil || len(removed) != 0 {
		t.Fatalf("an empty setting removed %v (%v)", removed, err)
	}
}

// TestMaterialsAndModelsAreData is data-model §3: the two lists are seeded on first start and read
// afterwards, so adding a value needs no code change.
func TestMaterialsAndModelsAreData(t *testing.T) {
	held := open(t)

	materials, err := held.Materials()
	if err != nil {
		t.Fatalf("read the materials: %v", err)
	}

	if !contains(materials, "FLEX") || !contains(materials, "PLA+") {
		t.Fatalf("the seeded materials are %v, and FLEX and the compound forms are in the seed", materials)
	}

	// A value added to the file is read without a release.
	path := filepath.Join(held.Path(), materialsName)

	if err = os.WriteFile(path, []byte(`{"schema_version":1,"items":["PLA","CARBONX"]}`), 0o600); err != nil {
		t.Fatalf("write the material list: %v", err)
	}

	materials, err = held.Materials()
	if err != nil {
		t.Fatalf("read the materials again: %v", err)
	}

	if !contains(materials, "CARBONX") {
		t.Fatalf("the added material is not read: %v", materials)
	}

	models, err := held.PrinterModels()
	if err != nil {
		t.Fatalf("read the models: %v", err)
	}

	if !contains(models, "MK3.9") || !contains(models, "MK3.5") {
		t.Fatalf("the seeded models are %v, and MK3.9 and MK3.5 are their own entries", models)
	}
}

// contains answers whether one list holds one value.
func contains(held []string, wanted string) bool {
	for _, one := range held {
		if one == wanted {
			return true
		}
	}

	return false
}

// TestCursorSurvivesRestart is §8.6: the stream's place is a document, so a restart resumes rather
// than replaying a day of frames.
func TestCursorSurvivesRestart(t *testing.T) {
	dir := t.TempDir()

	first, err := Open(dir)
	if err != nil {
		t.Fatalf("open the store: %v", err)
	}

	if first.Cursor() != "" {
		t.Fatalf("a new store holds the cursor %q", first.Cursor())
	}

	if err = first.SetCursor("cursor-1"); err != nil {
		t.Fatalf("write the cursor: %v", err)
	}

	second, err := Open(dir)
	if err != nil {
		t.Fatalf("re-open the store: %v", err)
	}

	if second.Cursor() != "cursor-1" {
		t.Fatalf("the cursor is %q after a restart, want cursor-1", second.Cursor())
	}
}

// TestWalkDocument is printers/<id>/doc.json: the scheduler's own record, kept apart from the index so
// a folder's publish rewrites the index and not this.
func TestWalkDocument(t *testing.T) {
	held := open(t)

	if _, err := held.ReadWalk(printerA); err != nil {
		t.Fatalf("an unwalked printer's record is an error: %v", err)
	}

	at := time.Date(2026, 12, 26, 19, 55, 0, 0, time.UTC)

	if err := held.WriteWalk(printerA, WalkDocument{PrinterID: printerA, NextSweep: at, LastSweep: at}); err != nil {
		t.Fatalf("write the walk record: %v", err)
	}

	read, err := held.ReadWalk(printerA)
	if err != nil {
		t.Fatalf("read the walk record: %v", err)
	}

	if !read.NextSweep.Equal(at) {
		t.Fatalf("the next sweep is %s, want %s", read.NextSweep, at)
	}

	if _, err = held.Read(printerA); !errors.Is(err, ErrNoDocument) {
		t.Fatalf("the walk record was written into the index: %v", err)
	}
}

// TestNoDirectory is a start the host granted no data directory: it is a sentinel, not a crash.
func TestNoDirectory(t *testing.T) {
	if _, err := Open(""); !errors.Is(err, ErrNoDirectory) {
		t.Fatalf("an empty directory was opened: %v", err)
	}
}

// TestAStoredDocumentCarriesWhenItWasReadAndByWhom is data model §7.4's two fields the readers
// cannot fill. A head read and a whole-file read each hand the store a document that names no
// printer and no time, because neither reader knows them: the printer is the store's own filing
// argument and the time is the moment the read's document arrived. Both fields were declared by
// §7.4 and never set, so every raw document on the live instance carried `printer_id: ""` and
// `read_at: 0001-01-01T00:00:00Z`. Every raw document is written through WriteDoc, whichever read
// produced it, so that is where they are stamped.
//
// On the code before the fix this fails with `printer_id = ""` and `read_at = 0001-01-01 00:00:00
// +0000 UTC` for both sources.
func TestAStoredDocumentCarriesWhenItWasReadAndByWhom(t *testing.T) {
	held := open(t)

	for _, source := range []string{gcode.SourceHead, gcode.SourceFile} {
		t.Run(source, func(t *testing.T) {
			// A reader's own document: path, version, source and the keys it parsed, and
			// neither of the two fields this test is about.
			raw := gcode.RawDocument{
				SchemaVersion: gcode.SchemaVersion,
				Path:          "usb/part.bgcode",
				Version:       "version-" + source,
				Source:        source,
				Complete:      true,
				Comments:      map[string]string{},
				Config:        map[string]string{"filament used [g]": "12.5"},
			}

			if raw.PrinterID != "" || !raw.ReadAt.IsZero() {
				t.Fatal("the fixture carries a printer or a time before it is stored")
			}

			before := time.Now().UTC()

			if err := held.WriteDoc(printerA, raw); err != nil {
				t.Fatalf("write the document: %v", err)
			}

			stored, present, err := held.ReadDoc(printerA, index.VersionKeyOfVersion(raw.Version))
			if err != nil {
				t.Fatalf("read the document back: %v", err)
			}

			if !present {
				t.Fatal("the document was not stored")
			}

			if stored.PrinterID != printerA {
				t.Fatalf("printer_id = %q, want %q: the stored document names no printer", stored.PrinterID, printerA)
			}

			if stored.ReadAt.IsZero() {
				t.Fatalf("read_at = %v: the stored document names no time", stored.ReadAt)
			}

			if stored.ReadAt.Before(before.Add(-time.Second)) || stored.ReadAt.After(time.Now().UTC().Add(time.Second)) {
				t.Fatalf("read_at = %v, want the moment of the read (%v or just after)", stored.ReadAt, before)
			}

			if name, offset := stored.ReadAt.Zone(); name != "UTC" || offset != 0 {
				t.Fatalf("read_at = %v in zone %q, want UTC", stored.ReadAt, name)
			}
		})
	}
}
