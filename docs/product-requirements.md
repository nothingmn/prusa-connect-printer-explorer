# Product requirements — prusa-connect-printer-explorer

Status: draft for programme-manager confirmation. No implementation exists yet.

This document states what the extension must do, what it must never do, and how each claim is
proved. It is written for the architect who design the module and for the reviewer who will hold the
submission to it. Every requirement is numbered and is either a test that can fail or a live
observation that can be repeated.

Companion documents: `docs/ui-specification.md` (the two screens, exactly) and
`docs/data-model.md` (the indexed record and where each field comes from).

---

## 1. Product purpose and problem statement

A printer's USB stick holds a thousand or more files across a few hundred folders, named by the
slicer with material, nozzle, layer height, printer model and duration baked into the file name. The
printer's own screen lists them one folder at a time, in whatever order the filesystem returns, with
8.3-truncated names for older firmware and no way to search, filter, sort or compare. Re-printing a
file that worked last month means remembering which folder it went into.

The Connect server can already list that tree over the network, folder by folder. It has no index,
no search, and no cross-file view of what has actually been printed and how long it took.

This extension builds one index of the tree, keeps it current, and serves a search-first page over
it: type part of a name, narrow by material or by when it was printed, sort, page, and start a print
from a row. It is a finder, not a file manager.

The constraint that shapes every design decision: the index is built from hundreds of listing
requests the printer itself paces, the process runs inside the Connect container under a memory
budget it declares, and reading a printer's folders costs a permission class an install does not
grant.

## 2. Target user

The person who owns or operates one Prusa printer on a Connect instance and prints from a stick that
they or a colleague filled over months:

- they know roughly what the file is called, or what material it was;
- they want to find it in seconds and start it, from a phone or a desktop browser;
- they are not the instance administrator, so the module must be usable by a viewer and honest about
  what a viewer cannot do;
- they will never want to move, rename or delete a file from this screen, because the printer's
  screen and the slicer already do that and a wrong click destroys a print they cannot recreate.

The secondary user is the instance administrator who installs the module and writes the per-printer
grant, and who needs to be told that step in one numbered line rather than discovering it from a
refusal.

## 3. Scope and non-goals

**In scope.** One printer per installation. A recursive index of that printer's own storage. A
search-first results grid with per-column filters, sorting and paging. A details page for one file
with its full print history. Starting a print, behind a confirmation. Print history and duration
aggregates read from the server's job history. Deep per-file metadata extracted from Connect, from
PrusaLink and from inside the file itself, with every raw field kept. Optional PrusaLink enrichment,
on by operator decision only.

**Not in scope, and not to be added without a new decision.**

- Downloading, deleting, renaming, moving, uploading or copying any file. There is no route and no
  control for any of these (FR-72).
- Browsing the server's own storages (`/api/v1/storages`). This module indexes the printer.
- Folders as navigable results, a tree view, or breadcrumb navigation. The flat, search-first grid
  replaces folder walking.
- More than one printer per installation (OQ-2).
- A second printer model's quirks, per-model layouts, or a device picker inside the page.
- Editing, uploading or validating G-code, and writing any file to the printer or to a host storage.
  A **download for enrichment is permitted** (FR-89): the module may fetch a file, extract what it
  carries and delete its copy immediately. Nothing is kept from it, nothing is served from it, and no
  content is ever cached for a later request or written to a log.
- Any telemetry, analytics, or connection to a service outside the operator's own network.
- Multi-user annotations, favourites, tags, or ratings. Nothing the module invents about a file is
  presented as if the printer reported it.

## 4. Data sources and what each yields

| Source | What it yields | Cost and limits |
| --- | --- | --- |
| Connect device file listing, `GET /api/v1/devices/{id}/files?path=` | One folder per call: `path`, 8.3 short `name`, `display_name`, `folder`, `size`, `modified`, `read_only`. No paging, no cursor, no `since`, no digest. | `observe` for the storage root only; any real folder path takes `operate`, which means the per-printer operator grant. Not paged: a folder arrives whole. An empty `items` array may mean "still being read" (see FR-61). |
| Slicer file-name convention | Material, nozzle diameter, layer height, printer model, estimated duration — when the name follows the convention. | Free: parsed from `display_name` at index time. Blank for firmware files and stray names. |
| Server job history, `GET /api/v1/jobs` | Per job: job id, state, outcome, started, ended, and the printer-side path plus display name. | No material and no filament figures. Rows for deleted or renamed files never match. Retention decides how far back it reaches. |
| Device thumbnail, `GET /api/v1/devices/{id}/files/thumbnail?path=` | The preview the printer reads out of the file, as a PNG. | 404 `core.storage/NO_THUMBNAIL` for a file with no picture. Presence only in the index; the image is fetched on demand (FR-32, data model §6). |
| Optional PrusaLink, `http://<operator address>:80` | **Head read (`.bgcode` only):** the leading 64 KiB or less, closed as soon as the text metadata block has been read — printer model, filament type per extruder, nozzle diameter, layer height, filament used, estimated printing time, and any other key the block carries. **Full read (`.gcode`, only when the operator enables it):** the whole file streamed once, from which the `; key = value` comment lines, the `prusaslicer_config` block (supports, brim, fuzzy skin, perimeters, fill pattern, per-extruder filament, per-mode times) and the tool-change count are extracted. | Digest authentication. No recursive listing, no metadata block in a listing entry and no size field in one, no HTTP Range support, and roughly 128 KB/s served. A plain `.gcode` file's metadata sits in its last ~17 KB, so reaching it costs a full transfer — one 49 MB file took 383 s and the 14.5 GiB tree would take tens of hours. That pass is best-effort, throttled and off unless enabled (FR-79 to FR-88, data model §7, §8 and §12). |
| Module's own store, `module-data/<name>/` | The persisted index and the print-history snapshot, with a schema version. | Written by the module only. No host storage is written. |

