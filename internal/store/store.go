// Package store is the module's own data directory: the paths inside it, one whole
// document per file written atomically, the schema version every document carries,
// the enabled set the operator edits, the two name lists that are data, the raw
// metadata documents, the event cursor, and the temp file the deep read leaves behind
// when it is interrupted.
//
// # The layout
//
//	tmp/
//	enabled.json                        {"schema_version":1,"enabled":{"<id>":false}}
//	cursor.json                         where the event stream resumes from
//	materials.json, printer-models.json  the two name lists, seeded on first start
//	printers/<id>/index.json            the walk's document, written by walk alone
//	printers/<id>/enrich.json           the enrichment queue, written by enrich alone
//	printers/<id>/doc.json              the walk state and the last completed sweep
//	printers/<id>/meta/<version key>.json one raw metadata document per read version
//
// Two documents, two owners: the walk never opens enrich.json and the enrichment
// worker never opens index.json. That split is what makes two whole-document writers
// safe on one printer.
//
// # Every write
//
// Whole document, a temp file beside its target, fsync, and a rename at 0600. A
// reader therefore sees the document that was there or the document that landed, and
// never half of one. Nothing is appended and nothing is patched.
//
// # The enabled set
//
// An absent enabled.json, a file with no entry for a printer, and an entry of true
// all mean enabled: only an operator's "off" is ever stored, and only false is ever
// read back. A membership test on the returned map would invert that and leave a
// fresh install indexing nothing, so call sites ask EnabledFor, never m[id].
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/gcode"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// SchemaVersion is the shape of every module-level document this package writes:
// enabled.json, cursor.json, doc.json, and the two seeded name lists. A document from
// a newer release is refused by name rather than half-read (NFR-9, FR-109); the two
// printer documents carry index.SchemaVersion, which is the same number today.
const SchemaVersion = 1

// ErrNoDirectory is a start with no writable directory: the host granted none. It is
// a state, not a crash — the module serves an empty index and refuses every write —
// so it is a sentinel rather than an error value a caller has to inspect.
var ErrNoDirectory = errors.New("store: no data directory was granted")

// ErrNoDocument is a document that is not there yet: a printer this build has never
// read, an enabled set nobody has written. It is not a failure to load.
var ErrNoDocument = errors.New("store: the document does not exist yet")

// The names of the module-level documents.
const (
	enabledName   = "enabled.json"
	cursorName    = "cursor.json"
	materialsName = "materials.json"
	modelsName    = "printer-models.json"
	printersDir   = "printers"
	tempDir       = "tmp"
	indexName     = "index.json"
	enrichName    = "enrich.json"
	walkName      = "doc.json"
	metaDir       = "meta"
	// DownloadPrefix and DownloadSuffix name the one temporary file a deep read
	// writes: tmp/download-<random>.part. The sweep removes every file carrying the
	// pair, whatever its name.
	DownloadPrefix = "download-"
	DownloadSuffix = ".part"
)

// DefaultMaterials is the seeded material list (data-model §3): the names the
// reference tree states, plus FLEX and the compound forms such as PLA+. It is data,
// not code: a material the module has never seen is read as soon as it is in this
// file, with no release.
//
//nolint:gochecknoglobals // a seed list, written once and read as data afterwards.
var DefaultMaterials = []string{
	"PLA", "PETG", "ASA", "ABS", "TPU", "PC", "PVB", "HIPS", "PVA", "FLEX", "PLA+",
}

// DefaultPrinterModels is the seeded model list (data-model §3). MK3.9 and MK3.5 are
// their own entries and are never folded into MK3.
//
//nolint:gochecknoglobals // a seed list, written once and read as data afterwards.
var DefaultPrinterModels = []string{
	"MK3", "MK3S", "MK3.9", "MK3.5", "MK4", "MK4S", "MINI", "COREONE", "XL",
}

// listDocument is the shape of the two name lists.
type listDocument struct {
	SchemaVersion int      `json:"schema_version"`
	Items         []string `json:"items"`
}

// enabledDocument is the shape of enabled.json. Enabled holds an entry only for a
// printer an operator switched off.
type enabledDocument struct {
	SchemaVersion int             `json:"schema_version"`
	Enabled       map[string]bool `json:"enabled"`
}

// cursorDocument is where the event stream resumes from. It is one cursor because
// there is one subscription, and it is written after every window so a restart
// resumes rather than replaying a day of frames.
type cursorDocument struct {
	SchemaVersion int    `json:"schema_version"`
	Cursor        string `json:"cursor"`
	UpdatedAt     string `json:"updated_at,omitempty"`
}

