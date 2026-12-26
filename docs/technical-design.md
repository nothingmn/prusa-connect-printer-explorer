# Technical design — prusa-connect-printer-explorer

**What this is.** The design a developer builds from without asking another question: the repository
layout, the manifest exactly as it ships, every Go package and the structures in it, the two background
loops, all nine routes and their answer shapes, the print path, the two metadata readers, the bundle, the
tests, the gates, the release pipeline, and the risks. Requirement and field names are the locked ones
(`FR-`, `MR-`, `AC-`, `NFR-`, `REV-`, `OQ-`, `OR-` in `docs/product-requirements.md`,
`docs/ui-specification.md`, `docs/data-model.md`, `docs/decisions.md`).

**What it is not.** It is not an implementation, and nothing here is built yet. It decides *how*, and
leaves every *what* where the product documents put it. Where those documents and this one disagree the
product documents win, and §1.3 lists the four places this design had to decide something the documents
do not settle.

---

## 1. The decisions this design makes

### 1.1 The shape, in one page

A single Go process (`kind: sink`, `contract_v1`) that Connect starts as a child. It holds one in-memory
index per enabled printer, built by one background scheduler that walks the printer's USB tree through
`deviceapi.Client.Files`, and it serves a Svelte bundle from the host as a page in the sidebar. It
starts with nothing configured, serves an empty index, and does nothing at all until either a printer is
visible to the caller or the operator writes a grant.

The one connection outside the server is the printer's own PrusaLink on port 80, declared as the
operator-entered `prusalink_url` option, used for slicer metadata and the preview picture.

### 1.2 What is decided here, once

| Decision | Choice | Why |
| --- | --- | --- |
| Language of the readers | hand-written, standard library only | §12; measured: the only Go `.bgcode` reader returns the whole file as a string and is INI-only, and `libbgcode`/the core's parser are AGPL/OCL |
| Search | in-memory slice + lowercased haystack, hand-rolled matcher | §7; 4 MiB / 83 µs at 1,250 records against bleve's 51 MiB, which is OOM-killed at 20,000 under a 64 MiB cgroup |
| Index storage | one JSON document per printer, atomic whole-document replace | §6; FR-6, FR-109 |
| Scheduling | one goroutine, round-robin, one listing in flight module-wide | §8; FR-110, AC-24 |
| Caller answers | three per-principal answers cached 60 s, fail-closed | §9.2; FR-67, FR-95, FR-70 |
| Print confirmation | a signed, single-use nonce bound to caller, printer, path and file version | §10.2 |
| Metadata reads | head read of `.bgcode` on when PrusaLink is configured; whole-file `.gcode` read opt-in, budgeted per printer per day | §11; OQ-4 |
| Bundle | Svelte 5 + `@prusa/connect-ui` 0.1.x, built by `moduleBuild`, committed lockfile | §13; the siblings' proven shape |
| Version | `0.1.0` in four places, held equal by a test | §15.3 |

### 1.3 Four things the documents leave open, and how this design closes them

1. **The preview's source** (FR-91). The document says the module fetches the host's device thumbnail
   route as its own identity. No call on the module wire reaches that route: `deviceapi` carries eight
   methods (`device.list`, `get`, `command`, `approve`, `jobs`, `files`, `job_history`, `print`), its own
   package doc says a module does not reach the host over HTTP and why, and `routes.call` reaches other
   modules only. **Decision:** the picture is fetched from the same printer's PrusaLink
   (`/thumb/l/{storage}/{name}`, measured: PNG 380×285, 68,527 bytes, ~0.10 s) using the module's own
   Digest credentials — the module acting as itself, which is the property FR-91 is actually about, and
   inside the one egress entry already declared. A missing picture is a 404; a path the printer cannot
   resolve is a *failure* (503), never a 404. When PrusaLink is not configured the route answers 503 and
   the page draws the load-failure placeholder, which the ui specification already distinguishes from
   "this file has no preview". See §9.9 and risk R-1.
2. **The print-start guard** (FR-56). The printer's declared guard — which verbs a state accepts — is not
   on the module wire either: `connectorapi.StateSet` is placed by a driver at install and is "not read
   from a running module". **Decision:** the module ships a captured copy of the published
   `device-states` vocabulary as data and reads it with the SDK's own `connectorapi.StateSet.Accepted`,
   exactly as `telegram-printer-farm` does; the capture is refreshed by `scripts/refresh-states.sh` from
   `GET /api/v1/vocabularies/device-states`. See §10.3.
3. **`refresh=true`** (FR-63, REV-18). `deviceapi.FilesParams` has no refresh field, so the module cannot
   ask for a forced re-read and therefore never does one during a print. FR-63's prohibition is
   satisfied structurally, and the dirty folder of FR-64 is re-listed (which is what makes the host re-read a
   folder it has forgotten). See §8.6.
4. **Two option lists disagree.** FR-75 lists seven settings; the architect's brief listed six and left
   out `enrich_from_prusalink`. FR-75 is the locked requirement and it is the only way to switch the head
   read off without blanking the address, so **the manifest carries seven** and this document says so in
   §3.2. The brief's route names (`/fleet`, `/printer-enabled`) are likewise superseded by MR-13's locked
   nine-path set, which is `/printers` for both the read and the toggle.

---

## 2. Repository layout

```
prusa-connect-printer-explorer/
├── go.mod                     module github.com/nothingmn/prusa-connect-printer-explorer, go 1.26,
│                              replace of the sdk with ./.core/sdk; no go.sum (a directory replace is never fetched)
├── main.go                    handshake, method set, settings, start-up order
├── routes.go                  the ten registrations and the one mutating wrapper
├── access.go                  the caller-check helper and the three per-principal caches
├── faults.go                  every fault code this module answers with
├── views.go                   the answer shapes (the JSON the bundle reads)
├── files.go                   GET /files
├── file.go                    GET /file
├── printers.go                GET /printers, POST /printers
├── live.go                    GET /live
├── printerstate.go            GET /printer-state
├── thumbnail.go               GET /thumbnail
├── print.go                   POST /print
├── reindex.go                 POST /reindex
├── status.go                  GET /status
├── settings.go                the config struct, its defaults and its start-up validation
├── *_test.go                  one file per handler, plus wire_test.go (the fake host) and
│                              declared_test.go (the source-walking gates)
├── module.yaml                §3
├── openapi.json               3.1 fragment, nine paths, ten operations
├── README.md                  what it is, install, the numbered grant step, the cost table
├── CHANGELOG.md               newest heading is `## 0.1.0`
├── LICENSE                    MIT
├── .gitignore                 `.core`, `dist/`, `ui/node_modules`, `ui/dist`
├── .github/workflows/ci.yml   §15
├── .github/workflows/release.yml
├── docs/
│   ├── product-requirements.md, ui-specification.md, data-model.md, decisions.md   (locked, unchanged)
│   ├── technical-design.md    this file
│   ├── audit.md               the R1–R18 verdict table, one row per registration (MR-15, §17)
│   └── release-body-0.1.0.md  release notes written for the installer (R17)
├── scripts/
│   ├── manifest-ceilings.py   refuses a why over 200 or a sends over 300 characters (§15.2)
│   └── refresh-states.sh      captures the device-state vocabulary into internal/guard/device-states.json
├── internal/
│   ├── fleet/                 the host's device surface, the visibility answer, the operate answers
│   ├── store/                 the data directory: layout, atomic writes, schema versions, temp sweep
│   ├── index/                 the records, the name parser, the history join, the snapshot
│   ├── search/                matcher, filters, sort, paging
│   ├── walk/                  the listing scheduler
│   ├── enrich/                the enrichment queue, budgets and counters
│   ├── prusalink/             Digest client, URL validation, head read, full read, picture
│   ├── gcode/                 the ASCII and .bgcode metadata readers
│   └── guard/                 the captured state vocabulary and the print-start gate
└── ui/
    ├── package.json, pnpm-lock.yaml, tsconfig.json, vite.config.ts
    └── src/
        ├── index.ts           defineModule + register.page
        ├── host.ts, api.ts, router.ts, format.ts, styles.css
        ├── shell.svelte       the page frame and the two hash routes
        ├── explorer.svelte    the two panes
        ├── printers.svelte    band A: the list, the enabled switch, the index line
        ├── live.svelte        bands B and C, five states
        ├── results.svelte     the eight columns, sort controls, the grid states
        ├── filters.svelte     band 3
        ├── paging.svelte      band 6
        ├── details.svelte     the details page
        ├── slicer.svelte      the configuration, four states, every group collapsed
        ├── history.svelte     §4.6
        ├── confirm.svelte     §4.7 and §4.8
        └── locales/en.json    flat, string values only
```

`ui/dist/` is not committed; the release build makes it, and CI proves it was made (§15.2). `.core` is a
relative symlink to a Prusa Connect checkout for local builds and is git-ignored, exactly as
`wled-printer-status` does it.

**What exists today:** the four locked product documents and this design. Everything else in that tree is
created by the build, and `docs/audit.md` and `docs/release-body-0.1.0.md` are written at submission time
from the tree as it will be tagged, not from this document.

---

## 3. `module.yaml`, exactly

### 3.1 The file

```yaml
# The manifest for prusa-connect-printer-explorer: the Go process in main.go and the
# browser bundle under ui/. The process indexes each printer's own USB storage and
# serves the explorer; the bundle is the page, and the module serves without it.

name: prusa-connect-printer-explorer
kind: sink
version: 0.1.0
license: MIT
title: Printer file explorer
summary: Searches the files on your printers' USB sticks, showing name, material, print history and slicer settings, and starts a print — which needs an operator grant an administrator writes on that printer.
codeowner: nothingmn
issue_tracker: https://github.com/nothingmn/prusa-connect-printer-explorer/issues
lifecycle: experimental
contract_major: 1
openapi: openapi.json
platforms:
  - linux_amd64
  - linux_arm64
  - darwin_arm64
  - windows_amd64

options:
  - key: printer
    type: string
    required: false
    default: ""
    summary: The one printer to index, by device id, or empty to index every printer the operator can see and has switched on. A printer this setting excludes cannot be switched on in the page.
  - key: prusalink_url
    type: url
    required: false
    default: ""
    summary: The PrusaLink address of one of your printers — plain http on port 80, such as http://10.0.0.114, and it must be the address Connect reports for that printer. That is where slicer metadata and the preview picture are read from. Empty, and the module indexes names, dates and print history alone.
  - key: prusalink_user
    type: string
    required: false
    default: ""
    summary: The username PrusaLink answers digest authentication for, such as maker. It is needed with the address and the password; with any of the three missing, no file is read.
  - key: prusalink_password
    type: secret
    required: false
    default: ""
    summary: That username's PrusaLink password. It is never written to the module's own store, never logged and never shown on a page.
  - key: enrich_from_prusalink
    type: bool
    required: false
    default: true
    summary: Reads the start of each .bgcode file for the settings it carries — about 64 KiB a file, four minutes for a thousand files. It stops while the printer is printing, and it is the switch for the head read alone.
  - key: enrich_gcode_full_read
    type: bool
    required: false
    default: false
    summary: Downloads each plain .gcode file once to read the settings at its end, because PrusaLink cannot read part of a file. On the measured tree that is 571 files, 10 GiB, about 23 hours of the printer's time. Off by default.
  - key: enrich_gcode_daily_mb
    type: int
    required: false
    default: 500
    summary: How many megabytes of .gcode the full read may download per printer per day, from 1 to 10240. It is split across one printer's files per day, and a file bigger than a whole day's budget is skipped.

permissions:
  - observe
  - operate

checks:
  - operate_resource

needs:
  data: true
  memory_mib: 64

egress:
  - option: prusalink_url
    ports: [80]
    from: process
    why: Reads slicer metadata from files on the printer's own USB stick, at the PrusaLink address you type. It writes nothing to the printer and keeps no copy of a file.
    sends: The username and password, in an Authorization header, and the path of each file read. The printer sends back the first 64 KiB of a .bgcode even with the deep read off, all of a .gcode when it is on, or a preview picture; the copy is deleted at once. Nothing else crosses.

ui:
  entry: ui/index.js
  library: ">=0.1.0 <1.0.0"
  contributes:
    pages:
      - path: files
        title: Printer files
