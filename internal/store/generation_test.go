package store

// The generation directory's own tests: build beside the live one, swap in one write, roll
// back, prune, reuse, and the migration that makes an existing install's index generation 1.

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/gcode"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// documentWith is one printer's index document holding one file at one version.
func documentWith(printerID, path string, size int64) index.Document {
	doc := index.NewDocument(index.PrinterRef{ID: printerID, Name: "Hermes MK4"})

	modified := time.Date(2025, 10, 24, 0, 30, 4, 0, time.UTC)

	record := index.FileRecord{
		PrinterID: printerID, Path: path, Folder: filepath.Dir(path),
		ShortName: filepath.Base(path), DisplayName: filepath.Base(path),
		SizeBytes: size, Modified: modified, Extension: "gcode",
	}

	record.Version = index.Version(record)
	doc.Files[path] = record

	return doc
}

// TestBeginLeavesTheLiveGenerationServing is PMC-06's first property: a rebuild is a new
// directory, and the live one is answered from until the swap.
func TestBeginLeavesTheLiveGenerationServing(t *testing.T) {
	held := open(t)

	live := documentWith(printerA, "usb/first.gcode", 1024)
	if err := held.Write(printerA, live); err != nil {
		t.Fatalf("write the live document: %v", err)
	}

	before, err := held.Current(printerA)
	if err != nil {
		t.Fatalf("read the pointer: %v", err)
	}

	if before.Generation != 1 {
		t.Fatalf("the first generation is %d, want 1", before.Generation)
	}

	staged, err := held.Begin(printerA, time.Now())
	if err != nil {
		t.Fatalf("begin a generation: %v", err)
	}

	if staged != 2 {
		t.Fatalf("the staged generation is %d, want 2", staged)
	}

	if number, present := held.Staged(printerA); !present || number != 2 {
		t.Fatalf("staged = %d (present %t), want 2", number, present)
	}

	after, err := held.Current(printerA)
	if err != nil {
		t.Fatalf("read the pointer again: %v", err)
	}

	if after.Generation != 1 {
		t.Fatalf("the live generation moved to %d before the swap", after.Generation)
	}

	loaded, err := held.Read(printerA)
	if err != nil {
		t.Fatalf("read the live index: %v", err)
	}

	if _, present := loaded.Files["usb/first.gcode"]; !present {
		t.Fatal("the live generation stopped answering while a rebuild was staged")
	}

	// And the staged generation's index is not the live one's.
	if _, err := held.ReadAt(printerA, staged); !errors.Is(err, ErrNoDocument) {
		t.Fatalf("the staged generation already has an index: %v", err)
	}
}

// TestSwapIsOnePointerWrite holds the swap: the staged generation becomes the answer, and the
// one it replaced is kept as the rollback.
func TestSwapIsOnePointerWrite(t *testing.T) {
	held := open(t)

	if err := held.Write(printerA, documentWith(printerA, "usb/first.gcode", 1024)); err != nil {
		t.Fatalf("write the live document: %v", err)
	}

	staged, err := held.Begin(printerA, time.Now())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}

	rebuilt := documentWith(printerA, "usb/second.gcode", 2048)
	if err = held.WriteAt(printerA, staged, rebuilt); err != nil {
		t.Fatalf("write the staged document: %v", err)
	}

	pointer, err := held.Swap(printerA, staged, time.Now())
	if err != nil {
		t.Fatalf("swap: %v", err)
	}

	if pointer.Generation != staged || pointer.Previous != 1 {
		t.Fatalf("the pointer is %+v, want generation %d with 1 behind it", pointer, staged)
	}

	if _, present := held.Staged(printerA); present {
		t.Fatal("a build is still recorded as staged after the swap")
	}

	loaded, err := held.Read(printerA)
	if err != nil {
		t.Fatalf("read after the swap: %v", err)
	}

	if _, present := loaded.Files["usb/second.gcode"]; !present {
		t.Fatal("the swapped generation is not the one being read")
	}

	if _, present := loaded.Files["usb/first.gcode"]; present {
		t.Fatal("the swap merged the two generations")
	}
}

// TestRollbackAndPrune is the pair the design states together: the previous generation is
// kept for a rollback, and everything older than it goes.
func TestRollbackAndPrune(t *testing.T) {
	held := open(t)

	if err := held.Write(printerA, documentWith(printerA, "usb/one.gcode", 1)); err != nil {
		t.Fatalf("write generation 1: %v", err)
	}

	// Two swaps: generation 3 is live, 2 is behind it, 1 is older than both.
	for _, number := range []int{2, 3} {
		if _, err := held.Begin(printerA, time.Now()); err != nil {
			t.Fatalf("begin %d: %v", number, err)
		}

		if err := held.WriteAt(printerA, number, documentWith(printerA, "usb/n.gcode", int64(number))); err != nil {
			t.Fatalf("write generation %d: %v", number, err)
		}

		if _, err := held.Swap(printerA, number, time.Now()); err != nil {
			t.Fatalf("swap %d: %v", number, err)
		}
	}

	removed, err := held.PruneGenerations(printerA)
	if err != nil {
		t.Fatalf("prune: %v", err)
	}

	if len(removed) != 1 || removed[0] != 1 {
		t.Fatalf("prune removed %v, want only the third-oldest generation", removed)
	}

	if _, err := os.Stat(held.GenerationDir(printerA, 1)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("generation 1 is still on disk: %v", err)
	}

	// The rollback goes to the generation before the live one, which the prune kept.
	pointer, err := held.Rollback(printerA)
	if err != nil {
		t.Fatalf("roll back: %v", err)
	}

	if pointer.Generation != 2 {
		t.Fatalf("the rollback landed on generation %d, want 2", pointer.Generation)
	}

	loaded, err := held.Read(printerA)
	if err != nil {
		t.Fatalf("read after the rollback: %v", err)
	}

	if _, present := loaded.Files["usb/n.gcode"]; !present {
		t.Fatal("the rolled-back generation is not the one being read")
	}

	// A second rollback walks forward again: it is a pointer, not a history.
	if again, err := held.Rollback(printerA); err != nil || again.Generation != 3 {
		t.Fatalf("the second rollback = %+v (%v), want generation 3", again, err)
	}
}