// WalkDocument is printers/<id>/doc.json: the scheduler's own record for one printer,
// kept apart from the index so that publishing a folder rewrites the index and not
// this. NextSweep is the daily sweep's own instant.
type WalkDocument struct {
	SchemaVersion int             `json:"schema_version"`
	PrinterID     string          `json:"printer_id"`
	Walk          index.WalkState `json:"walk_state"`
	Storage       string          `json:"storage_state,omitempty"`
	NextSweep     time.Time       `json:"next_sweep"`
	LastSweep     time.Time       `json:"last_completed_sweep"`
}

// Store is one data directory.
type Store struct {
	dir string
	now func() time.Time

	// writeMu serialises the module-level documents, which two goroutines can
	// otherwise race: a toggle from a request and a cursor from the event stream.
	// A per-printer document is written by one owner only (index.json by the walk,
	// enrich.json by the worker), so those need no lock of their own.
	writeMu sync.Mutex

	swept int
}

// Open finds or creates the directory a manifest's needs.data grant names.
//
// It creates printers/ and tmp/, refuses a directory it cannot write, and sweeps any
// temporary file a previous interruption left behind (NFR-14). It reads no printer
// document: loading an index is the caller's job, because refusing one document from
// a newer release must not stop the others from loading (FR-109).
func Open(dir string) (*Store, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, ErrNoDirectory
	}

	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("store: resolve %q: %w", dir, err)
	}

	for _, made := range []string{root, filepath.Join(root, printersDir), filepath.Join(root, tempDir)} {
		if err = os.MkdirAll(made, 0o700); err != nil {
			return nil, fmt.Errorf("store: create %s: %w", made, err)
		}
	}

	held := &Store{dir: root, now: time.Now}

	swept, err := held.SweepTemp()
	if err != nil {
		return nil, err
	}

	held.swept = swept

	return held, nil
}

// Path is the directory this store owns.
func (s *Store) Path() string {
	if s == nil {
		return ""
	}

	return s.dir
}

// SweptTemp is how many leftover downloads Open removed. The caller logs it once.
func (s *Store) SweptTemp() int {
	if s == nil {
		return 0
	}

	return s.swept
}

// SetClock replaces the clock a test measures with. Nothing else reads the wall
// clock, so one call makes every timestamp in a test deterministic.
func (s *Store) SetClock(now func() time.Time) {
	if s != nil && now != nil {
		s.now = now
	}
}

// The paths, all absolute under the data directory.
func (s *Store) PrinterDir(printerID string) string {
	return filepath.Join(s.dir, printersDir, safeName(printerID))
}

// IndexPath is the live generation's index document:
// printers/<id>/gen/<n>/index.json.
func (s *Store) IndexPath(printerID string) string {
	return filepath.Join(s.GenerationDir(printerID, s.currentNumber(printerID)), indexName)
}

// currentNumber answers the generation a printer is being read from, and 1 for a printer
// this build has not pointed anywhere yet.
func (s *Store) currentNumber(printerID string) int {
	pointer, err := s.Current(printerID)
	if err != nil || pointer.Generation == 0 {
		return 1
	}

	return pointer.Generation
}

// EnrichPath is printers/<id>/enrich.json, the enrichment worker's document.
func (s *Store) EnrichPath(printerID string) string {
	return filepath.Join(s.PrinterDir(printerID), enrichName)
}

// WalkPath is the live generation's scheduler record:
// printers/<id>/gen/<n>/doc.json.
func (s *Store) WalkPath(printerID string) string {
	return filepath.Join(s.GenerationDir(printerID, s.currentNumber(printerID)), walkName)
}

// DocPath is the live generation's raw metadata document for one version:
// printers/<id>/gen/<n>/meta/<version key>.json.
func (s *Store) DocPath(printerID, versionKey string) string {
	return filepath.Join(s.GenerationDir(printerID, s.currentNumber(printerID)), metaDir, safeName(versionKey)+".json")
}

// TempPath is one name inside tmp/. Callers name the file; the sweep removes it.
func (s *Store) TempPath(name string) string {
	return filepath.Join(s.dir, tempDir, safeName(name))
}

// TempDir is the directory one download writes into.
func (s *Store) TempDir() string {
	if s == nil {
		return ""
	}

	return filepath.Join(s.dir, tempDir)
}

