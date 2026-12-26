# Product requirements — prusa-connect-printer-explorer

Status: review 1 applied — every finding REV-01 to REV-47 and every open question OQ-1 to OQ-10 is
resolved, and each resolution is recorded with its ID in `docs/decisions.md`. The programme manager
decided them; the operator reviews the critical ones. **Design review 1** then amended FR-42, FR-44, FR-46,
FR-47, FR-59, FR-61, FR-62, FR-91, FR-93 and AC-7/AC-17 where the design found a requirement naming a
mechanism the SDK does not carry; those rulings are PMC-02 and DSG-01…DSG-34 in `docs/decisions.md`, and the
text below is the amended text. No implementation exists yet.

This document states what the extension must do, what it must never do, and how each claim is
proved. It is written for the architect who design the module and for the reviewer who will hold the
submission to it. Every requirement is numbered and is either a test that can fail or a live
observation that can be repeated.

Companion documents: `docs/ui-specification.md` (the two screens: the Explorer and a file's page) and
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

This extension builds an index of each printer's tree, keeps it current, and serves a search-first page
over it: type part of a name, narrow by material or by when it was printed, sort, page, and start a
print from a row — with the printers you can see listed beside it, and the one you pick shown live. It
is a finder, not a file manager.

The constraint that shapes every design decision: the index is built from hundreds of listing
requests the printer itself paces, the process runs inside the Connect container under a memory
budget it declares, and reading a printer's folders costs a permission class an install does not
grant.

## 2. Target user

The person who owns or operates the Prusa printers on a Connect instance and prints from a stick that
they or a colleague filled over months:

- they know roughly what the file is called, or what material it was;
- they want to find it in seconds and start it, from a phone or a desktop browser;
- they are not the instance administrator, so the module must be usable by a viewer and honest about
  what a viewer cannot do — including seeing the file's preview (FR-91);
- they may be able to see more than one printer on the instance's fleet, and they expect one screen to
  cover every printer they can see rather than one install per printer;
- they will never want to move, rename or delete a file from this screen, because the printer's
  screen and the slicer already do that and a wrong click destroys a print they cannot recreate.

The secondary user is the instance administrator who installs the module and writes the per-printer
grant, and who needs to be told that step in one numbered line rather than discovering it from a
refusal.

## 3. Scope and non-goals

**In scope.** A two-pane landing page: the printers the caller can see and the live view of the one
selected, beside the search-first grid (FR-100). Indexing every printer the caller can see on the
instance, narrowed to one by the optional `printer` setting (FR-1, OQ-2). A recursive index of each indexed printer's own storage. A
search-first results grid with per-column filters, sorting and paging. A details page for one file
with its full print history. Starting a print, behind a confirmation. Print history and duration
aggregates read from the server's job history. Deep per-file metadata extracted from Connect, from
PrusaLink and from inside the file itself, with every raw field kept. PrusaLink enrichment in two
switches: a head read that is on whenever the address and credentials are configured, and a
whole-file read that is off until the operator enables it.

**Not in scope, and not to be added without a new decision.**

- Any route and any control for downloading, deleting, renaming, moving, uploading or copying a file
  (FR-72). A background read for enrichment is permitted and is governed by FR-89, and the preview
  image the printer renders is relayed by one read-only route (FR-91); neither is a file management
  control.
- Browsing the server's own storages (`/api/v1/storages`). This module indexes the printers' own
  storage.
- Folders as navigable results, a tree view, or breadcrumb navigation. The flat, search-first grid
  replaces folder walking.
- A second install per printer, or a device-management surface inside the page. One install covers
  every printer the caller can see; the printer filter narrows the index and a printer's name is a
  label, never a link to the host's device page (OQ-2).
- Editing, uploading or validating G-code, and writing any file to a printer or to a host storage.
  A **download for enrichment is permitted** (FR-89): the module may fetch a file, extract what it
  carries and delete its copy immediately. Nothing is kept from it, nothing is served from it, and no
  content is ever cached for a later request or written to a log.
- Any telemetry, analytics, or connection to a service outside the operator's own network.
- Multi-user annotations, favourites, tags, or ratings. Nothing the module invents about a file is
  presented as if the printer reported it.

## 4. Data sources and what each yields

| Source | What it yields | Cost and limits |
| --- | --- | --- |
| Connect device file listing, `GET /api/v1/devices/{id}/files?path=` | One folder per call: `path` (no leading slash, e.g. `usb/rich/fence`), 8.3 short `name`, `display_name`, `size`, `modified`, `read_only`. The record's `folder` is the `path` minus its last segment (data model §2). No paging, no cursor, no `since`, no digest. | `observe` for the storage root only; any real folder path takes `operate`, which means the per-printer operator grant. Not paged: a folder arrives whole. An empty `items` array may mean "still being read" (see FR-61). |
| Slicer file-name convention | Material, nozzle diameter, layer height, printer model, estimated duration — when the name follows the convention. | Free: parsed from `display_name` at index time. Blank for firmware files and stray names. |
| Server job history, `GET /api/v1/jobs` | Per job: job id, state, outcome, started, ended, and the printer-side path plus display name. | No material and no filament figures. Rows for deleted or renamed files never match. Retention decides how far back it reaches. |
| Device thumbnail, `GET /api/v1/devices/{id}/files/thumbnail?path=` | The preview the printer reads out of the file, as a PNG. | 404 `core.storage/NO_THUMBNAIL` for a file with no picture. **Two callers:** the bundle asks it directly with the signed-in person's own session when PrusaLink is not configured for that printer (an operator sees the picture, a viewer gets 403/401 and a placeholder naming the reason), and the module's own `/thumbnail` route relays the picture from PrusaLink when it is configured. Never stored (FR-91, PMC-02, data model §6). |
| Optional PrusaLink, `http://<operator address>:80` | **Head read (`.bgcode` only, on whenever the address and credentials are set):** the leading 64 KiB or less, closed as soon as the text metadata block has been read — printer model, filament type per extruder, nozzle diameter, layer height, filament used, estimated printing time, and any other key the block carries. **Full read (`.gcode`, only when the operator enables it):** the whole file streamed once, from which the `; key = value` comment lines, the `prusaslicer_config` block (supports, brim, fuzzy skin, perimeters, fill pattern, per-extruder filament, per-mode times) and the tool-change count are extracted. | Digest authentication. No recursive listing, no metadata block in a listing entry and no size field in one, no HTTP Range support, and roughly 128 KB/s served. A plain `.gcode` file's metadata sits in its last ~17 KB, so reaching it costs a full transfer — one 49 MB file took 383 s. The full read covers the 571 `.gcode` files on the measured tree: 10.04 GiB, about 23.4 hours of the printer's time, about 22 days at the 500 MB daily default; the head read is one pass of 666 files, 43.6 MB, about four minutes. Both reads pause while a print is in progress. Off, or throttled, per FR-79 to FR-88 and data model §7, §8 and §12. |
| Module's own store, `module-data/<name>/` | The persisted index and the print-history snapshot, with a schema version. | Written by the module only. The module's own data directory is not a host storage: nothing is written to a printer's storage or to any other host storage. |

The index is the join of the listing, the file name, the thumbnails and the job history. It is not a
mirror of file content and it never claims a fact the printer did not report or a name did not encode.

## 5. Functional requirements

Each requirement is written so that a test or a live observation can fail it. Requirement IDs are
referenced from the UI specification.

### A. The index

| ID | Requirement |
| --- | --- |
| FR-1 | The module indexes every printer the caller can see on the instance **that the extension is enabled for** (FR-108), and only each printer's own storage (OQ-2). The operator setting `printer` is optional: empty indexes every visible printer, a device id restricts the index to that one. The server's storages are never indexed. One namespace can be installed once, so a view across printers has to live inside one install. |
| FR-2 | Indexing is recursive: every folder reachable from each indexed printer's storage root is listed, at any depth. |
| FR-3 | Folders are not results. The index holds files only; each file record carries its containing folder path. |
| FR-4 | The index holds exactly one record per printer and file path. A path seen twice on one printer is one record, updated in place; the same path on two printers is two records. |
| FR-5 | Non-printable files (firmware `.bbf`, stray text files) are indexed and listed like any other file, with slicer fields blank. No file is hidden by type in v1. |
| FR-6 | The index is persisted as **one JSON document per printer** in the module's data directory, each carrying a schema version, and each is loaded at start (data model §11). A restart serves the loaded index without walking any printer. |
| FR-7 | The index lives in memory as one structure per printer after load, in one process. No database, no embedded search library, no external service. |
| FR-8 | Every screen request is answered from the index, restricted to the caller's visible printers. No route lists a printer's folders in order to answer a request. |

### B. Search

| ID | Requirement |
| --- | --- |
| FR-9 | The search input is the first control on the results screen. With an empty query the whole index is listed (subject to filters). |
| FR-10 | Matching is case-insensitive substring over the display name. |
| FR-11 | `*` matches any run of characters and `?` matches exactly one. A query containing either is matched as a glob over the whole display name; a query containing neither is matched as a substring. A malformed pattern never errors and never matches nothing by accident: `[`, `]` and `\` are treated as literal characters, an unclosed `[` is a literal, and a query of only `*` matches every file in the caller's visible and filtered set, exactly as an empty query does. |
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
| FR-19 | The duration filter offers Any, no estimate, under 30 minutes, 30 minutes to 2 hours, 2 to 6 hours, over 6 hours. It buckets on exactly the value the duration cell shows — the name-derived estimate, falling back to the last actual duration (FR-37) — so the filter and the cell never disagree, and a file whose cell reads an em dash is the `no estimate` bucket. |
| FR-20 | The count filter offers Any, never printed, printed once, printed 2 or more times. |
| FR-21 | Filters combine with AND, each returns to Any on its own, every active filter is carried in the URL, and the count line reports the narrowed total against the index total for the caller's visible printers. When the history holds rows that matched no file (`history_unmatched` above zero, data model §11), the count area carries one fixed extra line — `3 recorded prints have no file on the stick` — which is not a control and is the only place that number appears. |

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
| FR-30 | A requested page is clamped into the range 1 to the last page rather than erroring: `page=999999` opens the last page, and a missing, unparseable or below-1 value (`page=0`, `page=-1`, `page=abc`) opens page 1. The page number is in the URL, so a reload, a back navigation or a shared link opens the same page. |

### F. Results columns and their content

| ID | Requirement |
| --- | --- |
| FR-31 | The grid has exactly eight columns, in this order: icon, filename, material, modified date, last printed, duration, count, actions. No column is added, removed or reordered. |
| FR-32 | The icon column shows the file's thumbnail in a fixed 48×32 box, fitted without distortion. A file with no thumbnail shows a neutral placeholder of the same box. A missing or failed image never collapses the row or shifts a column. |
| FR-33 | The filename cell shows the display name on the first line and the containing folder path on the second, the path in a lighter weight. When more than one printer is visible the second line is prefixed with the printer's name (`fence` — `/rich/fence`, FR-99); with one printer nothing is prefixed. Long values are truncated in the middle with the full text in the cell's title. |
| FR-34 | The material cell shows the material parsed from the file name, or an em dash when the name carries none. |
| FR-35 | The modified cell shows the listing's modified date in the reader's local time zone as `YYYY-MM-DD`, with the exact date and time in the cell's title. |
| FR-36 | The last-printed cell shows a relative time ("3 days ago") with the absolute timestamp in the title, or the word "never". |
| FR-37 | The duration cell shows the estimated duration parsed from the file name, formatted `4h 05m`. When the name carries no estimate it shows the last actual duration from print history followed by the word "printed". When neither exists it shows an em dash. |
| FR-38 | The count cell shows the number of times the file has been printed on this printer, as an integer, `0` when never. It counts terminal jobs only: a job that is printing now does not increment it, is shown on the details page as `printing now` beside the count, and moves the number when it settles. It is never a dash and never blank, so the column sorts and filters consistently. |
| FR-39 | The grid does not show file size, short name or file type; those are details-page fields. The printer's name appears only as the prefix of the filename cell's second line and only when more than one printer is visible (FR-99). The grid carries no toolbar, no bulk-selection bar, no column chooser, no export, no upload or new-folder control and no breadcrumb. This is the one forbidden list — the UI specification draws the screen and refers to this line rather than keeping its own. |
| FR-40 | Columns other than filename have fixed widths; the filename column takes the remainder. Below 1100 px the grid scrolls horizontally rather than wrapping a row onto two lines. |

### G. Row actions

| ID | Requirement |
| --- | --- |
| FR-41 | The actions column holds exactly two actions: **Start Print** and **View Details**. There is no third action, no overflow menu, no row context menu and no bulk selection anywhere in the grid. |
| FR-42 | **View Details** is a link to the bundle's details hash route for that file — `#/details?printer=<the printer's device id>&path=<the file path>` (FR-46) — keyboard reachable, so it can also be opened in a new tab. The printer travels in the hash because the same path on two printers is two records (FR-4), so a path alone does not name a file (PMC-02, DSG-06). |
| FR-43 | **Start Print** opens the confirmation defined in the UI specification §4.7. Nothing is sent until the person confirms. |
| FR-44 | Both actions appear on every row. **Start Print** is shown disabled, with its reason in plain words beside it, in five cases: **the host's answer that the caller may operate that printer (action `operate` on the device)** is false; the module's grant is missing on that printer; the printer is not connected; the printer reports a job in progress, or its own guard for a print start would refuse one now (FR-56); and the file is not a print job — its lowercased `display_name` extension is not `gcode`, `bgcode` or `bgc`. The first and second reasons are one access question asked twice, with the caller as the subject and with the instance as the subject (DSG-03). |
| FR-45 | No row and no other surface of the module offers download, delete, rename, move, upload, copy or any other write. |

### H. Details page

| ID | Requirement |
| --- | --- |
| FR-46 | The details page is the bundle's own hash route, `#/details?printer=<the printer's device id>&path=<the file path>` — not a module registration (ui §1, ui §6). The printer is in the hash so a path held by two printers names one file (FR-4); a hash with a path and no printer still opens when exactly one visible printer holds it. A reload re-reads it. An unknown path, an invisible printer or an unnameable path renders a not-found statement inside the module page, with a control back to the grid. |
| FR-47 | The thumbnail is shown 320 px wide at its natural aspect ratio, never stretched, cropped or letterboxed into a different shape, on a neutral background. It is requested from the module's own `/thumbnail?printer=&path=` route, which relays the printer's picture to any caller who may **view** that printer — so a viewer sees the preview whenever the module can reach a picture (FR-91). Where it cannot — PrusaLink is not configured for that printer, and the caller may not operate it either — the image is requested from the host's own device thumbnail route with the caller's session and the placeholder names that reason rather than showing a generic failure (PMC-02). An image that fails to load for any other reason shows the placeholder and states that the preview could not be loaded; a file with no picture shows a placeholder box of the same size reading "no preview". |
| FR-48 | Metadata is grouped into File, Slicer, Print summary and Enrichment. The groups and the fields in them are fixed by the UI specification §4.4. |
| FR-49 | Every field the index holds for the file is either shown in one of those groups (including the file's own `path`, in the File group), shown in the slicer-configuration section of the UI specification §4.5, or listed in the data model §13.1 as held but deliberately not shown. No field is silently dropped. |
| FR-50 | A back control returns to the results grid with the query, filters, sort and page exactly as they were. |
| FR-51 | The full print history is a grid at the bottom of the page, newest first, with columns started, ended, duration, outcome and job id, and a line stating how many rows it shows. Every record the index holds for the file is shown: there is no row cap (REV-45). |
| FR-52 | A file with no recorded prints shows a one-line statement in place of the grid. The grid is not drawn empty and no column headers appear. |
| FR-53 | The page carries a **Start Print** button using the same confirmation as the row action (FR-43). |

### I. Starting a print

| ID | Requirement |
| --- | --- |
| FR-54 | Nothing is sent before the person confirms. Cancelling the confirmation sends nothing and closes it. |
| FR-55 | The confirmation names the file's display name, the printer's name and model, and the estimated duration when the file name carries one, and states that the printer will start printing immediately. |
| FR-56 | A print start is decided by the printer's own declared guard, never by a word the module interprets. Immediately before sending — after the confirmation is accepted, at the moment of the send — the route re-reads two things: the device record's state word, and the guard/vocabulary that printer serves for a print start. It refuses when that guard does not accept the current state, and the refusal quotes the printer's own word. `FINISHED` is the measured resting state of the reference printer and its guard accepts a start, so it is allowed; the module never refuses on a word like `idle`, which this printer does not report. The word `idle` does not appear in this specification as a state test. |
| FR-57 | While the command is in flight the dialog is modal and stays so: both buttons are disabled, the confirming button reads "Sending…", and neither `Escape` nor a click outside dismisses it, so the grid behind it is not reachable. One confirmation sends at most one command; a second press cannot produce a second command. There is no automatic retry after a refusal or a failure — the dialog reports the outcome (FR-58) and a new confirmation may be opened. |
| FR-58 | After the command returns, the page states what happened in plain words and quotes the printer's reported state word. It never claims the print started on the strength of the module's own request alone; when the state cannot be read it says so. On a refusal the route re-stats the file's path (`GET …/devices/{id}/files?path=<file>`, which answers the entry with 200 while the file exists); when the printer no longer holds it the page says the file is no longer on the stick rather than blaming the printer, and the row is dropped at the next completed read of that folder (FR-98). |
| FR-59 | Starting a print requires the operator permission class. The route checks the caller and refuses a viewer, and that refusal is proved by a direct request rather than by observing a disabled button. **The check itself is the host's answer that this caller may operate that printer — action `operate` on the device, the printer's id as the object — asked once per principal and cached for 60 s.** A printer whose answer cannot be obtained refuses (FR-70) rather than assuming either answer, and the live acceptance run proves an administrator gets `true` and a viewer `false` (DSG-03, AC-5). |

### J. Indexing and freshness

| ID | Requirement |
| --- | --- |
| FR-60 | The index is built by a background pass, one pass at a time per indexed printer. It starts at module start when no usable persisted index exists, and it never runs inside a request handler. Requests read an immutable snapshot (FR-97). |
| FR-61 | **An empty item list is never an empty folder, and the module wire carries no reading flag to tell them apart** (`deviceapi.Listing` carries `Entry`, `Storages`, `Items`, `Total`, `Limit`, `Offset`). A read may replace a folder's rows only when it answers a **non-empty** item list. The indexer retries an empty answer after 2 seconds, at most three attempts in one pass, and keeps its previous rows while the read does not land. A folder still empty after the third attempt is counted as deferred, queued for the next pass, keeps its previous rows, is never recorded as empty, and does not stop the pass finishing. A read answered while the configured storage is absent is a failure, not an empty folder (FR-93). |
| FR-62 | A folder's snapshot is replaced only from a completed read — one that answered a non-empty item list — and only while the configured storage is mounted as the same pass's storage-root read found it. Files that disappeared are therefore removed only when a completed read of their folder replaces it; no row is removed because its timestamp is older than something, and no row is removed while the stick is out (FR-93). The cost of the rule is named: a genuinely empty folder is retried and deferred on every pass and never gains rows, which the reference tree has none of, and the deferral is visible in `/status`. |
| FR-63 | Listing requests are paced at one second or more apart. A full sweep is not started while a printer reports a job in progress, and `refresh=true` is never used while a print is running. |
| FR-64 | Routine updates come from the indexed printers' events, **subscribed to through `bus.subscribe` under the `observe` permission** — the module publishes no events, so the manifest declares no `events:` key (PMC-01) — applied per folder: `device.files.changed` (device and folder path, fires when a read begins and when it lands), `device.storages.changed` (a stick in or out, FR-93), and `device.job.started` and `device.job.settled` read from a durable, resumable cursor, which refresh the print-history snapshot when a job settles. A file-change event that arrives while a print is running marks that folder dirty, and it is read after the job settles. A full sweep runs daily as the backstop for changes made while nothing was watching. |
| FR-65 | The screen states the index state in one line beside the total count: during a first build, the files found and the folders read so far — never a fraction of a total the module cannot know before it finishes; afterwards, the last completed time and the file count. |
| FR-66 | While a first build is incomplete the grid serves what is indexed and the line says the index is still being built. A folder that has never completed a read contributes no rows; it is never recorded as an empty folder. |

### K. Permissions, and answering as the caller

| ID | Requirement |
| --- | --- |
| FR-67 | Every route resolves the printers as the caller, by listing devices with the caller's principal. The index is served only for printers in the caller's visible set, and every row carries the printer it belongs to (OQ-2). The visibility answer is cached per principal for 60 seconds and is never cached across principals (FR-95). |
| FR-68 | A printer outside the caller's visible set answers exactly as a printer that does not exist: same status, same fault code, same body. Its files are absent from every grid, count and filter, and nothing on the screen hints that the printer exists. |
| FR-69 | Every count, total and index-status line is computed over the caller's filtered set and over the caller's visible printers. A filtered list beside an unfiltered total is a defect, and so is a total that includes a printer the caller cannot see. |
| FR-70 | No principal, or a host that cannot answer the fleet question, means refusal. The module never falls back to its own identity, never serves the index to an unidentified caller, and never serves a stale fleet answer in place of a refusal — the 60-second cache is a cache, not a fallback. |
| FR-71 | The UI is not a security boundary. Every control maps to a route whose refusal for a viewer is proved by a direct request, and no route exists only because the UI does not draw a control for it. Two routes carry no screen control and are stated as such: `/status` (the module's counters, read-only, FR-96) and `/reindex` (an operator's trigger for a full rebuild, refused without the operate class). Both appear in the OpenAPI fragment with their required action. |
| FR-72 | The only write the module makes to a printer is the print-start command. It never calls file delete, folder create or delete, file upload, or a transfer. `/reindex` and `/status` touch the module's own index and counters and write nothing to a printer. |

### L. Installation and settings

| ID | Requirement |
| --- | --- |
| FR-73 | The install instructions, in the README and on the module page, state as a numbered per-printer step that a signed-in administrator must write the operator grant, because reading a printer's folders takes the operate class and an install grants only the viewer role. The step carries the exact request. The manifest's `summary` carries the same obligation in one sentence, so the card an operator reads before installing names it too (REV-28). |
| FR-74 | Where the grant is missing, the screen names that printer — its device id and the instance's subject — and shows the paste-ready grant request with both already substituted, once per printer whose grant is missing. |
| FR-75 | Settings are `printer` (optional: the printer to index; empty indexes every printer the caller can see, a device id restricts the index to that one), `enrich_from_prusalink` (on by default, effective only when `prusalink_url`, `prusalink_user` and `prusalink_password` are all set, and switchable off; it enables the `.bgcode` head read), `enrich_gcode_full_read` (off by default; enables the whole-file `.gcode` read and states its cost in its own summary: about 23 hours of the printer's time and about 22 days at the default budget), `enrich_gcode_daily_mb` (default 500; the daily transfer budget for that pass), `prusalink_url`, `prusalink_user` and `prusalink_password`. Every setting is optional. |
| FR-76 | The PrusaLink password is held only as a secret option: never written to the module's store, never logged, never rendered back into a page, never placed in a URL. |
| FR-77 | A settings save is a module restart. The persisted index survives it and the module serves the loaded index immediately rather than walking the printers again. A changed `printer` value invalidates the index and starts a fresh build (data model §11). |
| FR-78 | The module installs and serves with every optional setting absent, including PrusaLink entirely unconfigured, and with no index yet built. It always starts: no operator input — a bad address, a failed login, an unknown device id — makes it exit or fail to serve (FR-94). |

### M. Metadata depth, and what it costs

The operator's requirement, in substance: as much metadata as can be extracted from Connect, from
PrusaLink, and from inside the file itself — layer height, filament swaps and tool changes, and slicer
settings such as supports, support type, brim and fuzzy skin — so that the details page is a deep
understanding of one file rather than a nicer search row.

| ID | Requirement |
| --- | --- |
| FR-79 | The record keeps **every raw field obtained for a file**, each tagged with the source it came from: the Connect listing entry as reported, the file name as written, the `.bgcode` text metadata block, and the `.gcode` slicer configuration. Each block is stored as a map of key to value and never as a fixed schema: a key the module does not recognise is kept and shown, so a setting added by a future PrusaSlicer appears without a code change. |
| FR-80 | With `enrich_from_prusalink` on — the default whenever the PrusaLink address and both credentials are configured — the module reads the leading bytes of a **`.bgcode` file only**, closes the download as soon as the text metadata block has been read (measured: the block chain ends at offset 42,257, so the read is capped at 64 KiB), and stores **every key the block carries** — on the measured files `printer_model`, `filament_type` per extruder, `nozzle_diameter`, `layer_height`, filament used per extruder and estimated printing time. No other file type is opened for its head. |
| FR-81 | With `enrich_gcode_full_read` enabled, the module streams a plain `.gcode` file exactly once and extracts: every `; key = value` comment line, the whole `prusaslicer_config` block between its begin and end markers as a key-to-value map (`layer_height`, `perimeters`, `fill_pattern`, `support_material`, `support_material_type`, `brim_width`, `fuzzy_skin`, `fuzzy_skin_thickness`, per-extruder `filament_type` and filament used, per-mode estimated times, and every other key present), and the number of tool changes seen in the body with the distinct tools used. The file is not stored: the read is a stream, and the bytes are discarded as they pass. |
| FR-82 | The cost of both passes is stated in the manifest prose, the option summaries and the README, not discovered, and the two figures differ by an order of magnitude. **Full read:** the configuration sits in the last ~17 KB, PrusaLink refuses HTTP Range, the printer serves about 128 KB/s, one 49 MB file took 383 s; across the measured tree the `.gcode` files number 571, hold 10.04 GiB and cost about 23.4 hours of the printer's own time — about 22 days elapsed at the default 500 MB daily budget. It is therefore best effort: background, one file at a time, at most `enrich_gcode_daily_mb` megabytes per day, paused while a print is running, resumed where it stopped after a restart, and switched off unless the operator turns it on. **Head read:** one pass over 666 files, 43.6 MB, about four minutes in total, run once per file version. It also pauses while a print is running. |
| FR-83 | A file version is read once. A version that changes (path + size + modified) is re-queued. Files are ordered so that the ones the operator actually prints go first: those with print history, newest last-printed first, then the rest by modified date descending. A file is started only when its own size fits what remains of that day's budget; a file larger than the whole daily budget — the largest on the tree is 690.8 MiB, about 1.4 days of it — is skipped, and its own page says so rather than promising a read that cannot happen. |
| FR-84 | Raw blocks are persisted per file version in their own document, loaded on demand by the details route, and never held in memory for the whole tree. A document whose version no longer exists is pruned at the next build. |
| FR-85 | Every stored value carries its source — Connect listing, file name, PrusaLink head, PrusaLink full read — and the details page states it per group. A derived aggregate is kept beside the raw map and never instead of it: storing a raw block never discards a derived value. |
| FR-86 | A lower-precedence source never overrides a higher one: a PrusaLink value never replaces a listing field, and a file's own header never replaces a name-derived material. A disagreement is kept under its own key and is visible on the details page as the lower source's value, not silently resolved. |
| FR-87 | For a file whose configuration has not been read, the details page says so and says what reading it would cost — rather than drawing an empty section that a reader takes as "this file carries nothing". |
| FR-88 | Enrichment caps: 64 KiB and one concurrent request for a head read, one file at a time for a full read. No enrichment pass blocks a screen request, the index build, or the process's liveness answer. |
| FR-89 | A download is permitted for enrichment and nothing is kept from it. The module may stream a file into memory, or into a temporary file inside the module's own data directory when the content must be walked twice, and it **deletes its copy immediately after the extraction**. Nothing survives the pass: no content is served, cached for a later request, or logged, and a temporary file left behind by an interrupted download is removed at the next start. |
| FR-90 | A whole-file SHA-256 is an **optional** field, computed only while a full download has already happened during the deep pass. It is never fetched in order to be hashed, its absence is normal and is never shown as an error, and the details page shows the value when it exists and says why it does not when it does not. |

### N. States and rules added by review 1

Each line below closes a gap found in review 1; the decisions behind them are recorded in
`docs/decisions.md`.

| ID | Requirement |
| --- | --- |
| FR-91 | **The preview is served by the module first, and by the host's own route when the module cannot reach a picture.** `GET /thumbnail?printer=<device id>&path=<file path>` resolves the printer as the caller (FR-42's printer parameter) and asks the same visibility question every reading route asks (FR-67); a caller who may not view that printer gets exactly the answer a nonexistent printer gets (FR-68). For a caller who may view it, the module fetches the picture from **the same printer's PrusaLink** (`/thumb/l/…`, with the module's own Digest credentials, inside the one declared egress entry) and relays it in the response — the module acting as its own identity, which is the property this requirement is about, and which is what lets a viewer, who carries only `observe`, see the preview at all. **Where PrusaLink is not configured for that printer the route answers 503 `PREVIEW_UNAVAILABLE`, and the bundle's image element asks the host's device thumbnail route directly with the caller's own session:** an operator, who holds `operate` on the printer, sees the picture, and a viewer sees a placeholder that names the reason — the operator permission on that printer, or a PrusaLink connection — rather than a generic failure (PMC-02). **Only a 404 from the source, after a successful resolve, means *no picture*;** a 5xx or a timeout is a failure, never an absence. No image bytes are stored: not in the index, not on disk, not in a log. |
| FR-92 | **The live state line is a second call.** The details page's printer-state line is answered by `GET /printer-state?printer=<device id>&path=<file path>`: one device read of that printer's state at the moment the line is shown. `/file` stays index-only (FR-8) — it makes no device read and its answer never carries a live state. The call has its own failure text (`the printer did not answer, so its state is unknown`), and its cost is one device read per details view. |
| FR-93 | **A removed stick is a state, never an empty folder.** `device.storages.changed` is subscribed to. When the configured storage is absent — no storage reported, or the configured one missing as the pass's own storage-root read found it — a folder read that answers is a **failure** and never an empty folder (FR-61); the index is served unchanged; no row may be removed, because a completed read that removes rows requires a non-empty answer **and** a mount the same pass saw present (FR-62); and the screen says the stick is out (ui §3.10). The configured storage is the sole `usb` entry a printer reports; where it reports two, the one mounted at `/usb`, else the first. |
| FR-94 | **The module always starts and always serves.** An unusable `prusalink_url` (a scheme other than `http`, a port, userinfo, a foreign host, a redirect — MR-8), a failed Digest login, or a PrusaLink that does not answer switches enrichment off with a named reason, shown in one line on the module's screens and in the option's own settings line; the index, the grid and the print start are unaffected. No operator input produces an exit, a crash loop or an unserved module: a typo in an address must not take the extension down. |
| FR-95 | **Per-caller answers are cached for 60 seconds.** The visibility answer (which printers this caller can see), the caller's own operate answer for one printer, and the module's own grant answer are each cached per principal for 60 s. A page view asks at most one of each. A denial from the host invalidates that principal's entry rather than being cached as an allow; nothing is cached across principals and no answer outlives its TTL. This is what lets NFR-3's 50 ms and FR-44's disabled-with-its-reason both hold on a cold cache. |
| FR-96 | **Counters are an instrument, and they live on `/status`.** `GET /status` answers, **per enabled printer** (FR-111): PrusaLink requests made and bytes read, separated by source (head read, full read); the number of raw metadata documents held; files and folders indexed; the times of the last completed read and the last completed sweep; the enrichment queue depth; whether enrichment is on, and the reason when it is off. It also gives the module-wide totals across the enabled set. The counters are cumulative since the module started. They carry no file content, no path and no credential. This is how AC-13 is closed and how the operator answers *did it download my files*. |
| FR-97 | **A request reads an immutable snapshot.** The structure a request starts with is the structure it finishes with, even while a folder update or the daily sweep publishes. An update publishes atomically — a complete new state replaces the old in one step — so no reader sees half a folder. A page that no longer exists after an update is clamped (FR-30), never answered with an error. |
| FR-98 | **A file that vanished between index and action has its own outcome.** On a print refusal the route re-stats the path (`GET …/devices/{id}/files?path=<file>`, which answers the entry with 200 while it exists). When the printer answers that the entry does not exist, the person is told the file is no longer on the stick, the refusal is not reported as the printer's fault, and the row disappears at the next completed read of that folder (FR-62). A re-stat that cannot be answered says so rather than guessing. |
| FR-99 | **The fleet changes the grid only when there is a fleet to show.** When the caller can see exactly one printer, nothing about a printer is rendered in the grid — no filter, no prefix, no column — and the locked layout of ui §3.1 is unchanged. When the caller can see more than one, one printer filter sits beside the search input (multi-select over the visible printers plus `all printers`), the count line carries the number of printers, and the filename cell's second line is prefixed with the printer's name. Counts, filters and totals stay computed over the visible and selected set (FR-69). The printer's name is never a link. |

### O. The landing page — the operator's requirement, added before build

The operator asked for the module's first screen to show the farm and the selected printer's live work
beside the search grid. These lines state it; ui §1 and ui §3 draw it.

| ID | Requirement |
| --- | --- |
| FR-100 | **The landing page is one screen with two panes.** The left pane is the printer list and the live view of the selected printer; the right pane is the results grid of FR-9 to FR-45, unchanged — eight columns (FR-31), 25 rows (FR-27), numbered paging at the bottom right (FR-28), exactly two row actions (FR-41). The default hash route is `#/`, which is what the host's navigation opens and what a reload restores. The details page stays its own screen (FR-46). |
| FR-101 | **The left pane lists the printers and holds the selection.** It shows every printer in the farm the caller can see, one row each: the printer's name, its own state word and whether it is connected. At most one printer is selected at a time, the selection is written into the URL as `printer=<device id>`, and a reload, a shared link or the back button keeps it. With exactly one visible printer, that printer is selected automatically; with more than one and no selection in the URL, nothing is selected and the pane asks for a choice. The list is ordered by name. |
| FR-102 | **While the selected printer prints, the left pane shows the work.** It shows the live job — state word, job id, progress, elapsed and remaining time where the host reports them, and the name of the file that job is printing — and beneath it the same content the details page shows for that file: the thumbnail, the File, Slicer, Print summary and Enrichment groups (ui §4.4), the slicer configuration in its four states (ui §4.5), and the full print history, newest first (FR-51). The file is found by the job's own path in the index; when it is not there — deleted, renamed, or a print that did not come from the stick — the pane shows the job's own file name and says the file is no longer on the stick. The job's fields come from the host's device record and job row; the file's fields come from the index; the pane never claims a fact the host did not report. |
| FR-103 | **While the selected printer is not printing, the left pane shows the printer and nothing about a file.** Name, model and firmware line, its own state word, whether it is connected, and when its last job settled. No file group, no placeholder file and no empty metadata block is drawn. |
| FR-104 | **The left pane has stated states, never a blank area.** *Printer not answering* — the device record's `connected` flag is false, or the last read failed: the printer's name, the last state the host reported and the words `the printer is not answering`. *Stick out* — `device.storages.changed` (FR-93): the printer's name, its state word and `the USB stick is out, so its files cannot be read`. *No printer visible* — `no printer available`, with no name and no device id (FR-68). *Nothing selected* — the list and `choose a printer to see it live`. |
| FR-105 | **The left pane is live; the page is not.** The browser asks `/printers` and, when a printer is selected, `/live?printer=<id>` on an interval of 2.5 s — never faster than 2 s, never slower than 3 s — and redraws the left pane only. It is never a full page reload: the right pane's query, filters, sort, page, scroll position and any open dialog survive a refresh untouched, and a refresh does not re-fetch the grid. The interval pauses while the tab is hidden and resumes when it is shown. The refresh reads no printer's folders and runs no enrichment: the two routes answer from the host's device record, the job rows the module already holds, and the index (FR-92). |
| FR-106 | **Start Print moves the live view.** A print started from a row or from the details page moves the left pane's selection to the printer the command went to — whether or not that printer was selected — and within one refresh cycle the pane shows the file the host says is printing. The content is the host's own running job, never the module's request: until the host reports the job the pane says the print was sent and the printer has not reported it yet (FR-58); when the host's job row and state word say so, the file is shown as printing. No page reload is involved and the grid is unchanged (FR-57). |
| FR-107 | **The list is the caller's own view, and nothing else.** The printer list is built from the caller's visible set with the same answer every reading route uses (FR-67): a printer the caller cannot see is absent from the list, and a URL that names it answers exactly as a nonexistent printer does — same status, same fault code, same body, with no fragment of that printer anywhere in it (FR-68). Selecting a printer never widens what the caller can see, and the count line, filters and totals stay computed over the visible set (FR-69). |

### P. Several printers: what is enabled, what is indexed, and in what order

The operator asked to choose which printers the extension works on, and for indexing to run across
several printers without one printer's trouble touching another's records. These lines state it.

| ID | Requirement |
| --- | --- |
| FR-108 | **The enabled-printer set is the operator's, and it is persisted.** Every printer the caller can see is enabled by default. The operator switches a printer off or on from its row in the landing page's printer list (FR-101); the flag is stored per device id in the module's own data directory and survives a restart. A switched-off printer is not walked, not enriched, contributes no rows to any grid, count or filter, and its list row says it is not enabled by this extension with a one-line reason. The toggle takes effect at once, without a settings save and without a restart; switching a printer on starts only that printer's first pass (FR-109). Switching requires the caller's operator right on that printer — the same check a print start makes (FR-59) — so a viewer sees the switch disabled with its reason and the route refuses a direct request. The `printer` setting stays the default for the set: empty means every visible printer, a device id means only that one, and a printer excluded by `printer` cannot be switched on — its row says so. A printer the caller cannot see is never listed and never enabled (FR-107). |
| FR-109 | **One index per printer.** Each enabled printer has its own index document in the module's data directory, named from its device id, and each document carries its own schema version, its own walk state, its own last-completed time, its own print-history snapshot, its own enrichment queue and counters, and its own storage and connection state. Every file and history record carries the printer it belongs to. A printer's records are replaced only by that printer's own completed reads, and one printer's failure, stick-out (FR-93) or unreachable state never removes, empties or blocks another printer's index. |
| FR-110 | **One scheduler works across the printers.** Background work iterates the enabled printers round-robin, with **one listing request in flight for the whole module** and the one-second minimum spacing (FR-63) honoured globally rather than per printer — the printer paces the request, not the printer's turn. A printer that fails repeatedly backs off on its own schedule while the others continue; a printer that is printing is skipped for refresh (FR-63) while the others are still refreshed; the daily sweep runs per printer; each printer keeps its own enrichment queue and its own daily megabyte budget. One printer's slow or failing walk delays only its own records. |
| FR-111 | **Status is per printer, and the screen says it.** `/status` reports, for each enabled printer: files indexed, folders read, the time of its last completed read, its enrichment queue depth and its PrusaLink request and byte counters, plus its storage and connection state. The landing page's printer list shows each printer's index state in its row (ui §3.2). A module-level line gives the totals across the enabled set. |
| FR-112 | **The memory budget covers every enabled printer.** NFR-1's 64 MiB declared budget and 48 MiB measured resident ceiling apply to the **sum** of every enabled printer's in-memory index, not to one printer. The measured per-file resident cost is about 500 bytes (data model §11), so a printer of the reference size is a few MiB resident and the budget covers roughly ten of them; the measurement is repeated with the number of printers the operator actually enables and recorded, so the arithmetic in the design is a measurement and not an estimate. |

## 6. Non-functional requirements

| ID | Requirement |
| --- | --- |
| NFR-1 | **Memory.** The declared budget is 64 MiB (`needs.memory_mib: 64`). The measured resident peak with **every enabled printer's index loaded** must stay at or below 48 MiB, leaving the budget headroom for the runtime's own overhead; the measurement is recorded with the command that produced it, and repeated with the number of printers enabled (FR-112). The reference tree is one printer's (1,248 files, 341 folders); at roughly 500 bytes per record it is a few MiB resident, so the ceiling covers about ten printers of that size. |
| NFR-2 | **CPU at rest.** No polling loop in the process. With nothing happening the process uses no measurable CPU: work happens on a printer's change or job event, on the daily sweep, and on a request. The landing page's 2–3 s left-pane refresh (FR-105) is a browser interval that makes a request; it starts no server-side loop, and the route it calls is answered from the host's device record and the index. |
| NFR-3 | **Latency.** A search-and-page request over the full index answers in under 50 ms of server time, and a page of 25 rows is interactive in under 200 ms on a LAN. Both measured on the reference instance and recorded. The per-caller answers a request needs are cached for 60 seconds (FR-95), so a cold cache is the worst case, not every case. |
| NFR-4 | **Thumbnail cost, and whose budget it is.** The browser asks for at most one image per row on the current page and never more than 25 per page view, each from the module's own `/thumbnail` route (FR-91). Presence is decided by that request: a 404 or a failed load draws the placeholder and never collapses the row (FR-32). The module issues no presence probe of its own — not during indexing, not inside a request — so a page view can never add 25 device round trips to a 50 ms budget. `has_thumbnail` in the index is only a cached hint learned when the details page asks (data model §6). |
| NFR-5 | **One static binary.** The module builds with a plain `go build ./...`, `CGO_ENABLED=0`, no Makefile, no `go generate` step and no cgo. Anything generated is committed. |
| NFR-6 | **No host toolchain.** The build runs in a container; Node lives in CI, not on the instance host. The UI bundle is built by the declared bundle command and committed as build output; the module runs and serves without the bundle. |
| NFR-7 | **Release size.** The repository plus bundle stays under the marketplace's 50 MB release limit. |
| NFR-8 | **Logging.** Transitions only: index started, index completed with counts, a folder that kept failing, a print sent and what the printer answered, a refusal. No per-file line, no per-request line, no credential, no file content. |
| NFR-9 | **Restart safety.** The index and the print-history snapshot carry a schema version. A document written by a newer release is refused by name rather than half-read. |
| NFR-10 | **Time.** Instants are stored as UTC and rendered in the reader's local zone. Durations are computed from UTC instants, never from formatted strings. A job whose end equals its start has no duration. |
| NFR-11 | **Accessibility of the controls.** Every filter, sort control, action and page link is reachable by keyboard and carries a text label or an accessible name; colour is never the only signal of sort direction, filter state or print state. |
| NFR-12 | **Enrichment cost.** A `.bgcode` head read is capped at 64 KiB, one file at a time; on the measured printer that is about 0.35 s per file and leaves the printer healthy. The whole head pass over the measured tree is 666 files, 43.6 MB, about four minutes, once per file version. A `.gcode` full read is capped by the daily megabyte budget, one file at a time, and is never run while a print is in progress; the head read pauses during a print too. The full pass covers 571 files and 10.04 GiB on the measured tree — about 23.4 hours of the printer's time, about 22 days elapsed at the 500 MB default — and skips any file larger than a whole day's budget (FR-83). Neither pass blocks the index from serving or the process from answering. |
| NFR-13 | **Storage for raw metadata.** A parsed `.gcode` configuration is roughly 200 to 400 keys, so the raw documents are one small file per read file version, loaded on demand and never resident. The worst case, every file read, is a few tens of megabytes of disk; each printer's index document stays under a couple of megabytes. Neither figure is allowed to push resident memory past the NFR-1 budget, and the measured disk total for the reference tree is recorded. |
| NFR-14 | **Temporary space for a download.** At most one downloaded file exists at a time, inside the module's data directory, and it is deleted as soon as its metadata has been extracted. The module checks free space before starting a download and refuses one unless **twice the file's own size** is free, rather than filling the volume, and it removes any leftover temporary file when it starts. On the measured tree the largest single file is **690.8 MiB** (`usb/taran/MECCA_full_bed_0.4n_0.1mm_PLA_MK4IS_3d3h43m.gcode`, 724,381,206 bytes): at the measured 128 KB/s it holds the one temporary slot for about 90 minutes and is about 1.4 days of the default daily budget. The cap is one file of that order, never a tree's worth (FR-83). |

## 7. Marketplace submission requirements

The rule set is `docs/program/prusa-marketplace-rules.md` in the portfolio repository (R1–R18, its
§3 audit, §4 checklist, §6 pipeline). This section states what that means for this module. It is a
requirement set, not advice: a submission that fails any line here is not ready to be tagged.

| ID | Requirement |
| --- | --- |
| MR-1 | The repository is public, under the author's own account, and the manifest's `license`, `title`, `summary` and codeowner strings are plain text with no control characters, line breaks or direction overrides. |
| MR-2 | Releases are signed by the marketplace builder from a `v*` tag, with the signing key held in a GitHub environment named `release` and passed by name, and a trusted publisher registered for the extension id, this repository, the workflow file name `release.yml` and the environment `release`. |
| MR-3 | The tag ends with the version. Four strings are shown equal in the submission record: the manifest's `version`, the version literal the process reports, the newest `##` heading in `CHANGELOG.md`, and the tag's tail. The equality is kept by a test that reads `module.yaml` and the binary's version literal from the tree — `TestManifestAndBinaryVersionsMatch` — because a rejected release is re-cut with a new number and that is exactly the moment the four drift apart. The version is a bare `MAJOR.MINOR.PATCH` with no prerelease suffix; a beta is a GitHub pre-release, not a suffix. |
| MR-4 | The manifest key set is the closed set the SDK defines, enumerated in MR-17. Every declaration is traced to a call site and every call site to a declaration: an option, a permission, an action or an egress entry that no code path reaches is removed, and a code path with no declaration is added. There is no event declaration to trace in either direction: this module publishes no events, and the device events it reads are subscribed to through `bus.subscribe` under `observe` (FR-64, PMC-01). |
| MR-5 | Egress: exactly one entry is expected — the optional PrusaLink address the operator enters, declared with `option:` naming the `prusalink_url` option, port 80, `from: process`, a `why` of at most 200 characters and a `sends` of at most 300. Nothing else dials: the host is reached through the SDK, and the UI bundle makes no connection outside the host's own origin. |
| MR-6 | The egress entry's prose names the data and the transfer, not the protocol. `why` says the module reads slicer metadata from files on the printer's stick. `sends` names the username and password that travel with the request and the path of the file being read, and says that the file itself is downloaded when the operator enables the deep read and its copy deleted immediately afterwards — because that is what the operator approves, and a head read, a whole-file read and a temporary copy on disk are three different promises. `sends` must also say that **the module reads the beginning of a file even when the deep read is off**, and that nothing of it is kept: the operator who leaves the deep read off has still approved a read of the file. Both `why` and `sends` are measured with `scripts/manifest-ceilings.py` in the release build, because the 200 and 300 character ceilings are enforced only at install. |
| MR-7 | The entry is declared in the same release as the code path that uses it. *Unavailable* here means the code path does not exist in that release — not that an operator-facing switch is off, since both enrichment switches default as FR-75 states. A declaration shipped while its code path is absent, or an entry for a port the code does not use, is a false statement to the person approving the install. |
| MR-8 | The declared space is enforced where the connection is made: only `http`, only port 80, only the host in the option, no userinfo, no path outside the one being read, and every redirect refused. A table of refused inputs each provably opens zero connections is kept. A refused input never stops the module: enrichment switches off with a named reason (FR-94). |
| MR-9 | `checks:` declares the actions the routes ask for — `operate_resource` for starting a print, for switching a printer on or off, and for the operator's `/reindex`. Every non-GET route goes through one helper that asks the host about the caller, and a source-walking test fails when a new non-GET registration is not wrapped. A route whose action is not declared answers a refusal, not an allow. |
| MR-10 | Every read answers as the caller (R8), and every route that takes a file path resolves its printer as the caller (R9). The proof is a fake fleet returning two printers for one principal and one for another: every reading route answers with the caller's own set, and an invisible printer and a nonexistent one answer byte-identically. |
| MR-11 | Filtering is total (R10): the rows, the total on the count line, the index-status line, the printer list and every aggregate answer the caller's set. A fixture with one visible and one invisible printer asserts the same visible number everywhere. The print route's answer body is a read as well (R11): it carries the printer's state word read back after the send, and that word is answered as the caller like any other reading route. |
| MR-12 | Fail closed (R12): no principal and no answer from the host are both refusals, covering every route in the inventory. |
| MR-13 | An **OpenAPI 3.1 fragment** is shipped at the manifest's `openapi:` key, one operation per route, each with `operationId`, `summary` and `description`, paths relative to the module's mount. The nine paths are `/files`, `/file`, `/printers` (GET the list, POST one printer's enabled flag), `/live`, `/printer-state`, `/thumbnail`, `/print` (POST), `/reindex` (POST) and `/status`. The bundle's screens are hash routes, not registrations, and the module registers no catch-all (ui §1). The path set in the fragment equals the set of registrations in the code, and both the path count and the operation count are recorded. The host serves it at `<mount>/openapi.json`. |
| MR-14 | The **UI bundle** is declared under `ui:` with `entry`, `library` and `contributes`, written by `module add` rather than by hand. It is served by the host at `/api/v1/modules/{namespace}/ui/<entry>`, and the proof that it landed is a 200 with the bundle's bytes at that path — derived from the manifest's `entry`, not typed by hand. The locale catalogue is flat with string values only. The bundle is additive: the module installs, runs and serves with it absent, and the module reads its namespace from the host object rather than hard-coding it. |
| MR-15 | Before the first submission the §3 audit is run against the tree as it will be tagged, its verdict table (one row per registration, row count equal to the registration count) is kept in `docs/`, and each of R1–R18 has its named check with its output recorded. |
| MR-16 | Release notes are written for the person installing: what changed, that the install must be re-added when `checks:` or `egress:` changed, and the per-printer grant step. They do not address a reviewer, and the release body carries no review narration. |
| MR-17 | The manifest declares exactly this key set, each key traced to the code that needs it: `permissions` (`observe` for the reads and for the device event subscriptions, `operate` for the print start), `checks` (`operate_resource`, MR-9), `egress` (the `prusalink_url` option, port 80, `from: process` — MR-5), `openapi` (MR-13), `ui` (MR-14), and `needs` (`data: true` for one index document per enabled printer, the enabled set, the raw documents and the temporary file; `memory_mib: 64`). **`events` is absent, and its absence is a decision rather than an oversight:** that key names the endpoints a module *publishes* on, and this module publishes none. The device events it reacts to are subscribed to through `bus.subscribe` under the `observe` permission, which needs no manifest declaration (FR-64, PMC-01). §3's audit is run against this list, so an undeclared call path is a finding rather than a surprise at install. |

### 7.1 Egress honesty: what is rendered and what is sent

The reviewer reads a rendered surface as a transmission. This table is the claim the manifest makes,
and each row must survive being read against the code.

| Surface | What crosses it | Declared as |
| --- | --- | --- |
| Module → host (device listing, job history, the live pane's refresh, the print command) | Requests and answers over the SDK's own connection to the server, never a socket of the module's. The preview is the one place bytes travel through the module: it fetches the picture from the printer's **PrusaLink** (the egress row below) and relays it to a caller who may view that printer (FR-91). Where PrusaLink is not configured for that printer, the **bundle's image element** asks the host's device thumbnail route directly with the signed-in person's own session — a browser request to the host, carrying the operator permission that person already holds, and never a module one (PMC-02). | Nothing: this is not egress. The module opens no port and makes no outbound dial to the host. A relayed preview is the printer's rendered image, held only for the in-flight response and never stored. |
| Module → PrusaLink device, only when the head read, the deep read or a preview is on | The username and password (HTTP Digest) and the path of the file being read. The printer's bytes travel the other way: a `.bgcode` head of at most 64 KiB, a whole `.gcode` file when the operator has enabled the deep read, or the **preview picture** (measured 68 KB for a large thumbnail), held in memory or in one temporary file inside the module's data directory and deleted immediately after extraction or relay. Nothing else leaves the process. | The single `egress:` entry, `option: prusalink_url`, port 80, `from: process`. Its `why` says files are read for slicer metadata; its `sends` names the credentials, the requested path, that the beginning of a file is read even when the deep read is off, that the file is downloaded when the deep read is on, that the picture is fetched for the preview, and that the copy is deleted afterwards. |
| UI bundle → module routes | Calls to the module's own routes, through the host's client transport, same origin, carrying the signed-in person's session as the host handles it. | Nothing: no egress, and nothing is sent to a third party. |
| What the UI renders | The printer list — each printer's name, its own state word and whether it is connected — the selected printer's live state word, and when it is printing, the job's id, progress and elapsed/remaining time with the name of the file that job is printing; file display names and folder paths, material, nozzle, layer height, printer model, the printer's own firmware/model line, modified dates, estimated and actual durations, print counts, the 8.3 short name, the file size, the read-only flag, the file's full path, print history rows with their job ids and timestamps, the thumbnail image, the printer's device id and the instance's subject inside the paste-ready grant request, and — where the file has been read — the whole slicer configuration it contains: perimeters, fill pattern, support settings, brim, fuzzy skin, per-extruder filament and temperatures, per-mode times and every other key in the block. | Served by the host from the module's own routes to the signed-in person. The manifest's `summary` states that the page shows the files on the printers, their print history and their slicer settings, and that starting a print needs an operator grant an administrator writes on that printer. The device id and the instance subject are rendered by the module itself, so they belong in the `summary`, not in the PrusaLink `sends`. |
| Anything else | Nothing. No telemetry, no update check, no marketplace call at runtime. | Nothing declared, because nothing exists. |

## 8. Acceptance criteria

Each line names the observation that closes it. "The tests pass" is not one of them.

| ID | Criterion |
| --- | --- |
| AC-1 | On a live instance, a fresh install plus the documented per-printer grant yields a completed first index of the reference tree: 1,248 files across 341 folders, with the count line showing that number. The line during the build reports the files found and the folders read so far, never a fraction of a total; 1,248 and 341 are asserted only at completion (FR-65). |
| AC-2 | Searching a substring of a known filename returns that file on the first page under the default sort, and the count line's number is asserted arithmetically: it equals the sum of the row counts the paging control implies, and page 1 holds 25 rows whenever that total exceeds 25. |
| AC-3 | Material, modified, last-printed, duration and count filters each narrow the result set, and combining two narrows further; clearing one restores the set that the other alone produces. |
| AC-4 | A full index pass on the reference tree keeps resident memory at or below the NFR-1 figure, measured and recorded with the command. |
| AC-5 | A viewer can search, filter, sort, page and open a details page; a direct request to the print route as that viewer is refused, and the printer's job state is unchanged afterwards. |
| AC-6 | A file with a preview renders it in the grid and on the details page at its own aspect ratio; a firmware file renders the placeholder in both places and causes no layout shift. |
| AC-7 | The reference printer's job history dedupes to **102 distinct jobs over 53 files** from 107 rows, and the newest row is at the top of the details history grid. The dedupe key is the job's own id, and the count is **re-derived on the live 107 rows during the acceptance run** and recorded in `docs/acceptance-0.1.0.md`: if it comes out differently, this figure is corrected by the programme manager and the key is not changed to fit it. No row on the reference tree is unmatched — and an unmatched row is a legal state, not a failure: it stays in the history with its own count, and the Files count area says how many there are (FR-21). |
| AC-8 | A folder that answers an empty item list is retried after 2 s, at most three times in one pass, is never recorded as an empty folder, and its previous rows survive; a folder still empty on the third attempt is queued for the next pass and the pass still finishes. The check is deliberate: on a host whose listing cache has been flushed, a full folder answers empty, and no row may be lost to it (FR-61, FR-62). |
| AC-9 | A file deleted on the printer disappears from the grid after its folder's next completed read, and no stale row survives the daily sweep. |
| AC-10 | Starting a print from a row and from the details page both show the confirmation, send nothing on Cancel, and on confirm state the printer's own answer; a second print cannot be sent from one confirmation. |
| AC-11 | With the grant withdrawn, the screen names the printer, shows the paste-ready grant request, and disables the print action with that reason. |
| AC-12 | A release cut from a `v*` tag installs from the marketplace, and the bundle fetched at `/api/v1/modules/{namespace}/ui/<entry>` answers 200 with the bundle's bytes. |
| AC-13 | With the head read on, a `.bgcode` file gains material, nozzle, layer height, model and estimated duration in under 64 KiB read and the printer stays healthy afterwards. A plain `.gcode` file produces no download while the deep read is off, closed by two observations on `/status` rather than by a log line: the full-read request counter and the full-read byte counter are unchanged across the whole pass, and no raw metadata document exists for that file version. The same counters are what answer the operator's *did it download my files*. |
| AC-14 | After a `.gcode` deep read, the details page shows the slicer configuration grouped — layer height, perimeters, fill pattern, supports and support type, brim, fuzzy skin, per-extruder filament type and used, per-mode times, and the remainder — plus a tool-change count, and every key present in the block appears somewhere on the page or in its "everything else" table. |
| AC-15 | The deep read stops at its daily megabyte budget, resumes after a restart without re-reading a file it already completed, and never runs while a print is in progress; a file whose configuration has not been read says so on its page rather than showing an empty section. |
| AC-16 | A deep read leaves nothing behind: afterwards the module's data directory holds the index and the raw metadata documents and no downloaded file, and a download interrupted mid-way leaves no partial file after the next start. Where a full read set a SHA-256, the recorded value equals a hash computed independently on the same file. |
| AC-17 | With PrusaLink configured for the printer, a viewer — `observe` only, no operate class — opens a file that has a preview and sees it, in the grid and on the details page, because the module relays the picture on the viewer's behalf (FR-91). With PrusaLink **not** configured, the operator sees the same picture through the host's device route, and the viewer sees the placeholder naming the reason — the operator permission on that printer, or a PrusaLink connection — and never a generic load failure (PMC-02). A direct request to `/thumbnail` for that file by a principal who cannot see the printer answers exactly as a nonexistent printer does, byte for byte. No image bytes are on disk afterwards. |
| AC-18 | With a print running, the stick is removed: `device.storages.changed` arrives, every row the index held is still there, the count line is unchanged, the screen says the stick is out, and no folder read recorded during the absence empties a folder. Re-inserting the stick and completing one folder read restores that folder after the next pass. |
| AC-19 | With a fake fleet returning two printers to one principal and one to another: the landing page's printer list holds exactly the visible set; with two visible the printer filter and the filename's second-line prefix appear; with one, neither appears and the grid is the single-printer layout unchanged; the count line, filters and totals never include the invisible printer; and a URL naming it answers as a nonexistent printer (FR-99, FR-107). |
| AC-20 | With `prusalink_url` set to each refused form in MR-8's table in turn — `https`, a port, userinfo, a foreign host, a redirecting host — the module starts, serves the index, and shows `PrusaLink is switched off: <reason>` on its screens and in the settings line. No exit, no restart loop, and a print start still works. |
| AC-21 | The module opens at `#/` with the two panes. Selecting a printer writes it into the URL and a reload keeps it. With a print running, the left pane shows that file's thumbnail, the four metadata groups, the slicer configuration in its own state and the full print history, plus the live job's state word, progress and the file name. With the printer idle, the left pane shows the printer and no file details. Pressing Start Print in the grid moves the left pane to that printer and, within one 2.5 s refresh and with no page reload, the left pane shows the file the host reports as printing; the grid's query, filters, sort and page are unchanged (FR-100 to FR-107). |
| AC-22 | Switching a printer off in its list row removes its rows from the grid and from every count, stops its walk and its enrichment, and shows the row as not enabled with its reason; a restart keeps it off, and switching it back on rebuilds only that printer's index (FR-108). |
| AC-23 | With two printers enabled and one failing or with its stick removed, the other printer's document, rows, history and counts are unchanged and its own reads continue; each printer has its own index document, its own last-completed time and its own enrichment queue (FR-109). |
| AC-24 | Across a pass over two enabled printers, no two listing requests are ever in flight at once and consecutive requests are at least one second apart measured module-wide; a printer that is printing is skipped while the other is still refreshed; a printer failing repeatedly backs off without delaying the other (FR-110). |

## 9. Open questions, and their rulings

Every question below was put to the programme manager and is now ruled; the ruling is the requirement
and `docs/decisions.md` records it in one line. Nothing in this section is still open.

| ID | Question | Ruling |
| --- | --- | --- |
| OQ-1 | Does the search box also match material, printer model and dates, or only the filename? | **Confirmed: filename only.** The per-column filters reach every other field, and a query that silently matches a material name makes "no results" ambiguous. Nothing is stranded either: the material filter's `not in file name` entry reaches the files whose names carry no material. |
| OQ-2 | One printer per installation, or a printer selector covering the fleet? | **Overruled: the module indexes every printer the caller can see.** The review's conclusion was forced by a different constraint than the one written here — one namespace can be installed once, so a fleet view has to live inside one install, and the visibility rules become per row rather than per install. `printer` is optional (empty = every visible printer; a device id = only that one). With more than one visible printer, the landing page's left pane lists them (FR-101), a printer filter sits beside the search box (FR-99) and the filename's second line carries the printer name; with one printer none of the three appears and the locked layout is unchanged. Counts, filters and totals stay computed over the caller's visible set (FR-67 to FR-69). |
| OQ-3 | Is print history read live from the server's job route on each page load, or snapshotted into the index? | **Confirmed as amended.** Snapshotted into the index, because a details page must not wait on a network round trip and the aggregates have to be sortable and filterable. The refresh triggers were wrong: file-change events do not fire when a job settles, so it refreshes on `device.job.started` and `device.job.settled` (a durable, resumable cursor opened through `bus.subscribe` under `observe`) and on the daily sweep (FR-64). |
| OQ-4 | Is PrusaLink enrichment on by default? | **Confirmed as amended: the switch is split in two.** The head read is cheap and one-off — 666 files, 43.6 MB, about four minutes — and yields model, material, nozzle, layer height and a duration for the files whose names carry no slicer convention, so it is **on by default whenever `prusalink_url` and its credentials are set**. The whole-file `.gcode` read stays **off** and opt-in, with its cost in its own summary (about 23 hours of the printer's time, about 22 days at the default budget). Both pause while a print runs (FR-75, FR-80, FR-82). |
| OQ-5 | Is a whole-file SHA-256 a requirement? | **Confirmed: no.** It stays an optional field, computed only when a full download has already happened for that file's settings, never fetched in order to be hashed, shown when present and explained when not (FR-90). |
| OQ-6 | When the caller may not start a print, is the action hidden or shown disabled? | **Confirmed: shown disabled, with the reason beside it.** A hidden control teaches nothing, and the route's refusal is what the review tests. The reason list is the five in FR-44 — the two visibility refusals, a disconnected printer, a printing printer, and a file that is not a print job. |
| OQ-7 | What is the shipping experience when the administrator has not written the grant? | **Confirmed, plus three additions.** The module installs, lists nothing, names the printer and shows the paste-ready grant request. Added: the count line and the grant-missing state in ui §3.4 and §3.10, and the same obligation in the manifest's `summary` (FR-73, FR-74, REV-42). |
| OQ-8 | The details page shows the whole slicer configuration. Does it show every key, or a curated subset? | **Confirmed as amended.** Every key, grouped: Filament, Print settings, Supports, Adhesion and brim, Surface finish, Speed, Temperatures, then **Everything else**. Every group is **collapsed by default**, because with several hundred keys the configuration would otherwise push the print history far down the page — and the print history stays at the **bottom** of the details page, which is the operator's own requirement (ui §4.5, §4.6). |
| OQ-9 | Which `.gcode` files does the deep read take first, given that the pass is about 23 hours of the printer's time? | **Confirmed as amended.** Files with print history first, newest last-printed first, then the rest by modified date descending. Added: a file is started only when its own size fits what remains of the day's budget, and a file larger than a whole day's budget — the largest on the tree is 690.8 MiB, about 1.4 days — is skipped and its own page says so (FR-83). |
| OQ-10 | Is a downloaded file allowed to touch disk at all, or must everything be held in memory? | **Confirmed, with the size corrected.** Disk is allowed: a 690.8 MiB file cannot be held inside a 64 MiB budget, and a `.gcode` read may need a second pass over the same bytes. One temporary file at a time inside the module's data directory, deleted immediately after extraction, swept at start, and refused unless twice the file's size is free (FR-89, NFR-14). |
