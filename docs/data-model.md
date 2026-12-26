# Data model — the indexed record per file

This document states every field the extension holds, where it comes from, and how it is derived. A
field that is not in this document does not exist; a screen that shows a value must name the field
here, and a field here that no screen shows must be listed in §13 as deliberately unshown.

The model has four parts: a **file record** per file on the printer's storage, a **history record**
per print job, a **folder record** per folder read at least once, and a **raw metadata document** per
file version whose content has been read. The index document in §11 holds the first three; the raw
documents sit beside it on disk and are loaded one at a time.

The operator's standing requirement is **data greed**: as much metadata as can be extracted from
Connect, from PrusaLink, and from inside the file itself — layer height, filament swaps and tool
changes, supports and support type, brim, fuzzy skin, and the rest of the slicer configuration — kept
raw and shown in full. §7 is that part of the model, and §8 is what it costs.

## 1. Sources, in the order they are trusted

| Order | Source | What it can answer | What it cannot |
| --- | --- | --- | --- |
| 1 | Connect device file listing | Which files exist, in which folder, with what size, modified time and read-only flag; the 8.3 short name and the display name. | Any slicer metadata. No content. |
| 2 | The file's display name | Material, nozzle diameter, layer height, printer model, estimated duration — when the name follows the slicer's convention. | Nothing for firmware files, hand-renamed files, or names that do not follow it. |
| 3 | Server job history | Every recorded job: when it started, when it ended, how it ended, and the path the printer used. | Material, filament, or any file metadata. Nothing for a job whose file has been deleted or renamed. |
| 4 | Connect device thumbnail route | Whether a preview exists, answered as 200 or 404. | Nothing else unless the image is fetched. |
| 5 | PrusaLink head read (`.bgcode`) | Every key in the file's text metadata block. | Nothing for a plain `.gcode` file. |
| 6 | PrusaLink full read (`.gcode`, operator-enabled) | Every `; key = value` comment, the whole `prusaslicer_config` block, and a tool-change count. | Nothing from a `.bgcode` file, and nothing at a price below the whole transfer. |

**Precedence.** A value known from a higher source is never replaced by a lower one. The listing wins
for size, date and names; the name wins over PrusaLink for material, nozzle, layer height, model and
estimated duration; PrusaLink fills only blanks and its disagreements are kept under their own keys
(§7.5). Every value records which source it came from.

## 2. The file record

One record per file path. Folders are recorded separately (§10) and are never results.

| Field | Type | Source | Derivation |
| --- | --- | --- | --- |
| `path` | string | listing `path` | Verbatim. Part of the identity (§9). |
| `folder` | string | listing `path` | The parent of `path`, verbatim, leading slash preserved. Empty for a file at the storage root. |
| `short_name` | string | listing `name` | Verbatim 8.3 name, e.g. `SKULL-~1.GCO`. Display only; never used to derive the extension. |
| `display_name` | string | listing `display_name` | Verbatim, e.g. `skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode`. |
| `size_bytes` | integer | listing `size` | Verbatim. Part of the identity. |
| `modified` | timestamp, UTC | listing `modified` | Verbatim. Part of the identity. |
| `read_only` | boolean | listing `read_only` | Verbatim. Shown on the details page; it never changes what the module offers, because the module offers no write. |
| `extension` | string | `display_name` | Lowercased text after the last `.` in `display_name`. **Never** from `short_name`, which mangles `.bgcode` to `.bgc` and `.gcode` to `.gco`. |
| `material` | string or null | `display_name`, then PrusaLink | §3, then `filament_type` from a metadata block when the name carried none. |
| `nozzle_mm` | number or null | `display_name`, then PrusaLink | §3, then `nozzle_diameter`. |
| `layer_height_mm` | number or null | `display_name`, then PrusaLink | §3, then `layer_height`. |
| `printer_model` | string or null | `display_name`, then PrusaLink | §3, then `printer_model`. |
| `estimated_seconds` | integer or null | `display_name`, then PrusaLink | §3, then the estimated printing time, converted to seconds. |
| `filament_g` | number or null | PrusaLink | Total filament used in grams from a metadata block or a `filament used [g]` comment; the per-extruder list lives in the raw document. |
| `config_state` | enum `none` / `head` / `full` / `failed` | derived | `head` when a `.bgcode` metadata block was read, `full` when a `.gcode` deep read completed, `none` while no read has happened, `failed` when the last attempt failed. This is what the details page reports, so "not read yet" is never drawn as "nothing there". |
| `config_keys` | integer | raw document | How many keys the raw document holds. Lets the page say "312 settings" without loading the document. |
| `tool_changes` | integer or null | deep read | Count of `T<n>` tool-change commands seen in a `.gcode` body. Null unless a deep read ran. |
| `tools_used` | integer array | deep read | The distinct tool numbers seen. Null unless a deep read ran. |
| `raw_doc` | string or null | derived | The relative name of the raw metadata document (§7.4), or null when none exists. |
| `sha256` | string or null | full read | The whole-file SHA-256, present only when a full download already happened for that file during the deep pass and was hashed as it was read (§7.6). Null otherwise, and never fetched just to be hashed. |
| `has_thumbnail` | enum `unknown` / `present` / `absent` | thumbnail route | `unknown` until asked once; then `present` on 200 or `absent` on 404 `core.storage/NO_THUMBNAIL`. Never probed during indexing (§6). |
| `times_printed` | integer | history | Count of distinct job ids joined to this file after dedupe (§4.1, §5). |
| `last_printed_at` | timestamp or null | history | `started` of the newest joined job. |
| `last_outcome` | enum or null | history | `outcome` of the newest joined job: `finished`, `failed`, `cancelled`, `unknown`. |
| `last_duration_seconds` | integer or null | history | `ended − started` of the newest joined job that carries a duration; null when none does. |
| `total_print_seconds` | integer | history | Sum of the durations of all joined jobs that carry one. |
| `folder_read_at` | timestamp, UTC | index | When the completed read that produced this row finished. |
| `version` | string | derived | `path` + `size_bytes` + `modified`, joined. §9. |

