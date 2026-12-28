# Data model — the indexed record per file

This document states every field the extension holds, where it comes from, and how it is derived. A
field that is not in this document does not exist; a screen that shows a value must name the field
here, and a field here that no screen shows must be listed in §13 as deliberately unshown.

The model has five parts: a **file record** per file on a printer's storage, a **history record** per
print job, a **folder record** per folder read at least once, a **raw metadata document** per file
version whose content has been read, and one **index document per enabled printer** (§11) holding the
first three. The enabled printers themselves, and the two name lists of §3, are small data files beside
them. The live printer state the left pane shows is held in memory and stored nowhere (§11.1).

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
| 4 | Connect device thumbnail route | The preview the printer renders from the file, as a PNG or a 404. Relayed by the module's own `/thumbnail` route, which is what decides what a viewer sees (§6). | Nothing else: it is the printer's rendering, not the file's content. |
| 5 | PrusaLink head read (`.bgcode`, on by default when configured) | Every key in the file's text metadata block. | Nothing for a plain `.gcode` file. |
| 6 | PrusaLink full read (`.gcode`, operator-enabled) | Every `; key = value` comment, the whole `prusaslicer_config` block, and a tool-change count. | Nothing from a `.bgcode` file, and nothing at a price below the whole transfer. |
| 7 | The host's device record and job rows | The printer's own state word, its `connected` flag, its model and firmware, and the running job's progress and times — the live values of §11.1. | Nothing about a file's contents, and nothing that stays true for long. |

**Precedence.** A value known from a higher source is never replaced by a lower one. The listing wins
for size, date and names; the name wins over PrusaLink for material, nozzle, layer height, model and
estimated duration; PrusaLink fills only blanks and its disagreements are kept under their own keys
(§7.5). Every value records which source it came from.

## 2. The file record

One record per printer and file path. Folders are recorded separately (§10) and are never results.

| Field | Type | Source | Derivation |
| --- | --- | --- | --- |
| `printer_id` | string | index | The device id of the printer this record belongs to. Part of the identity (§9). |
| `printer_name` | string | host device record, at read time | The instance's name for that printer, refreshed on each completed sweep. Display only; a rename never changes a record's identity. |
| `path` | string | listing `path` | Verbatim and **without a leading slash** — `usb/rich/fence/FENCEP~1.GCO`. Part of the identity (§9). |
| `folder` | string | listing `path` | The listing `path` with its last segment removed, mount segment kept, and **no leading slash** (`usb/rich/fence`). A file at the storage root has folder `usb` — the mount — never an empty string, and never a leading `/`. |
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
| `has_thumbnail` | enum `unknown` / `present` / `absent` | thumbnail route, details page only | A **cached hint**, learned the first time the details page asks that printer for the image; `unknown` until then. It lives **in memory** and is never written into the index document (§6). Never probed during indexing and never probed to fill a grid page. |
| `times_printed` | integer | history | Count of distinct **terminal** job ids joined to this file after dedupe (§4.1, §5). A job that is printing now is not counted. |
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
- A token matching `^([0-9]+d)?([0-9]+h)?([0-9]+m)?([0-9]+s)?$` with **at least one component** is a
  **duration-shaped token**, and its value is the estimated duration in seconds. **Any** token may be
  the duration, not only the last one, because a suffix after the duration is common
  (`…_0.1mm_PLA_MK4IS_11h41m_bed1.bgcode`). When more than one token is duration-shaped, the one
  nearest the end of the name is the estimate and the others stay name text.
- The material is a token in the material list (below). Where the name follows the slicer's own order —
  nozzle, layer height, material — the token immediately after the layer-height token is taken first,
  and the list decides only when the positional token is not the material.
- A token matching a known printer-model family is the printer model; `MK4IS` is `MK4` plus the
  `IS`/`IS+` input-shaper suffix, and `MK3.9`/`MK3.5` are their own entries, not `MK3` variants.
- Every field not found is null. Nothing is inferred from the file size or the print history, and a
  name with no duration-shaped token yields **no estimate** rather than a guess.

**The two lists are data, not code.** `material` is matched against a list held as data in the module's
data directory (§11), seeded with PLA, PETG, ASA, ABS, TPU, PC, PVB, HIPS, PVA, **FLEX** and compound
forms such as `PLA+`. FLEX is in that seed because 83 files on the reference tree state it; before it
was added those files read an em dash in the Material column and fell into the `not in file name`
filter bucket while their names plainly carried a material. A material missing from the list is not an
error — the file reads `not in file name` until the list is extended — and extending the list needs no
release, because it is data.

`printer_model` is matched against a second list on the same footing, seeded with MK3, MK3S, MK3.9,
MK3.5, MK4, MK4S, MINI, COREONE and **XL**. It grows the same way, and the reference tree's three gaps
— XL, MK3.9 and MK3.5 — are exactly what a closed code list produces.

Files that do not follow the convention — firmware `.bbf`, `BOOT.BIN`, hand-renamed files — keep all
slicer fields null, are still indexed, and rely on a content read (§7) if the operator has enabled
one.