// NewTempFile creates the one temporary download file, named
// tmp/download-<random>.part. The caller deletes it on every path, and SweepTemp
// removes a leftover at the next start.
func (s *Store) NewTempFile() (*os.File, error) {
	if s == nil {
		return nil, ErrNoDirectory
	}

	return os.CreateTemp(filepath.Join(s.dir, tempDir), DownloadPrefix+"*"+DownloadSuffix)
}

// Read answers one printer's index document. A document from a newer release is
// refused with index.ErrNewer, naming both versions; an absent document answers
// ErrNoDocument, which is a printer this build has not walked yet.
func (s *Store) Read(printerID string) (index.Document, error) {
	held := index.Document{}

	found, err := s.readJSON(s.IndexPath(printerID), &held)
	if err != nil {
		return index.Document{}, err
	}

	if !found {
		return index.Document{}, fmt.Errorf("store: %s: %w", s.IndexPath(printerID), ErrNoDocument)
	}

	if err = index.CheckSchemaVersion(held.SchemaVersion); err != nil {
		return index.Document{}, fmt.Errorf("store: %s: %w", s.IndexPath(printerID), err)
	}

	// A document written before a field existed carries a nil map, and every reader
	// of it would be a nil dereference waiting to happen.
	if held.Files == nil {
		held.Files = map[string]index.FileRecord{}
	}

	if held.Folders == nil {
		held.Folders = map[string]index.FolderRecord{}
	}

	return held, nil
}

// Write replaces one printer's index document atomically. The walk is its only
// caller, which is what keeps two whole-document writers off one file.
func (s *Store) Write(printerID string, doc index.Document) error {
	doc.SchemaVersion = index.SchemaVersion

	body, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("store: encode the index of %s: %w", printerID, err)
	}

	return s.writeAtomically(s.IndexPath(printerID), body)
}

// ReadEnrich answers one printer's enrichment document, and an empty one for a
// printer no read has touched: the worker's first pass is not a failure to load.
func (s *Store) ReadEnrich(printerID string) (index.EnrichDocument, error) {
	held := index.NewEnrichDocument()

	found, err := s.readJSON(s.EnrichPath(printerID), &held)
	if err != nil {
		return index.EnrichDocument{}, err
	}

	if !found {
		return index.NewEnrichDocument(), nil
	}

	if err = index.CheckSchemaVersion(held.SchemaVersion); err != nil {
		return index.EnrichDocument{}, fmt.Errorf("store: %s: %w", s.EnrichPath(printerID), err)
	}

	if held.Queue == nil {
		held.Queue = []index.EnrichItem{}
	}

	if held.Completed == nil {
		held.Completed = []string{}
	}

	if held.SpentToday == nil {
		held.SpentToday = map[string]int64{}
	}

	if held.Skipped == nil {
		held.Skipped = map[string]string{}
	}

	return held, nil
}

// WriteEnrich replaces one printer's enrichment document. The enrichment worker is
// its only caller.
func (s *Store) WriteEnrich(printerID string, doc index.EnrichDocument) error {
	doc.SchemaVersion = index.SchemaVersion

	body, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("store: encode the enrichment of %s: %w", printerID, err)
	}

	return s.writeAtomically(s.EnrichPath(printerID), body)
}

// ReadWalk answers one printer's scheduler record, and an empty one for a printer
// this build has not walked: a first pass starts from zero, and that is not an error.
func (s *Store) ReadWalk(printerID string) (WalkDocument, error) {
	held := WalkDocument{SchemaVersion: SchemaVersion, PrinterID: printerID}

	found, err := s.readJSON(s.WalkPath(printerID), &held)
	if err != nil {
		return WalkDocument{}, err
	}

	if !found {
		return WalkDocument{SchemaVersion: SchemaVersion, PrinterID: printerID, Walk: index.WalkState{State: index.WalkIdle}}, nil
	}

	if err = index.CheckSchemaVersion(held.SchemaVersion); err != nil {
		return WalkDocument{}, fmt.Errorf("store: %s: %w", s.WalkPath(printerID), err)
	}

	return held, nil
}

// WriteWalk replaces one printer's scheduler record.
func (s *Store) WriteWalk(printerID string, doc WalkDocument) error {
	doc.SchemaVersion = SchemaVersion
	doc.PrinterID = printerID

	body, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("store: encode the walk state of %s: %w", printerID, err)
	}

	return s.writeAtomically(s.WalkPath(printerID), body)
}