The index is the join of the listing, the file name, the thumbnails and the job history. It is not a
mirror of file content and it never claims a fact the printer did not report or a name did not encode.

## 5. Functional requirements

Each requirement is written so that a test or a live observation can fail it. Requirement IDs are
referenced from the UI specification.

### A. The index

| ID | Requirement |
| --- | --- |
| FR-1 | The module indexes exactly one printer per installation, chosen by the operator setting `printer`, and only that printer's own storage. The server's storages are never indexed. |
| FR-2 | Indexing is recursive: every folder reachable from the storage root is listed, at any depth. |
| FR-3 | Folders are not results. The index holds files only; each file record carries its containing folder path. |
| FR-4 | The index holds exactly one record per file path. A path seen twice is one record, updated in place. |
| FR-5 | Non-printable files (firmware `.bbf`, stray text files) are indexed and listed like any other file, with slicer fields blank. No file is hidden by type in v1. |
| FR-6 | The index is persisted as one JSON document in the module's data directory carrying a schema version, and is loaded at start. A restart serves the loaded index without walking the printer. |
| FR-7 | The index lives in memory as one structure after load. No database, no embedded search library, no external service. |
| FR-8 | Every screen request is answered from the index. No route lists the printer's folders in order to answer a request. |

### B. Search

| ID | Requirement |
| --- | --- |
| FR-9 | The search input is the first control on the results screen. With an empty query the whole index is listed (subject to filters). |
| FR-10 | Matching is case-insensitive substring over the display name. |
| FR-11 | `*` matches any run of characters and `?` matches exactly one. A query containing either is matched as a glob over the whole display name; a query containing neither is matched as a substring. |
| FR-12 | Search matches the display name only. Material, dates, durations and counts are reached through the per-column filters, not through the query box. |
| FR-13 | Typing refreshes the grid after 250 ms of no keystroke, without a full page load, and writes the query into the URL so a reload or a shared link reproduces it. |
| FR-14 | A query that matches nothing renders the no-match empty state with the query echoed and a control that clears it. It is not an error and not a blank page. |

### C. Filters

| ID | Requirement |
| --- | --- |
| FR-15 | A filter control sits directly under the header of each filterable column: material, modified date, last printed, duration, count. The filename column is served by the search input; the icon and actions columns carry no filter. |
| FR-16 | The material filter is a multi-select of the distinct materials present in the index, plus one explicit entry for files whose name carries none. |
| FR-17 | The modified filter offers Any, last 7 days, last 30 days, last 12 months, older than 12 months. |
| FR-18 | The last-printed filter offers Any, never printed, printed, last 7 days, last 30 days, last 12 months. |
| FR-19 | The duration filter offers Any, no estimate, under 30 minutes, 30 minutes to 2 hours, 2 to 6 hours, over 6 hours. |
| FR-20 | The count filter offers Any, never printed, printed once, printed 2 or more times. |
| FR-21 | Filters combine with AND, each returns to Any on its own, every active filter is carried in the URL, and the count line reports the narrowed total against the index total. |

### D. Sort

| ID | Requirement |
| --- | --- |
| FR-22 | Every column except icon and actions carries a sort control in its header. |
| FR-23 | Sort is one field at a time. The first activation sorts ascending, the second sorts descending, the active column shows its direction, and the others show a neutral marker. |
| FR-24 | The default sort is filename ascending, case-insensitive on the display name, with ties broken by folder path and then by path. |
| FR-25 | Each column has one defined sort key (table in the UI specification §3.5). Files with no value for the key sort last in both directions rather than mixing into the middle. |
| FR-26 | Sort is applied to the filtered set before paging. Changing the query, a filter or the sort returns to page 1. |