## 4. The history record

One record per job row returned by the server's job history for the indexed printer, after dedupe.

| Field | Type | Source | Derivation |
| --- | --- | --- | --- |
| `job_id` | string | job row `id` | **The job's own identity: the version 7 UUID the host gives each print (`Job.ID`). The dedupe key.** Not the printer's job number, which a machine reuses after a reset. |
| `started` | timestamp, UTC | job row | Verbatim. |
| `ended` | timestamp, UTC or null | job row | Verbatim. |
| `state` | string | job row | The printer's own state word for the job, e.g. `PRINTING`, `FINISHED`. |
| `outcome` | enum | job row | `finished`, `failed`, `cancelled`, `unknown`. `unknown` means *the server does not know how it ended* and is never rendered as a failure. |
| `duration_seconds` | integer or null | derived | `ended − started`, and **null when `ended` equals `started` or either is absent**. A zero-length record carries no duration and never contributes to a total. |
| `printer_path` | string | job row `path` | Verbatim, the printer-side path with the 8.3 name and a leading `/usb/…`. |
| `display_name` | string | job row | Verbatim. |
| `matched_path` | string or null | derived | The file record this job belongs to, or null when nothing matched (§4.2). |
| `match_kind` | enum `folder+short` / `display` / `none` | derived | Which rule matched. |
| `device_job_id` | string | job row `device_job_id` | The printer's own job number, shown and never keyed on: it is what the printer's screen displays, and it is **not unique** — a machine reuses its numbers after a reset. The details history grid's *Job* column shows this value. |

### 4.1 Dedupe rule

- Rows are grouped by `job_id` — **the host's UUID for the print**, not the printer's job number. The SDK
  says of the number that "it is not unique: a machine reuses its numbers after a reset", so keying on it
  would merge two different prints into one record and make `times_printed`, `last_printed_at`,
  `last_duration_seconds` and `total_print_seconds` wrong at once. The number is kept as `device_job_id`
  and displayed; the UUID is the key (DSG-04). One `job_id` produces one record.
- The rows are read **paged, and completely, before this rule runs**: the job-history call answers 50 rows
  by default with no total, so a single call would dedupe — and aggregate — over a fraction of a printer's
  history. Every page is read until the cursor comes back empty (DSG-05).
- When a group holds both a terminal row and a non-terminal row, **the terminal row wins**: a row whose
  `outcome` is `finished`, `failed` or `cancelled`, or whose `state` is not `PRINTING`, replaces one that
  reads `PRINTING` with `outcome: unknown` and `ended == started`. That shape is a phantom row the
  history feed repeats for a job that already ended, and counting it would tell the operator *I don't
  know how it ended* about a print that plainly did.
- When a group holds only non-terminal rows, it is kept in the history grid with no duration and
  `outcome: unknown`, but it does **not** increment `times_printed` and does **not** set
  `last_printed_at`: those count terminal jobs only, so the number means what a reader assumes. A job
  printing right now is shown as printing on its own page and moves the count when it settles (FR-38).
- Dedupe never merges two different `job_id`s, however identical their fields. Two prints of one file
  are two jobs, and a file printed six times reads as six.

### 4.2 Join rule

Listing paths carry **no** leading slash (`usb/rich/fence`); job paths carry one and use 8.3 names for
every segment (`/usb/RICH/FENCE/FENCEP~1.GCO`). The join therefore normalises, and it does so in this
order:

- **Primary:** `casefold(trimprefix("/", dirname(job.printer_path))) == casefold(folder)` **and**
  `casefold(last segment of job.printer_path) == casefold(short_name)`. On the measured set this
  resolved 104 of the 107 rows. Raw equality resolved none, and case-insensitive equality on the whole
  path resolved none either, because of the leading slash.
- **Fallback:** case-folded `display_name`, for rows the primary rule missed. The fallback exists for
  one measured shape: a job path whose **directory** is itself an 8.3 name —
  `/usb/ALEXAN~1/67_KIN~1.GCO` — so its directory cannot be compared with a real folder name at all.
  Both measured exceptions are of that shape.
- The fallback is never the primary key: `display_name` alone is not unique on the measured tree —
  three names were each shared by two files — so a display-name match with more than one candidate is
  left unmatched rather than assigned to the first.
- A row that matches nothing — the file was deleted or renamed after the print — stays in the history
  with `matched_path: null` and is a legal state, not a failure. Its count appears once, as the fixed
  line on the Explorer's count area (FR-21); no file's page shows another file's rows.
- The join never crosses printers: a job row belongs to the printer it was listed for, and a row from
  one printer's history is matched only against that printer's files.
- In the measured order: 107 rows dedupe to **102 distinct job ids**, which join to **53 files**. The 102 was
  measured under the printer's job number; it is re-derived under the UUID key on the same 107 rows during
  the acceptance run and recorded in `docs/acceptance-0.1.0.md`. If the number changes, this figure is
  corrected — the key is not.