## 3. The file name convention

The slicer writes `<name>_<nozzle>n_<layer>mm_<material>_<model>_<duration>.gcode` or `.bgcode`:

```
skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode
           │    │     │    │     └── estimated duration  8h 44m
           │    │     │    └──────── printer model  MK4IS
           │    │     └───────────── material  PLA
           │    └─────────────────── layer height  0.2 mm
           └──────────────────────── nozzle  0.4 mm
```

Parsing rules, all applied to `display_name` only:

- The extension is stripped first. The remaining stem is split on `_`.
- A token matching `^[0-9.]+n$` is the nozzle diameter in mm.
- A token matching `^[0-9.]+mm$` is the layer height in mm.
- A token in the known material set (PLA, PETG, ASA, ABS, TPU, PC, PVB, HIPS, PVA, and compound forms
  such as `PLA+`) is the material. Matching is case-insensitive; the stored value is the token as
  written.
- A token matching a known printer-model family (`MK3`, `MK3S`, `MK4`, `MK4S`, `MINI`, `COREONE`, and
  the `IS`/`IS+` input-shaper suffix) is the printer model.
- A token matching `^[0-9]+h[0-9]+m$`, `^[0-9]+h$`, `^[0-9]+m$` or `^[0-9]+s$` is the estimated
  duration in seconds.
- The last token before the extension is the duration by convention; a name whose last token is not a
  duration yields no estimate rather than a guess.
- Every field not found is null. Nothing is inferred from the file size or the print history.

Files that do not follow the convention — firmware `.bbf`, `BOOT.BIN`, hand-renamed files — keep all
slicer fields null, are still indexed, and rely on a content read (§7) if the operator has enabled
one.

## 4. The history record

One record per job row returned by the server's job history for the indexed printer, after dedupe.

| Field | Type | Source | Derivation |
| --- | --- | --- | --- |
| `job_id` | string | job row | The device job id. The dedupe key. |
| `started` | timestamp, UTC | job row | Verbatim. |
| `ended` | timestamp, UTC or null | job row | Verbatim. |
| `state` | string | job row | The printer's own state word for the job, e.g. `PRINTING`, `FINISHED`. |
| `outcome` | enum | job row | `finished`, `failed`, `cancelled`, `unknown`. `unknown` means *the server does not know how it ended* and is never rendered as a failure. |
| `duration_seconds` | integer or null | derived | `ended − started`, and **null when `ended` equals `started` or either is absent**. A zero-length record carries no duration and never contributes to a total. |
| `printer_path` | string | job row `path` | Verbatim, the printer-side path with the 8.3 name and a leading `/usb/…`. |
| `display_name` | string | job row | Verbatim. |
| `matched_path` | string or null | derived | The file record this job belongs to, or null when nothing matched (§4.2). |
| `match_kind` | enum `folder+short` / `display` / `none` | derived | Which rule matched. |