### E. Paging

| ID | Requirement |
| --- | --- |
| FR-27 | Page size is 25 rows, fixed. It is not configurable and there is no "show all". |
| FR-28 | The paging control sits at the bottom right of the grid: previous, numbered pages, next. |
| FR-29 | The page window shows the first page, the last page, and up to two neighbours either side of the current page, with ellipses where it skips. The current page is marked and is not a link. |
| FR-30 | A requested page is clamped into range rather than erroring. The page number is in the URL, so a reload, a back navigation or a shared link opens the same page. |

### F. Results columns and their content

| ID | Requirement |
| --- | --- |
| FR-31 | The grid has exactly eight columns, in this order: icon, filename, material, modified date, last printed, duration, count, actions. No column is added, removed or reordered. |
| FR-32 | The icon column shows the file's thumbnail in a fixed 48×32 box, fitted without distortion. A file with no thumbnail shows a neutral placeholder of the same box. A missing or failed image never collapses the row or shifts a column. |
| FR-33 | The filename cell shows the display name on the first line and the containing folder path on the second, the path in a lighter weight. Long values are truncated in the middle with the full text in the cell's title. |
| FR-34 | The material cell shows the material parsed from the file name, or an em dash when the name carries none. |
| FR-35 | The modified cell shows the listing's modified date in the reader's local time zone as `YYYY-MM-DD`, with the exact date and time in the cell's title. |
| FR-36 | The last-printed cell shows a relative time ("3 days ago") with the absolute timestamp in the title, or the word "never". |
| FR-37 | The duration cell shows the estimated duration parsed from the file name, formatted `4h 05m`. When the name carries no estimate it shows the last actual duration from print history followed by the word "printed". When neither exists it shows an em dash. |
| FR-38 | The count cell shows the number of times the file has been printed as an integer, `0` when never. It is never a dash and never blank, so the column sorts and filters consistently. |
| FR-39 | The grid does not show file size, short name, printer name or file type. Those are details-page fields. |
| FR-40 | Columns other than filename have fixed widths; the filename column takes the remainder. Below 1100 px the grid scrolls horizontally rather than wrapping a row onto two lines. |

### G. Row actions

| ID | Requirement |
| --- | --- |
| FR-41 | The actions column holds exactly two actions: **Start Print** and **View Details**. There is no third action, no overflow menu, no row context menu and no bulk selection anywhere in the grid. |
| FR-42 | **View Details** is a link to the module's own details route for that file's path, keyboard reachable, so it can also be opened in a new tab. |
| FR-43 | **Start Print** opens the confirmation defined in the UI specification §4.7. Nothing is sent until the person confirms. |
| FR-44 | Both actions appear on every row. **Start Print** is shown disabled, with the reason beside it, when the caller may not operate the printer, when the grant is missing, or when the printer is not connected. |
| FR-45 | No row and no other surface of the module offers download, delete, rename, move, upload, copy or any other write. |

### H. Details page

| ID | Requirement |
| --- | --- |
| FR-46 | The details page is its own route in the module's UI, `/details?path=<the file path>`. A reload re-reads it. An unknown path renders a not-found statement inside the module page, with a control back to the grid. |
| FR-47 | The thumbnail is shown 320 px wide at its natural aspect ratio, never stretched, cropped or letterboxed into a different shape, on a neutral background. A file with no thumbnail shows a placeholder box of the same size reading "no preview". |
| FR-48 | Metadata is grouped into File, Slicer, Print summary and Enrichment. The groups and the fields in them are fixed by the UI specification §4.4. |
| FR-49 | Every field the index holds for the file is either shown in one of those groups, shown in the slicer-configuration section of the UI specification §4.5, or listed in the data model as deliberately not shown. No field is silently dropped. |
| FR-50 | A back control returns to the results grid with the query, filters, sort and page exactly as they were. |
| FR-51 | The full print history is a grid at the bottom of the page, newest first, with columns started, ended, duration, outcome and job id, and a line stating how many rows it shows. |
| FR-52 | A file with no recorded prints shows a one-line statement in place of the grid. The grid is not drawn empty and no column headers appear. |
| FR-53 | The page carries a **Start Print** button using the same confirmation as the row action (FR-43). |

### I. Starting a print