## 5. Derived aggregates

`times_printed`, `last_printed_at`, `last_outcome`, `last_duration_seconds` and
`total_print_seconds` are computed from the deduped, joined history once per index build, never at
render time.

- `times_printed` counts **terminal jobs**, not rows, and not distinct durations. A running job is not
  counted; it is shown separately as *printing now* (FR-38).
- `last_printed_at` is the newest `started` of a terminal job, and that row is also the first row of the
  details page's history grid.
- `last_duration_seconds` prefers the newest job that carries a duration, so a phantom row at the top
  of a file's history does not blank the duration of the print that ended before it.
- `total_print_seconds` sums only durations that exist. A file with three zero-length records and one
  8h 44m record reads as 8h 44m total, not as four prints averaging two hours. It is kept deliberately:
  it answers a question the operator asks — how much machine time this file has cost — it costs one
  addition per joined job, and every duration it sums is already in the record. It is a decision, not a
  leftover, and a later reader should not delete it as one.
- None of the five is inferred from the estimated duration in the file name.

## 6. Thumbnail presence, and who decides it

- **The browser's own image request decides presence.** A placeholder appears when that request comes
  back 404 or the image fails to load — exactly the FR-32 behaviour — so nothing in the module waits on
  a probe to decide what to draw.
- **The module serves the picture first, from `GET /thumbnail?printer=&path=` (FR-91):** it checks that the
  caller may **view** that printer, fetches the picture from the same printer's PrusaLink as the module —
  which holds the per-printer operate grant — and relays the bytes in the response. That route exists
  because a viewer holds only `observe`, and the preview is one of the operator's explicit requirements.
- **Where PrusaLink is not configured for that printer, the module answers `PREVIEW_UNAVAILABLE` and the
  browser asks the host's device thumbnail route directly, with the caller's own session** (PMC-02): an
  operator sees the picture, and a viewer sees a placeholder naming the reason — the operator permission on
  that printer, or a PrusaLink connection. The module never proxies that request and never sees the bytes.
- **Only a 404 from the source, after a successful resolve, means *no picture*.** A 5xx or a timeout is a
  failure, never an absence: `has_thumbnail` stays as it was and the page draws the failure placeholder.
- **No image bytes are stored.** Not in the index, not on disk, not in a log: the image is held only for
  the in-flight response.
- `has_thumbnail` is a **cached hint**, learned the first time the details page asks, and never a value the
  grid depends on. It is `unknown` until then, it lives **in memory** behind its own mutex, and it is never
  written into `index.json`: a read route that rewrote the published document would break FR-97's immutable
  snapshot and rewrite a ~1 MB index up to 25 times per page view (DSG-11).
- Nothing is probed while indexing: probing 1,248 files would add 1,248 requests to a walk that already
  costs 476, for a value only the visible rows need. A page view issues at most the 25 image requests
  the browser itself makes, and none of them is the module's (NFR-4).

## 7. Deep metadata from inside the file

This is the data-greed half of the model. It is a map, not a schema: whatever keys the file carries are
kept, and a key the module has never heard of is stored and shown like any other.

### 7.1 What a `.bgcode` file carries, as measured

Magic `GCDE` at offset 0, then a file metadata block, printer and print blocks, then a **picture**,
then the slicer block (a flat map of key to string, or a JSON document), then the G-code block. The order
matters: the pictures come **before** the slicer block, so a chain is each file's own prefix and on the
reference stick it runs from **42 KB to 256 KB, median 177 KB** — 256 KiB capturing 445 of 661 versions
whole (PMC-09), which is why the cap is 1 MiB (PMC-11). One measured file whose chain was short still
ended at offset 42,257 of 43,272,675. The blocks carry `printer_model`,
`filament_type` per extruder, `nozzle_diameter`, `layer_height`, filament used per extruder and
`estimated printing time`.

It did **not** carry the printer-settings block, so settings such as `support_material`, `brim_width`
and `fuzzy_skin` are not guaranteed to be present in a `.bgcode` head. The page says which keys it has;
it never implies that a missing support setting means no supports.

### 7.2 What a `.gcode` file carries, as measured

PrusaSlicer 2.9.x writes an ASCII file whose **head** is only the `; generated by PrusaSlicer …` line
plus embedded thumbnails — 71,344 bytes on a measured 155 MB file. The head is the generator line and
the pictures, not the model, and the tree's largest file is 690.8 MiB (NFR-14), so the head is the cheap
end of any file. The useful part is the **tail, roughly the last 16.6 KB**:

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

One JSON document per file version, in `module-data/<name>/printers/<device id>/meta/`, named from the
file's version:

| Key | Contents |
| --- | --- |
| `schema_version` | Integer. A newer document is refused by name. |
| `printer_id`, `path`, `version` | Which printer's file version this describes. |
| `read_at`, `read_bytes` | When the read ran and how many bytes it consumed. |
| `source` | `prusalink-head` or `prusalink-file`. |
| `complete` | False when the read was cut short; a partial document is kept and marked, never presented as whole. |
| `saw_gcode` | A `.bgcode` head read only: true when the block chain reached the first G-code block, which is the marker that everything before it has been read. **The order the writer produces is not metadata-then-pictures:** the file, printer and print blocks come first, then the pictures, then the slicer block with the several hundred settings this module exists for, then the G-code block. So a picture is not the end of the metadata and the G-code block is the only proof the prefix is whole (PMC-08). |
| `comments` | The key-to-value map from `; key = value` lines outside the config block. |
| `config` | The key-to-value map from the `prusaslicer_config` block. |
| `duplicates` | Keys that occurred more than once, with their count. |
| `tools_used`, `tool_changes` | Only from a full read. |
| `sha256` | Only from a full read: the hash computed while the file streamed past (§7.6). |

These documents are loaded **on demand** by the details route and are never resident as a whole. The
file record carries only `config_state`, `config_keys`, `tool_changes`, `tools_used` and `raw_doc`, so
the grid and the page can say whether a deep read exists without touching disk. A document whose
version no longer exists is pruned at the next build.

**What counts as a read (PMC-08).** A document is *whole* when its parse is the whole of the metadata
the file carries: for a head read, `saw_gcode` — the walk reached the first G-code block, so the slicer
block behind the pictures has been read too; for a whole-file read, `complete`. A chain that stopped
short has keys and does not have all of them — the 24 keys of the file, printer and print blocks are
what a head answers for a file whose chain is longer even than the ceiling — which is why it is
not a read. Only a whole document counts as the read of that version. A version whose document is not whole
is not read: on the next pass the enrichment queue carries it again, its own page says the read stopped
before the metadata was whole, and after three attempts it is recorded as skipped with that sentence
rather than asked for on every pass for ever. The completed list is a cache of this answer, so a start
reconciles the two: a version it holds whose document is not whole goes back on the queue. That is what
lets a fixed reader reach files an earlier build stopped halfway through.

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
  module next starts. Free space is checked before the download begins and a download is refused unless
  **twice the file's own size** is free on the volume (NFR-14); a file that cannot be made room for is
  skipped rather than filling the disk, and one larger than a whole day's budget is not started at all
  (FR-83).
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
14.5 GiB, but the deep read touches only its `.gcode` files: **571 files, 10.04 GiB, about 23.4 hours of
the printer's own time** — about 22 days elapsed at the default budget. The head read is a different
order of magnitude altogether: **666 versions, each paying its own 42–256 KB prefix, 233 MiB and about
forty minutes measured**, once per file version. Both reads pause while a print is running.

**The two reads, and their caps.**

| Read | Scope | Bytes | Time | Cap |
| --- | --- | --- | --- | --- |
| Head | `.bgcode` only | ≤ 1 MiB, and in practice each file's own prefix: 42 KB to 256 KB, median 177 KB | 661 of 667 read whole at 1 MiB (388 keys each); the 256 KiB pass cost 233 MiB / ~40 min, the 1 MiB re-read 219 requests / 69 MB | 1 MiB, one at a time, closed as soon as the walk reaches the G-code block; pauses while a print runs. The cap is a ceiling, not a cost — see the measurement below |
| Full | `.gcode`, only with `enrich_gcode_full_read` | the whole file | 383 s for 49 MB; 571 files / 10.04 GiB / ~23.4 h of printer time, ~22 days at the default | `enrich_gcode_daily_mb` per **printer** per day (default 500 MB) — each enabled printer has its own queue and its own budget (FR-110) — one at a time, paused during a print, started only when the file fits the day's remainder, and a file larger than the whole budget is skipped (FR-83); the copy is deleted immediately after extraction and the SHA-256 is taken as the bytes pass |

**The head read's ceiling, measured (PMC-08; raised by PMC-09 to 256 KiB and by PMC-11 to 1 MiB).** The
writer puts the pictures between the print block and the slicer block, so a chain is each file's own
prefix. At FR-88's original 64 KiB, **7 of 659 `.bgcode` versions** fit: they read 59,187–60,218 bytes,
and the rest were still reading at the 65,536-byte ceiling with only the 24 keys of the file, printer and
print blocks. At **256 KiB**, **445 of 661 versions read whole**; their chains measure 41,782 bytes at the
shortest, 261,943 at the longest, the median at **176,930**, and the bands 7 under 64 KiB, 95 at 64–128,
172 at 128–192 and 171 at 192–256. That pass left **216** versions longer than 256 KiB — 213 of them
stopped exactly on the cap, which says their chains sit just past it — so the ceiling is now **1 MiB**.
It stays a ceiling rather than a cost because the read still closes at the first G-code block: a file
whose prefix already fitted costs exactly what it cost before, and only the files the old cap cut are
read further. **At 1 MiB the pass read 661 of 667 `.bgcode`/`.bgc` versions whole** — every one that has a usable path
through PrusaLink, 388 configuration keys each, median 379. It cost **219 requests and 69,330,334 bytes**
(the 216 versions the 256 KiB pass had cut). **Six files were not read**: their names carry `+` or
parentheses (`color_middle_+4.2_…`, `rims_car+wheel+v1_2_…`, `hard-hat-hanger-for-2019-ram-1500-v2(1)_…`)
and PrusaLink answers `the printer has no such path` (404) for them, so the version is recorded as skipped
with that sentence and stays in the queue as a dead path. A version longer even than 1 MiB would still be
asked three times, marked and skipped; none on this stick is. The 256 KiB pass measured 233 MiB and about
forty minutes — not the 100 MB and ten minutes the first estimate projected.