```

There is **no `events:` block**, and its absence is the declaration — PMC-01 in `docs/decisions.md`. The
SDK's own field is "the endpoints the module publishes on": this module publishes none. It *subscribes* to
`device.files.changed`, `device.storages.changed`, `device.job.started` and `device.job.settled` through
`bus.subscribe`, which is a read under `observe` and needs no manifest line. FR-64 and MR-17 name
the four types and say the key is absent; the manifest does not carry it, because a line here would be a
false statement at install in the one place an operator reads before granting.

### 3.2 Every key, and the code that needs it (MR-17, R16)

| Key | Value | Call site |
| --- | --- | --- |
| `name` | `prusa-connect-printer-explorer` | `main.go` `name` const; the host holds the two equal |
| `kind` | `sink` | the resource kind every `access.Check` object names |
| `version` | `0.1.0` | `extension.Version("0.1.0")` in `main.go`, CHANGELOG's newest heading, the tag's tail (§15.3) |
| `license` | `MIT` | `LICENSE` beside it |
| `title`, `summary`, `codeowner`, `issue_tracker`, `lifecycle` | catalogue text | `main.go` `repository` const is the issue tracker without `/issues` |
| `contract_major` | `1` | `wire.ProtocolMajor` in the handshake |
| `openapi` | `openapi.json` | the fragment's path set equals §9.1's ten registrations |
| `platforms` | four pairs | `.github/workflows/ci.yml` builds one binary per pair read out of this file |
| `printer` | string, default empty | `index.Set` (which printers are eligible) and `printers.go` (a printer this setting excludes cannot be switched on) |
| `prusalink_url`, `prusalink_user`, `prusalink_password` | url, string, secret | `prusalink.New` (§11.2); the secret is read into memory and never written |
| `enrich_from_prusalink` | bool, default true | `enrich.Policy.headRead` (§11.4); FR-75, and the only way to stop head reads without blanking the address |
| `enrich_gcode_full_read` | bool, default false | `enrich.Policy.fullRead` (§11.5) |
| `enrich_gcode_daily_mb` | int, default 500 | `enrich.Budget` (§11.5), per printer per day |
| `permissions: observe` | reads | `device.list`, `device.get`, `device.jobs`, `device.job_history`, `device.files` at a storage root, `bus.subscribe` |
| `permissions: operate` | acts | `device.files` at a real folder path (the walk), `device.print` (the print route) |
| `checks: operate_resource` | a question about a person | `access.go` `mayOperate` for the caller, and the same action asked with no subject for the module's own grant |
| `needs.data` | `true` | `store.Open` (§5.1): the index documents, the enabled set, the two name lists, the raw documents, the temporary file |
| `needs.memory_mib` | `64` | NFR-1; measured ceiling 48 MiB across every enabled printer |
| `egress[0]` | the `prusalink_url` option, port 80, from the process | `prusalink` is the only package that opens a socket; `TestEveryDialIsDeclared` walks the tree |
| `ui.entry` | `ui/index.js` | `ui/vite.config.ts` writes `dist/ui/index.js`; CI asserts the file exists |
| `ui.library` | `>=0.1.0 <1.0.0` | `ui/package.json` pins `@prusa/connect-ui` 0.1.x |
| `ui.contributes.pages[0]` | `path: files`, `title: Printer files` | `ui/src/index.ts` `host.register.page('files', Shell)` — the same string |

### 3.3 The two egress ceilings, measured

| Field | Text | Length | Ceiling |
| --- | --- | --- | --- |
| `why` | Reads slicer metadata from files on the printer's own USB stick, at the PrusaLink address you type. It writes nothing to the printer and keeps no copy of a file. | **161** | 200 |
| `sends` | The username and password, in an Authorization header, and the path of each file read. The printer sends back the first 64 KiB of a .bgcode even with the deep read off, all of a .gcode when it is on, or a preview picture; the copy is deleted at once. Nothing else crosses. | **272** | 300 |

Both are counted in characters, not bytes, and both are re-measured by `scripts/manifest-ceilings.py`
inside the release build, because the host enforces them at `module add` — after every gate has passed —
and a breach there costs a rebuild and a redeploy, not a correction (§15.2). The `sends` sentence names
the credential, the header it travels in, the requested path, the head read with the deep read off, the
whole-file read when it is on, the preview picture, and the deletion of the copy: the five things
REV-29 and MR-6 require and the one this design added when the preview's source moved to PrusaLink.

---

## 4. The process

### 4.1 Start-up order

1. Write the handshake line, build the session, fill the method set (`wirerpc.RoleChild`, the
   `routesapi.MethodServe` handler, `wirerpc.MethodInfo`, `wirerpc.MethodConfigure`).
2. `MethodConfigure` arrives once: decode the config into `settings`, apply every default, and validate
   `prusalink_url` (§11.2). A bad address does not fail the call — it sets `enrich.offReason` and the
   module serves. `Grants.Data` gives the absolute data directory.
3. `store.Open(dataDir)`: create `printers/`, `meta/` per printer and `tmp/`; sweep any leftover
   temporary download (NFR-14); load `enabled.json`, `materials.json`, `printer-models.json` and every
   `printers/<id>/index.json`, refusing a document whose `schema_version` is newer than this build names
   it (and refusing that one document only — FR-109).
4. Publish each loaded document as that printer's first snapshot, so a request answered one millisecond
   after start is answered from disk and never from an empty index (FR-6, FR-77).
5. Start the four loops, in this order: the event subscriber, the scheduler, the enrichment worker, the
   daily-sweep timers. Nothing in a handler starts a loop or waits on one (FR-60, NFR-2).
6. Log one transition line: printers loaded, files, folders, enrichment on or the reason it is off.

Nothing exits. A bad address, a failed login, an unknown device id and a missing grant are all states
(FR-94, FR-21).

### 4.2 The data directory

`Grants.Data` is the root. Inside it:

```
enabled.json                        {"schema_version":1,"enabled":{"<device id>":true|false}}
materials.json                      {"schema_version":1,"items":["PLA","PETG","ASA","ABS","TPU","PC","PVB","HIPS","PVA","FLEX","PLA+"]}
printer-models.json                 {"schema_version":1,"items":["MK3","MK3S","MK3.9","MK3.5","MK4","MK4S","MINI","COREONE","XL"]}
printers/<device id>/index.json     the index document, §6.2
printers/<device id>/doc.json       the walk state and the last completed sweep (separate so a folder's
                                    publish rewrites the index and not the scheduler's own record)
printers/<device id>/meta/<version key>.json    one raw metadata document per read file version, §12.5
tmp/                                one file at a time, named download-<random>.part
```

Every write is `tmp → fsync → rename at 0600`, whole document, never a patch. The version key is the
SHA-256 of `path + "\x00" + size + "\x00" + modified` in lower-case hex, first 32 characters, so a document
name is stable, path-safe and version-exact (§14).

---

## 5. Packages and the structures in them

Ten Go packages: the root `main` and nine under `internal/`. Dependencies point one way —
`main → walk, enrich, index, search, fleet, store, guard` ; `walk → index, fleet, store, guard?` no;
`walk → index, fleet, store` ; `enrich → index, store, prusalink, gcode` ; `prusalink → gcode` ;
`index → store` ; `search → index`. Nothing under `internal/` imports `main`, and no package imports a
handler.

| # | Package | Responsibility | Not its job |
| --- | --- | --- | --- |
| 1 | `main` | handshake, method set, settings, the ten routes, the caller-check helper, the answer shapes, fault mapping | walking, parsing, indexing |
| 2 | `internal/fleet` | the host's device surface as this module uses it: list as a person, get one, files, jobs, job history, print; the visibility answer; the caller's operate answer; the module's own grant answer; a 60 s cache for each | deciding what a printer contains |
| 3 | `internal/store` | the data directory: paths, atomic writes, schema versions, the enabled set, the two name lists, raw documents, the temp sweep, pruning | the meaning of a record |
| 4 | `internal/index` | `FileRecord`, `HistoryRecord`, `FolderRecord`, `Document`, `Snapshot`; the name parser; the history dedupe and join; the aggregates; the atomic publish | any I/O except through `store` |
| 5 | `internal/search` | the haystack, plain-term AND, the word-anchored glob with its two fast paths, the five filters, the six sort keys, paging and clamping | knowing where a record came from |
| 6 | `internal/walk` | the scheduler: round-robin, one request in flight module-wide, 1 s spacing, `reading` retry, per-printer backoff, print-aware pause, the daily sweep, the dirty-folder set, the event handlers | serving a request |
| 7 | `internal/enrich` | the queue, the order, the per-printer daily budget, the per-file ceiling rule, the pause rule, the counters, the off reason | opening a socket |
| 8 | `internal/prusalink` | URL validation, the Digest HTTP client with every redirect refused, the head read, the full read with the tail window and SHA-256, the preview picture | what a key means |
| 9 | `internal/gcode` | the ASCII comment scanner, the INI and 3.0 JSON config blocks, the thumbnail blocks, the duration parser, the `.bgcode` block walker, zlib, CRC-32 | deciding when to read a file |
| 10 | `internal/guard` | the captured `device-states` vocabulary and one question: does this printer, in this state, accept `core.command.start_print` | sending anything |

### 5.1 `internal/store`

```go
// Open finds or creates the directory a manifest's needs.data grant names.
func Open(dir string) (*Store, error)

type Store struct {
    dir      string              // Grants.Data
    now      func() time.Time    // a clock a test replaces
}

// Paths, all absolute under dir.
func (s *Store) IndexPath(printerID string) string      // printers/<id>/index.json
func (s *Store) DocPath(printerID, versionKey string) string
func (s *Store) TempPath(name string) string

// Read and write one whole document atomically.
func (s *Store) Read(printerID string) (index.Document, error)   // ErrNewer names both versions
func (s *Store) Write(printerID string, doc index.Document) error
func (s *Store) WriteDoc(printerID string, raw gcode.RawDocument) error
func (s *Store) ReadDoc(printerID, versionKey string) (gcode.RawDocument, bool, error)
func (s *Store) PruneDocs(printerID string, live map[string]bool) (removed int, err error)

// The enabled set and the two name lists.
func (s *Store) Enabled() (map[string]bool, error)
func (s *Store) SetEnabled(printerID string, on bool) error   // atomic; survives a restart
func (s *Store) Materials() ([]string, error)
func (s *Store) PrinterModels() ([]string, error)

// Housekeeping at start and after every pass.
func (s *Store) SweepTemp() (int, error)
```

`ErrNewer{found, this int}` is the refusal NFR-9 and FR-109 require: one printer's document from a newer
release is refused by name, the other printers load, and the refused printer's row says so.

### 5.2 `internal/index`

```go
// Document is one printer's index, exactly data-model §11's table.
type Document struct {
    SchemaVersion    int                        `json:"schema_version"`
    Printer          PrinterRef                 `json:"printer"`
    Walk             WalkState                  `json:"walk_state"`
    BuiltAt          time.Time                  `json:"built_at"`
    CompletedAt      time.Time                  `json:"completed_at"`
    Folders          map[string]FolderRecord    `json:"folders"`         // by path
    Files            map[string]FileRecord      `json:"files"`           // by path, §5.3
    History          []HistoryRecord            `json:"history"`         // deduped, newest first
    HistoryUnmatched int                        `json:"history_unmatched"`
    Enrich           EnrichState                `json:"enrich_queue"`
    Storage          string                     `json:"storage_state"`   // mounted | absent
    Connection       string                     `json:"connection_state"` // connected | not answering
}

type PrinterRef struct{ ID, Name string }                  // json: id, name
type WalkState struct {
    State    string    `json:"state"`        // idle | walking | backoff
    Attempts int       `json:"attempts"`
    Last     time.Time `json:"last_attempt"`
    Reason   string    `json:"reason,omitempty"` // grant-missing, not-answering, storage-absent
}
type FolderRecord struct {                                  // data-model §10
    Path       string    `json:"path"`
    ReadAt     time.Time `json:"read_at"`
    Entries    int       `json:"entries_seen"`
    Complete   bool      `json:"complete"`         // the current attempt, never the stored rows
    Attempts   int       `json:"attempts_this_pass"`
    Deferred   bool      `json:"deferred,omitempty"` // still reading after three attempts
}
type EnrichState struct {
    Queue      []EnrichItem `json:"queue"`
    SpentToday map[string]int64 `json:"spent_today"` // day key "2006-01-02" → bytes, per printer document
    Off        string       `json:"off_reason,omitempty"`
}
// What an index document persists of enrichment is the queue and the day's spend.
// The request and byte counters /status reports are cumulative since the module
// started (FR-96) and therefore live in memory (internal/enrich, §11.6); a restart
// starts them at zero while the day's spend and the completed versions survive.
type EnrichItem struct {
    Path       string `json:"path"`
    VersionKey string `json:"version_key"`
    SizeBytes  int64  `json:"size_bytes"`
    Kind       string `json:"kind"`      // head | full
    Attempts   int    `json:"attempts"`
    LastError  string `json:"last_error,omitempty"`
}
```

`FileRecord` is data-model §2 field for field, with two storage-only additions that no screen reads:
`VersionKey` (the raw-document name) and `Source` (a per-group provenance map, data-model §7.5).

### 5.3 `FileRecord`

```go
type FileRecord struct {
    PrinterID       string    `json:"printer_id"`
    PrinterName     string    `json:"printer_name"`      // refreshed on each completed sweep
    Path            string    `json:"path"`              // no leading slash: usb/rich/fence/FENCEP~1.GCO
    Folder          string    `json:"folder"`            // usb/rich/fence; "usb" at the mount root
    ShortName       string    `json:"short_name"`        // listing name, 8.3
    DisplayName     string    `json:"display_name"`
    SizeBytes       int64     `json:"size_bytes"`
    Modified        time.Time `json:"modified"`          // UTC
    ReadOnly        bool      `json:"read_only"`
    Extension       string    `json:"extension"`         // lower-case, from DisplayName only
    Material        *string   `json:"material"`
    NozzleMM        *float64  `json:"nozzle_mm"`
    LayerHeightMM   *float64  `json:"layer_height_mm"`
    PrinterModel    *string   `json:"printer_model"`
    EstimatedSeconds *int64   `json:"estimated_seconds"`
    FilamentG       *float64  `json:"filament_g"`
    ConfigState     string    `json:"config_state"`      // none | head | full | failed
    ConfigKeys      int       `json:"config_keys"`
    ToolChanges     *int      `json:"tool_changes"`
    ToolsUsed       []int     `json:"tools_used"`
    RawDoc          *string   `json:"raw_doc"`
    SHA256          *string   `json:"sha256"`
    HasThumbnail    string    `json:"has_thumbnail"`     // unknown | present | absent
    TimesPrinted    int       `json:"times_printed"`
    LastPrintedAt   *time.Time `json:"last_printed_at"`
    LastOutcome     *string   `json:"last_outcome"`
    LastDurationSeconds *int64 `json:"last_duration_seconds"`
    TotalPrintSeconds   int64  `json:"total_print_seconds"`
    FolderReadAt    time.Time `json:"folder_read_at"`
    Version         string    `json:"version"`           // path + size + modified, joined (§14)
    VersionKey      string    `json:"version_key"`       // internal
    Source          map[string]string `json:"source"`    // group → connect|filename|prusalink-head|prusalink-file|derived
}
```

Every nullable field is a pointer so that "the file did not say" is distinguishable from zero, which
NFR-10 and FR-79 both require.

### 5.4 `Snapshot`, and how a request reads one

```go
// Snapshot is one printer's index as one request sees it: immutable, never edited in place.
type Snapshot struct {
    Printer     PrinterRef
    Walk        WalkState
    BuiltAt     time.Time
    CompletedAt time.Time
    Storage     string
    Connection  string
    Enabled     bool
    Grant       bool            // the module's own operate answer, as last observed
    Files       []FileRecord    // sorted by path at publish
    byPath      map[string]*FileRecord
    History     []HistoryRecord
    Unmatched   int
    Folders     int
    Enrich      EnrichState
}

// Publisher owns the current snapshot per printer.
type Publisher struct{ /* sync/atomic.Pointer[Snapshot] per printer + a map guarded by a mutex */ }

func (p *Publisher) Get(printerID string) (*Snapshot, bool)
func (p *Publisher) Publish(printerID string, s *Snapshot)   // one atomic store
func (p *Publisher) Set(ids []string)                        // printers that are enabled and visible
```

A request takes `Get` once per printer it needs, and uses that pointer to the end of the answer
(FR-97). The walk builds a complete new `Snapshot` and stores it in one step, so no reader sees half a
folder. Paging is clamped against the snapshot the request holds; a page that no longer exists is
clamped, never answered with an error (FR-30, FR-97).

---

## 6. Building an index

### 6.1 What a listing contributes, and what it replaces

`fleet.Files(ctx, printerID, path)` with no principal. The answer's `Items` (folders and files) is folded
to file records; `Entry` at a file path is the re-stat used by §10.5.

- A folder's rows are replaced **wholesale** by one completed read of that folder, and only while the
  printer's storage is mounted (FR-62, FR-93). Nothing is merged on `modified`, and nothing is removed
  because a timestamp looks old.
- A read answered with an empty `Items` while the host is still reading is *not* an empty folder
  (FR-61): the record stays as it was, `Complete` is false, the attempt is counted, and the scheduler
  retries (§8.4).
- A file whose `path + size + modified` changed is a new version: the record keeps its `path`, its raw
  document is dropped and the version is re-queued for enrichment, and the name-derived fields are
  recomputed (data-model §9).
- `folder_read_at` moves only on a completed read.

### 6.2 The name parser (`index.ParseName`)

Applied to `display_name` only, in this order:

```go
// ParseName reads the slicer's convention out of a display name.
//   skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode
func ParseName(displayName string, materials, models []string) NameFields

type NameFields struct {
    Material    *string
    NozzleMM    *float64
    LayerMM     *float64
    Model       *string
    Seconds     *int64
}
```

1. Lower-case extension stripped from the name; the stem is split on `_`.
2. `^[0-9.]+n$` → nozzle in mm (`0.4n`). `^[0-9.]+mm$` → layer height (`0.2mm`). Each is taken from the
   **first** token that matches, and a token that matches both shapes is the nozzle.
3. **Duration:** a token matching `^([0-9]+d)?([0-9]+h)?([0-9]+m)?([0-9]+s)?$` with at least one
   component. **Any** token may be the duration, and when more than one matches, the one nearest the end
   wins and the others stay name text (REV-03; `…_11h41m_bed1.bgcode` is why). Days are part of the
   grammar because 1,207 of 1,248 names on the reference tree carry one and 1,178 did not match the
   hours-only grammar.
4. **Material:** the token immediately after the layer-height token is tried first; if it is not in the
   list, the first token in the list wins. The list is data (`materials.json`), seeded with PLA, PETG,
   ASA, ABS, TPU, PC, PVB, HIPS, PVA, **FLEX** and compound forms such as `PLA+`. FLEX is in the seed
   because 83 files on the reference tree state it and were previously read as an em dash.
5. **Model:** a token in the model list (`printer-models.json`, seeded with MK3, MK3S, MK3.9, MK3.5, MK4,
   MK4S, MINI, COREONE, XL). `MK4IS` is `MK4` plus the input-shaper suffix and maps to `MK4`; `MK3.9` and
   `MK3.5` are their own entries and are never folded into `MK3`.
6. Nothing else is inferred: no size, no history, no guess at a duration. A name with no
   duration-shaped token reads `null`.

`ParseName` is a pure function of (name, two lists) and is tested by a table of 40 names taken from the
recon plus the traps: two duration tokens, `;;;` style empty materials, an 8.3 name pasted as a display
name, a name with a `_` inside the model token, and the three files whose names carry no material.

### 6.3 The history snapshot (`index.JoinHistory`)

```go
// JoinHistory dedupes one printer's job rows and joins them to that printer's files.
func JoinHistory(rows []fleet.JobRow, files map[string]*FileRecord) (joined []HistoryRecord, unmatched int)
```

**Dedupe (data-model §4.1).** Group by `job_id` (the device job number). A group holding a terminal row
(`outcome` in finished/failed/cancelled, or `state` != `PRINTING`) takes that row; a group of only
`PRINTING`/`unknown` rows is kept with `outcome: unknown` and no duration, and never counts. Dedupe never
merges two different ids: two prints of one file are two jobs.

**Duration.** `ended − started`, and **null when `ended` equals `started`** or either is absent
(NFR-10). A zero-length row is the phantom shape the feed repeats.

**Join (data-model §4.2), in this order:**

1. Primary: `casefold(strings.TrimPrefix(dirname(job.printer_path), "/")) == casefold(file.Folder)` **and**
   `casefold(lastSegment(job.printer_path)) == casefold(file.ShortName)`.
2. Fallback: `casefold(job.display_name) == casefold(file.DisplayName)`, and only when exactly one file in
   that printer holds that display name. A display name shared by two files is left unmatched rather
   than assigned to the first.
3. No match: `matched_path: null`, `match_kind: none`, counted in `HistoryUnmatched`. It is a legal
   state, not a failure.

The measured order is 107 rows → 102 distinct ids → 53 files, with the primary rule resolving 104 of 107
and the two exceptions being job paths whose *directory* is itself an 8.3 name (`/usb/ALEXAN~1/67_KIN~1.GCO`).
The join never crosses printers.

**Aggregates (data-model §5), computed once per build:** `times_printed` counts terminal jobs only;
`last_printed_at` and `last_outcome` come from the newest terminal job; `last_duration_seconds` prefers
the newest job that carries one; `total_print_seconds` sums only durations that exist. A job printing now
is not counted and is shown as `printing now` (§9.6).

### 6.4 Publishing a build

`walk` holds a mutable `index.Document` per printer, edits it folder by folder under its own mutex, and
after each completed folder (and after each settle) recomputes the aggregates, builds the `Snapshot`,
and calls `Publisher.Publish`. That is one atomic pointer store per published change: a reader either
sees the folder or does not.

Cost of one build, measured: 1,248 records at about 500 bytes each is under 1 MB of JSON and a few MiB
resident per printer; the 48 MiB ceiling therefore covers about ten printers of the reference size
(NFR-1, FR-112).

---

## 7. Search, filters, sort, paging (`internal/search`)

### 7.1 The index shape and why

```go
// Table is one built searchable set: every visible, enabled file with its haystack.
type Table struct {
    rows     []index.FileRecord
    haystack []string // lower-cased display name, one per row, built once at load
}
```

**The measurement, because it is the whole justification.** At 1,250 records a flat slice plus one
lower-cased haystack per record is **4.0 MiB RSS and 83 µs median per query** (p95 211 µs); at 12,500 —
ten printers — 11.3 MiB and 864 µs; a stripped binary is 1.8 MB with zero third-party modules. Bleve's
in-memory index took **51 MiB at 1,250 records** and was **OOM-killed (exit 137) at 20,000** under a
64 MiB cgroup, and `GOMEMLIMIT` did not save it: it is a GC pacing target, not a cap. Bluge cost 50 MiB
at 20,000 with a 64.6 MiB high-water mark. Both rewrite a wildcard into a regexp over the term
dictionary, so `*foo` costs a full dictionary walk. `path.Match` is 6–7× slower than a 30-line matcher.
Against NFR-3 (50 ms) the slice is three orders of magnitude inside its budget at the reference size.

### 7.2 The matcher

```go
// Match answers whether one haystack satisfies one query.
// A query is split on spaces; every term must match (AND). A term with no '*'
// or '?' is a substring; a term with either is a word-anchored glob.
func Match(haystack, query string) bool

// globTerm matches one term against one haystack, word-anchored.
func globTerm(term, hay string) bool
```

Rules, exactly as FR-11 and REV-44 fix them:

- Case-insensitive throughout: both the haystack and every term are lower-cased once.
- `*` matches any run of characters and `?` exactly one, **within a word**: a glob never crosses a
  word boundary, so `fence*` does not match `rich/fence-post` by starting mid-word. Plain terms use
  `strings.Contains` and are not word-anchored — a substring is a substring.
- Two literal fast paths, provably equivalent and worth 2.3×: a term of the form `abc*` is
  `strings.HasPrefix(hay,"abc") || strings.Contains(hay," abc")`; `*abc` is
  `strings.HasSuffix(hay,"abc") || strings.Contains(hay,"abc ")`. Everything else (`mid*term`, `?`) uses
  the backtracking matcher.
- **A malformed pattern never errors and never silently matches nothing:** `[`, `]` and `\` are literal
  characters, an unclosed `[` is a literal `[`, and a term that is only `*` matches every row exactly as
  an empty query does.
- Only the display name is searched (OQ-1); `?`/`*` in the *query box* are the only wildcards.

### 7.3 Filters, sort, paging

```go
type Filter struct {
    Materials []string // case-folded; "none" is the not-in-file-name bucket
    Modified  string   // "", 7d, 30d, 12m, older
    Last      string   // "", never, printed, 7d, 30d, 12m
    Duration  string   // "", none, lt30, 30to120, 120to360, gt360
    Count     string   // "", never, once, 2plus
    Printers  []string // printer_filter; empty is every visible printer
    Query     string
}

func Apply(t *Table, f Filter) []int          // indices, filtered set only
func Sort(rows []index.FileRecord, key, dir string)  // one key, stable, no-value last both ways
func Page(n, page, size int) (lo, hi int)     // clamp to 1..last; size is 25, never configurable
```

- Durations bucket on **exactly** the value the duration cell shows: `estimated_seconds`, falling back to
  `last_duration_seconds`; a row whose cell is an em dash is the `none` bucket (REV-38).
- A no-value row sorts **last in both directions**, so an empty material is never at the top of a
  descending sort.
- `Page` clamps: `page` missing, `0`, `-1` or `abc` opens page 1, `999999` opens the last page, and a
  snapshot that shrank after the request is clamped rather than answered with an error (FR-30, FR-97).
- The total the count line shows is the filtered total over the caller's visible, enabled set — never the
  page, never the module's whole index (FR-21, FR-69, R10).

---

## 8. The listing client and the scheduler (`internal/walk`)

### 8.1 One goroutine, one request in flight

```go
type Scheduler struct {
    fleet   *fleet.Client
    pub     *index.Publisher
    store   *store.Store
    printers map[string]*printerWork   // per enabled printer
    work     chan job                  // unbuffered: one job at a time, module-wide
    lastReq  time.Time                 // the module-wide spacing clock
    inflight int32                     // asserted to be 0 or 1 by a test hook
}

type printerWork struct {
    id        strings.DeviceID
    queue     []string      // folder paths still to read in this pass
    seen      map[string]bool
    dirty     map[string]bool // folders a file event named while a print ran
    backoff   backoffState
    nextSweep time.Time
    printing  bool          // from device.job.started / settled and device.get
    storage   string        // mounted | absent
    grant     bool          // the module's own operate answer, as last observed
}
```

Rules, and each is one test:

- **Round-robin.** The loop takes the next printer with work and one folder from it, then moves on. One
  printer's slow walk delays only its own records (FR-110).
- **One listing request in flight for the whole module** (FR-110, AC-24). The `work` channel is
  unbuffered and the loop is single-threaded; a test hook asserts `inflight ∈ {0,1}` at every sample.
- **1 s minimum spacing, measured module-wide** from the *start* of the previous request, not per printer
  (FR-63, AC-24). The measured medians are 0.38 s per request (0.62 s on a cold folder), so at 1 s the
  printer paces the walk and 476 requests take about 15 minutes.
- **`refresh=true` is never sent**: the wired call has no such parameter (§1.3-3).
- **Print-aware pause.** A printer whose job is running is skipped for folder reads; the others continue
  (FR-63, FR-110). The pause is not a lock: the printer stays in the rotation and is asked again on the
  next turn, so a print that ends mid-pass resumes within one turn.
- **A storage that is away** is skipped the same way and its state is `storage_state: absent` (FR-93).

### 8.2 What a pass is

A pass for one printer is: read the storage root (`path=""`, which answers the storages and takes
`observe` alone), then a depth-first walk of every folder under the configured mount, each folder one
request. 341 folders including the root on the reference tree, four levels deep.

The **first** pass for a printer starts when it becomes enabled and has no usable document, or when its
document is empty; a pass never runs inside a request handler (FR-60).

### 8.3 Per-printer backoff

Consecutive failures back off `5s, 15s, 60s, 300s`, capped at 300 s, reset by any completed folder read.
`walk_state` is `backoff` with `attempts` and `last_attempt`, and the printer's row says *the printer is
not answering* (ui §3.2). A refusal with the host's access code is not a backoff but the **grant-missing**
state (`reason: grant-missing`), which no amount of retrying clears and which the page turns into the
paste-ready request (FR-74).

### 8.4 The reading flag

`device.files` at a cold folder answers an empty item list while the host reads it; the module cannot
see a `reading` field (the wired `Listing` carries `Items`, `Total`, `Limit`, `Offset` and `Entry` only),
so the detector is the answer's **shape**: an empty `Items` with `Total == 0` for a folder that has never
answered, or for one the host has told us it is re-reading (a `device.files.changed` naming the folder).

- Retry that folder after **2 s**, at most **3 attempts in one pass** (FR-61, REV-10).
- A folder still unanswered after three attempts is marked `deferred`, keeps its previous rows, is never
  recorded as empty, and is queued for the next pass; **the pass still finishes** (AC-8).
- The measured hit rate is why this matters: 135 of 476 responses came back that way, 75 cleared on one
  re-read, 3 on a third, and 18 were still reading after three attempts and answered on a later pass.

### 8.5 The daily sweep

Each enabled printer carries its own `nextSweep` (24 h after its last completed pass, ±10 min of jitter
so ten printers do not align). The sweep is the backstop for changes made while nothing was watching
(FR-64). It is a full pass: same spacing, same retry, same pause rules.

### 8.6 Events

One subscription on the module's own principal, types narrowed to the four:

```go
busapi.SubscribeParams{
    Types: []string{
        event.TypeDeviceFilesChanged, event.TypeDeviceStoragesChanged,
        event.TypeDeviceJobStarted,   event.TypeDeviceJobSettled,
    },
    Resume: cursor,           // persisted in the printer's doc so a restart resumes, not replays
}
```

| Event | What the scheduler does |
| --- | --- |
| `device.files.changed` (device, folder) | Re-list that folder now. If a print is running on that printer, add it to `dirty` instead and read it after the settle (FR-64, REV-18). |
| `device.storages.changed` | Set `storage_state` and publish at once: `absent` freezes removals and the screen says the stick is out (FR-93, AC-18). A `present` re-queues the pass. |
| `device.job.started` | Mark the printer printing, stop its folder reads, and refresh its history snapshot. |
| `device.job.settled` | Clear the print flag, refresh the history snapshot (that is what moves `Last printed` and `Count`), then drain `dirty` for that printer. |

A subscription callback must never block: it writes to a small per-printer mailbox and returns, because
a slow callback stalls the host's event stream. The cursor is persisted after each window, so a restart
resumes rather than replaying a day.

### 8.7 A full pass, end to end

1. `device.get` as the caller at the moment the page asks (not the walk) supplies name, model, firmware,
   `connected` and the state word; the walk only needs the id.
2. Root read, then the walk, one folder per turn, with the retry and spacing rules.
3. Each completed folder replaces that folder's rows, recomputes the aggregates for the printer and
   publishes a new snapshot.
4. At the end: `complete` timestamps, the history refresh, `PruneDocs`, and a transition log line
   (`index completed printer=<id> files=1248 folders=341 requests=476 deferred=0`).

---

## 9. The routes

### 9.1 The inventory — nine paths, ten registrations

Registered on `http.ServeMux` with method patterns (Go 1.22+), relative to the mount, in `routes.go`.
`access.go`'s `mutating(mux, pattern, action, h)` registers every non-GET pattern, so a grep for literal
patterns alone does not miss one (R1, R7).

| # | Method | Path | Purpose | Caller check | Answer |
| --- | --- | --- | --- | --- | --- |
| 1 | GET | `/printers` | the caller's printer list, each with its enabled flag, state word, connection and index line | none beyond the host's view check; reads as the caller | `PrinterList` |
| 2 | POST | `/printers` | switch one printer's enabled flag | `mutating(..., operate_resource, ...)` | `PrinterList` (a read, R11) |
| 3 | GET | `/files` | the grid: query, filters, printer filter, sort, page | none; reads as the caller | `FilesAnswer` |
| 4 | GET | `/file` | one file, its groups, its slicer configuration and its history — index only, no device read | none; resolves the printer as the caller | `FileAnswer` |
| 5 | GET | `/live` | the left pane: one printer's record and, while it prints, its running job and that file | none; resolves as the caller | `LiveAnswer` |
| 6 | GET | `/printer-state` | the details page's live state line, one device read | none; resolves as the caller | `StateAnswer` |
| 7 | GET | `/thumbnail` | the preview picture, relayed | none beyond the caller's view of that printer | PNG bytes, or a fault |
| 8 | POST | `/print` | start one print, behind a confirmation | `mutating(..., operate_resource, ...)` | `PrintAnswer` (a read, R11) |
| 9 | POST | `/reindex` | the operator's rebuild trigger | `mutating(..., operate_resource, ...)` | `ReindexAnswer` (a read, R11) |
| 10 | GET | `/status` | counters, per printer and module-wide | none beyond the caller's view of those printers | `StatusAnswer` |

`openapi.json` is not a registration: the host serves the fragment at `<mount>/openapi.json` (MR-13).
The path set in the fragment is exactly the nine above, `jq '.paths|length'` is 9, and the operation count
is 10. Both numbers go into `docs/audit.md` with the commands that produced them.

No catch-all is registered. `/` answers the ten-path table's absence with the host's own 404, and the
bundle's two screens are hash routes inside the page (§13.2).

### 9.2 The caller-check helper, and the three caches (`access.go`)

```go
// mayOperate answers whether the caller of r may act on this printer now.
// It writes the refusal itself and returns false when it may not.
func mayOperate(w http.ResponseWriter, r *http.Request, printerID string) bool

// moduleOperates answers whether this module itself holds operate on this printer.
func moduleOperates(ctx context.Context, printerID string) (bool, error)

// visible returns the printers the caller may see, as the caller.
func visible(ctx context.Context, r *http.Request) ([]fleet.Printer, error)

// mutating wraps a non-GET handler in one caller check and one declared action.
func mutating(mux *http.ServeMux, pattern, action string, h handlerFunc)
```

- The question is `access.Check{Subject: routesapi.PrincipalOf(r), Action: "operate_resource",
  ObjectType: "device", ObjectID: printerID}`. `operate_resource` is declared under `checks:`; the host
  refuses a question about an action the instance did not declare, and this module treats that refusal
  as a refusal of the request (MR-9).
- The module's own grant is the same call with an empty `Subject`, which the contract defines as *the
  instance itself*, and it needs `operate` under `permissions:` (it has it).
- **Three caches, each per principal for 60 s** (FR-95, REV-24): the visibility answer, the caller's
  operate answer per printer, the module's own grant answer per printer. A page view asks at most one of
  each. Nothing is cached across principals. A **denial invalidates** that entry rather than caching it
  as an allow, and a failed question is never cached at all — it is a refusal of the request.
- **Fail closed** (FR-70, R12): no principal → `NO_PRINCIPAL`; a host that cannot answer → the affected
  route refuses with `FLEET_UNAVAILABLE` (list) or `ACCESS_UNKNOWN` (check) rather than answering an
  empty or full list. The 60 s cache is a cache, never a fallback: an error never returns a stale fleet.
- **A target that is invisible answers exactly as one that does not exist**: `PRINTER_NOT_FOUND`, 404,
  the same body, from the same function, whether the printer exists and is hidden or does not exist
  (FR-68, R9). One helper, `resolvePrinter(ctx, r, idOrPath)`, takes the principal as a parameter; there
  is no resolver without one.

### 9.3 `GET /printers`

Query: none. Answer:

```json
{
  "printers": [
    {
      "id": "07e893bb-…", "name": "Hermes MK4", "model": "MK4", "firmware": "8.0.3+17111",
      "state": "FINISHED", "connected": true,
      "enabled": true,
      "not_enabled_reason": null,
      "index": {"state": "idle", "files": 1248, "folders": 341,
                "completed_at": "2026-12-26T13:26:00Z", "deferred_folders": 0,
                "building": false},
      "storage": "mounted",
      "grant": {"held": true},
      "can_toggle": true
    }
  ],
  "count": 1,
  "enabled_count": 1
}
```

Ordered by name, case-insensitively. `not_enabled_reason` is one of `operator` / `setting` and is present
only when `enabled` is false. `can_toggle` is the caller's own operate answer for that printer; a viewer
gets `false` and the switch is drawn disabled with its reason. A caller who can see no printer gets
`{"printers": [], "count": 0}` and the page draws *no printer available* — empty is an answer, not an
error (FR-104, and the review gate's "empty is an answer").

### 9.4 `POST /printers` — the enabled toggle

Body `{"id": "<device id>", "enabled": true|false}`. Behaviour:

1. `mutating(..., operate_resource, ...)` — the same check a print start makes (FR-108).
2. Resolve as the caller; invisible is 404 like nonexistent.
3. Refuse `enabled: true` for a printer the `printer` setting excludes (`SETTING_EXCLUDES_PRINTER`, 409)
   — its row says so.
4. `store.SetEnabled` writes **first**, then the scheduler starts or stops that printer, so a store that
   cannot be written refuses and nothing changes (the configuration-store rule).
5. Answer is `PrinterList` — the caller's own list, filtered, so a mutation's body is a read (R11).

Switching a printer on starts only that printer's first pass; switching it off removes its rows from
every grid, count and filter at once, because `search.Table` is built from the enabled and visible set.

### 9.5 `GET /files`

Query: `q`, `material` (comma list or `none`), `modified`, `last`, `duration`, `count`,
`printer_filter`, `sort`, `dir`, `page`. Unknown values are ignored rather than refused, and each falls
back to its default (`Any`), because a hand-edited URL must not break the screen (ui §3.11).

```json
{
  "files": [
    {
      "path": "usb/rich/skull/skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode",
      "folder": "/rich/skull",
      "display_name": "skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode",
      "printer_id": "07e893bb-…", "printer_name": "Hermes MK4",
      "material": "PLA",
      "modified": "2025-10-24T00:30:04Z",
      "last_printed_at": "2026-11-02T19:41:00Z",
      "duration_seconds": 31440,
      "duration_source": "estimate",
      "times_printed": 4,
      "printing_now": false,
      "extension": "gcode",
      "thumbnail": "usb/rich/skull/skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode",
      "printable": {"allowed": true, "reason": null}
    }
  ],
  "page": 1, "pages": 50, "page_size": 25,
  "total": 1248, "matched": 37,
  "index": {
    "files": 1248, "printers": 1, "building": false,
    "completed_at": "2026-12-26T13:26:00Z",
    "unmatched_history": 0,
    "storage": "mounted", "connection": "connected"
  },
  "materials": ["ABS", "ASA", "FLEX", "PETG", "PLA", "TPU"],
  "printers": [{"id": "07e893bb-…", "name": "Hermes MK4", "files": 1248}]
}
```

- `folder` is **rendered** for display (`/` at the mount root, `/rich/skull` otherwise); `path` is
  verbatim and is what `/file` and `/print` take (REV-02).
- `duration_seconds` is the value the cell shows and the value the filter buckets on; `duration_source` is
  `estimate`, `printed` or null so the cell can append the word *printed*.
- `printable` is the caller's own answer for that row's printer, from the 60 s cache; the five reasons are
  FR-44's, and the UI draws the action disabled with the reason beside it.
- `printers` and `materials` are computed over the caller's visible **and enabled** set, and the count is
  the filtered total of that set (R10): a viewer cannot learn from an arithmetic difference that a third
  printer exists.

### 9.6 `GET /file`

Query: `path`. Index only — no device read, no live state (FR-8, FR-92, REV-15). Answer:

```json
{
  "file": { … every FileRecord field, with folder rendered and printer_name … },
  "slicer": {
    "state": "full", "keys": 312, "read_at": "2026-11-02T19:40:00Z", "source": "prusalink-file",
    "complete": true,
    "sections": {
      "filament": {"filament_type": "PLA", "filament used [g]": "3.12"},
      "layers":   {"layer_height": "0.2", "perimeters": "2"},
      "supports": {"support_material": "0", "support_material_type": "grid"},
      "adhesion": {"brim_width": "0"},
      "surface":  {"fuzzy_skin": "none"},
      "speed":    {"max_volumetric_speed": "15"},
      "temperatures": {"temperature": "215"},
      "multi":    {"tool_changes": "3", "tools_used": "0,1,2"}
    },
    "everything_else": {"gcode_flavor": "reprap"},
    "duplicates": {"layer_height": 3}
  },
  "history": [ {"job_id": "2159", "started": "…", "ended": "…", "duration_seconds": 10645,
                "outcome": "finished", "state": "FINISHED"} ],
  "groups_note": {"sha256": "not computed: the file has not been read to the end"},
  "printable": {
    "allowed": true, "reason": null,
    "confirmation": {"nonce": "…", "expires_at": "2026-12-26T14:05:00Z"}
  }
}
```

- The raw document is loaded **on demand** from `store.ReadDoc` for this one file version and is never
  held resident (FR-84). A missing document with `config_state: head` is reported as `head` with its
  key count, because the record already knows it.
- Section placement is by key name, case-insensitively, and by name only; a key the module does not know
  lands in `everything_else` rather than being guessed into the wrong section (ui §4.5).
- `confirmation.nonce` is issued on every read of a file the caller may print (§10.2) and is the only
  thing about printing that this route carries.
- Unknown path, invisible printer, path that exists on no visible printer: `FILE_NOT_FOUND`, 404, one
  body (`NO_FILE` and `INVISIBLE` are the same answer).

### 9.7 `GET /live`

Query: `printer` (device id). Answer:

```json
{
  "printer": {"id": "…", "name": "Hermes MK4", "model": "MK4", "firmware": "8.0.3+17111",
              "state": "PRINTING", "connected": true, "storage": "mounted",
              "index": {"state": "idle", "files": 1248, "completed_at": "…"},
              "grant": {"held": true}},
  "job": {"id": "8891", "state": "PRINTING", "progress": 42, "time_remaining_seconds": 11520,
          "started": "2026-12-26T16:40:00Z",
          "path": "usb/rich/skull/…", "display_name": "skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode"},
  "file": { … the same shape as /file's `file`, `slicer`, `history` … },
  "file_present": true
}
```

- One `device.get` and one `device.jobs` as the caller, then the index. No folder read, no enrichment
  (FR-105).
- `job` is null when the host reports no running job, and `file` is null with it — the pane draws its
  not-printing state and no file group at all (FR-103).
- `file_present: false` when the running job's path is not in the snapshot: the pane names the job's own
  file and says it is no longer on the stick (FR-102).
- A printer the caller cannot see is `PRINTER_NOT_FOUND`, identical to a printer that does not exist
  (FR-107).
- Cost: two host calls per 2.5 s refresh per selected printer, both cached-answer-free reads; measured
  device reads are milliseconds.

### 9.8 `GET /printer-state`

Query: `path`. One `device.get` as the caller, of the printer that file belongs to. Answer:

```json
{"state": "PRINTING", "read_at": "2026-12-26T19:52:11Z"}
```

A host that does not answer is `PRINTER_UNREACHABLE` (502) and the page prints *the printer did not
answer, so its state is unknown* (FR-92). The route never touches the index and never stores what it
read (data-model §11.1).

### 9.9 `GET /thumbnail`

Query: `path`.

1. Resolve the file's printer **as the caller**; invisible and nonexistent are the same 404.
2. If PrusaLink is not configured, the module has no complete credential triple, or the address is not the
   one Connect reports for **this** printer (§11.2): `PREVIEW_UNAVAILABLE` (503) with the sentence *the
   preview needs PrusaLink configured for this printer*. The page draws the load-failure placeholder,
   which is not the same as *no preview* (ui §4.2).
3. Otherwise fetch `GET /thumb/l/{storage}/{name}` from the printer, where `{storage}` is the record's
   first path segment (`usb`) and `{name}` is the rest of the path with its last segment replaced by the
   record's `short_name` — the printer's own name for the file. One request in the common case.
4. A 404 is relayed as `404 core.storage/NO_THUMBNAIL` **only after** one resolve call
   (`GET /api/v1/files/{storage}/{name}`) answers that entry, proving the printer holds the file and that
   its `refs.thumbnail` is the path just asked for. A resolve that fails, or answers no entry, is
   `PREVIEW_UNAVAILABLE` (503) — a failure, never an absence (data-model §6, FR-91).
5. A 200 is relayed with `Content-Type` from the printer, `Cache-Control: no-store`, and the bytes
   written straight through. **No image bytes are stored** — not in the index, not on disk, not in a
   log; the picture exists only for the in-flight response.
6. `has_thumbnail` is set to `present` or `absent` on that record as a cached hint, learned here and
   nowhere else.

Cost, measured: 68,527 bytes and about 0.10 s for a large PrusaLink thumbnail; at most one picture per
row and never more than 25 per page view, which is NFR-4's budget. The route issues no probe of its own
and no enrichment read; a picture fetched while the printer prints is allowed, because the live pane's
own band C needs it and it is 68 KB (the enrichment pause is about the metadata passes, §11.4).

### 9.10 `POST /print`

Body `{"path": "usb/…", "nonce": "…"}`. Full behaviour in §10. Answer:

```json
{"outcome": "sent", "printer_state": "PRINTING", "read_at": "2026-12-26T19:52:14Z",
 "job_id": "8891"}
```

`outcome` is one of `sent`, `not_sent`, and the answer is a **read as the caller** (R11): the state word
is the one read back after the send, and the route resolves the printer as the caller. A refused start is
`PRINT_REFUSED` (409) carrying `printer_word` — the printer's own word, never a paraphrase — and
`FILE_GONE` (409) when the re-stat says the file is no longer on the stick (FR-98).

### 9.11 `POST /reindex`

Body `{}` or `{"printer": "<id>"}`. Behind `operate_resource`; refuses a viewer. It queues a full pass for
every enabled printer the caller can see (or the one named, resolved as the caller). It writes nothing to
a printer (FR-71, FR-72). Answer is a read of the enabled set:

```json
{"queued": [{"id": "07e893bb-…", "name": "Hermes MK4", "queued_at": "2026-12-26T19:55:00Z"}], "count": 1}
```

A request naming a printer that is not enabled answers `PRINTER_NOT_ENABLED` (409) and queues nothing.

### 9.12 `GET /status`

Per enabled printer the caller can see, plus module-wide totals (FR-96, FR-111):

```json
{
  "build": {"version": "0.1.0", "contract": 1, "store_schema": 1, "repository": "https://github.com/nothingmn/prusa-connect-printer-explorer"},
  "printers": [
    {"id": "…", "name": "Hermes MK4",
     "files": 1248, "folders": 341, "deferred_folders": 0,
     "last_completed_read": "…", "last_completed_sweep": "…",
     "enrich": {"head": {"requests": 666, "bytes": 43620761},
                "full": {"requests": 0, "bytes": 0},
                "queue_depth": 0, "off_reason": null},
     "storage": "mounted", "connection": "connected", "grant": {"held": true}}
  ],
  "totals": {"printers": 1, "files": 1248, "raw_documents": 666,
             "requests": 666, "bytes": 43620761,
             "enrich_on": true, "off_reason": null}
}
```

Counters are cumulative since the module started. They carry **no file content, no path and no
credential**, and every printer figure is computed over the caller's visible set — a viewer who sees one
of two printers gets one row and a total of one (R10). This is what closes AC-13 and answers *did it
download my files*.

---

## 10. Starting a print

### 10.1 The order of operations

```
POST /print {path, nonce}
 1. mutating(operate_resource)      → caller may act on this module at all
 2. resolvePrinter(path, caller)    → 404 PRINTER_NOT_FOUND (invisible == nonexistent)
 3. moduleOperates(printer)         → 409 GRANT_MISSING, the paste-ready request on the page
 4. mayOperate(printer, caller)     → 403 NOT_PERMITTED
 5. nonce check                     → 409 CONFIRMATION_STALE (burn it first, atomically)
 6. device.get (state word)         → 502 PRINTER_UNREACHABLE
 7. guard.Accepts(state, start_print) and capability present
                                    → 409 PRINT_REFUSED {printer_word}
 8. device.print{ID, Path}          → 502 / 409 as the host answers
 9. device.get (read-back)          → answer {outcome:"sent", printer_state}
```

### 10.2 The confirmation

The nonce is a base64url HMAC over `principal \x00 printer_id \x00 path \x00 version \x00 issued_unix`
with a 32-byte key generated at start, so a restart invalidates every outstanding confirmation. It is
issued by `GET /file` (§9.6) — the one read the confirmation dialog needs anyway — and carries:

- **the caller** (`routesapi.PrincipalOf`), so a confirmation opened by one person cannot be pressed by
  another: the module recomputes the HMAC with the pressing caller's principal and refuses a mismatch;
- **the printer and the path**, so a confirmation for one row cannot print another;
- **the file version** (`path + size + modified`), so a file re-uploaded between the dialog and the press
  is refused rather than printed as something else;
- **an expiry of 5 minutes**, which the dialog states when it lapses;
- **single use**: the nonce's digest is stored in a bounded `used` set (with its expiry) and removed
  before the command is sent, so one confirmation yields at most one command and a double press cannot
  produce a second (FR-57). A refusal does not restore it — a refusal ends that confirmation.

The dialog itself sends nothing until **Start print** is pressed, and the module re-reads the state at
the send, not at the open (FR-54, FR-56, FR-57).

### 10.3 The guard

`internal/guard` holds `device-states.json`, captured from `GET /api/v1/vocabularies/device-states`,
and validates it with `connectorapi.StateSet.Problems()` at start-up. Two questions, in this order:

```go
// Accepts reports whether a printer of this driver, in this state, may be sent verb.
func (g *Guard) Accepts(driver, state, verb string) bool

// Allows is the whole gate a control must pass: the printer declares the capability
// and its guard accepts the verb in the state it reports now.
func (g *Guard) Allows(capabilities []string, driver, state, verb string) bool
```

- The verb is `core.command.start_print`, and it must be in the device record's `Capabilities`
  (a printer that never declared it cannot start a print whatever its state says).
- The state word is read from the device record's state tree, `/state`.
- The answer comes from the published table, never from a word this module interprets. `FINISHED`
  accepts `start_print` in that table, which is why the reference printer's resting state starts a print
  and why the word *idle* appears nowhere in this design (REV-08, FR-56).
- A driver with no captured row answers **no** for every verb; it does not fall back to a state list.
- A refusal quotes the printer's word: `Not sent. The printer reports BUSY.` — the machine's word, and
  the module never reports it as its own decision.

### 10.4 What the route never does

- No retry, ever: one press, one command, and a refusal ends it (FR-57).
- No pre-emptive file check beyond §10.5, and no file management call of any kind.
- No second route. There is no pause, no stop, no resume, no send-gcode (ui §5).
- No interpretation of a capability the printer does not declare.

### 10.5 The vanished file

On a refusal (`PRINT_REFUSED`), the route re-stats the path once with
`device.files{ID, Path: <file path>}` — the single-entry read, which answers the entry while the file
exists. Three outcomes:

| Re-stat | What the person is told | What else happens |
| --- | --- | --- |
| entry present | `Not sent. The printer did not accept the command.` plus the printer's word | nothing; the row stays |
| no entry | `Not sent. That file is no longer on the stick, so there is nothing to print.` | the folder is queued for a completed read; the row goes then (FR-98, FR-23) |
| re-stat failed | `Not sent. The printer did not answer, so this page cannot say whether the file is still there.` | nothing is guessed (FR-98) |

### 10.6 The command

`deviceapi.PrintParams{Principal: "", ID: printerID, Path: record.Path}` — no storage and no source, so
the host prints the file *already on the printer* and does not transfer anything (FR-72: the only write
this module makes to a printer). The command runs as the module, which is why step 3 checks the module's
own grant: a module without `operate` on that device would be refused by the host, and the page would
have offered a button that cannot work.

---

## 11. Enrichment (`internal/enrich`, `internal/prusalink`)

### 11.1 Two reads, two switches, one worker

| Read | Files | Bytes a file | Switch | Cap |
| --- | --- | --- | --- | --- |
| Head | `.bgcode` only | first 64 KiB, closed as soon as the text block is decoded | `enrich_from_prusalink` (default on) | 64 KiB, one at a time, paused during a print |
| Full | `.gcode` only | the whole file, streamed once | `enrich_gcode_full_read` (default off) | `enrich_gcode_daily_mb` per printer per day (default 500), one at a time, paused during a print, skipped when the file exceeds a whole day's budget |

Measured cost, and it is the reason for the split: the head pass is 666 files, 43.6 MB, about four
minutes and ~0.35 s a file; the full pass is 571 files, 10.04 GiB and about 23.4 hours of the printer's
own time, about 22 days elapsed at the default budget. The largest file is 690.8 MiB — about 1.4 days of
budget and about 90 minutes of the one temporary slot.

### 11.2 The PrusaLink client, and the address rule

```go
// New validates the option and builds the client, or answers why enrichment is off.
func New(rawURL, user, password string, opts Options) (*Client, error)

type OffReason struct{ Code, Sentence string }   // url-scheme, url-port, url-userinfo,
                                                  // url-host, url-path, login-failed, no-address
```

Validation happens **where the connection is made** (R4), once at start and once before the first
request of every pass:

| Refused | Rule |
| --- | --- |
| `https://10.0.0.114` | scheme must be `http` |
| `http://10.0.0.114:8080` | port must be 80 or absent; the client dials 80 and nothing else |
| `http://user@10.0.0.114` | userinfo is refused; the credential is the option pair |
| `http://10.0.0.115`, `http://example.com` | **the host must be the address Connect reports for a visible printer**: the module compares it with `/network/lan_ipv4` in that printer's state tree, which `device.get` already carries under `observe`. A host no enabled printer claims is `url-host` and enrichment is off — MR-8's "foreign host", and AC-20's fifth form |
| `http://10.0.0.114/usb`, `http://10.0.0.114?x=1` | no path, query or fragment |
| `file:///etc/passwd`, `http://[::1]/`, `ftp://10.0.0.114` | scheme and host shape |
| a host answering `302` | every redirect is refused, so a bounce to another host never happens |

**One address serves one printer, and the design says so out loud.** `prusalink_url` is a single option
while the module indexes a fleet, so the address is bound to the printer whose reported `lan_ipv4` equals
it. Every other enabled printer has enrichment off with the reason `the PrusaLink address names another
printer`, and its files' pages read *the settings inside this file have not been read* rather than
pretending. A fleet that wants deep metadata on two printers needs a second release with a second address
slot, which is an egress declaration and therefore an operator decision, not a design one.

The client is one `http.Client` with `CheckRedirect: func(...) error { return http.ErrUseLastResponse }`
— **every** 3xx is refused, not only 302 — a 20 s timeout, and a `Transport` with no proxy lookup. Digest
is hand-rolled: one unauthenticated request collects `WWW-Authenticate: Digest realm="Printer API",
nonce=…`, and the authenticated request sends `Authorization: Digest username="…", realm="Printer API",
nonce="…", uri="…", response="…"` — RFC 2069 style, which is what the printer sends (it carries no `qop`).
The nonce is held for 5 minutes and the challenge is re-read on any 401.

A refused address, a failed login or a printer that does not answer sets `enrich.off`, which `/status`
and every screen render as one line: `PrusaLink is switched off: <sentence>`. **It never exits, never
loops and never blocks a request** (FR-94, REV-21, AC-20).

### 11.3 Where a read starts and ends

- **Head** (`Client.Head(ctx, printerPath, size)`): `GET /{storage}/{path}`, read at most 65,536 bytes
  into a buffer, close the body at the moment the `.bgcode` block chain yields the text metadata block or
  at 64 KiB, whichever comes first. Measured: first byte at ~0.042 s, 64 KiB at ~0.35 s, and the printer
  answers `/api/v1/status` in 8 ms afterwards.
- **Full** (`Client.Full(ctx, printerPath, size, dst io.Writer)`): `GET /{storage}/{path}`, streamed once
  into a temporary file, with the last 1 MiB kept in a ring buffer and `sha256` computed as the bytes pass.
  The tail window is what the ASCII reader wants (§12.1): `estimated printing time` sits in the last
  ~16.6 KB of a PrusaSlicer 2.9.x `.gcode` file.
- **Picture** (`Client.Picture(ctx, name, size, w io.Writer)`): `GET /thumb/l/{storage}/{name}`, streamed
  to the response.
- A read whose `Content-Length` is absent (the printer sends it on files but not on thumbnails) streams
  until EOF with the same caps.

### 11.4 The head pass

- On by default whenever `prusalink_url`, `prusalink_user` and `prusalink_password` are all set and
  `enrich_from_prusalink` is true.
- Queue order: file versions whose record is `.bgcode`, ordered by `last_printed_at` descending (files
  the operator actually prints first), then `modified` descending.
- One at a time, one printer at a time, no read while **that** printer prints.
- A version read once is never read again; a changed version re-enters the queue (data-model §9).
- Nothing counts against the megabyte budget: the head pass costs 43.6 MB in total, once.

### 11.5 The full pass, and the budget

- Off until `enrich_gcode_full_read` is true.
- Queue order: history first (`last_printed_at` newest first), then `modified` descending (OQ-9).
- `Budget` per printer per day: `spent_today[YYYY-MM-DD]` in the printer's document, reset when the day
  key changes. A file is started only when `size_bytes <= remaining(day)`.
- **A file larger than a whole day's budget is skipped** and the skip is recorded on its own page
  (`this file is larger than the deep read's whole daily budget`) rather than retried forever (FR-83).
- Before the download: `statfs` on the data directory, and refuse unless `2 × size_bytes` is free
  (NFR-14, OQ-10). One temporary file at a time, named `tmp/download-<random>.part`.
- After the extraction — including on every error path — the file is `os.Remove`d, and a leftover is
  removed by `store.SweepTemp` at the next start.
- The SHA-256 is the by-product of this stream and of nothing else (FR-90): absent for every file not
  read to its end, and never a reason for a download.

### 11.6 Counters

`enrich.Counters` holds, per printer, `head.requests`, `head.bytes`, `full.requests`, `full.bytes`, and
`raw_documents` (read from `store`), plus a `queue_depth`. They are what `/status` reports and what AC-13
is closed with: with the deep read off, `full.requests` and `full.bytes` are unchanged across a whole
pass and no raw document exists for that version. A test drives both claims through the fake host and
the fake printer.

### 11.7 Nothing blocks a screen

Enrichment runs in its own goroutine, reads only the snapshot and the store, and publishes through the
same `Publisher`. A request never waits on it, on the walk, or on a socket of the module's own (FR-88).

---

## 12. The metadata readers (`internal/gcode`)

### 12.1 The ASCII reader

```go
// ReadASCII extracts one .gcode file's metadata from its head and its tail.
func ReadASCII(head, tail []byte, size int64) (RawDocument, error)
```

- The head window is the first **1 MiB**: the generator line plus every thumbnail base64 block (measured
  71,344 bytes on a 155 MB file, and a multi-size PNG file can run to a few hundred kilobytes).
- The tail window is the last **1 MiB**: the statistics block, `objects_info`, the 3.0 JSON block and the
  whole INI `prusaslicer_config` block (measured 16,407 and 16,610 bytes of statistics-plus-config, and
  89,702 bytes for a 3.0 file's whole tail). The first partial line of the tail and the last partial line
  of the head are trimmed, so no half key is parsed. A file under 2 MiB is read once, whole.
- If the INI block's `end` marker or the `objects_info` line was not seen inside the window, the read is
  repeated once with a 4 MiB tail, and a second miss marks the document `complete: false` rather than
  pretending it is whole.
- **Comment keys:** `^;\s*(<key>)\s*=\s*(<value>)$` outside the config block (`estimated printing time
  (normal mode)`, `filament used [g]`, `filament_type`, `printer_model`, …). Keys kept verbatim; values
  kept as strings exactly as written; a repeated key keeps its last value and records the repetition.
- **The INI block:** everything between `; prusaslicer_config = begin` and `= end`, one `key = value` per
  line, ~300–400 keys, kept as a map (no schema, no renaming).
- **The 3.0 block:** everything between `; prusaslicer_json_config = begin` and `= end`, with each line's
  leading `; ` stripped, decoded with `encoding/json` into `map[string]any` and kept under its own key
  `prusaslicer_json_config` in the raw document. A file that has both blocks yields both; the INI block
  stays the source for the grouped view because it has eight years of stability.
- **Thumbnail blocks:** a `; <tag> begin WxH <b64len>` line where `<tag>` is `thumbnail`,
  `thumbnail_JPG` or `thumbnail_QOI`, base64 rows of 78 characters each, closed by `; <tag> end`. The
  third number is the **base64 length**, not the image's — a fact that traps a naive reader. The blocks
  are **parsed and discarded**: this module stores no image bytes and serves the picture from the
  printer.
- **The generator line:** `; generated by PrusaSlicer <version> on <date> at <time> UTC`, matched on
  `PrusaSlicer` specifically (a file touched by PrusaGCodeViewer is not a sliced file), with the second
  whitespace field taken and anything after `+` stripped.
- **Tool changes:** every line beginning `T<digits>` counts one, and the distinct numbers form
  `tools_used`. This is the only way the module learns a file actually changes filament, and it exists
  only after a full read.
- **A duration parser** for the slicer's own time strings (`8h 44m 12s`, `37s`, `1d 2h`): repeated
  optional `<int><unit>` tokens with unit ∈ {d,h,m,s}, never a fixed `HH:MM:SS`, and `0` for anything
  unparseable. It is deliberately a different function from the name parser's grammar: one parses a
  token, the other a sentence.
- **Bounds:** a retained value is capped at 4 KiB (16 KiB for `objects_info`), so one pathological file
  cannot exhaust a 64 MiB budget.

### 12.2 The `.bgcode` reader

```go
// ReadBGCode walks the block prefix of a .bgcode file and stops at the first G-code block.
func ReadBGCode(r io.ReaderAt, size int64) (RawDocument, error)
```

- **File header, 10 bytes:** magic `GCDE` (bytes 0–3), version `uint32` (must be 1), checksum type
  `uint16` (0 none, 1 CRC32).
- **Block header, 8 bytes uncompressed or 12 compressed:** type `uint16`, compression `uint16`,
  uncompressed size `uint32`, and the compressed size `uint32` **only when compression is not 0**. The
  published table is misleading here and the C++ `get_size()` is the truth; reading the compressed size
  unconditionally desynchronises the rest of the stream. This is the one rule that needs its fixture.
- **Block types 0–5:** 0 file metadata, 1 G-code, 2 slicer metadata, 3 printer metadata, 4 print
  metadata, 5 thumbnail. Parameter bytes are 2 for types 0–4 (an encoding: 0 INI, 1 JSON) and 6 for
  type 5 (format, width, height). A type above 5 or a compression above 3 stops the walk; it is not an
  error.
- **Compression:** 0 none, 1 deflate (a **zlib** stream — `compress/zlib`, not `compress/flate`), 2 and 3
  heatshrink. Heatshrink appears only in G-code blocks, which this reader never touches, so **no
  heatshrink and no meatpack decoder is needed** for metadata.
- **CRC-32:** `hash/crc32.ChecksumIEEE` over the block header as written plus the parameter bytes plus the
  payload **as stored**, compare with the 4-byte little-endian value that follows. A mismatch marks the
  block `complete: false` and the walk continues.
- **Payloads:** INI is `key=value\n` with no spaces around `=` (unlike the ASCII form); JSON is one whole
  document. A line with no `=` is skipped rather than failing the block.
- **Stop:** the first type-1 block. Nothing this reader wants can appear after it. Measured: all five
  metadata/thumbnail blocks of a real file end at byte 9,406 of 149,258, and a real print's chain ends at
  42,257 of 43,272,675 — both inside the 64 KiB head.
- **Merge precedence** when a key appears in several blocks: print > printer > file > slicer, because a
  real 2.6.0 file carries the statistics in both printer and print metadata.

### 12.3 The raw document

`gcode.RawDocument` is data-model §7.4 field for field: `schema_version`, `printer_id`, `path`,
`version`, `read_at`, `read_bytes`, `source` (`prusalink-head` | `prusalink-file`), `complete`,
`comments`, `config`, `json_config` (3.0 only), `duplicates`, `tools_used`, `tool_changes`, `sha256`. It
is written once per version by `store.WriteDoc` and read on demand by `GET /file`.

### 12.4 Test fixtures

- **One real `.bgcode` saved as test data**, under `internal/gcode/testdata/`: the 149,258-byte
  `mini_cube_b.bgcode` from `cirello-io/bgcodego`'s `_testdata`, which is **BSD-3-Clause** (the licence
  permits redistribution with its notice; `testdata/LICENSE.bgcodego` carries it, and the file's origin
  and digest are recorded beside it). It is a real PrusaSlicer 2.6.0 file and exercises the 8-byte and the
  12-byte block header, all four metadata types, both thumbnail sizes, a zlib slicer block, heatshrink
  G-code, and a CRC on every block. A second fixture is **synthesised in the test** and is not committed:
  14 bytes plus three blocks built by a helper, one of them deflated, to pin the compressed-size field.
- **ASCII fixtures are synthetic**, written in the test from the formats measured on real files: one
  2.9.x-shaped file (head line, two thumbnails, tail statistics and a 40-key INI block), one
  3.0-shaped file (both the JSON block and the INI block), one file with no slicer block at all, one with
  a repeated key, one with `;;;` colours and a `nil` entry, one whose tail is truncated mid-key, and one
  whose `objects_info` line is longer than the head window.
- The `prusa3d/gcode-metadata` corpus (LGPL-2.1) is **not** copied into the tree; it is used by hand to
  check values while the fixtures are written.

### 12.5 Licence cleanliness

No line is copied from `libbgcode` (AGPL-3.0), `PrusaSlicer` (AGPL-3.0) or the Connect core's
`internal/gcodemeta` (source-available, NoSaaS). The format is a public specification and the structures
are facts; the readers are written from the specification and checked against real files. `bgcodego`
(BSD-3) is a **test oracle** at most, and only its fixture is vendored, with its notice.

---

## 13. The UI bundle

### 13.1 Stack and build

- Svelte 5 + TypeScript, `@prusa/connect-ui` **0.1.x** (the range the siblings pin: `>=0.1.0 <1.0.0`, the
  resolved package `0.1.0-beta.1` as `wled-printer-status` and `telegram-printer-farm` use), Vite,
  `moduleBuild({entry: 'src/index.ts', outDir: 'dist/ui'})` from `@prusa/connect-ui/build`.
- `pnpm-lock.yaml` is **committed**; the build runs `pnpm install --frozen-lockfile && pnpm run build`.
- The build runs in a `node:22-bookworm` container on a machine with no Node, and **twice**, with the two
  `dist/ui` trees compared byte for byte. Identical output is the proof that the bundle is reproducible
  rather than a local artefact.
- `svelte-check --fail-on-warnings` is a gate beside the build.
- `dist/module.yaml` is copied beside the bundle by a post-build step, because the release layout is
  `module.yaml` at the root and the entry under `ui/`, and the marketplace builder copies `ui/dist/ui`
  into `release/ui`.

### 13.2 Routes and registration

Two hash routes inside the one page, resolved by `router.ts` from `location.hash`, so a reload, a shared
link and the back button all land on the same screen:

| Hash | Screen |
| --- | --- |
| `#/` and `#/?printer=<id>` | the Explorer: the printer list and the live pane on the left, the grid on the right |
| `#/details?path=<encoded path>` | the file details page |

`index.ts` registers exactly one page, with the same path the manifest declares:

```ts
export default defineModule((host) => {
  holdHost(host);
  host.register.page('files', Shell);   // module.yaml: contributes.pages[0].path
});
```

The namespace is read from the host object and never written down (MR-14).

### 13.3 The Explorer

- **Left pane, 300–360 px, fixed.** Band A: the printer list, one row per visible printer, in name
  order, each with the enabled switch (a checkbox labelled *Index <name>*, disabled with its reason when
  the caller may not operate that printer), the name, the printer's own state word in a monospace face,
  a filled or hollow dot with the word *connected* / *not answering*, and a second line carrying the
  index state — the eight states of ui §3.2 in their fixed precedence. A row is a button that writes
  `printer=<id>` into the hash and repaints the live pane at once. The switch writes `POST /printers`.
- **Bands B and C** are the live view, with exactly five states: nothing selected, printing, not
  printing, not answering, stick out. While printing, band C draws the thumbnail at 240 px, the file's
  display name and folder, one line of the slicer values that exist, the four groups of ui §4.4 stacked
  in one column, the slicer configuration in whichever of its four states applies, and the print history
  newest first with every row. Not printing draws band B alone.
- **Refresh:** `setInterval(2500)` calling `GET /printers` and, when a printer is selected,
  `GET /live?printer=`; it repaints bands A–C only, never the grid, never the scroll position, never an
  open dialog, and it is cleared when `document.hidden` and restarted on `visibilitychange`. No page
  reload, ever.
- **Right pane, unchanged:** search input (250 ms debounce, writes `q`), the printer filter only when more
  than one printer is visible, the count line with its eleven forms (ui §3.4), eight columns in the fixed
  order with fixed widths and the filename column taking the remainder, per-column filter controls, sort
  controls in the headers, 25 rows, and the paging band at the bottom right with numbered pages.
- **Start Print** in a row opens the confirmation; **View Details** is an `<a href="#/details?path=…">`,
  so it is keyboard reachable and openable in a new tab.

### 13.4 The details page

`‹ Back to files` returns to the grid with query, filters, sort, page and selected printer intact (the
state is in the hash, so *back* restores it). The identity block is the thumbnail at 320 px, the display
name, the folder, the one-line slicer summary and **Start Print**. Then the four groups in two columns,
then the slicer configuration with **every group collapsed on first view** including *Everything else*,
each heading carrying its key count, then the print history at the bottom, newest first, uncapped. The
four `config_state` states are drawn as ui §4.5 says, and the `none` state's cost line is computed from
the record's own `size_bytes` at the measured 128 KB/s.

### 13.5 The confirmation dialog

The dialog is a `<dialog>` with `showModal()`: it traps focus, `Escape` and a click outside cancel, focus
lands on **Cancel**, and while the request is in flight both buttons are disabled and the confirming one
reads *Sending…* — and neither `Escape` nor a click outside dismisses it. Its text is ui §4.7's, verbatim,
with the estimate clause omitted when the file name carries none, and the guard-refusal line quoting the
printer's own word. It opens with a `GET /file?path=` for the nonce and the printable answer; it presses
with `POST /print`. A refusal closes the confirmation and offers no retry.

### 13.6 Accessibility and language

Every control has an accessible name (the column headers are buttons with `aria-sort`, the switch is a
labelled checkbox, paging buttons are *Previous page* / *Next page*, the row is a button with
`aria-selected`), focus is always visible, sort direction, filter state and print outcome carry text or an
arrow and never colour alone, and `S`/`N` abbreviations never appear (NFR-11).

`ui/src/locales/en.json` is **flat**: string keys to string values, nothing nested, no plurals objects —
a nested value makes the host drop the whole catalogue and every `t()` renders its own key. A gate beside
the build asserts three things: every value is a string, every key the screens name exists, and the key
count is the number the file actually holds.

---

## 14. Identity, versions and time

- A file's identity is `printer_id + path + size_bytes + modified` (data-model §9). `version` is the three
  joined for display; `version_key` is `hex(sha256(path \x00 size \x00 modified))[:32]` and names the raw
  document.
- Instants are stored and transported as UTC (`time.Time` with `UTC()`), rendered in the browser's zone,
  formatted `YYYY-MM-DD` and `YYYY-MM-DD HH:MM`, and durations are computed from instants and never from
  formatted strings. A job whose end equals its start has no duration (NFR-10).
- Durations render `4h 05m`, `42m`, `<1m`, and an em dash for unknown; nothing renders seconds in a human
  label (ui §2). The formatting lives in `format.ts` so the grid, the details page and the live pane
  cannot disagree.
- `time/tzdata` is compiled in, so a zone name never depends on the container's `/usr/share/zoneinfo`.

---

## 15. Tests and gates

### 15.1 The Go tests, by package

**`internal/gcode`** — `TestReadBGCodeFixture` (the saved real file: all four metadata types, both
thumbnail sizes, a zlib slicer block, a CRC on every block, stopped at the first G-code block, and
`bytes read < 64 KiB`); `TestCompressedSizeFieldOnlyWhenCompressed` (a synthesised block at compression 0
followed by one at compression 1 — the desync rule); `TestCRC32IEEE`; `TestBGCodeJSONBlock`;
`TestASCIIHeadAndTail`; `TestASCIIBothConfigBlocks`; `TestASCIIRepeatedKeyAndDuplicates`;
`TestASCIITruncatedTailMarksIncomplete`; `TestASCIIThumbnailBlockDiscarded`; `TestASCIIValueBounds`;
`TestDHMSParser` (table: `37s`, `2m 31s`, `1h 15m 51s`, `1d 2h`, `` → 0).

**`internal/prusalink`** — `TestURLValidation` (the table of §11.2, each refused form asserting **zero
connections** on a fake listener, and `http://10.0.0.114` still working); `TestForeignHostIsRefused` (a
host no printer reports as its `lan_ipv4` — enrichment off with `url-host` and no dial);
`TestAddressBindsToOnePrinter` (two printers, one address: the other printer's `off` reason names it);
`TestRedirectRefused` (302, 307
and 308 to a second listener, zero connections there); `TestDigestChallenge` (a fake printer sending the
measured `WWW-Authenticate` and refusing a wrong password); `TestHeadReadStopsAtBlock` (the read closes at
the text block and never reads past 64 KiB); `TestFullReadHashesAsItStreams`; `TestTailWindow` (the
statistics of a synthetic file are found in the last 1 MiB and not in the first); `TestPictureRelay` and
`TestPictureAbsentIs404`; `TestNoCredentialsNoDial`.

**`internal/guard`** — `TestCaptureValidates` (`StateSet.Problems()` is empty for the shipped capture);
`TestFinishedAcceptsStartPrint`; `TestBusyRefusesStartPrint`; `TestUnknownDriverAcceptsNothing`;
`TestUnknownStateAcceptsNothing`; `TestCapabilityGate` (a verb absent from `Capabilities` is refused even
when the state accepts it).

**`internal/index`** — `TestParseName` (40-name table: the day grammar, two duration tokens, a suffix after
the duration, `MK4IS`, `MK3.9`, `MK3.5`, FLEX, `PLA+`, no duration → null, an 8.3 name as display name);
`TestJoinPrimary`; `TestJoinDisplayFallback`; `TestJoinAmbiguousDisplayNameStaysUnmatched`;
`TestJoinNeverCrossesPrinters`; `TestDedupeTerminalWins`; `TestZeroLengthCarriesNoDuration`;
`TestTerminalOnlyCounts` (`times_printed`, `last_printed_at`); `TestTotalPrintSecondsSumsExistingOnly`;
`TestSnapshotImmutable` (a request's snapshot is unchanged while a new one is published);
`TestDocumentNewerIsRefusedByName`; `TestFolderReplacedWholesale`; `TestStorageAbsentRemovesNothing`.

**`internal/search`** — `TestMatchTable` (plain, `abc*`, `*abc`, `mid*term`, `?`, two terms ANDed, `*`
alone, `[`/`]`/`\` literal, an unclosed `[`, an empty query); `TestGlobWordAnchored` (`fence*` does not
match `rich/fence-post`); `TestFastPathsEquivalent` (the same match count with the fast paths disabled);
`TestFilters` (each of the five, and two combined); `TestDurationBucketMatchesCell`; `TestSortNoValueLast`
(both directions); `TestPageClamp` (`0`, `-1`, `abc`, `999999`, a shrunken snapshot);
`TestBenchmarkSearch` (`BenchmarkMatch` at 1,248 records, recorded with the machine's number).

**`internal/store`** — `TestAtomicWrite`; `TestEnabledSurvivesRestart`; `TestNewerDocumentRefusedOneOnly`;
`TestSweepTemp`; `TestPruneDocs`; `TestMaterialsAndModelsAreData` (adding a value needs no code change).

**`internal/fleet`** — `TestListAsCaller` (principal A sees 2, B sees 1); `TestVisibilityCachePerPrincipal`
(60 s, nothing shared); `TestDenialInvalidates`; `TestEmptyPrincipalRefuses`; `TestHostErrorRefuses` (`not
a stale or full list`); `TestInvisibleEqualsNonexistent` (every parameterised route, byte comparison);
`TestModuleGrantAnswer`.

**`internal/walk`** — `TestOneListingInFlight` (a sampling hook asserts `inflight ∈ {0,1}`);
`TestSpacingIsModuleWide` (consecutive request starts ≥ 1 s apart across two printers);
`TestReadingRetry` (an empty answer retried at 2 s, three attempts, previous rows kept, pass finishes,
folder deferred — AC-8); `TestBackoffPerPrinter` (one printer failing does not delay the other);
`TestPrintPause` (a printing printer is skipped, the other is walked); `TestDirtyFolderDrainedOnSettle`;
`TestStorageAbsentFreezesRemovals`; `TestSweepPerPrinter`; `TestEventToFolderRead` (each of the four events
maps to its effect, from a fake bus window); `TestCursorResumes`.

**`internal/enrich`** — `TestHeadOnWhenConfigured`; `TestFullOffByDefault`; `TestBudgetPerPrinterPerDay`;
`TestFileLargerThanBudgetSkipped`; `TestNoReadWhilePrinting`; `TestTempFileRemovedOnEveryPath`
(success, parse error, truncated read, cancel — the file is gone in all four); `TestRefusesWithoutTwiceThe
Space`; `TestCountersBySource` (head and full, requests and bytes — AC-13); `TestBadURLDisablesEnrichment`
and `TestFailedLoginDisablesEnrichment` (the module still serves, prints still work — AC-20).

**`main`** — the fake host harness, and these, in the order the review will read them:

- `TestEveryMutatingRouteAsks` — source-walks every registration and refuses a non-GET pattern that is not
  wrapped by `mutating(...)` (MR-9, R7).
- `TestEveryDialIsDeclared` — source-walks for `http.Client{`, `.Do(`, `net.Dial` and asserts the only
  package with one is `internal/prusalink`, and that `module.yaml` declares it (R3).
- `TestManifestDeclarationsResolve` — every option key, permission, check and egress option appears in the
  code by a grep, and every declared action string is under `checks:` (MR-4, R16).
- `TestNoEventsPublished` — no call to `bus.emit` and no `events:` key (the publication-only rule).
- `TestManifestEgressWithinCeilings` — `why` ≤ 200 and `sends` ≤ 300 characters, read from the file.
- `TestReadsSeeCallerFleet` — two visible for A, one for B, on `/printers`, `/files`, `/live`, `/status`
  (MR-10, R8).
- `TestFilterIsTotal` — two visible, one invisible: the same number `2` in the list, the count line, the
  totals, the material list, the printer rows and `/status`, and no fragment of the invisible one anywhere
  (R10, R11).
- `TestInvisibleIs404` — every parameterised route, an invisible id and a nonexistent one, byte-identical
  (R9).
- `TestViewerIsRefusedAndNothingChanges` — a viewer at `POST /print`, `POST /printers` and `POST /reindex`,
  the same fault, and the store's `sha256sum` unchanged (R7).
- `TestNoPrincipalRefuses` — every route in the table, no principal, a refusal (R12).
- `TestHostErrorRefuses` — the fleet call erroring, every reading route refusing rather than answering a
  list (R12).
- `TestPrintNeedsConfirmation` — no nonce, a stale nonce, a nonce from another caller, a nonce from
  another printer, a nonce for another file version: five refusals, and a fake print sink that recorded
  nothing.
- `TestPrintOneCommandPerConfirmation` — two presses with one nonce: one command.
- `TestPrintGuardRefusalNamesThePrinterWord` — the fake printer at `BUSY`: refused, body carries `BUSY`,
  no command sent.
- `TestPrintFileGone` — the re-stat answering no entry: `FILE_GONE`, and the folder queued.
- `TestPrintReadBack` — the answer carries the state read after the send, not the module's request.
- `TestThumbnailRelay` — a viewer sees the picture; an invisible printer answers as a nonexistent one;
  PrusaLink off answers 503; no bytes on disk afterwards (AC-17).
- `TestStatusCountersPerPrinter` (FR-111).
- `TestManifestAndBinaryVersionsMatch` — `module.yaml`'s `version` equals `main.go`'s literal, and the
  newest `## ` heading in `CHANGELOG.md` equals both (§15.3, MR-3, R18).

### 15.2 Gates, in this order

```sh
gofmt -l . | tee /tmp/fmt          # must be empty; a non-zero exit is not the signal, the LIST is
go build ./...
go vet ./...
go test ./... -count=1             # uncached: -count=1 or the green means nothing
CGO_ENABLED=1 go test ./... -race -count=1
python3 scripts/manifest-ceilings.py module.yaml
```

- **`gofmt -l` is read, not trusted:** it exits 0 while listing unformatted files.
- **`-race` needs `CGO_ENABLED=1`**; without cgo the detector runs nothing and the gate is a green that
  proves nothing.
- **The low-port rule:** the suite is run once more as a GitHub runner would —
  `docker run --sysctl net.ipv4.ip_unprivileged_port_start=1024 --user 1000:1000 …` — because Docker lets
  a fixture bind `:80` and a runner does not. Every fixture here binds an ephemeral port, and this gate is
  what keeps that true.
- **The bundle gate:** built twice in `node:22-bookworm`, the two `dist/ui` trees compared with `diff -r`,
  `test -f dist/ui/index.js`, and the flat-catalogue check of §13.6.
- **The bundle-200 proof, on an installed instance:** `curl -si <mount>/ui/ui/index.js` answers 200 with
  the bundle's bytes, the path built from the manifest's `entry` and not typed by hand (MR-14, AC-12).

### 15.3 The four version strings

`module.yaml`'s `version: 0.1.0`, `extension.Version("0.1.0")` in `main.go`, the newest `## 0.1.0` heading
in `CHANGELOG.md`, and the tail of the tag `v0.1.0`. The first three are held equal by
`TestManifestAndBinaryVersionsMatch`, which reads both files from the tree and runs in CI; the fourth is
held by the marketplace's own `check-version` and shown in the submission record. A beta is a GitHub
pre-release and never a suffix here: a suffix installs and then never starts.

---

## 16. CI and release

### 16.1 `.github/workflows/ci.yml`

Every push and every pull request: check out; check the SDK out at `.core` (`--branch sdk/v0.1.0-beta.1`,
the ref `release.yml` publishes against); `go build`, `go vet`, `go test -count=1`,
`CGO_ENABLED=1 go test -race -count=1`; `gofmt -l`; `manifest-ceilings.py`; install Node 22, `corepack
enable`, `pnpm install --frozen-lockfile`, `pnpm run check`, `pnpm run build`, build a second time and
`diff -r` the two trees, assert `test -f dist/ui/index.js`; build the release directory (one binary per
platform read out of `module.yaml`, `module.yaml` at the root, `ui/` beside it); generate a **throwaway**
signing key in the runner; hand the directory to `prusa3d/prusa-connect-marketplace-publish@v1` with
`dry-run: 'true'` and `check-version: 'false'`. Nothing is uploaded, no attestation is recorded, and the
real key is never touched: a release the marketplace would refuse fails here instead of at publishing.

### 16.2 `.github/workflows/release.yml`

`on: release: types: [published]` only. It calls
`prusa3d/prusa-connect-marketplace-publish/.github/workflows/publish.yml@v1` with `path: .`,
`core-ref: sdk/v0.1.0-beta.1`, `bundle-command: cd ui && pnpm install --frozen-lockfile && pnpm run
build`, `bundle-output: ui/dist`, `node-version: '22'`, and the key passed **by name**
(`PRUSA_CONNECT_EXTENSION_SIGNING_KEY: ${{ secrets.PRUSA_CONNECT_EXTENSION_SIGNING_KEY }}`) — never
`secrets: inherit`. `permissions: contents: read, id-token: write, attestations: write`. The key lives in
a GitHub environment named `release` with required reviewers, and only `v*` tags may deploy to it.

**This work creates no release and no tag.** The first tag is cut by the operator after the review of this
design, the per-printer grant is documented, and the §3 audit has run.

### 16.3 The release body (`docs/release-body-0.1.0.md`)

Written for the installer, and it must state: what the module does; that the first install needs the
per-printer operator grant and how to write it (the numbered step, §17.2); that reading a printer's
folders takes a permission an install does not grant, so **without the grant the page lists nothing and
shows the request**; that PrusaLink is optional and what each switch costs; and that a release which
changes `checks:` or `egress:` must be re-added rather than restarted. It never addresses a reviewer and
never narrates a review (`grep -niE 'reviewer|finding|round [0-9]|resubmi'` must be empty, R17).

---

## 17. README, and installing it

### 17.1 What the README must contain

One paragraph on what it is; the sentence "it only reads what is on the printer's storage and starts a
print, and never offers download, delete, rename, move, upload or copy"; the install; the grant step; the
first-run-without-grant behaviour; the cost table; what it stores and where; what it never does; and how to
build it locally with no Go toolchain and no Node.

### 17.2 The numbered grant step, with the exact request

Reading a printer's folders takes the **operate** class, and an install records `operate` and **withholds**
it: `module add -approve` grants the viewer role on the organisation and no role above it. So the install
instructions carry this, per printer, in this order:

```sh
# 1. install, and read the line that says operate was withheld
/prusa_connect module add -from ./dist

# 2. find the printer's device id (Devices, in the Connect app), then write the grant as a signed-in
#    administrator, once per printer, substituting the instance and the id
CONNECT=http://localhost:8080
DEVICE=<the printer's device id>
INSTANCE=<this instance's name>
curl -s -X POST "$CONNECT/api/v1/grants/device/$DEVICE" \
  -H 'content-type: application/json' \
  -d "{\"relation\":\"operator\",\"subject\":\"sink:$INSTANCE\"}"

# 3. read it back — the only proof short of a folder read
curl -s "$CONNECT/api/v1/grants/subject/sink:$INSTANCE/direct"
```

The page does the same work rather than only describing it: for a printer whose grant is missing it names
the device id and the instance's subject and prints that curl with both substituted, once per printer
(FR-74). A **reinstall of the same module keeps a direct device grant**; only removing the module withdraws
it, so a fix does not cost the operator the grant twice.

### 17.3 The first run without the grant

The module installs, serves, and lists nothing. The grid's *Grant missing* state says so, with the request
above; the printer's row says *needs the operator grant*; the count line says *1,248 files · the module
cannot read one printer's folders yet* when another printer answers. Nothing crashes, nothing exits, and no
screen blames the printer (OQ-7, AC-11).

### 17.4 The cost table (README, and the option summaries)

| What | How much | Where it is stated |
| --- | --- | --- |
| First index of the reference tree | 476 listing requests, ~15 min at 1 s spacing, 0.44 MB of JSON | the index line and `/status` |
| `device.files` per folder | median 0.38 s, worst 1.35 s; 19.5 % answered from the server's cache at ~6 ms | this table |
| Head read (`.bgcode`) | 666 files, 43.6 MB, ~4 min, ~0.35 s a file | `enrich_from_prusalink`'s summary |
| Full read (`.gcode`) | 571 files, 10.04 GiB, ~23.4 h of printer time, ~22 days at 500 MB/day | `enrich_gcode_full_read`'s summary |
| The largest file | 690.8 MiB: ~90 min of the one temporary slot, 1.4 days of budget | the file's own page |
| Memory | 64 MiB declared, 48 MiB measured ceiling for the sum of every enabled printer | NFR-1 |
| Disk | under 1 MB of index per printer; one raw document of 200–400 keys per read version | NFR-13 |
| Temporary space | one file at a time, deleted immediately, refused unless 2× its size is free | NFR-14 |

---

## 18. Risk register

| # | Risk | Likelihood | Cost if it happens | What reduces it |
| --- | --- | --- | --- | --- |
| R-1 | **The preview's source.** FR-91 names the host's device thumbnail route; the module wire has no call for it. The design fetches from PrusaLink instead. | certain (already true) | previews need PrusaLink configured; a viewer of a printer without PrusaLink draws the failure placeholder | the handler sits behind one interface (`pictureSource`); a `deviceapi` thumbnail call replaces it in one file. **Unclosed**: needs a product decision or an SDK addition (§1.3-1) |
| R-2 | **PrusaLink path resolution unverified.** Whether `/thumb/l/usb/rich/fence/FENCEP~1.GCO` resolves a *long* folder name is not measured; only short directory names were tried. | medium | pictures 404 for files in long-named folders, unless the resolve step catches it | the 404 → resolve → 404-or-503 rule (§9.9 step 4) turns a wrong guess into a failure rather than a wrong absence; the address's binding to one printer (§11.2) bounds the blast radius; one live probe on the reference printer closes it |
| R-2b | **One PrusaLink address for a fleet.** The option is single, so deep metadata reaches one printer per install. | certain (a limitation, not a defect) | every other printer's pages say the settings have not been read | stated in the option's summary, in §11.2 and on the page; a second slot is a manifest change with its own egress approval |
| R-3 | **The captured guard can be stale.** A firmware that moves a verb leaves the table wrong until the capture is refreshed. | medium | a print button offered when the printer would refuse, or refused when it would accept | the capture's `captured_at` is logged at start; a refusal from the printer is reported as the printer's word; `scripts/refresh-states.sh` is one command |
| R-4 | **`device.files` has no `reading` flag**, so the detector is a heuristic (empty items, `Total == 0`). A genuinely empty folder cannot be distinguished from an unread one on first sight. | medium | an empty folder is retried three times and deferred for a pass; no rows are lost | rows are only ever replaced by a read that landed; the deferral counts into `/status` and the index line; the reference tree has no genuinely empty folder |
| R-5 | **Memory with ten printers.** NFR-1's ceiling is measured for one printer; FR-112 requires the measurement be repeated as printers are enabled. | low | a restart loop at a large fleet | the search table is the only large allocation besides the snapshots; the ceiling arithmetic (500 B/record) is recorded, and the measurement is an acceptance step |
| R-6 | **The thumbnail traffic while printing.** The live pane asks for a picture during a print, and the enrichment pause rule does not cover it. | low | ~68 KB and 0.1 s of printer traffic per visible refresh | one picture per row per page view, `no-store`, no probe; the pause rule is stated as being about the metadata passes |
| R-7 | **A 690.8 MiB download holds the temporary slot for ~90 minutes** and 1.4 days of budget. | certain when the deep read is on | one file a day, effectively | the per-file ceiling skip is visible on the file's page; the budget is per printer so one printer cannot starve another |
| R-8 | **`gofmt -l` and the low-port gate are the two that report green while doing nothing.** | certain if not read | a red CI discovered at publish | §15.2 states both as "read the list, not the status" |
| R-9 | **The bundle's flat catalogue.** A nested value drops the whole file and every `t()` renders its key. | medium | a page reading `explorer.title` everywhere | the three-assertion gate of §13.6, beside the build |
| R-10 | **`checks:` takes effect only when the instance is re-added.** | certain on upgrade | every write answers an access-unknown refusal after an in-place upgrade | the release body says it, per R17 |
| R-11 | **The 3.0 JSON config block is alpha-stage** and its `stats` is unproven; a release 3.0 could drop the INI block. | low | the grouped configuration thins out for 3.0 files | both blocks are parsed and kept; the INI block is the grouped source; a 3.0 release file joins the fixtures before that is relied on |

---

## 19. R1–R18, and where this design satisfies each

The verdict table itself is `docs/audit.md`: one row per registration (ten), the row count asserted equal
to the registration count with `wc -l`, produced by running §3 of
`docs/program/prusa-marketplace-rules.md` against the tree **as it will be tagged** (MR-15). This table
is the mapping from each rule to where the design makes it hold.

| Rule | Where it is satisfied | How it is proved |
| --- | --- | --- |
| R1 registrations enumerated from code | §9.1 is built from `routes.go`'s ten `mux.HandleFunc` calls and one `mutating` wrapper; `openapi.json` carries the same nine paths | `grep -rnE 'mux\.HandleFunc\(' \| grep -v _test` count = `jq '.paths\|length'` = 9, operations 10; `docs/audit.md` rows = 10 |
| R2 fix by class | the classes are written once: "every answer that names a device", "every answer that returns a collection", "every route that mutates", "every route that resolves a target" — §9.2's helpers are the only path to any of them | `TestFilterIsTotal`, `TestInvisibleIs404`, `TestReadsSeeCallerFleet` enumerate by shape, not by route name |
| R3 every outbound connection declared | one dial site, `internal/prusalink`; one egress entry, §3.1 | `TestEveryDialIsDeclared` (source walk) |
| R4 the declared space enforced where the connection is made | §11.2's table, `CheckRedirect` refusing every 3xx, validated at start and before every pass | `TestURLValidation` (zero connections per refused form), `TestRedirectRefused` |
| R5 `sends` names the data | §3.3: credentials and the header, the path, the head bytes with the deep read off, the whole file when on, the picture, the deletion | the field-by-field mapping in §3.3 against §11's reads |
| R6 every declared cap enforced | 64 KiB head, 25 rows, 300/200 characters, `enrich_gcode_daily_mb` per printer per day, one temporary file | `TestHeadReadStopsAtBlock`, `TestPageClamp`, `TestManifestEgressWithinCeilings`, `TestBudgetPerPrinterPerDay` |
| R7 every non-GET route checks the caller and declares the action | `mutating(...)` in `routes.go`; `operate_resource` under `checks:` | `TestEveryMutatingRouteAsks`, `TestViewerIsRefusedAndNothingChanges` (store hash unchanged) |
| R8 every read answers as the caller | `visible(r)` and `ListParams{Principal: …}` at every call site; `fleet` is the only package that calls `List` | `TestReadsSeeCallerFleet` (2 for A, 1 for B, every reading route) |
| R9 invisible equals nonexistent | one `resolvePrinter(ctx, r, …)` taking the principal; one fault `PRINTER_NOT_FOUND` | `TestInvisibleIs404`, byte-comparison of status, code and body on every parameterised route |
| R10 filtering is total | totals, `materials`, `printers`, index lines, `/status` rows and totals all computed over the caller's visible **and enabled** set | `TestFilterIsTotal` (the number `2` everywhere) |
| R11 a mutation's body is a read | `POST /printers` answers `PrinterList`; `POST /print` answers the state read back; `POST /reindex` answers the enabled set | the same three tests, plus `TestPrintReadBack` |
| R12 fail closed | `NO_PRINCIPAL` / `FLEET_UNAVAILABLE` / `ACCESS_UNKNOWN`; a failed question is never cached | `TestNoPrincipalRefuses`, `TestHostErrorRefuses` |
| R13 the UI is not a security boundary | every control maps to a route in §9.1; `/status` and `/reindex` carry no control and are still registered and checked | the §9.1 → `ui/src/api.ts` mapping, and the viewer test at every mutating route by direct request |
| R14 a write touches only visible targets | `/printers` and `/reindex` resolve as the caller and refuse an out-of-set target before anything is written | `TestReindexOnlyVisible`, `TestToggleOnlyVisible` |
| R15 never fetch an address from the request | no request field is an address: `prusalink_url` is an option, and a body/query names a path or a printer id only | `TestNoAddressFromRequest` (a body carrying `{"address": …}` is ignored, and the fake listener records nothing) |
| R16 manifest prose is a claim about behaviour | §3.2's declaration-to-call-site table | `TestManifestDeclarationsResolve`, `TestNoEventsPublished` |
| R17 release notes for the installer | §16.3's list | `grep -niE 'reviewer\|finding\|round [0-9]\|resubmi' docs/release-body-0.1.0.md` empty |
| R18 the version moves in both halves | four equal strings | `TestManifestAndBinaryVersionsMatch`, plus the tag check at submission |

---

## 20. What is left open

1. **R-1, the preview's source** — the one place a locked requirement names a mechanism the SDK does not
   carry. The design's substitute is implementable today; whether that is acceptable, or whether the
   requirement waits for a `deviceapi` thumbnail call, is the operator's call.
2. **R-2, PrusaLink's long-name resolution** — one probe on the reference printer closes it before the
   first build, and the design's resolve step keeps a wrong guess from becoming a wrong absence.
3. **The per-file ceiling's exact number** — this design skips a file larger than a whole day's budget,
   which is FR-83's rule; whether a second, smaller ceiling (a fraction of the day) is wanted is a product
   choice the documents do not make.
4. **The `state` word's source path** — `/state` on the device record's state tree is what the recon
   measured; a driver that publishes its state machine elsewhere would need the path added to the
   capture, which is data.