| ID | Requirement |
| --- | --- |
| FR-54 | Nothing is sent before the person confirms. Cancelling the confirmation sends nothing and closes it. |
| FR-55 | The confirmation names the file's display name, the printer's name and model, and the estimated duration when the file name carries one, and states that the printer will start printing immediately. |
| FR-56 | Before sending, the route re-reads the printer's job state and refuses when that state says a job is in progress or is not idle. The refusal names the printer's own state word. |
| FR-57 | While the command is in flight the confirm button is disabled and reads "Sending…". One confirmation sends at most one command; a second press cannot produce a second command. |
| FR-58 | After the command returns, the page states what happened in plain words and quotes the printer's reported state word. It never claims the print started on the strength of the module's own request alone; when the state cannot be read it says so. |
| FR-59 | Starting a print requires the operator permission class. The route checks the caller and refuses a viewer, and that refusal is proved by a direct request rather than by observing a disabled button. |

### J. Indexing and freshness

| ID | Requirement |
| --- | --- |
| FR-60 | The index is built by a background pass. It starts at module start when no usable persisted index exists, and it never runs inside a request handler. |
| FR-61 | A folder read that answers an empty item list together with a reading flag is not an empty folder. The indexer retries that folder until the read lands, and keeps the previous snapshot for it while it does not. |
| FR-62 | A folder's snapshot is replaced only from a completed read. Files that disappeared are therefore removed only when a completed read of their folder replaces it; no row is removed because its timestamp is older than something. |
| FR-63 | Listing requests are paced at one second or more apart. A full sweep is not started while the printer reports a job in progress, and `refresh=true` is never used while a print is running. |
| FR-64 | Routine updates come from the printer's file-change event for the indexed printer, applied per folder. A full sweep runs daily as the backstop for changes made while nothing was watching. |
| FR-65 | The screen states the index state in one line beside the total count: during a first build, folders completed against folders known; afterwards, the last completed time and the file count. |
| FR-66 | While a first build is incomplete the grid serves what is indexed and the line says the index is still being built. A folder that has never completed a read contributes no rows; it is never recorded as an empty folder. |

### K. Permissions, and answering as the caller

| ID | Requirement |
| --- | --- |
| FR-67 | Every route resolves the printer as the caller, by listing devices with the caller's principal. The index is served only for a printer in the caller's visible set. |
| FR-68 | A printer outside the caller's visible set answers exactly as a printer that does not exist: same status, same fault code, same body. Different answers for the two are a defect. |
| FR-69 | Every count, total and index-status line is computed over the caller's filtered set. A filtered list beside an unfiltered total is a defect. |
| FR-70 | No principal, or a host that cannot answer the fleet question, means refusal. The module never falls back to its own identity, never serves the index to an unidentified caller, and never serves a stale fleet answer in place of a refusal. |
| FR-71 | The UI is not a security boundary. Every control maps to a route whose refusal for a viewer is proved by a direct request, and no route exists only because the UI does not draw a control for it. |
| FR-72 | The only write the module makes to a printer is the print-start command. It never calls file delete, folder create or delete, file upload, or a transfer. |

### L. Installation and settings

| ID | Requirement |
| --- | --- |
| FR-73 | The install instructions, in the README and on the module page, state as a numbered per-printer step that a signed-in administrator must write the operator grant, because reading printer folders takes the operate class and an install grants only the viewer role. The step carries the exact request. |
| FR-74 | Where the grant is missing, the screen names the printer and shows the paste-ready grant request with that printer's real id and the instance's subject already substituted. |
| FR-75 | Settings are `printer` (the printer to index), `enrich_from_prusalink` (off by default; enables the `.bgcode` head read), `enrich_gcode_full_read` (off by default; enables the whole-file `.gcode` read and states its cost in its own summary), `enrich_gcode_daily_mb` (default 500; the daily transfer budget for that pass), `prusalink_url`, `prusalink_user` and `prusalink_password`. All except `printer` are optional. |
| FR-76 | The PrusaLink password is held only as a secret option: never written to the module's store, never logged, never rendered back into a page, never placed in a URL. |
| FR-77 | A settings save is a module restart. The persisted index survives it and the module serves the loaded index immediately rather than walking the tree again. |
| FR-78 | The module installs and serves with every optional setting absent, including PrusaLink entirely unconfigured, and with no index yet built. |

### M. Metadata depth, and what it costs

The operator's requirement, in substance: as much metadata as can be extracted from Connect, from
PrusaLink, and from inside the file itself — layer height, filament swaps and tool changes, and slicer
settings such as supports, support type, brim and fuzzy skin — so that the details page is a deep
understanding of one file rather than a nicer search row.