**The full read is best effort by design**: it is off unless the operator enables it, it stops at its
daily budget and resumes at the next window, it remembers which file versions it completed so a
restart does not re-read them, it pauses while a print is running, and a version that changes is
re-queued. A file it has not reached shows `config_state: none` and the page says so. **A remembered
version is one whose document is whole** (§7.4): a version whose stored document is not — a read cut
short, or a head read that stopped before the metadata prefix — is queued again rather than remembered
as done (PMC-08).

**A whole-file SHA-256 is a by-product, never a reason to fetch.** A full read hashes the bytes as they
pass (§7.6); nothing else produces one, and a file that has not been read to its end has no hash. §14
records why a hash is never the purpose of a download.

## 9. Identity and change rule

**A file version is its path plus its size plus its modified time, on one printer.** Identity therefore
has four parts — `printer_id` and those three — and the same path on two printers is two files, never
one.

- Two listing entries are the same version when all three are equal. A difference in either size or
  modified time is a **new version**: the record keeps its `path`, its raw document is dropped and
  re-queued, and name-derived fields are recomputed from the new display name.
- `modified` alone is not enough: a copy that preserves the timestamp is a different file with a
  different size, and a rewrite that preserves the size is a different file with a different time.
- Deletion is not detected by timestamps. Entries carry no revision or generation, so a removed file
  simply stops appearing. **A folder's rows are replaced wholesale by a completed read of that folder** —
  never merged on modified time, never removed because a timestamp looks old — and only while that
  printer's storage is mounted (FR-93).
- A row carries `folder_read_at`. A folder whose last read failed keeps its previous rows and their
  previous timestamp; it is never emptied by a failure, and a failed read is never recorded as an empty
  folder.
- Folder renames appear as a new folder with the same files and the old folder's removal, both from
  completed reads.

## 10. Folder records

One row per folder **per printer**: `printer_id`, `path`, `read_at`, `entries_seen`, `complete`,
`attempts_this_pass`.

`complete` describes the **current attempt**, never the stored rows: it is false while a read is in
progress, and while the answer is an empty item list carrying a reading flag (FR-61). The rows a folder
contributes always come from its **last completed read**, so a folder that completed once and is
re-reading keeps its rows and `complete: false` empties nothing. A folder that has never completed a
read contributes no rows and is never recorded as empty. The folder count, the progress line and the
daily sweep all come from this table.

## 11. The index documents — one per printer, one generation at a time

**One document per enabled printer per generation**, in the module's data directory
(`module-data/<name>/printers/<device id>/gen/<n>/index.json`), written atomically through a temporary
file. The generation a printer is read from is named by `printers/<device id>/current.json`, and §15
states the whole layout: a nightly rebuild writes a new generation and swaps the pointer, so this
document is never edited in place by a rebuild.
They are never merged: a printer's document is replaced only by that printer's own completed reads, and
one printer's failure never touches another's (FR-109).

| Key | Contents |
| --- | --- |
| `schema_version` | Integer, per document. A document written by a newer release is refused by name rather than half-read, and refusing one printer's document never stops another's from loading. |
| `printer` | That printer's id and name. A `printer` setting that excludes a device removes its document. |
| `walk_state` | `idle`, `walking` or `backoff`, with the attempt count and the time of the last attempt — the scheduler's own record for this printer (FR-110). |
| `built_at`, `completed_at` | When this printer's current build started, and when its last full sweep completed. |
| `folders` | The folder records of §10, for this printer. |
| `files` | The file records of §2, one per path on this printer. |
| `history` | The deduped history records of §4 for this printer. |
| `history_unmatched` | Count of this printer's history rows with `matched_path: null`. |
| `enrich_queue` | This printer's file versions still to be deep-read, in order, with the bytes spent so far today. **Held in `printers/<id>/enrich.json` beside the index, not in it**, and written by the enrichment worker alone: two whole-document writers on one file is a race with no defined winner, and one writer per document is the only version that is safe (DSG-12). The snapshot carries a copy for answers. |
| `storage_state`, `connection_state` | `mounted` / `absent` (FR-93) and `connected` / `not answering`, as last observed. |

Beside the index documents sit the module's own small files, none of which is an index: `enabled.json`
(the enabled flag per device id, FR-108 — **absence means enabled**, and only an operator's "off" is ever
written, so an empty data directory indexes every printer the caller can see), `materials.json` and
`printer-models.json` (the two name lists
of §3), and each printer's `meta/` directory (the raw documents of §7.4).

