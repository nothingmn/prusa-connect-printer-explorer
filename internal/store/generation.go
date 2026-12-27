// Generation directories: one printer's index as an immutable build that is swapped in
// whole, rather than edited in place.
//
// # Why
//
// A nightly rebuild that rewrote the live index would answer from a half-built tree for
// the whole of the walk, and a walk over a real printer takes minutes to hours. So a
// rebuild is a **generation**: a new directory, built end to end beside the live one,
// swapped in by one atomic pointer flip (`current.json`), with the previous generation kept
// for a rollback and everything older pruned (PMC-06).
//
//	printers/<id>/current.json      the pointer: generation, previous, the last full pass
//	printers/<id>/staging.json      present only while a rebuild is being built
//	printers/<id>/enrich.json       the enrichment queue, per printer (not per generation)
//	printers/<id>/gen/<n>/index.json
//	printers/<id>/gen/<n>/doc.json
//	printers/<id>/gen/<n>/meta/<version key>.json
//
// # What a generation costs, and what it reuses
//
// A fresh generation re-walks the tree and takes a fresh history snapshot, and it reuses
// the previous generation's raw metadata documents **only where the file's path, size and
// modified time all match** — because a version key is those three hashed, so a reused
// document is a document about exactly the bytes that are still on the stick. A version
// that moved is re-read.
//
// # The live generation keeps serving
//
// Nothing here touches the live directory while a generation is staged: the pointer is
// written once, atomically, at the swap. A reader that took the old pointer finishes on the
// old generation, and a reader that takes the new one sees the whole new tree — never half
// of each (FR-97, FR-127).
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// The names this file adds to the data directory's layout.
const (
	currentName = "current.json"
	stagingName = "staging.json"
	genDir      = "gen"
)

// GenerationPointer is printers/<id>/current.json: which generation a printer's index is
// read from, which one it was before, and when the last full pass completed.
type GenerationPointer struct {
	SchemaVersion int       `json:"schema_version"`
	Generation    int       `json:"generation"`
	Previous      int       `json:"previous,omitempty"`
	FullPassAt    time.Time `json:"full_pass_at"`
}

// StagingPointer is printers/<id>/staging.json: the generation being built beside the live
// one, and when its build started.
type StagingPointer struct {
	SchemaVersion int       `json:"schema_version"`
	Generation    int       `json:"generation"`
	StartedAt     time.Time `json:"started_at"`
}

// GenerationDir is printers/<id>/gen/<n>.
func (s *Store) GenerationDir(printerID string, generation int) string {
	return filepath.Join(s.PrinterDir(printerID), genDir, strconv.Itoa(generation))
}

// Current answers the pointer a printer's index is read from.
//
// A printer this build has never written has no pointer yet, and its first generation is
// generation 1: an empty data directory is a printer whose first pass has not run, not a
// printer that cannot be read.
func (s *Store) Current(printerID string) (GenerationPointer, error) {
	if s == nil {
		return GenerationPointer{}, ErrNoDirectory
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	return s.currentLocked(printerID)
}

// currentLocked reads the pointer, migrating a data directory written before generations
// existed.
//
// The migration is a move, not a copy: the old `printers/<id>/index.json` becomes
// generation 1's document, so an install that upgrades keeps its index and serves it
// without walking a printer.
func (s *Store) currentLocked(printerID string) (GenerationPointer, error) {
	held := GenerationPointer{SchemaVersion: SchemaVersion}

	found, err := s.readJSON(filepath.Join(s.PrinterDir(printerID), currentName), &held)
	if err != nil {
		return GenerationPointer{}, err
	}

	if found && held.Generation > 0 {
		return held, nil
	}

	migrated, err := s.migrateLegacy(printerID)
	if err != nil {
		return GenerationPointer{}, err
	}

	if !migrated && !found {
		// Nothing on disk: generation 1 exists as a name, and its document is written by
		// the first pass that lands.
		held.Generation = 1

		return held, nil
	}

	if err = s.readJSONInto(filepath.Join(s.PrinterDir(printerID), currentName), &held); err != nil {
		return GenerationPointer{}, err
	}

	if held.Generation == 0 {
		held.Generation = 1
	}

	return held, nil
}

// migrateLegacy moves a pre-generation index into generation 1 and writes the pointer. It
// answers whether there was anything to migrate.
func (s *Store) migrateLegacy(printerID string) (bool, error) {
	root := s.PrinterDir(printerID)

	legacy := filepath.Join(root, indexName)
	if _, err := os.Stat(legacy); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}

		return false, fmt.Errorf("store: stat %s: %w", legacy, err)
	}

	target := s.GenerationDir(printerID, 1)
	if err := os.MkdirAll(target, 0o700); err != nil {
		return false, fmt.Errorf("store: create %s: %w", target, err)
	}

	if err := os.Rename(legacy, filepath.Join(target, indexName)); err != nil {
		return false, fmt.Errorf("store: move %s into generation 1: %w", legacy, err)
	}

	// The scheduler's own record and the raw documents move with it: they describe the
	// same generation, and a document left behind would be pruned as a stranger.
	for _, name := range []string{walkName, metaDir} {
		from := filepath.Join(root, name)

		if _, err := os.Stat(from); err != nil {
			continue
		}

		if err := os.Rename(from, filepath.Join(target, name)); err != nil {
			return false, fmt.Errorf("store: move %s into generation 1: %w", from, err)
		}
	}

	pointer := GenerationPointer{SchemaVersion: SchemaVersion, Generation: 1}

	body, err := marshal(pointer)
	if err != nil {
		return false, err
	}

	if err = s.writeAtomically(filepath.Join(root, currentName), body); err != nil {
		return false, err
	}

	return true, nil
}