// TestRollbackRefusesWithNothingBehind holds the one refusal: there is nothing to go back to.
func TestRollbackRefusesWithNothingBehind(t *testing.T) {
	held := open(t)

	if err := held.Write(printerA, documentWith(printerA, "usb/one.gcode", 1)); err != nil {
		t.Fatalf("write: %v", err)
	}

	if _, err := held.Rollback(printerA); err == nil {
		t.Fatal("a first generation rolled back to nothing")
	}
}

// TestReuseDocsOnlyWhereTheVersionMatches is PMC-06's cost rule: a raw document is reused
// from the previous generation only when the path, the size and the modified instant all
// still match — which is exactly what the version key is.
func TestReuseDocsOnlyWhereTheVersionMatches(t *testing.T) {
	held := open(t)

	if err := held.Write(printerA, documentWith(printerA, "usb/keep.gcode", 1024)); err != nil {
		t.Fatalf("write the live index: %v", err)
	}

	keep := documentWith(printerA, "usb/keep.gcode", 1024).Files["usb/keep.gcode"]
	moved := documentWith(printerA, "usb/moved.gcode", 2048).Files["usb/moved.gcode"]

	for _, record := range []index.FileRecord{keep, moved} {
		raw := gcode.NewRawDocument(printerA, record.Path, record.Version)
		raw.Config["printer_model"] = "MK4IS"

		if err := held.WriteDoc(printerA, raw); err != nil {
			t.Fatalf("write the raw document of %s: %v", record.Path, err)
		}
	}

	staged, err := held.Begin(printerA, time.Now())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}

	live := map[string]bool{index.VersionKey(keep): true}

	copied, err := held.ReuseDocs(printerA, 1, staged, live)
	if err != nil {
		t.Fatalf("reuse: %v", err)
	}

	if copied != 1 {
		t.Fatalf("reused %d documents, want the one whose version still exists", copied)
	}

	if _, err := os.Stat(filepath.Join(held.GenerationDir(printerA, staged), metaDir,
		index.VersionKey(keep)+".json")); err != nil {
		t.Fatalf("the kept version was not reused: %v", err)
	}

	if _, err := os.Stat(filepath.Join(held.GenerationDir(printerA, staged), metaDir,
		index.VersionKey(moved)+".json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a version that moved was reused: %v", err)
	}
}

// TestARawDocumentLandsInBothGenerations is the rule that makes a head read during a rebuild
// visible at once and durable across the swap.
func TestARawDocumentLandsInBothGenerations(t *testing.T) {
	held := open(t)

	if err := held.Write(printerA, documentWith(printerA, "usb/part.bgcode", 512)); err != nil {
		t.Fatalf("write the live index: %v", err)
	}

	staged, err := held.Begin(printerA, time.Now())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}

	record := documentWith(printerA, "usb/part.bgcode", 512).Files["usb/part.bgcode"]

	if err := held.WriteDoc(printerA, gcode.NewRawDocument(printerA, record.Path, record.Version)); err != nil {
		t.Fatalf("write a raw document while a rebuild is staged: %v", err)
	}

	for _, generation := range []int{1, staged} {
		path := filepath.Join(held.GenerationDir(printerA, generation), metaDir, index.VersionKey(record)+".json")

		if _, err := os.Stat(path); err != nil {
			t.Fatalf("generation %d does not hold the document a head read just landed: %v", generation, err)
		}
	}
}

// TestALegacyIndexBecomesGenerationOne is the migration an upgrading install needs: the
// document written before generations existed is moved, not re-walked.
func TestALegacyIndexBecomesGenerationOne(t *testing.T) {
	held := open(t)

	root := held.PrinterDir(printerA)
	if err := os.MkdirAll(filepath.Join(root, metaDir), 0o700); err != nil {
		t.Fatalf("make the legacy layout: %v", err)
	}

	doc := documentWith(printerA, "usb/legacy.gcode", 4096)

	body, err := marshal(doc)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}

	if err = os.WriteFile(filepath.Join(root, indexName), body, 0o600); err != nil {
		t.Fatalf("write the legacy index: %v", err)
	}

	loaded, err := held.Read(printerA)
	if err != nil {
		t.Fatalf("read a legacy index: %v", err)
	}

	if _, present := loaded.Files["usb/legacy.gcode"]; !present {
		t.Fatal("the legacy index did not load")
	}

	pointer, err := held.Current(printerA)
	if err != nil {
		t.Fatalf("read the pointer: %v", err)
	}

	if pointer.Generation != 1 {
		t.Fatalf("the migrated generation is %d, want 1", pointer.Generation)
	}

	if _, err := os.Stat(filepath.Join(root, indexName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the legacy document is still in the printer directory: %v", err)
	}

	if _, err := os.Stat(filepath.Join(held.GenerationDir(printerA, 1), indexName)); err != nil {
		t.Fatalf("the legacy document was not moved into generation 1: %v", err)
	}
}