**A `printer` setting that excludes a device removes that printer's document**, and the removal happens at
start-up after the settings are decoded — one log line per removed document — so a narrowed setting cannot
leave an excluded printer's rows being served (FR-77).

Size, for the measured tree: 1,248 file records at roughly **500 bytes each** is under 1 MB of JSON and
a few MiB resident after decode — **per printer**. NFR-1's 48 MiB ceiling covers the sum across every
enabled printer, which is why the measurement is repeated with the number of printers enabled (FR-112).
The raw metadata documents live beside the index documents, one per read file version, and are part of
no index.

### 11.1 The live state — held in memory, never persisted

The left pane and the details page's state line need values that are stale the moment they are written,
so they live for the length of a response and are stored nowhere:

| Value | Where it comes from | Why it is not in an index |
| --- | --- | --- |
| Printer name, model, firmware | the host's device record | changes without any file changing |
| `connected` | the host's device record | "not answering" is a fact about right now |
| The printer's own state word | the host's device record | it is the printer's word, not the module's |
| The running job: id, file path and name, progress, elapsed, remaining | the host's job row for the running job, plus the job events of FR-64 | a stored progress figure is a wrong progress figure |
| The `printing now` marker beside a count | the same job row | the count itself stays the index's own |

`/live` and `/printer-state` answer from these and from the index; they read no printer's folders and run
no enrichment (FR-105). **`/live` answers with the printer record, the running job, and the file's
identity only** — `printer_id`, `path`, `version` — so the left pane fetches the file's groups, slicer
configuration and history from `/file` once per version rather than 24 times a minute (DSG-13). A value the
host does not report is not invented: the pane says it is not reported.

## 12. Measured live facts (background)

Measured against one live instance and one MK4 printer during programme research. These are the
numbers the design and the budgets are built on, not targets.

**The tree.** 1,248 files across 341 folders (root included), 14.5 GiB, four levels deep. The largest
single file is **690.8 MiB** (`usb/taran/MECCA_full_bed_0.4n_0.1mm_PLA_MK4IS_3d3h43m.gcode`,
724,381,206 bytes) — about 90 minutes of a single download at the measured speed, and 1.4 days of the
default daily budget.

**The file-name convention, counted.** Of the 1,248 names, 1,207 carry a duration-shaped token once days
are allowed (`3d3h43m`, `1d11h17m`) and 1,178 carried one under the older grammar that stopped at hours;
20 more have a duration that is followed by a suffix (`…_11h41m_bed1.bgcode`) and so are not the last
token; 21 carry no duration anywhere and correctly read null. The material set reaches 1,230 files once
**FLEX** is included — 83 files state it — against 1,149 without it. Nine of the ten largest files carry
a day component, which is why the missing day unit cost the flagship files their estimate.

**A full folder walk.** 476 listing requests at about one second spacing, roughly 15 minutes wall
clock. Per request: median 0.38 s, worst 1.35 s, 0.44 MB of JSON in total. 93 of the 476 responses
(19.5%) were answered from the server's cache at about 6 ms each. The printer's own directory read,
not the network, sets the pace.

**The reading flag.** On the same walk, 135 of the 476 responses carried a flag saying the folder was
being read and returned an empty `items` array: 96 on the first attempt, 75 of those cleared on one
re-read, 3 on a third, and 18 folders were still reading after three attempts and only answered on a
later pass. **An empty item list with that flag is not an empty folder** (FR-61). `refresh=true` is the
costly call — it puts a request on the printer's wire — and is never used while a print is running.