// WriteDoc stores one raw metadata document under the version it was read from. The
// document carries its own printer, path and version, so a reader needs nothing but
// the file.
//
// Two of those fields are stamped here rather than by a reader, because a reader cannot know
// them and both were declared and never set: `printer_id` is the printer the store is filing
// under, and `read_at` is the moment the read's document was handed over — the read has just
// returned, so this is the read's own time in UTC (data model §7.4). Every raw document is
// written through this one call, whether a `.bgcode` head read or a whole-file `.gcode` read
// produced it, so a document on disk never again carries an empty printer and a zero date.
//
// While a rebuild is staged the document is written into **both** generations: the live one
// serves the page now, and the staged one is what the swap makes live, so a head read that
// lands during a rebuild is visible at once and is not lost when the pointer flips (PMC-06).
func (s *Store) WriteDoc(printerID string, raw gcode.RawDocument) error {
	if raw.Version == "" {
		return errors.New("store: a raw document names no version")
	}

	raw.PrinterID = printerID
	raw.ReadAt = time.Now().UTC()

	key := index.VersionKeyOfVersion(raw.Version)

	body, err := json.Marshal(raw)
	if err != nil {
		return fmt.Errorf("store: encode the metadata of %s: %w", raw.Path, err)
	}

	if err = s.writeAtomically(s.DocPath(printerID, key), body); err != nil {
		return err
	}

	if staged, present := s.Staged(printerID); present {
		path := filepath.Join(s.GenerationDir(printerID, staged), metaDir, safeName(key)+".json")
		if err = s.writeAtomically(path, body); err != nil {
			return fmt.Errorf("store: write %s into staged generation %d: %w", key, staged, err)
		}
	}

	return nil
}

// ReadDoc answers one file version's raw document, and false for a version that has
// not been read: the details page says so rather than pretending.
func (s *Store) ReadDoc(printerID, versionKey string) (gcode.RawDocument, bool, error) {
	held := gcode.RawDocument{}

	found, err := s.readJSON(s.DocPath(printerID, versionKey), &held)
	if err != nil {
		if errors.Is(err, ErrNoDocument) {
			return gcode.RawDocument{}, false, nil
		}

		return gcode.RawDocument{}, false, err
	}

	if !found {
		return gcode.RawDocument{}, false, nil
	}

	if err = index.CheckSchemaVersion(held.SchemaVersion); err != nil {
		return gcode.RawDocument{}, false, fmt.Errorf("store: %s: %w", s.DocPath(printerID, versionKey), err)
	}

	return held, true, nil
}

// PruneDocs removes the raw documents whose version no longer exists on the printer.
// live holds the version keys the current index knows, so a document left over from a
// file that was deleted or re-uploaded goes at the next completed pass (FR-109).
func (s *Store) PruneDocs(printerID string, live map[string]bool) (int, error) {
	if s == nil {
		return 0, ErrNoDirectory
	}

	// The live generation's own metadata directory: a staged generation's documents are its
	// business until it is swapped in.
	dir := filepath.Join(s.GenerationDir(printerID, s.currentNumber(printerID)), metaDir)

	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}

		return 0, fmt.Errorf("store: read %s: %w", dir, err)
	}

	removed := 0

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		key := strings.TrimSuffix(entry.Name(), ".json")
		if live[key] {
			continue
		}

		if err = os.Remove(filepath.Join(dir, entry.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
			return removed, fmt.Errorf("store: remove %s: %w", entry.Name(), err)
		}

		removed++
	}

	return removed, nil
}

// Enabled answers every printer an operator switched off. A printer absent from the
// map is enabled: only "off" is stored.
func (s *Store) Enabled() (map[string]bool, error) {
	held := enabledDocument{}

	found, err := s.readJSON(filepath.Join(s.dir, enabledName), &held)
	if err != nil {
		return nil, err
	}

	off := map[string]bool{}

	if !found {
		return off, nil
	}

	if err = index.CheckSchemaVersion(held.SchemaVersion); err != nil {
		return nil, fmt.Errorf("store: %s: %w", enabledName, err)
	}

	for id, on := range held.Enabled {
		if !on {
			off[id] = true
		}
	}

	return off, nil
}