| ID | Requirement |
| --- | --- |
| FR-79 | The record keeps **every raw field obtained for a file**, each tagged with the source it came from: the Connect listing entry as reported, the file name as written, the `.bgcode` text metadata block, and the `.gcode` slicer configuration. Each block is stored as a map of key to value and never as a fixed schema: a key the module does not recognise is kept and shown, so a setting added by a future PrusaSlicer appears without a code change. |
| FR-80 | With `enrich_from_prusalink` enabled, the module reads the leading bytes of a **`.bgcode` file only**, closes the download as soon as the text metadata block has been read (measured: the block chain ends at offset 42,257, so the read is capped at 64 KiB), and stores **every key the block carries** — on the measured files `printer_model`, `filament_type` per extruder, `nozzle_diameter`, `layer_height`, filament used per extruder and estimated printing time. No other file type is opened for its head. |
| FR-81 | With `enrich_gcode_full_read` enabled, the module streams a plain `.gcode` file exactly once and extracts: every `; key = value` comment line, the whole `prusaslicer_config` block between its begin and end markers as a key-to-value map (`layer_height`, `perimeters`, `fill_pattern`, `support_material`, `support_material_type`, `brim_width`, `fuzzy_skin`, `fuzzy_skin_thickness`, per-extruder `filament_type` and filament used, per-mode estimated times, and every other key present), and the number of tool changes seen in the body with the distinct tools used. The file is not stored: the read is a stream, and the bytes are discarded as they pass. |
| FR-82 | The cost is stated in the manifest prose, the option summaries and the README, not discovered: the configuration sits in the last ~17 KB, PrusaLink refuses HTTP Range, the printer serves about 128 KB/s, one 49 MB file took 383 s, and the 14.5 GiB tree is tens of hours of transfer. The pass is therefore best effort — background, one file at a time, at most `enrich_gcode_daily_mb` megabytes per day (default 500, about 1.1 hours of the printer's bandwidth), paused while a print is running, resumed where it stopped after a restart, and switched off unless the operator turns it on. |
| FR-83 | A file version is read once. A version that changes (path + size + modified) is re-queued. Files are ordered so that the ones the operator actually prints go first: those with print history, newest last-printed first, then the rest by modified date descending. |
| FR-84 | Raw blocks are persisted per file version in their own document, loaded on demand by the details route, and never held in memory for the whole tree. A document whose version no longer exists is pruned at the next build. |
| FR-85 | Every stored value carries its source — Connect listing, file name, PrusaLink head, PrusaLink full read — and the details page states it per group. A derived aggregate is kept beside the raw map and never instead of it: storing a raw block never discards a derived value. |
| FR-86 | A lower-precedence source never overrides a higher one: a PrusaLink value never replaces a listing field, and a file's own header never replaces a name-derived material. A disagreement is kept under its own key and is visible on the details page as the lower source's value, not silently resolved. |
| FR-87 | For a file whose configuration has not been read, the details page says so and says what reading it would cost — rather than drawing an empty section that a reader takes as "this file carries nothing". |
| FR-88 | Enrichment caps: 64 KiB and one concurrent request for a head read, one file at a time for a full read. No enrichment pass blocks a screen request, the index build, or the process's liveness answer. |
| FR-89 | A download is permitted for enrichment and nothing is kept from it. The module may stream a file into memory, or into a temporary file inside the module's own data directory when the content must be walked twice, and it **deletes its copy immediately after the extraction**. Nothing survives the pass: no content is served, cached for a later request, or logged, and a temporary file left behind by an interrupted download is removed at the next start. |
| FR-90 | A whole-file SHA-256 is an **optional** field, computed only while a full download has already happened during the deep pass. It is never fetched in order to be hashed, its absence is normal and is never shown as an error, and the details page shows the value when it exists and says why it does not when it does not. |

## 6. Non-functional requirements

| ID | Requirement |
| --- | --- |
| NFR-1 | **Memory.** The declared budget is 64 MiB (`needs.memory_mib: 64`). The measured resident peak during a full index of the measured tree (1,248 files, 341 folders) must stay at or below 48 MiB, leaving the budget headroom for the runtime's own overhead. The measured figure is recorded with the command that produced it. |
| NFR-2 | **CPU at rest.** No polling loop. With nothing happening the process uses no measurable CPU: work happens on the printer's change event, on the daily sweep, and on a request. |
| NFR-3 | **Latency.** A search-and-page request over the full index answers in under 50 ms of server time, and a page of 25 rows is interactive in under 200 ms on a LAN. Both measured on the reference instance and recorded. |
| NFR-4 | **Thumbnail cost.** Thumbnails are requested only for the rows on the current page, at most 25 per page view. A 404 is remembered so the placeholder does not re-request the same absent preview. |
| NFR-5 | **One static binary.** The module builds with a plain `go build ./...`, `CGO_ENABLED=0`, no Makefile, no `go generate` step and no cgo. Anything generated is committed. |
| NFR-6 | **No host toolchain.** The build runs in a container; Node lives in CI, not on the instance host. The UI bundle is built by the declared bundle command and committed as build output; the module runs and serves without the bundle. |
| NFR-7 | **Release size.** The repository plus bundle stays under the marketplace's 50 MB release limit. |
| NFR-8 | **Logging.** Transitions only: index started, index completed with counts, a folder that kept failing, a print sent and what the printer answered, a refusal. No per-file line, no per-request line, no credential, no file content. |
| NFR-9 | **Restart safety.** The index and the print-history snapshot carry a schema version. A document written by a newer release is refused by name rather than half-read. |
| NFR-10 | **Time.** Instants are stored as UTC and rendered in the reader's local zone. Durations are computed from UTC instants, never from formatted strings. A job whose end equals its start has no duration. |
| NFR-11 | **Accessibility of the controls.** Every filter, sort control, action and page link is reachable by keyboard and carries a text label or an accessible name; colour is never the only signal of sort direction, filter state or print state. |
| NFR-12 | **Enrichment cost.** A `.bgcode` head read is capped at 64 KiB, one file at a time; on the measured printer that is about 0.35 s per file and leaves the printer healthy. A `.gcode` full read is capped by the daily megabyte budget, one file at a time, and is never run while a print is in progress. Neither pass blocks the index from serving or the process from answering. |
| NFR-13 | **Storage for raw metadata.** A parsed `.gcode` configuration is roughly 200 to 400 keys, so the raw documents are one small file per read file version, loaded on demand and never resident. The worst case, every file read, is a few tens of megabytes of disk; the index document itself stays under a couple of megabytes. Neither figure is allowed to push resident memory past the NFR-1 budget, and the measured disk total for the reference tree is recorded. |
| NFR-14 | **Temporary space for a download.** At most one downloaded file exists at a time, inside the module's data directory, and it is deleted as soon as its metadata has been extracted. The module checks free space before starting a download and refuses one that would not fit rather than filling the volume, and it removes any leftover temporary file when it starts. Measured on the reference tree the largest single file was 155 MB, so the cap is one file of that order, never a tree's worth. |

## 7. Marketplace submission requirements

The rule set is `docs/program/prusa-marketplace-rules.md` in the portfolio repository (R1–R18, its
§3 audit, §4 checklist, §6 pipeline). This section states what that means for this module. It is a
requirement set, not advice: a submission that fails any line here is not ready to be tagged.

| ID | Requirement |
| --- | --- |
| MR-1 | The repository is public, under the author's own account, and the manifest's `license`, `title`, `summary` and codeowner strings are plain text with no control characters, line breaks or direction overrides. |
| MR-2 | Releases are signed by the marketplace builder from a `v*` tag, with the signing key held in a GitHub environment named `release` and passed by name, and a trusted publisher registered for the extension id, this repository, the workflow file name `release.yml` and the environment `release`. |
| MR-3 | The tag ends with the version. Four strings are shown equal in the submission record: the manifest's `version`, the version literal the process reports, the newest `##` heading in `CHANGELOG.md`, and the tag's tail. The version is a bare `MAJOR.MINOR.PATCH` with no prerelease suffix; a beta is a GitHub pre-release, not a suffix. |
| MR-4 | The manifest key set is the closed set the SDK defines. Every declaration is traced to a call site and every call site to a declaration: an option, a permission, an event, an action or an egress entry that no code path reaches is removed, and a code path with no declaration is added. |
| MR-5 | Egress: exactly one entry is expected — the optional PrusaLink address the operator enters, declared with `option:` naming the `prusalink_url` option, port 80, `from: process`, a `why` of at most 200 characters and a `sends` of at most 300. Nothing else dials: the host is reached through the SDK, and the UI bundle makes no connection outside the host's own origin. |
| MR-6 | The egress entry's prose names the data and the transfer, not the protocol. `why` says the module reads slicer metadata from files on the printer's stick. `sends` names the username and password that travel with the request and the path of the file being read, and says that the file itself is downloaded when the operator enables the deep read and its copy deleted immediately afterwards — because that is what the operator approves, and a head read, a whole-file read and a temporary copy on disk are three different promises. |
| MR-7 | The entry is declared in the same release as the code path that uses it. A declaration shipped while enrichment is unavailable, or an entry for a port the code does not use, is a false statement to the person approving the install. |
| MR-8 | The declared space is enforced where the connection is made: only `http`, only port 80, only the host in the option, no userinfo, no path outside the one being read, and every redirect refused. A table of refused inputs each provably opens zero connections is kept. |
| MR-9 | `checks:` declares the actions the routes ask for — `operate_resource` for starting a print. Every non-GET route goes through one helper that asks the host about the caller, and a source-walking test fails when a new non-GET registration is not wrapped. A route whose action is not declared answers a refusal, not an allow. |
| MR-10 | Every read answers as the caller (R8), and every route that takes a file path resolves its printer as the caller (R9). The proof is a fake fleet returning two printers for one principal and one for another: every reading route answers with the caller's own set, and an invisible printer and a nonexistent one answer byte-identically. |
| MR-11 | Filtering is total (R10): the rows, the total on the count line, the index-status line and every aggregate answer the caller's set. A fixture with one visible and one invisible printer asserts the same visible number everywhere. |
| MR-12 | Fail closed (R12): no principal and no answer from the host are both refusals, covering every route in the inventory. |
| MR-13 | An **OpenAPI 3.1 fragment** is shipped at the manifest's `openapi:` key, one operation per route, each with `operationId`, `summary` and `description`, paths relative to the module's mount. The path set in the fragment equals the set of registrations in the code, and both counts are recorded. The host serves it at `<mount>/openapi.json`. |
| MR-14 | The **UI bundle** is declared under `ui:` with `entry`, `library` and `contributes`, written by `module add` rather than by hand. It is served by the host at `/api/v1/modules/{namespace}/ui/<entry>`, and the proof that it landed is a 200 with the bundle's bytes at that path — derived from the manifest's `entry`, not typed by hand. The locale catalogue is flat with string values only. The bundle is additive: the module installs, runs and serves with it absent, and the module reads its namespace from the host object rather than hard-coding it. |
| MR-15 | Before the first submission the §3 audit is run against the tree as it will be tagged, its verdict table (one row per registration, row count equal to the registration count) is kept in `docs/`, and each of R1–R18 has its named check with its output recorded. |
| MR-16 | Release notes are written for the person installing: what changed, that the install must be re-added when `checks:` or `egress:` changed, and the per-printer grant step. They do not address a reviewer, and the release body carries no review narration. |

### 7.1 Egress honesty: what is rendered and what is sent

The reviewer reads a rendered surface as a transmission. This table is the claim the manifest makes,
and each row must survive being read against the code.

| Surface | What crosses it | Declared as |
| --- | --- | --- |
| Module → host (device listing, job history, thumbnail, print command) | Requests and answers over the SDK's own connection to the server, never a socket of the module's. | Nothing: this is not egress. The module opens no port and makes no outbound dial to the host. |
| Module → PrusaLink device, only when enrichment is enabled | The username and password (HTTP Digest) and the path of the file being read. The file's bytes travel the other way: a `.bgcode` head of at most 64 KiB, or a whole `.gcode` file when the operator has enabled the deep read, held in memory or in one temporary file inside the module's data directory and deleted immediately after extraction. Nothing else leaves the process. | The single `egress:` entry, `option: prusalink_url`, port 80, `from: process`. Its `why` says files are read for slicer metadata; its `sends` names the credentials, the requested path, that the file is downloaded when the deep read is on, and that the copy is deleted afterwards. |
| UI bundle → module routes | Calls to the module's own routes, through the host's client transport, same origin, carrying the signed-in person's session as the host handles it. | Nothing: no egress, and nothing is sent to a third party. |
| What the UI renders | File display names and folder paths, material, nozzle, layer height, printer model, modified dates, estimated and actual durations, print counts, print history rows and outcomes, the printer's name and its state word, the thumbnail image, and — where the file has been read — the whole slicer configuration it contains: perimeters, fill pattern, support settings, brim, fuzzy skin, per-extruder filament and temperatures, per-mode times and every other key in the block. | Served by the host from the module's own routes to the signed-in person. The manifest's `summary` states that the page shows the files on the printer, their print history and their slicer settings, so the install prompt and the screen agree. |
| Anything else | Nothing. No telemetry, no update check, no marketplace call at runtime. | Nothing declared, because nothing exists. |

## 8. Acceptance criteria

Each line names the observation that closes it. "The tests pass" is not one of them.

| ID | Criterion |
| --- | --- |
| AC-1 | On a live instance, a fresh install plus the documented per-printer grant yields a completed first index of the reference tree: 1,248 files across 341 folders, with the count line showing that number. |
| AC-2 | Searching a substring of a known filename returns that file on the first page under the default sort, and the count line shows a number that matches the number of rows the paging control implies. |
| AC-3 | Material, modified, last-printed, duration and count filters each narrow the result set, and combining two narrows further; clearing one restores the set that the other alone produces. |
| AC-4 | A full index pass on the reference tree keeps resident memory at or below the NFR-1 figure, measured and recorded with the command. |
| AC-5 | A viewer can search, filter, sort, page and open a details page; a direct request to the print route as that viewer is refused, and the printer's job state is unchanged afterwards. |
| AC-6 | A file with a preview renders it in the grid and on the details page at its own aspect ratio; a firmware file renders the placeholder in both places and causes no layout shift. |
| AC-7 | The reference printer's 107 job-history rows dedupe and join to 53 distinct indexed files with no unmatched row; the newest row is at the top of the details history grid. |
| AC-8 | A folder that answers an empty item list with a reading flag is retried and is never recorded as an empty folder; its previous rows survive until a completed read replaces them. |
| AC-9 | A file deleted on the printer disappears from the grid after its folder's next completed read, and no stale row survives the daily sweep. |
| AC-10 | Starting a print from a row and from the details page both show the confirmation, send nothing on Cancel, and on confirm state the printer's own answer; a second print cannot be sent from one confirmation. |
| AC-11 | With the grant withdrawn, the screen names the printer, shows the paste-ready grant request, and disables the print action with that reason. |
| AC-12 | A release cut from a `v*` tag installs from the marketplace, and the bundle fetched at `/api/v1/modules/{namespace}/ui/<entry>` answers 200 with the bundle's bytes. |
| AC-13 | With enrichment enabled, a `.bgcode` file gains material, nozzle, layer height, model and estimated duration in under 64 KiB read and the printer stays healthy afterwards; a plain `.gcode` file produces no download at all while the deep read is off, proved by the printer's own request count or the module's log. |
| AC-14 | After a `.gcode` deep read, the details page shows the slicer configuration grouped — layer height, perimeters, fill pattern, supports and support type, brim, fuzzy skin, per-extruder filament type and used, per-mode times, and the remainder — plus a tool-change count, and every key present in the block appears somewhere on the page or in its "everything else" table. |
| AC-15 | The deep read stops at its daily megabyte budget, resumes after a restart without re-reading a file it already completed, and never runs while a print is in progress; a file whose configuration has not been read says so on its page rather than showing an empty section. |
| AC-16 | A deep read leaves nothing behind: afterwards the module's data directory holds the index and the raw metadata documents and no downloaded file, and a download interrupted mid-way leaves no partial file after the next start. Where a full read set a SHA-256, the recorded value equals a hash computed independently on the same file. |

## 9. Open questions

Each has a recommendation. The programme manager confirms or overrules; nothing below blocks the
architect from starting on the parts that are settled.

| ID | Question | Recommendation |
| --- | --- | --- |
| OQ-1 | Does the search box also match material, printer model and dates, or only the filename? | Filename only. The per-column filters already reach every other field, and a query that silently matches a material name makes "no results" ambiguous. Revisit if the operator asks. |
| OQ-2 | One printer per installation, or a printer selector covering the fleet? | One printer per installation, named in settings. The locked layout has no room for a selector, the measured tree is one printer's, and a fleet view would need a printer column that the operator's column order excludes. |
| OQ-3 | Is print history read live from the server's job route on each page load, or snapshotted into the index? | Snapshotted into the index at the same time as the files, refreshed on the same triggers. A details page load must not depend on a second network round trip, and the aggregates (times printed, total time) have to be in the index to sort and filter on. |
| OQ-4 | Is PrusaLink enrichment on by default? | Off by default, opt-in per installation. It needs credentials the operator may not have, and the file-name convention already supplies the fields that matter for most files. |
| OQ-5 | Is a whole-file SHA-256 a requirement? | No. It is an optional field, computed only when a full download has already happened for that file's settings during the deep pass, and never fetched in order to be hashed. Recommended: keep it as an optional field, shown when present and explained when not (FR-90), so a future identity or dedupe use has the value without a design change. |
| OQ-6 | When the caller may not start a print, is the action hidden or shown disabled? | Shown disabled with the reason beside it. A hidden control teaches nothing and leaves the person wondering whether the file or the module is at fault; the route refuses either way, and that refusal is what the review tests. |
| OQ-7 | What is the shipping experience when the administrator has not written the grant? | The module installs, lists nothing, and states plainly that it cannot read the printer's folders yet, naming the printer and showing the paste-ready grant request. That is a better first run than an empty grid that looks like a broken install. |
| OQ-8 | The details page shows the whole slicer configuration. Does it show every key, or a curated subset? | Every key, grouped: Filament, Print settings, Supports, Adhesion and brim, Surface finish, Speed, Temperatures, then **Everything else** as a plain key-to-value table, each group collapsible and the remainder collapsed by default. Hiding a key the operator asked for is the failure mode the deep-read exists to avoid; a group heading is enough to keep the page readable. |
| OQ-9 | Which `.gcode` files does the deep read take first, given that the tree is tens of hours of transfer? | Files with print history first, newest last-printed first, then everything else by modified date descending (FR-83). That spends the budget on files the operator prints rather than on the firmware archives at the bottom of the stick. |
| OQ-10 | Is a downloaded file allowed to touch disk at all, or must everything be held in memory? | Disk is allowed, because a `.gcode` deep read may need a second walk over the same bytes and a 155 MB file held in memory would compete with the 64 MiB budget. One temporary file at a time inside the module's data directory, deleted immediately after extraction, and swept at start (FR-89, NFR-14). |