**Print history.** 107 rows today, which dedupe to **102 distinct jobs over 53 files** — five of the rows
are the phantom repeats of jobs that had already ended (§4.1). The primary join (case-folded folder plus
8.3 short name, after stripping the job path's leading slash) resolved 104 of the 107 rows; the
display-name fallback resolved the remaining 3, both of them job paths whose directory is itself an 8.3
name. Raw equality resolved none and whole-path case-insensitive equality resolved none, because the
listing path has no leading slash and the job path has one. Display names alone are not unique: three of
them were each shared by two files.

**PrusaLink on the same printer.** Reachable on port 80 with HTTP Digest authentication; answers a
listing, a file download and thumbnails. No recursive listing, no metadata block and no size field in
a listing entry, no content hash, and HTTP Range refused. Serves at about 128 KB/s: one 49 MB file took
383 s. An early close of a download is clean — the first 64 KiB in about 0.35 s, printer healthy
afterwards. Its address is a private LAN address and is deliberately not written here: this repository
is public, and the port and the behaviour are what the design depends on.

**Inside the files.** A `.bgcode` file's metadata block chain is 42–256 KB on the reference stick
(magic `GCDE` at 0, the file/printer/print blocks, then the pictures, then the slicer block), so a
1 MiB head read captures the map and closes at the G-code block behind it. A
PrusaSlicer 2.9.x `.gcode` file's head is `; generated by …` plus thumbnails, 71,344 bytes on a measured
155 MB file, and everything useful sits in the last ~16.6 KB.

**What that decided.** The name convention plus the Connect listing plus the print history are the
primary sources, because they cost nothing per file. The `.bgcode` head read is cheap — 666 versions,
233 MiB, forty minutes for the whole tree — so it is **on by default** whenever PrusaLink is
configured, not an optional extra. A `.gcode` full read is the only way to the printer-settings block and
is therefore an explicit, off-by-default, budgeted background pass, with the budget **per printer** and a
per-file ceiling that keeps one 691 MiB file from eating a day and a half of a 22-day pass. A hash is
only ever a by-product of a read that was already happening for its settings, never a reason to
download.

## 13. What the record deliberately does not hold

- **A copy of any file.** A download is permitted for enrichment (§7.6) and nothing survives it: the
  temporary copy is deleted immediately after extraction, no content is served on a route, and no
  content is cached, copied to a host storage, or logged.
- **A content hash for a file that was not read.** `sha256` exists only where a deep read already
  happened, because producing it any other way means a download for no other purpose (§7.6).
- **A thumbnail image.** `has_thumbnail` is a cached hint and nothing more, held in memory; the module
  relays the picture from PrusaLink on its own `/thumbnail` route, or the browser fetches the host's device
  route itself when PrusaLink is unconfigured, and no bytes are stored either way (§6, PMC-02).
- **A fixed schema for the slicer configuration.** It is a map (§7.3). Adding a named field for one
  setting is a change to this document first.
- **The printer's live state.** Read for the left pane and the details page's state line, shown as the
  printer's own words, and never stored: it is stale the moment it is written (§11.1).
- **Anything the module invents.** No tags, no favourites, no "similar files", no guessed material from
  a print history row.

### 13.1 Held but deliberately not shown

FR-49 allows a field to be held without appearing on a screen, but only if it is named here. These three
are:

| Field | Why no screen shows it |
| --- | --- |
| `folder_read_at` | the age of the index is already stated once, in the index line; a per-row read time in a cell would be noise beside the modified date |
| `version` | it is the identity rule's own key (§9); it changes when nothing a reader cares about changed, so it is a storage fact, not a fact about the file |
| `raw_doc` | it is the name of a document on the module's disk, and its existence is already reported by `config_state` and `config_keys` |

## 14. Deferred, recorded so it is not rediscovered as a good idea

| Consideration | Why it is deferred |
| --- | --- |
| Fetching a file only to hash it | Nothing on either screen needs a hash as a value of its own; the identity rule (§9) already distinguishes versions. A hash is a by-product of a deep read, never a reason for one. |
| A hash of the file's metadata region only | Cheaper than the whole file, but PrusaLink refuses Range, so it still means transferring to the tail. Revisit if a future PrusaLink adds Range support. |
| A typed schema over the slicer configuration | Every slicer version renames and adds keys; a schema would drop what it does not know, which is the opposite of the requirement. A map with grouped presentation loses nothing. |
| Reading metadata from the Connect server's storages instead of the printer | That path reads files the *server* holds, not the ones on the stick. Most of this tree exists only on the stick. |
| A PrusaLink listing as a second source of truth | No recursion, no size, no metadata block: more requests to learn less than the Connect listing already says. |

## 15. Generations — the index as a build that is swapped in, not edited

Each printer's index is a **generation**: a directory of its own, built end to end beside the live one
and swapped in by one atomic write. A nightly rebuild that rewrote the live documents would answer
every request from a half-built tree for the length of a walk, and on the reference printer a walk is
minutes to hours (PMC-06, FR-120).

```
module-data/<name>/
  printers/<device id>/
    current.json                     the pointer: which generation is live
    staging.json                     present only while a rebuild is being built
    enrich.json                      the enrichment queue, per printer (not per generation)
    gen/1/index.json                 generation 1: the walk's document
    gen/1/doc.json                   generation 1: the scheduler's own record
    gen/1/meta/<version key>.json    generation 1: one raw metadata document per read version
    gen/2/…                          the next build, until it is swapped in
```

| File | Contents |
| --- | --- |
| `current.json` | `schema_version`, `generation` (the live one), `previous` (the rollback), `full_pass_at` (when the swap happened). Written atomically, which is the whole of the swap: nothing else moves. |
| `staging.json` | `schema_version`, `generation`, `started_at`. It exists only while a build runs, so "is a rebuild staged" is a file's presence rather than a flag that can go stale. |
| `gen/<n>/index.json` | §11's document, unchanged in shape. |
| `gen/<n>/doc.json` | The scheduler's own record for that generation: walk state, storage and the next sweep. |
| `gen/<n>/meta/` | §7.4's raw metadata documents, keyed by version. |
| `enrich.json` | The enrichment queue and the completed list, **per printer**: a version that survives a rebuild is not read again, which is what makes the deep tier continuous across generations. A version is on the completed list only while its `.json` document in `gen/<n>/meta/` says the read was whole (PMC-08); that document is the authority and the list is the cache, reconciled at the first pass after a start. |

**What a rebuild does, in order.** It takes the next generation number (one past every generation on
disk, so a number is never reused), creates the directory, and copies the previous generation's raw
documents **only where the version key still exists in the new tree** — a key is the path, the size and
the modified instant hashed, so a copied document is about exactly the bytes still on the stick. It
walks the tree into a fresh document, takes a fresh history snapshot, and lets head reads land in it
(the store writes a document into both generations while a build is staged, so a read that lands during
a rebuild is visible at once and is not lost by the swap). Then it swaps.

**What the live generation keeps doing.** It serves every request, and its event-driven folder reads
still apply to it. A folder the live pass re-reads during a build is queued for the build too, and the
build's record takes the live record's read state — `config_state`, `config_keys`, `raw_doc`, the hash
and the tools — where the version still matches. That is the carry-over: a print's own changes, and a
head read that finished minutes ago, survive the swap without being re-read.

**Rollback and prune.** The swap names the generation it replaced as `previous`, and
`current.json` points back at it with one write. Everything older than the live and previous
generations is removed after the swap: two are kept because one serves and one is the way back.

**Nightly completion** is three conditions and no more: the build's light walk is complete (every
folder it discovered has been read), its history snapshot has landed, and every eligible `.bgcode`
version in it has been head-read — read, or recorded as skipped for being larger than a whole day's
budget. The whole-file `.gcode` read is outside the definition because it is opt-in and budgeted (FR-121,
PMC-07).