### 4.1 Dedupe rule

- Rows are grouped by `job_id`. One `job_id` produces one record.
- When a group holds both a terminal row and a non-terminal row, **the terminal row wins**: a row whose
  `outcome` is `finished`, `failed` or `cancelled`, or whose `state` is not `PRINTING`, replaces one that
  reads `PRINTING` with `outcome: unknown` and `ended == started`. That shape is a phantom row the
  history feed repeats for a job that already ended, and counting it would tell the operator *I don't
  know how it ended* about a print that plainly did.
- When a group holds only non-terminal rows, it counts once with no duration and `outcome: unknown`. A
  file being printed right now therefore adds at most one to `times_printed`.
- Dedupe never merges two different `job_id`s, however identical their fields. Two prints of one file
  are two jobs, and a file printed six times reads as six.

### 4.2 Join rule

- **Primary:** case-folded `folder` + case-folded `short_name` against the job's `printer_path`
  directory and its 8.3 file name. This resolved 104 of the 107 measured rows.
- **Fallback:** case-folded `display_name`, for rows the primary rule missed. All 107 resolved with the
  fallback, over 53 distinct files.
- The fallback is never the primary key: `display_name` alone is not unique on the measured tree —
  three names were each shared by two files — so a display-name match with more than one candidate is
  left unmatched rather than assigned to the first.
- A row that matches nothing — the file was deleted or renamed after the print — stays in the history
  with `matched_path: null`, and its count is reported on the details page's history line so an
  incomplete record is visible as incomplete.

## 5. Derived aggregates

`times_printed`, `last_printed_at`, `last_outcome`, `last_duration_seconds` and
`total_print_seconds` are computed from the deduped, joined history once per index build, never at
render time.

- `times_printed` counts **jobs**, not rows, and not distinct durations.
- `last_printed_at` is the newest `started`, and that row is also the first row of the details page's
  history grid.
- `last_duration_seconds` prefers the newest job that carries a duration, so a phantom row at the top
  of a file's history does not blank the duration of the print that ended before it.
- `total_print_seconds` sums only durations that exist. A file with three zero-length records and one
  8h 44m record reads as 8h 44m total, not as four prints averaging two hours.
- None of the five is inferred from the estimated duration in the file name.

## 6. Thumbnail presence

- The index stores presence only: `unknown`, `present` or `absent`. No image bytes are stored.
- Indexing does **not** probe the thumbnail route. Probing 1,248 files would add 1,248 requests to a
  walk that already costs 476, for a value only the 25 visible rows need.
- The route is asked on demand for the rows a page shows, and the answer is remembered, so the second
  view of a page issues no requests for files already known `absent`.
- The image itself is fetched by the browser from the host's device thumbnail route, as the signed-in
  person, so file bytes never pass through the module.
- A 404 is `core.storage/NO_THUMBNAIL` and is the only answer that means *no picture*. A 5xx or a
  timeout leaves the value `unknown`, and the UI shows the placeholder without recording an absence.

## 7. Deep metadata from inside the file

This is the data-greed half of the model. It is a map, not a schema: whatever keys the file carries are
kept, and a key the module has never heard of is stored and shown like any other.

### 7.1 What a `.bgcode` file carries, as measured

Magic `GCDE` at offset 0, then a file metadata block, then a **text metadata block** (a flat map of key
to string), then a QOI thumbnail. On the files probed the whole chain ends at **offset 42,257**, so a
head read capped at 64 KiB captures all of it. The text block carried `printer_model`,
`filament_type` per extruder, `nozzle_diameter`, `layer_height`, filament used per extruder and
`estimated printing time`.

It did **not** carry the printer-settings block, so settings such as `support_material`, `brim_width`
and `fuzzy_skin` are not guaranteed to be present in a `.bgcode` head. The page says which keys it has;
it never implies that a missing support setting means no supports.

### 7.2 What a `.gcode` file carries, as measured

PrusaSlicer 2.9.x writes an ASCII file whose **head** is only the `; generated by PrusaSlicer …` line
plus embedded thumbnails — 71,344 bytes on a 155 MB file. The useful part is the **tail, roughly the
last 16.6 KB**:

```
; estimated printing time (normal mode) = 8h 44m 12s
; estimated printing time (silent mode) = 9h 02m 40s
; filament used [mm] = 1043.22
; filament used [cm3] = 2.51
; filament used [g] = 3.12
; filament cost = 0.06
; total filament used [g] = 3.12
; total filament cost = 0.06
; estimated first layer printing time (normal mode) = 1m 02s
; filament_type = PLA
; printer_model = MK4IS
; prusaslicer_config = begin
; layer_height = 0.2
; perimeters = 2
; fill_pattern = grid
; support_material = 0
; support_material_type = grid
; brim_width = 0
; fuzzy_skin = none
; fuzzy_skin_thickness = 0.3
; temperature = 215
; first_layer_temperature = 215
; filament_settings_id = "Generic PLA @MK4IS"
… (several hundred more lines)
; prusaslicer_config = end
```

The `prusaslicer_config` block is a `key = value` list between the `begin` and `end` markers. It is
the file's own record of how it was sliced, and it is what makes the details page a description of the
file rather than of its name.

### 7.3 Extraction rules

- A line matching `^;\s*<key>\s*=\s*<value>$` inside the config block is a **config key**. The same
  shape outside the block is a **comment key** (the `estimated printing time`, `filament used`,
  `filament_type`, `printer_model` lines above live there).
- Keys are trimmed and otherwise kept **verbatim**, including the slicer's own spelling
  (`support_material_type`, not a renamed field), so a future slicer version's keys need no code change.
- Values are kept as strings exactly as written. Parsing to numbers happens at render time and never
  replaces the raw string; a value the module cannot parse is shown as text.
- A key repeated in the block keeps its last value and records that it repeated.
- Per-extruder lists (`filament_type = PLA;PETG`, `filament used [g] = 12.3,5.6`) are kept as the raw
  string plus a split array under a derived key, so a multi-material file's per-tool figures survive.
- **Tool changes** are counted during a full read: every line beginning `T<digits>` (optionally
  followed by further G-code parameters) is one tool change, and the distinct numbers form
  `tools_used`. Two materials means at least one tool change; this is the only way the module learns
  that a file actually changes filament, and it exists only after a full read.
- Nothing is turned into a fixed struct at the top of the record. There is no boolean "has supports"
  field; there is `support_material` with whatever value the slicer wrote, and the page groups it.

### 7.4 The raw metadata document

One JSON document per file version, in `module-data/<name>/meta/`, named from the file's version:

| Key | Contents |
| --- | --- |
| `schema_version` | Integer. A newer document is refused by name. |
| `path`, `version` | Which file version this describes. |
| `read_at`, `read_bytes` | When the read ran and how many bytes it consumed. |
| `source` | `prusalink-head` or `prusalink-file`. |
| `complete` | False when the read was cut short; a partial document is kept and marked, never presented as whole. |
| `comments` | The key-to-value map from `; key = value` lines outside the config block. |
| `config` | The key-to-value map from the `prusaslicer_config` block. |
| `duplicates` | Keys that occurred more than once, with their count. |
| `tools_used`, `tool_changes` | Only from a full read. |
| `sha256` | Only from a full read: the hash computed while the file streamed past (§7.6). |

These documents are loaded **on demand** by the details route and are never resident as a whole. The
file record carries only `config_state`, `config_keys`, `tool_changes`, `tools_used` and `raw_doc`, so
the grid and the page can say whether a deep read exists without touching disk. A document whose
version no longer exists is pruned at the next build.

### 7.5 Provenance and disagreement

Every value group in a record is tagged with the source that produced it: `connect`, `filename`,
`prusalink-head`, `prusalink-file`, `derived`. A lower source never overwrites a higher one; when the
two disagree the higher one is the field and the lower one is kept under its own key in the raw
document, and the details page shows the disagreement rather than resolving it silently. A file whose
name says `PLA` and whose header says `PETG` is a file worth looking at, not a value to average.

### 7.6 The download, and what is kept from it

A download for enrichment is permitted. What the module may and may not do with it:

- **It may stream the file into memory** and extract as the bytes pass. For a `.gcode` file whose
  settings sit at the end, that means reading the whole stream and keeping only the tail window, the
  config map and the tool-change counts.
- **It may write the file to one temporary file** inside the module's own data directory when the
  content has to be walked more than once — a `.gcode` read that wants both a head and a tail pass.
  One temporary file exists at a time, and it is deleted **immediately** after the extraction,
  including on the error path. A file left behind by an interrupted download is removed when the
  module next starts. Free space is checked before the download begins; a file that will not fit is
  skipped rather than allowed to fill the volume.