// Staged answers the generation being built for one printer, and false when no rebuild is
// in progress.
func (s *Store) Staged(printerID string) (int, bool) {
	if s == nil {
		return 0, false
	}

	held := StagingPointer{}

	found, err := s.readJSON(filepath.Join(s.PrinterDir(printerID), stagingName), &held)
	if err != nil || !found || held.Generation == 0 {
		return 0, false
	}

	return held.Generation, true
}

// Begin starts a generation for one printer: it takes the next number after every
// generation on disk, creates its directory, and records it as staged.
//
// The number only ever goes up, so a rollback followed by a rebuild never reuses a number
// and a reader can tell two builds apart from their names alone.
func (s *Store) Begin(printerID string, now time.Time) (int, error) {
	if s == nil {
		return 0, ErrNoDirectory
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	pointer, err := s.currentLocked(printerID)
	if err != nil {
		return 0, err
	}

	next := pointer.Generation

	numbers, err := s.Generations(printerID)
	if err != nil {
		return 0, err
	}

	for _, held := range numbers {
		if held > next {
			next = held
		}
	}

	if staged, present := s.Staged(printerID); present && staged > next {
		next = staged
	}

	next++

	if err = os.MkdirAll(filepath.Join(s.GenerationDir(printerID, next), metaDir), 0o700); err != nil {
		return 0, fmt.Errorf("store: create generation %d of %s: %w", next, printerID, err)
	}

	body, err := marshal(StagingPointer{SchemaVersion: SchemaVersion, Generation: next, StartedAt: now.UTC()})
	if err != nil {
		return 0, err
	}

	if err = s.writeAtomically(filepath.Join(s.PrinterDir(printerID), stagingName), body); err != nil {
		return 0, err
	}

	return next, nil
}

// Swap makes one staged generation the live one, in one atomic write of the pointer.
//
// The generation it replaced is kept, named as the previous one, so a rollback is one
// pointer write away. The staging record goes with the swap: there is no build in progress
// once the build is live.
func (s *Store) Swap(printerID string, generation int, now time.Time) (GenerationPointer, error) {
	if s == nil {
		return GenerationPointer{}, ErrNoDirectory
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	pointer, err := s.currentLocked(printerID)
	if err != nil {
		return GenerationPointer{}, err
	}

	next := GenerationPointer{
		SchemaVersion: SchemaVersion,
		Generation:    generation,
		Previous:      pointer.Generation,
		FullPassAt:    now.UTC(),
	}

	body, err := marshal(next)
	if err != nil {
		return GenerationPointer{}, err
	}

	if err = s.writeAtomically(filepath.Join(s.PrinterDir(printerID), currentName), body); err != nil {
		return GenerationPointer{}, err
	}

	_ = os.Remove(filepath.Join(s.PrinterDir(printerID), stagingName))

	return next, nil
}

// Rollback points one printer back at the generation before the live one, and answers the
// pointer it wrote. It refuses when there is no previous generation to go back to.
func (s *Store) Rollback(printerID string) (GenerationPointer, error) {
	if s == nil {
		return GenerationPointer{}, ErrNoDirectory
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	pointer, err := s.currentLocked(printerID)
	if err != nil {
		return GenerationPointer{}, err
	}

	if pointer.Previous == 0 || pointer.Previous == pointer.Generation {
		return GenerationPointer{}, fmt.Errorf("store: printer %s has no previous generation to roll back to", printerID)
	}

	back := GenerationPointer{
		SchemaVersion: SchemaVersion,
		Generation:    pointer.Previous,
		Previous:      pointer.Generation,
		FullPassAt:    pointer.FullPassAt,
	}

	body, err := marshal(back)
	if err != nil {
		return GenerationPointer{}, err
	}

	if err = s.writeAtomically(filepath.Join(s.PrinterDir(printerID), currentName), body); err != nil {
		return GenerationPointer{}, err
	}

	return back, nil
}

// Generations lists the generation numbers on disk for one printer, ascending.
func (s *Store) Generations(printerID string) ([]int, error) {
	if s == nil {
		return nil, ErrNoDirectory
	}

	root := filepath.Join(s.PrinterDir(printerID), genDir)

	entries, err := os.ReadDir(root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}

		return nil, fmt.Errorf("store: read %s: %w", root, err)
	}

	held := make([]int, 0, len(entries))

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		number, convErr := strconv.Atoi(entry.Name())
		if convErr != nil || number < 1 {
			continue
		}

		held = append(held, number)
	}

	sort.Ints(held)

	return held, nil
}

// PruneGenerations removes every generation except the live one and the one before it, and
// answers the numbers it removed.
//
// Two are kept on purpose: the live generation serves, and the previous one is the
// rollback. Anything older describes a tree that has moved twice since.
func (s *Store) PruneGenerations(printerID string) ([]int, error) {
	if s == nil {
		return nil, ErrNoDirectory
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	pointer, err := s.currentLocked(printerID)
	if err != nil {
		return nil, err
	}

	numbers, err := s.Generations(printerID)
	if err != nil {
		return nil, err
	}

	removed := make([]int, 0, len(numbers))

	for _, number := range numbers {
		if number == pointer.Generation || number == pointer.Previous {
			continue
		}

		if err = os.RemoveAll(s.GenerationDir(printerID, number)); err != nil {
			return removed, fmt.Errorf("store: remove generation %d of %s: %w", number, printerID, err)
		}

		removed = append(removed, number)
	}

	return removed, nil
}

// GenerationOf answers which generation a printer's index is being read from, and the whole
// pointer beside it.
func (s *Store) GenerationOf(printerID string) (GenerationPointer, error) {
	return s.Current(printerID)
}

// ReadAt answers one generation's index document.
func (s *Store) ReadAt(printerID string, generation int) (index.Document, error) {
	if s == nil {
		return index.Document{}, ErrNoDirectory
	}

	held := index.Document{}

	path := filepath.Join(s.GenerationDir(printerID, generation), indexName)

	found, err := s.readJSON(path, &held)
	if err != nil {
		return index.Document{}, err
	}

	if !found {
		return index.Document{}, fmt.Errorf("store: %s: %w", path, ErrNoDocument)
	}

	if err = index.CheckSchemaVersion(held.SchemaVersion); err != nil {
		return index.Document{}, fmt.Errorf("store: %s: %w", path, err)
	}

	if held.Files == nil {
		held.Files = map[string]index.FileRecord{}
	}

	if held.Folders == nil {
		held.Folders = map[string]index.FolderRecord{}
	}

	return held, nil
}

// WriteAt replaces one generation's index document atomically. The walk is its only caller,
// and it writes the live generation or the staged one — never both in one call.
func (s *Store) WriteAt(printerID string, generation int, doc index.Document) error {
	if s == nil {
		return ErrNoDirectory
	}

	doc.SchemaVersion = index.SchemaVersion

	body, err := marshal(doc)
	if err != nil {
		return fmt.Errorf("store: encode the index of %s: %w", printerID, err)
	}

	return s.writeAtomically(filepath.Join(s.GenerationDir(printerID, generation), indexName), body)
}

// ReadWalkAt answers one generation's scheduler record.
func (s *Store) ReadWalkAt(printerID string, generation int) (WalkDocument, error) {
	held := WalkDocument{SchemaVersion: SchemaVersion, PrinterID: printerID}

	path := filepath.Join(s.GenerationDir(printerID, generation), walkName)

	found, err := s.readJSON(path, &held)
	if err != nil {
		return WalkDocument{}, err
	}

	if !found {
		return WalkDocument{SchemaVersion: SchemaVersion, PrinterID: printerID, Walk: index.WalkState{State: index.WalkIdle}}, nil
	}

	if err = index.CheckSchemaVersion(held.SchemaVersion); err != nil {
		return WalkDocument{}, fmt.Errorf("store: %s: %w", path, err)
	}

	return held, nil
}

// WriteWalkAt replaces one generation's scheduler record.
func (s *Store) WriteWalkAt(printerID string, generation int, doc WalkDocument) error {
	doc.SchemaVersion = SchemaVersion
	doc.PrinterID = printerID

	body, err := marshal(doc)
	if err != nil {
		return fmt.Errorf("store: encode the walk state of %s: %w", printerID, err)
	}

	return s.writeAtomically(filepath.Join(s.GenerationDir(printerID, generation), walkName), body)
}

// ReuseDocs copies the raw metadata documents of one generation into another, and answers
// how many it copied.
//
// A document is copied only when its version key is one the new generation's own records
// carry: the key is the path, the size and the modified instant hashed, so a key in that set
// is a document about exactly the bytes still on the stick. Everything else is a version
// that moved or vanished, and a read that costs the printer nothing is what the head read
// queues for it.
func (s *Store) ReuseDocs(printerID string, from, to int, live map[string]bool) (int, error) {
	if s == nil {
		return 0, ErrNoDirectory
	}

	if from == to || from == 0 {
		return 0, nil
	}

	source := filepath.Join(s.GenerationDir(printerID, from), metaDir)
	target := filepath.Join(s.GenerationDir(printerID, to), metaDir)

	entries, err := os.ReadDir(source)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}

		return 0, fmt.Errorf("store: read %s: %w", source, err)
	}

	if err = os.MkdirAll(target, 0o700); err != nil {
		return 0, fmt.Errorf("store: create %s: %w", target, err)
	}

	copied := 0

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		key := strings.TrimSuffix(entry.Name(), ".json")
		if !live[key] {
			continue
		}

		body, readErr := os.ReadFile(filepath.Join(source, entry.Name()))
		if readErr != nil {
			return copied, fmt.Errorf("store: read %s: %w", entry.Name(), readErr)
		}

		if writeErr := s.writeAtomically(filepath.Join(target, entry.Name()), body); writeErr != nil {
			return copied, writeErr
		}

		copied++
	}

	return copied, nil
}

// DocGeneration answers which generation a raw document write belongs to: the staged one
// while a rebuild is in progress, and the live one otherwise. It is the rule that keeps a
// staged generation's metadata inside the generation that will be swapped in.
func (s *Store) DocGeneration(printerID string) (int, error) {
	if staged, present := s.Staged(printerID); present {
		return staged, nil
	}

	pointer, err := s.Current(printerID)
	if err != nil {
		return 0, err
	}

	return pointer.Generation, nil
}

// marshal encodes one document the way every write here does, with the newline a text file
// ends in so a reader of the file in an editor sees one document.
func marshal(into any) ([]byte, error) {
	body, err := json.Marshal(into)
	if err != nil {
		return nil, fmt.Errorf("store: encode %T: %w", into, err)
	}

	return append(body, '\n'), nil
}

// readJSONInto reads one document, migrating nothing and answering an error for a file that
// is not there.
func (s *Store) readJSONInto(path string, into any) error {
	found, err := s.readJSON(path, into)
	if err != nil {
		return err
	}

	if !found {
		return fmt.Errorf("store: %s: %w", path, ErrNoDocument)
	}

	return nil
}