## 16. The bridge record — five PrusaLink slots

A **bridge** is one PrusaLink address, its credential and the four working choices an operator changes.
Five exist. It is not a file record and it is not a printer record: it is the module's own knowledge of
how to reach a printer's own web interface, and it is answered as one document per slot.

| Field | Where it comes from | Shown as |
| --- | --- | --- |
| `slot` | 1 to 5 | the row's own number |
| `host` | the operator's `prusalinkN_url`, sanitised (§16.1) | the address, verbatim |
| `configured` | whether a value was set at all | an empty slot draws the hint instead |
| `user` | `prusalinkN_user` | the username |
| `password_set` | whether `prusalinkN_password` is non-empty | `password set` / `no password` — **never the value** |
| `state` | `empty`, `bound`, `unbound` or `refused` | the row's state mark |
| `status` | the sentence for that state | `no printer reports this address`, or the refusal's sentence |
| `reason` | the refusal's `code` and `sentence` when refused (§16.1) | beside the address |
| `printer` | the printer whose reported `lan_ipv4` equals `host` | the printer's name, never a link |
| `prefs` | `bridges.json` in the module's data directory | four controls |
| `suggested_host` | a visible printer's reported address no slot holds | the hint, with a copy button |

**The bind rule.** One address serves one printer: `host` is matched, case-insensitively after
sanitising, against each visible printer's reported `lan_ipv4`. A match binds the slot to that printer.
A host two slots name refuses the **later** slot with the earlier one's number in the sentence. A host
no printer reports is `unbound` — not an error — and binds on the first device answer that names it.

### 16.1 The address rule, and what is refused

The value is trimmed of whitespace, one leading `http://` is stripped, a trailing slash and any path are
dropped, the host is lower-cased, and an optional `:80` is removed. What cannot be removed without
changing which printer was meant is refused, and each refusal has its own code:

| Code | Refused because |
| --- | --- |
| `url-empty` | the value names nothing after trimming |
| `url-scheme` | the scheme is anything but `http` — **https included**, because stripping it would tell the operator a TLS address works |
| `url-port` | the port is not 80; a port is never normalised |
| `url-userinfo` | a username is inside the URL, and the credential is its own pair of settings |
| `url-query` | a query names a page, not a printer |
| `url-fragment` | a fragment names nothing on a printer |
| `url-host` | the host is neither an IPv4 literal nor a DNS-1123 host name |
| `url-duplicate` | another slot already holds this host, and the later slot is the one refused |

A dotted value that is not a quad — `10.0.0`, `10.0.0.256`, `10.0.0.0114` — is a legal DNS host name and
is accepted as one; the bind stage is what refuses a name no printer reports, which keeps the shape rule
to shapes and the printer rule to printers.

### 16.2 The per-bridge preferences

`bridges.json` at the module's data-directory root holds only what an operator changed:

```json
{"schema_version": 1, "bridges": {"1": {"enabled": true, "head_read": true, "full_read": false, "daily_mb": 500}}}
```

A slot the document does not name follows the manifest: `enrich_from_prusalink`,
`enrich_gcode_full_read` and `enrich_gcode_daily_mb`, and enabled when the slot has a usable address. An
empty slot, or one whose address was refused, cannot be switched on; the budget is clamped to 1 to 10240.
The per-printer index flag of FR-108 is a different question and lives in `enabled.json` — a bridge says
how to read a printer's files, the enabled flag says whether this extension indexes it at all.