- **Nothing is kept.** After the pass the module holds the extracted metadata document (§7.4) and
  nothing else. No file content is ever served on a route, cached for a later request, copied to a
  host storage, or written to a log.
- **The hash.** A full read computes the SHA-256 while the bytes pass, and that is the only way the
  module ever produces one. Because the value is a by-product of a download that was already
  happening, it is an optional field: absent for every file that was not read to its end, never
  fetched for its own sake, and never presented as an error when it is missing. It is not the identity
  key — the identity rule is §9 — and a future use for it costs no extra traffic.

## 8. PrusaLink: transport, cost and caps

**Transport.** HTTP Digest authentication, `http` only, port 80 only, host from the operator's option,
no userinfo in the URL, every redirect refused. The password is a secret option: never stored, never
logged, never rendered.

**What it does not have** (measured): no recursive listing, no metadata block in a listing entry, no
size field in a listing entry, no content hash, and no HTTP Range support. A `GET` whose body is closed
immediately after the response headers yields `Content-Length`, which is the only way to learn a size
through PrusaLink — and the Connect listing already supplies `size`, so the module never needs it.

**What it costs** (measured). About 128 KB/s served. One 49 MB file took 383 s. An early close works
cleanly: the first 64 KiB arrive in about 0.35 s and the printer is healthy afterwards. The tree is
14.5 GiB, so a full read of every `.gcode` is **tens of hours**.

**The two reads, and their caps.**

| Read | Scope | Bytes | Time | Cap |
| --- | --- | --- | --- | --- |
| Head | `.bgcode` only | ≤ 64 KiB | ~0.35 s per file | 64 KiB, one at a time, closed as soon as the text block is decoded |
| Full | `.gcode`, only with `enrich_gcode_full_read` | the whole file | 383 s for 49 MB | `enrich_gcode_daily_mb` per day (default 500 MB), one at a time, paused during a print; the copy is deleted immediately after extraction and the SHA-256 is taken as the bytes pass |

**The full read is best effort by design**: it is off unless the operator enables it, it stops at its
daily budget and resumes at the next window, it remembers which file versions it completed so a
restart does not re-read them, it pauses while a print is running, and a version that changes is
re-queued. A file it has not reached shows `config_state: none` and the page says so.

**A whole-file SHA-256 is a by-product, never a reason to fetch.** A full read hashes the bytes as they
pass (§7.6); nothing else produces one, and a file that has not been read to its end has no hash. §14
records why a hash is never the purpose of a download.

## 9. Identity and change rule

**A file version is its path plus its size plus its modified time.**

- Two listing entries are the same version when all three are equal. A difference in either size or
  modified time is a **new version**: the record keeps its `path`, its raw document is dropped and
  re-queued, and name-derived fields are recomputed from the new display name.
- `modified` alone is not enough: a copy that preserves the timestamp is a different file with a
  different size, and a rewrite that preserves the size is a different file with a different time.
- Deletion is not detected by timestamps. Entries carry no revision or generation, so a removed file
  simply stops appearing. **A folder's rows are replaced wholesale by a completed read of that folder**
  — never merged on modified time, never removed because a timestamp looks old.
- A row carries `folder_read_at`. A folder whose last read failed keeps its previous rows and their
  previous timestamp; it is never emptied by a failure, and a failed read is never recorded as an empty
  folder.
- Folder renames appear as a new folder with the same files and the old folder's removal, both from
  completed reads.

## 10. Folder records

One row per folder that has completed a read: `path`, `read_at`, `entries_seen`, `complete`.
`complete` is false while a read is in progress or was answered with an empty item list and a reading
flag; a folder with `complete: false` contributes no files, because its rows have not arrived. The
folder count, the progress line and the daily sweep all come from this table.

## 11. The index document

One JSON document in the module's data directory (`module-data/<name>/index.json`), written
atomically through a temporary file:

| Key | Contents |
| --- | --- |
| `schema_version` | Integer. A document written by a newer release is refused by name rather than half-read. |
| `printer` | The printer's id and display name the index was built for. A different `printer` setting invalidates the document. |
| `built_at`, `completed_at` | When the current build started and when the last full sweep completed. |
| `folders` | The folder records of §10. |
| `files` | The file records of §2, one per path. |
| `history` | The deduped history records of §4. |
| `history_unmatched` | Count of history rows with `matched_path: null`. |
| `enrich_queue` | The file versions still to be deep-read, in order, with the bytes spent so far today. |