// SetEnabled writes one printer's switch. It writes first and the caller starts or
// stops the printer afterwards, so a store that cannot be written changes nothing —
// the configuration-store rule.
//
// Switching a printer on removes its entry rather than storing true, because absence
// is what "enabled" means everywhere else in this module.
func (s *Store) SetEnabled(printerID string, on bool) error {
	if s == nil {
		return ErrNoDirectory
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	held := enabledDocument{}

	if _, err := s.readJSON(filepath.Join(s.dir, enabledName), &held); err != nil {
		return err
	}

	if held.Enabled == nil {
		held.Enabled = map[string]bool{}
	}

	if on {
		delete(held.Enabled, printerID)
	} else {
		held.Enabled[printerID] = false
	}

	held.SchemaVersion = SchemaVersion

	body, err := json.Marshal(held)
	if err != nil {
		return fmt.Errorf("store: encode %s: %w", enabledName, err)
	}

	return s.writeAtomically(filepath.Join(s.dir, enabledName), body)
}

// EnabledFor answers whether one printer is switched on, which is the only question
// the map answers safely: an absent entry is on.
func EnabledFor(off map[string]bool, printerID string) bool {
	return !off[printerID]
}

// Materials answers the material list, seeding it on first start. It is data: adding
// a value needs no code change.
func (s *Store) Materials() ([]string, error) {
	return s.readList(materialsName, DefaultMaterials)
}

// PrinterModels answers the model list, seeding it on first start.
func (s *Store) PrinterModels() ([]string, error) {
	return s.readList(modelsName, DefaultPrinterModels)
}

// readList answers one seeded name list, writing the seed when the file is absent.
func (s *Store) readList(name string, seed []string) ([]string, error) {
	held := listDocument{}

	path := filepath.Join(s.dir, name)

	found, err := s.readJSON(path, &held)
	if err != nil {
		return nil, err
	}

	if !found {
		held = listDocument{SchemaVersion: SchemaVersion, Items: append([]string(nil), seed...)}

		body, marshalErr := json.Marshal(held)
		if marshalErr != nil {
			return nil, fmt.Errorf("store: encode %s: %w", name, marshalErr)
		}

		if writeErr := s.writeAtomically(path, body); writeErr != nil {
			// A directory that cannot be written is not a reason to serve nothing: the
			// seed is what this build would have written anyway.
			return append([]string(nil), seed...), nil //nolint:nilerr // the seed is the answer
		}

		return held.Items, nil
	}

	if err = index.CheckSchemaVersion(held.SchemaVersion); err != nil {
		return nil, fmt.Errorf("store: %s: %w", name, err)
	}

	if len(held.Items) == 0 {
		return append([]string(nil), seed...), nil
	}

	return held.Items, nil
}

// Cursor is where the event subscription resumes from.
func (s *Store) Cursor() string {
	if s == nil {
		return ""
	}

	held := cursorDocument{}

	found, err := s.readJSON(filepath.Join(s.dir, cursorName), &held)
	if err != nil || !found {
		return ""
	}

	return held.Cursor
}

// SetCursor records where the stream has reached. It is written after each window, so
// a restart resumes rather than replaying what it already handled.
func (s *Store) SetCursor(cursor string) error {
	if s == nil {
		return ErrNoDirectory
	}

	if cursor == "" {
		return nil
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	held := cursorDocument{SchemaVersion: SchemaVersion, Cursor: cursor, UpdatedAt: index.Stamp(s.now())}

	body, err := json.Marshal(held)
	if err != nil {
		return fmt.Errorf("store: encode %s: %w", cursorName, err)
	}

	return s.writeAtomically(filepath.Join(s.dir, cursorName), body)
}

// Printers lists the printer ids this data directory holds a document for. It is what
// start-up loads, and what PruneExcluded judges the printer setting against.
func (s *Store) Printers() ([]string, error) {
	if s == nil {
		return nil, ErrNoDirectory
	}

	entries, err := os.ReadDir(filepath.Join(s.dir, printersDir))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}

		return nil, fmt.Errorf("store: read %s: %w", printersDir, err)
	}

	held := make([]string, 0, len(entries))

	for _, entry := range entries {
		if entry.IsDir() {
			held = append(held, entry.Name())
		}
	}

	sort.Strings(held)

	return held, nil
}