Size, for the measured tree: 1,248 file records at roughly 500 bytes each is under 1 MB of JSON and a
few MiB resident after decode. The raw metadata documents live beside the index, one per read file
version, and are not part of it.

## 12. Measured live facts (background)

Measured against one live instance and one MK4 printer during programme research. These are the
numbers the design and the budgets are built on, not targets.

**The tree.** 1,248 files across 341 folders (root included), 14.5 GiB, four levels deep.

**A full folder walk.** 476 listing requests at about one second spacing, roughly 15 minutes wall
clock. Per request: median 0.38 s, worst 1.35 s, 0.44 MB of JSON in total. 93 of the 476 responses
(19.5%) were answered from the server's cache at about 6 ms each. The printer's own directory read,
not the network, sets the pace.

**The reading flag.** On the same walk, 135 of the 476 responses carried a flag saying the folder was
being read and returned an empty `items` array: 96 on the first attempt, 75 of those cleared on one
re-read, 3 on a third, and 18 folders were still reading after three attempts and only answered on a
later pass. **An empty item list with that flag is not an empty folder** (FR-61). `refresh=true` is the
costly call — it puts a request on the printer's wire — and is never used while a print is running.

**Print history.** 107 rows today, over 53 distinct files. The primary join (case-folded folder plus
8.3 short name) resolved 104 of the 107; the display-name fallback resolved the remaining 3, reaching
107 of 107. Display names alone are not unique: three of them were each shared by two files.

**PrusaLink on the same printer.** Reachable on port 80 with HTTP Digest authentication; answers a
listing, a file download and thumbnails. No recursive listing, no metadata block and no size field in
a listing entry, no content hash, and HTTP Range refused. Serves at about 128 KB/s: one 49 MB file took
383 s. An early close of a download is clean — the first 64 KiB in about 0.35 s, printer healthy
afterwards. Its address is a private LAN address and is deliberately not written here: this repository
is public, and the port and the behaviour are what the design depends on.

**Inside the files.** A `.bgcode` file's metadata block chain ends at offset 42,257 (magic `GCDE` at 0,
file metadata block, text metadata block, QOI thumbnail), so a 64 KiB head read captures the map. A
PrusaSlicer 2.9.x `.gcode` file's head is `; generated by …` plus thumbnails, 71,344 bytes on a 155 MB
file, and everything useful sits in the last ~16.6 KB.

**What that decided.** The name convention plus the Connect listing plus the print history are the
primary sources, because they cost nothing per file. A `.bgcode` head read is cheap and belongs in the
optional enrichment. A `.gcode` full read is the only way to the printer-settings block and is
therefore an explicit, disabled-by-default, budgeted background pass. A hash is only ever a by-product
of a read that was already happening for its settings, never a reason to download.

## 13. What the record deliberately does not hold

- **A copy of any file.** A download is permitted for enrichment (§7.6) and nothing survives it: the
  temporary copy is deleted immediately after extraction, no content is served on a route, and no
  content is cached, copied to a host storage, or logged.
- **A content hash for a file that was not read.** `sha256` exists only where a deep read already
  happened, because producing it any other way means a download for no other purpose (§7.6).
- **A thumbnail image.** Presence only; the browser fetches the image from the host.
- **A fixed schema for the slicer configuration.** It is a map (§7.3). Adding a named field for one
  setting is a change to this document first.
- **The printer's live state.** Read at the moment of a print start and shown as the printer's own
  state word; not part of the index, because it is stale the moment it is written.
- **Anything the module invents.** No tags, no favourites, no "similar files", no guessed material from
  a print history row.

## 14. Deferred, recorded so it is not rediscovered as a good idea

| Consideration | Why it is deferred |
| --- | --- |
| Fetching a file only to hash it | Nothing on either screen needs a hash as a value of its own; the identity rule (§9) already distinguishes versions. A hash is a by-product of a deep read, never a reason for one. |
| A hash of the file's metadata region only | Cheaper than the whole file, but PrusaLink refuses Range, so it still means transferring to the tail. Revisit if a future PrusaLink adds Range support. |
| A typed schema over the slicer configuration | Every slicer version renames and adds keys; a schema would drop what it does not know, which is the opposite of the requirement. A map with grouped presentation loses nothing. |
| Reading metadata from the Connect server's storages instead of the printer | That path reads files the *server* holds, not the ones on the stick. Most of this tree exists only on the stick. |
| A PrusaLink listing as a second source of truth | No recursion, no size, no metadata block: more requests to learn less than the Connect listing already says. |