// PruneExcluded removes the documents of every printer the `printer` setting
// excludes (FR-77). Narrowing the setting therefore invalidates that printer's index
// at the next start, and no excluded printer's rows are ever published again.
//
// It answers the document paths it removed, sorted, so the caller logs one line per
// document removed rather than one line per printer: a person reading the log can see
// exactly what went.
func (s *Store) PruneExcluded(setting string, present []string) ([]string, error) {
	if s == nil {
		return nil, ErrNoDirectory
	}

	wanted := strings.TrimSpace(setting)
	if wanted == "" {
		// An empty setting is every printer the operator can see and has switched on:
		// nothing is excluded, so nothing is removed.
		return nil, nil
	}

	onDisk, err := s.Printers()
	if err != nil {
		return nil, err
	}

	all := make(map[string]bool, len(onDisk)+len(present))
	for _, id := range onDisk {
		all[id] = true
	}

	for _, id := range present {
		all[id] = true
	}

	var removed []string

	for id := range all {
		if id == wanted {
			continue
		}

		dir := s.PrinterDir(id)

		documents, walkErr := filesUnder(dir)
		if walkErr != nil {
			return removed, walkErr
		}

		if removeErr := os.RemoveAll(dir); removeErr != nil {
			return removed, fmt.Errorf("store: remove %s: %w", dir, removeErr)
		}

		removed = append(removed, documents...)
	}

	sort.Strings(removed)

	return removed, nil
}

// SweepTemp removes every leftover download (NFR-14). It answers how many files went,
// so the log can say so once rather than staying silent about a 690 MiB orphan.
func (s *Store) SweepTemp() (int, error) {
	if s == nil {
		return 0, ErrNoDirectory
	}

	dir := filepath.Join(s.dir, tempDir)

	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}

		return 0, fmt.Errorf("store: read %s: %w", dir, err)
	}

	removed := 0

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if err = os.Remove(filepath.Join(dir, entry.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
			return removed, fmt.Errorf("store: remove %s: %w", entry.Name(), err)
		}

		removed++
	}

	return removed, nil
}

// readJSON reads one document, answering false when the file is absent. A file that
// exists and cannot be read is an error: a half-written document would otherwise read
// as an empty one, which is the failure every atomic write here exists to prevent.
func (s *Store) readJSON(path string, into any) (bool, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}

		return false, fmt.Errorf("store: read %s: %w", path, err)
	}

	if len(body) == 0 {
		return false, nil
	}

	if err = json.Unmarshal(body, into); err != nil {
		return false, fmt.Errorf("store: read %s: %w", path, err)
	}

	return true, nil
}

// writeAtomically writes one whole document: a temp file beside its target, fsync, a
// rename at 0600, and the directory synced so the rename itself survives a power cut.
func (s *Store) writeAtomically(path string, body []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("store: create %s: %w", dir, err)
	}

	temp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*")
	if err != nil {
		return fmt.Errorf("store: create a temp file in %s: %w", dir, err)
	}

	name := temp.Name()

	cleanup := func() {
		_ = temp.Close()
		_ = os.Remove(name)
	}

	if err = temp.Chmod(0o600); err != nil {
		cleanup()

		return fmt.Errorf("store: set the mode of %s: %w", name, err)
	}

	if _, err = temp.Write(body); err != nil {
		cleanup()

		return fmt.Errorf("store: write %s: %w", name, err)
	}

	if err = temp.Sync(); err != nil {
		cleanup()

		return fmt.Errorf("store: sync %s: %w", name, err)
	}

	if err = temp.Close(); err != nil {
		_ = os.Remove(name)

		return fmt.Errorf("store: close %s: %w", name, err)
	}

	if err = os.Rename(name, path); err != nil {
		_ = os.Remove(name)

		return fmt.Errorf("store: rename %s to %s: %w", name, path, err)
	}

	// The rename is durable once the directory entry is. A filesystem that does not
	// support syncing a directory answers an error that is not this module's to
	// report, so it is not turned into a failed write.
	if handle, openErr := os.Open(dir); openErr == nil {
		_ = handle.Sync()
		_ = handle.Close()
	}

	return nil
}

// filesUnder lists the document files under one directory, for the per-document line
// PruneExcluded's caller logs.
func filesUnder(dir string) ([]string, error) {
	var held []string

	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}

			return err
		}

		if entry.IsDir() {
			return nil
		}

		held = append(held, path)

		return nil
	})
	if err != nil {
		return held, fmt.Errorf("store: list %s: %w", dir, err)
	}

	return held, nil
}

// safeName holds one path segment to the characters a device id or a version key can
// carry, so no id a caller sends can walk out of the data directory.
func safeName(name string) string {
	var held strings.Builder

	for _, char := range name {
		switch {
		case char >= 'a' && char <= 'z', char >= 'A' && char <= 'Z', char >= '0' && char <= '9':
			held.WriteRune(char)
		case char == '-', char == '_', char == '.', char == ':':
			held.WriteRune(char)
		default:
			held.WriteRune('_')
		}
	}

	out := held.String()
	if out == "" || out == "." || out == ".." {
		return "_"
	}

	return out
}
