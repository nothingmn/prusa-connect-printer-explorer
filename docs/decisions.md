# Decisions — review 1, and the operator's two additions

**What this is.** The programme manager's ruling on every finding of the independent product-owner
review (`REV-01` to `REV-47`) and every open question (`OQ-1` to `OQ-10`), plus two requirements the
operator added after the review. Each line is one decision, and the three documents under `docs/` are
edited to it: `product-requirements.md`, `ui-specification.md`, `data-model.md`.

**And a second review's rulings.** The technical design was then reviewed independently (`DSG-01` to
`DSG-34`, plus `PMC-02`), and its resolutions are in the section of that name below; they edit the design,
and the product documents wherever a resolution named an amendment.

**Status.** These are the programme manager's decisions, not the operator's. The critical ones are
marked ⚑ and await his review: the thumbnail route (`REV-11`, `REV-12`), the fleet-wide index (`OQ-2`),
the enrichment split (`OQ-4`), the per-file budget ceiling (`OQ-9`), and both operator additions
(`OR-1`, `OR-2`). Everything else follows from the measurements or from a constraint already agreed.

**How to read a row.** *Accepted* means the finding is applied as the review wrote it. *Decided* means
the finding offered alternatives and one was chosen; the choice is in the row. Nothing is deferred and
nothing is rejected.

## Programme-manager corrections

Where a document disagreed with the SDK rather than with itself, the programme manager corrected it after
the review. Each row is one correction and the documents are edited to it.

| ID | Status | Correction |
| --- | --- | --- |
| PMC-01 | applied | The manifest's `events` key names **the endpoints a module publishes on**, not what it listens to (`sdk/manifest/manifest.go`: *"the endpoints the module publishes on"*). This module publishes no events, so the key is **absent**. The device events of FR-64 — `device.files.changed`, `device.storages.changed`, `device.job.started`, `device.job.settled` — are read through `bus.subscribe`, which takes the `observe` permission and needs no manifest declaration. The text that named them in the manifest `events` list was wrong and would have been a false declaration at install. Corrected in FR-64, MR-4, MR-17, OQ-3 and rows REV-14 and REV-17. |

## Review findings

| ID | Status | Decision |
| --- | --- | --- |
| REV-01 | accepted | `folder` is the listing `path` minus its last segment, mount kept, **no** leading slash (`usb/rich/fence`); the join casefolds the job path's directory after stripping its leading `/` and compares it with `folder`, and the 8.3-directory rows (`/usb/ALEXAN~1/67_KIN~1.GCO`) are what the display-name fallback exists for. |
| REV-02 | accepted | Store `usb` for a file at the storage root; render the mount root as `/` and every other folder as `/rich/fence`; the mount segment is never shown and the invented `/RICH/SKULL` form is deleted. |
| REV-03 | accepted | Duration grammar `^([0-9]+d)?([0-9]+h)?([0-9]+m)?([0-9]+s)?$` with at least one component; the duration is the **duration-shaped token** anywhere in the name, not the last token. |
| REV-04 | accepted | Add **FLEX** to the material list; both the material and the printer-model lists are data in the module's data directory, so a new value needs no release; the model list gains XL, MK3.9 and MK3.5. |
| REV-05 | accepted | The largest file is **690.8 MiB** (724,381,206 bytes): about 90 minutes of the single temporary slot and 1.4 days of the default budget; a download is refused unless twice the file's size is free. |
| REV-06 | accepted | Full read: 571 `.gcode` files, 10.04 GiB, about 23.4 hours of printer time, about 22 days at the 500 MB default. Head read: 666 files, 43.6 MB, about four minutes. Both pause while a print runs. |
| REV-07 | accepted | The "not read yet" line interpolates the file's own `size_bytes` and a computed transfer time, and the `head` state shows the record's real `config_keys`. |
| REV-08 | accepted | The refusal is the printer's own declared guard refusing the current state, read from the state word and the served guard; the printer's word is quoted; **`FINISHED` is allowed**; the word "idle" is deleted as a state test. |
| REV-09 | accepted | 107 rows dedupe to **102 distinct jobs over 53 files**; no row on the reference tree is unmatched, and an unmatched row is a legal state with its own count. |
| REV-10 | accepted | Retry a reading-flagged folder after **2 s**, at most **3 attempts** in one pass, then queue it for the next pass keeping its previous rows; the pass still finishes. |
| REV-11 | accepted ⚑ | Thumbnail presence is decided by the browser's own image request (404 or load failure draws the placeholder); the module probes nothing during indexing or inside a request; `has_thumbnail` is a cached hint; NFR-4 becomes the browser's 25-per-page-view budget; NFR-3 is unchanged. |
| REV-12 | decided (b) ⚑ | The module serves the preview from its own `GET /thumbnail?path=`, checks the caller may view that printer, fetches the image from the device route as the module (which holds the operate grant) and relays it — so a viewer sees it; no image bytes are stored and §7.1 and data-model §6/§13 say so. |
| REV-13 | accepted | A read answered while the mount is absent is a **failure, never an empty folder**; `device.storages.changed` sets a stick-out state; the index is served unchanged and the screen says the stick is out; a completed read may remove rows only while the mount is present. |
| REV-14 | accepted, corrected by `PMC-01` | Subscribe to `device.job.started` and `device.job.settled` on a durable, resumable cursor and refresh the history snapshot on settle. Both are read through `bus.subscribe` under the `observe` permission and are named in FR-64; they are **not** in a manifest `events:` list, because that key is publication only and this module publishes nothing, so the key is absent. |
| REV-15 | accepted | `/file` stays index-only; the live state line is a second call to `/printer-state`, one device read per details view, with its own failure text. |
| REV-16 | accepted | One surface for the unmatched count: a fixed line in the Explorer's count area — `3 recorded prints have no file on the stick` — shown when `history_unmatched > 0`; the other two clauses are deleted. |
| REV-17 | accepted | A manifest key-set line (`MR-17`): `permissions`, `checks`, `egress`, `openapi`, `ui`, `needs`, each traced to its call site — and **no `events` key**, since that key is publication only and this module publishes nothing (`PMC-01`). |
| REV-18 | accepted | A file-change event arriving while a print runs marks the folder dirty; it is read after the job settles, and `refresh=true` is still never used during a print. |
| REV-19 | accepted | The first-build line reports files found and folders read **so far**, never a denominator; the mock matches; AC-1 asserts 1,248/341 at completion only. |
| REV-20 | accepted | A request reads an immutable snapshot, an update publishes atomically, and a page that no longer exists is clamped. |
| REV-21 | accepted | The module always starts and serves; an unusable `prusalink_url` or a failed Digest login switches enrichment off with a named reason on the page and in the settings line; no operator input produces an exit. |
| REV-22 | accepted | A fifth disable reason: the file is not a print job (lowercased `display_name` extension not `gcode`/`bgcode`/`bgc`). |
| REV-23 | accepted | On a refusal the route re-stats the path, tells the person the file is no longer on the stick, and the row is dropped at the next completed read of that folder. |
| REV-24 | accepted | The visibility, caller-operate and module-grant answers are cached per principal for **60 s**, at most one of each per page view, and a denial invalidates the entry. |
| REV-25 | accepted | All four: the state is re-read **at the send**; there is no automatic retry; the dialog is modal so the grid is unreachable in flight; a `.gcode` on a printer that refuses it is refused by the printer's own answer. |
| REV-26 | accepted | Add the "no printer chosen" state, how to find the device id (the host's device page) and its count-line form; with the fleet ruling an empty `printer` now means every visible printer, so the state reads as *no printer visible* or *no printer enabled*. |
| REV-27 | accepted | §7.1 gains the device id and instance subject in the grant request, the 8.3 short name, the file size, `read_only`, the job ids, the live-state timestamp and the firmware/model line; the id and subject belong in `summary`, not in the PrusaLink `sends`. |
| REV-28 | accepted | FR-73 requires the manifest `summary` to carry the operator-grant sentence, and §7.1's summary sentence says it. |
| REV-29 | accepted | MR-6 requires `sends` to say the module reads the beginning of a file even when the deep read is off and keeps nothing; `why` and `sends` are measured with `scripts/manifest-ceilings.py` in the release build. |
| REV-30 | accepted | MR-11 names the print route's answer body as a read, answered as the caller. |
| REV-31 | accepted | MR-3 names `TestManifestAndBinaryVersionsMatch` as the gate on the four version strings. |
| REV-32 | accepted | "Unavailable" means the code path does not exist in that release — not that a switch is off. |
| REV-33 | accepted | The example query string uses §3.11's vocabulary (`material=PLA,PETG&…&duration=120to360&count=2plus`). |
| REV-34 | accepted | `sort=filename`, so the key is not confused with the listing's `name` field. |
| REV-35 | decided | `/` and `/details` are **hash routes of the bundle**, not registrations; the registrations are nine paths (`/files`, `/file`, `/printers`, `/live`, `/printer-state`, `/thumbnail`, `/print`, `/reindex`, `/status`); no catch-all; the OpenAPI path set equals them. |
| REV-36 | accepted | `complete` describes the current attempt; rows always come from the last completed read, so `complete: false` empties nothing. |
| REV-37 | decided | `times_printed` counts terminal jobs only; a running job is shown separately as *printing now* and moves the count when it settles. |
| REV-38 | accepted | The duration filter buckets on exactly the value the duration cell shows; FR-44 gains the full disable-reason list. |
| REV-39 | accepted | `path` is shown in the File group; `folder_read_at`, `version` and `raw_doc` are listed as held but deliberately not shown (data-model §13.1). |
| REV-40 | accepted | Both §3 bullets rewritten: no route and no control for file management, with the enrichment read and the preview relay named as the two permitted reads; the module's data directory is not a host storage. |
| REV-41 | accepted | Clamp to 1..last page; `page=0`, `page=-1`, `page=abc` open page 1 and `page=999999` opens the last page. |
| REV-42 | accepted | Add the first-build-failed state, the grant-missing count line and the no-printer-chosen line. |
| REV-43 | accepted | AC-13 closes on `/status` counters — PrusaLink requests and bytes per source — plus the absence of a raw document for that version. |
| REV-44 | accepted | AC-2 states what to assert (filtered total equals the sum of page sizes; 25 rows on page 1 above 25); the glob rule is written: malformed characters are literals, `*` alone matches all, an unclosed `[` is a literal. |
| REV-45 | accepted | The 50-row cap and its second count line are dropped; the full history is shown. |
| REV-46 | accepted | `total_print_seconds` is kept, with its rationale recorded in data-model §5 so it is not deleted as a leftover. |
| REV-47 | accepted | One forbidden list, in FR-39; the UI specification draws the screen and refers to it. |

## Open questions

| ID | Ruling |
| --- | --- |
| OQ-1 | **Confirmed** — search matches the display name only; the material filter's `not in file name` entry still reaches the files whose names carry none. |
| OQ-2 | **Overruled ⚑** — the module indexes every printer the caller can see, one index each, because one namespace installs once and a fleet view has to live inside one install. `printer` becomes optional (empty = all visible, set = only that one); more than one visible printer adds the printer filter and the filename's second-line prefix, one printer adds neither and the locked layout is unchanged. |
| OQ-3 | **Confirmed as amended** — snapshotted into the index, refreshed on `device.job.started`/`settled` and the daily sweep; the original "same triggers" was wrong because file-change events do not fire on settle. |
| OQ-4 | **Confirmed as amended ⚑** — the switch is split: the head read is **on** by default whenever `prusalink_url` and its credentials are set; the whole-file `.gcode` read stays **off** and opt-in with its cost in its own summary. |
| OQ-5 | **Confirmed** — SHA-256 stays optional, produced only by a full read already happening, never fetched to be hashed. |
| OQ-6 | **Confirmed** — shown disabled with the reason beside it, now five reasons. |
| OQ-7 | **Confirmed** — install, list nothing, name the printer, hand over the paste-ready grant; plus the count-line state and the manifest `summary` sentence. |
| OQ-8 | **Confirmed as amended** — every key grouped, **every group collapsed on first view** (including Everything else), and the print history stays at the bottom of the details page. |
| OQ-9 | **Confirmed as amended ⚑** — history first, then modified descending; a file is started only if it fits the day's remaining budget, and one larger than the whole budget is skipped and says so on its page. |
| OQ-10 | **Confirmed** — disk is allowed: one temporary file, deleted immediately, swept at start, refused unless twice the file's size is free. |

## The operator's additions

Added by the operator after the review, before any build started. Both are marked ⚑ because they change
the layout, and both are requirements rather than review findings, so they carry their own IDs.

| ID | Status | Decision |
| --- | --- | --- |
| OR-1 | accepted ⚑ | The default landing page is a two-pane explorer: the printers the caller can see and the selected printer's live work on the left, the unchanged results grid on the right. Selecting a printer is in the URL; the left pane refreshes every 2.5 s without a page reload; Start Print moves the live view to the printing printer within one refresh; the visibility rules apply to the list as they do to every read. Requirements FR-100 to FR-107, ui §1 and §3.1–§3.3. |
| OR-2 | accepted ⚑ | The operator chooses which printers the extension is enabled for (a persisted per-printer flag, switched from the list, off means not walked, not enriched, no rows, with a reason shown); each enabled printer has its **own** index document, walk state, history snapshot, enrichment queue and counters; one scheduler runs across them with a single in-flight listing and the one-second spacing global; `/status` and the list report per printer; the 64 MiB budget covers the sum. Requirements FR-108 to FR-112, ui §3.2, data-model §11. |

## Design review 1 resolutions

The technical design was independently reviewed against the SDK, the two proven sibling modules, the recon
measurements and the locked product documents (`docs/technical-design.md` at `ed4c6fd`): **8 blocking, 15
major, 11 minor**, numbered `DSG-01` to `DSG-34`, plus one ruling the reviewer put to the programme manager
(`PMC-02`). Every one is resolved here. *Accepted* means the finding is applied as the review wrote it;
*decided* means the review offered alternatives and one was chosen, with the choice in the row. Nothing is
deferred and nothing is rejected. The design is edited to every row; the product-owner documents are edited
where a row names an amendment.

| ID | Status | Decision |
| --- | --- | --- |
| PMC-02 | decided | **The preview's source, and what a viewer sees.** (1) PrusaLink configured for a printer and reachable: the module's `/thumbnail` fetches `/thumb/l/<path>` with Digest and relays the PNG to a caller who may **view** that printer. (2) PrusaLink not configured: `/thumbnail` answers 503 `PREVIEW_UNAVAILABLE` and the bundle's image element asks the host's device thumbnail route directly with the caller's own session — an operator sees the picture, a viewer sees a placeholder naming that the preview needs the operator role on that printer or a PrusaLink connection. (3) Only a **404 after a successful resolve** means "this file has no picture"; every other failure is an error placeholder, never an absence. Amends FR-91, FR-47, AC-17, the requirements' §7.1 egress table, data-model §6 and §13; closes risk R-1. |
| DSG-01 | accepted | Quote every non-empty option default so YAML reads it as text (`"true"`, `"false"`, `"500"`): `manifest.readOption` requires a string, so the file as printed did not parse. Add `TestManifestParses`, which runs the SDK's own `manifest.Parse` on the shipped file in CI. |
| DSG-02 | accepted, per PMC-02 | The `/thumbnail` route keeps the PrusaLink relay; the unconfigured case answers 503 and the bundle asks the host's device route itself with the caller's session. The 404 branch resolves the file's entry and fetches the printer's own `refs.thumbnail`, so a 404 after that resolve is the only "no picture". Deletes the 503-on-404 branch, rewrites R-1 as closed, updates AC-17's expectation and §20's open list. |
| DSG-03 | decided | The per-printer "may this caller act on this printer" question is `access.check` with Action **`operate`**, ObjectType **`device`**, ObjectID the device id — `accessapi` defines object types as a device by its id or a resource kind by name, device actions include `operate`, and `operate` is in the manifest's `permissions:`. `mutating(...)` keeps asking `operate_resource` on `resource_kind: sink` as the siblings do, and `checks: [operate_resource]` stays. FR-44 and FR-59 are reworded to "the host's answer that the caller may operate that printer (action operate on the device)". Live acceptance proves an admin gets `true` and a viewer `false`; if the host answers otherwise the implementation falls back to a view check plus the send-time refusal and records a finding. |
| DSG-04 | accepted | Dedupe job history on **`Job.ID`**, the host's v7 UUID for the print, not on `DeviceJobID` — the SDK says the number is not unique and a machine reuses it after a reset. The number is kept as `device_job_id`, displayed by the history grid's *Job* column and never keyed on. Amends data-model §4/§4.1; AC-7's 102 is re-derived on the live 107 rows under the UUID key at acceptance, and the number is corrected rather than the key. |
| DSG-05 | accepted | Page job history per printer: `JobHistoryParams{ID, Limit: deviceapi.MaxPageLimit}`, then `Cursor` sent back until empty, with a stated bound of **50 pages** and one log line at the bound. Add `TestJobHistoryPagesOnTheCursor` (107-row fixture, two pages, same aggregates). |
| DSG-06 | decided | The printer travels in the request: `/file`, `/thumbnail`, `/printer-state` and `POST /print` take `printer=<device id>` plus `path`, and the details hash is `#/details?printer=<id>&path=<path>`. Path-only resolution stays for the single-holder case; otherwise `FILE_NOT_FOUND` (invisible == nonexistent) or `AMBIGUOUS_PATH`. Amends FR-42, FR-46, ui §1/§4/§6 and data-model where the details route is named. |
| DSG-07 | accepted | `freeBytes(dir)` behind two build-tagged files — `free_unix.go` (`//go:build unix`, `syscall.Statfs`) and `free_windows.go` (`syscall.GetDiskFreeSpaceEx`), standard library only — and a CI cross-build step for every platform `module.yaml` declares, **before** the tests. |
| DSG-08 | accepted (inverted rule) | A read replaces a folder's rows **only when its `Items` is non-empty**; any empty answer is a deferred read — retry 3× at 2 s, keep the rows, `complete: false`, count it, queue it for the next pass — and a read is actionable only when the storage root read in the same pass found the mount present. States that the module wire carries **no reading flag** (`Listing`: `Entry`, `Storages`, `Items`, `Total`, `Limit`, `Offset`) and that the deferral rule is what replaces it, with the cost named. Amends FR-61, FR-62, FR-93 and AC-8. |
| DSG-09 | accepted | A per-printer **last-known record** in `fleet` — `connected`, the state word, the current job — refreshed by `/live`, `device.record.changed` and the two job events, and read by `/files` with its age. A row refuses on a fresh busy or disconnected record and stays permissive on a stale one; the send-time re-read is authoritative. |
| DSG-10 | accepted | Implement FR-11 literally: one pattern over the whole display name when the query carries `*` or `?` (`[`, `]` and `\` literal; `*` alone matches all), a case-insensitive substring otherwise. The fast paths become whole-name implementations (`abc*` → `HasPrefix`, `*abc` → `HasSuffix`). The split/AND and word-anchored rules are dropped, and `TestGlobWordAnchored` with them; multi-term search, if ever wanted, is a requirement change. |
| DSG-11 | accepted | `has_thumbnail` lives **in memory** behind its own mutex, never in the snapshot and never on disk. Add `TestThumbnailLeavesTheIndexAlone` (digest and mtime of `index.json` unchanged across 25 requests). |
| DSG-12 | accepted | `walk` owns `printers/<id>/index.json`; `enrich` owns `printers/<id>/enrich.json` (queue, `spent_today`, completed version keys). The snapshot carries a copy of enrichment state for answers. Add `TestEnrichNeverWritesTheIndex`. |
| DSG-13 | accepted | `/live` answers band B only: the printer record, the job, and the identity of the file it names (`printer_id`, `path`, `version`). Band C is fetched once from `/file` when the version changes. Test that `/live` never calls `store.ReadDoc`. |
| DSG-14 | accepted | Absence of an `enabled.json` entry means **enabled**; only an operator's "off" is stored. `Publisher.Set` takes the enabled set only, and the caller's visible set is applied at request time. Test an empty data directory: every listed printer is enabled, walked and served. |
| DSG-15 | accepted | After the settings decode, prune every per-printer document the `printer` setting excludes (`store.PruneExcluded`), one log line per removed document. Test two documents with a setting naming one. |
| DSG-16 | accepted | State that `deviceapi.Print` for a file already on the printer sends `core.command.start_print`, so the gate and the send ask about one verb. Close R-3 **before** the build with one recorded live capture of the reference printer's guard and vocabulary, pin `captured_at` in a test, and record it as a design note. |
| DSG-17 | accepted | Split the PrusaLink checks: **shape only** at start (scheme, port, userinfo, path/query/fragment); the **host binding** on the first fleet answer, re-evaluated per pass and on `device.record.changed`, with a match clearing the reason. Test the order. |
| DSG-18 | accepted | §15.1 of the design is the single test inventory, and every test named anywhere appears in it. Add `TestGrantRequestIsRenderedVerbatim` (golden string) and `TestInventoryMatchesRegistrations` (table rows == registrations == openapi paths + 1). |
| DSG-19 | decided | Do **not** add record fields: the raw document's name is derived from `version` at read time, and per-group provenance lives inside the raw document. The locked data model stays exact, and FR-49 needs no disposition for a field that does not exist. |
| DSG-20 | accepted | Name both post-build copies: `module.yaml` → `dist/`, and `src/locales` → `dist/ui/locales`. The bundle gate checks that `dist/ui/locales/en.json` exists and parses — not only that the source catalogue is flat. |
| DSG-21 | accepted | `printer_filter=id1,id2` (comma list; `all` for none; unknown or invisible ids dropped). ui §3.11's single-id form is recorded as superseded. |
| DSG-22 | accepted | A four-row placeholder table in §13.4 — 404 → `no preview`; 403/401 from the host route → the reason sentence including PMC-02's wording; transient 5xx → `the preview could not be loaded`; not yet answered → the same-sized box — pinned by the bundle's own strings and asserted by the catalogue gate. |
| DSG-23 | accepted | State the memory arithmetic honestly: snapshots + search table + documents, with the duplication named in MiB, the ceiling marked **unverified above one printer**, and the acceptance run recording VmRSS at 1 printer, at 2 and at the operator's real count. |
| DSG-24 | accepted | The configured storage is the sole `Storages` entry named `usb`; with two, the one whose `Mountpoint` is `/usb`, else the first with one log line. A printer reporting no storage answers `storage_state: absent`. |
| DSG-25 | accepted | The full read rewinds the temporary file and reads its first 1 MiB — no extra printer traffic — and a test asserts the generator line is present in the document. |
| DSG-26 | accepted | The print answer's `job_id` comes from `deviceapi.Jobs` after the send, and is the **host job UUID** (`Job.ID`); the printer's number travels beside it as `device_job_id`, or `job_id` is null when the host has not reported the job yet. |
| DSG-27 | accepted | The budget's day boundary is a **UTC** date key, stated, keyed on `spent_today` and shown in `/status` as `budget_day_utc`. |
| DSG-28 | accepted | Clamp `enrich_gcode_daily_mb` to **1…10240** with one logged line, and a test that pins both ends. |
| DSG-29 | accepted | FR-24 is the requirement: folder then path. ui §3.7's printer-name tie-break is recorded as superseded, because multi-printer ordering is by the visible printer filter alone. |
| DSG-30 | accepted | The count line is served from `/files`' own `index` block; ui §6's `/status` mapping is recorded as superseded, and the R13 row notes that the bundle consumes neither `/status` nor `/reindex` — both stay registered and checked. |
| DSG-31 | accepted | Close §20 items 1 and 3; rewrite R-1 as closed; keep R-2's probe and the `/state` path; and note that §1.3 now lists **six** decisions rather than four (the guard capture, the empty-read rule and path-keyed resolution were the missing three). |
| DSG-32 | accepted | Correct the egress sentence: `manifest.Parse` enforces both ceilings itself (`boundedText`, `MaxEgressWhy = 200`, `MaxEgressSends = 300`), so a breach does not parse at all; `TestManifestParses` covers it for free. The measured lengths stand (`why` 161, `sends` 272). |
| DSG-33 | accepted | `aria-current="true"` on the printer row (or `role="option"` inside `role="listbox"`), with the left border kept as the visual mark. `aria-selected` is not a valid state on a button. |
| DSG-34 | accepted | Print the six Digest fields — `username`, `realm`, `nonce`, `uri`, a placeholder for `response`, and `algorithm` when the challenge carries one — and note that the measured challenge has no `qop`, so no `cnonce`/`nc` is needed and the stdlib hand-roll is correct rather than approximate. |
| DSG-35 | accepted | The Explorer's tier line reads `/status` for the deep read's counters, and DSG-30's "the bundle consumes neither `/status` nor `/reindex`" is corrected to "neither, except the tier line's counters". DSG-30's ruling stands unchanged: the **count line** is still drawn from `/files`' own `index` block and never from `/status`. The reason is a missing field rather than a preference — `building`, the generation, the last full pass and the counts are all on `/files`, but a head read is counted only on `/status`, so a screen that showed "deep reads 812 so far" from `/files` would be inventing the number. One `/status` call per grid load, never on the grid's 2.5 s cadence, so the count line's single-answer rule is intact; `/reindex` remains unconsumed. |

**One addition that carries no finding number**, because the review raised it in its coverage annex rather
than as a numbered finding: the design planned no acceptance-run document at all, so the requirements'
promise that each AC "names the observation that closes it" had nowhere to be recorded. **`docs/acceptance-0.1.0.md`**
joins the repository layout, one row per AC-1…AC-24 with the command or observation that closed it, written
during the acceptance run and not before.

## What this means for the build

The documents are internally consistent after this pass: requirement IDs are unchanged, new ones are
appended (FR-91 to FR-112, MR-17, AC-17 to AC-24), the eight-column order and 25-row paging are
untouched, only two row actions exist, the print history is still at the bottom of a file's page, and no
download, delete, rename or upload control exists anywhere. The architecture can start from these three
documents; the five ⚑ decisions are the ones worth one conversation with the operator first.

## The second wave's rulings — five bridges, two tiers, and a generation

The acceptance run of 2026-12-26 closed nineteen criteria, found two open defects, and put two new
requirements to the programme manager. Each ruling below is the requirement that was written from it;
the five IDs are `PMC-03` to `PMC-07` and they continue the corrections series rather than opening a
fourth.

| ID | Status | Ruling |
| --- | --- | --- |
| PMC-03 | decided | **Multi-bridge, five slots.** The module holds five PrusaLink addresses instead of one, because a farm's printers each have their own and one install must read them all. Slot 1 keeps `prusalink_url`, `prusalink_user` and `prusalink_password` exactly as they are, so the operator's saved address and credential survive the upgrade with no migration and no rewrite of his config block; slots 2 to 5 are `prusalink2_*` … `prusalink5_*`. The manifest grows to nineteen options and **five** egress entries, one per `_url` option, identical in prose and separate in declaration — the person approving the install is approving five addresses, and an entry he cannot see is one he did not approve (MR-5, MR-17). Each bridge's four preferences — enabled, head read, whole-file read, daily megabyte budget — live in the module's own store with the manifest's values as defaults, because they are working choices changed from the screen and a settings save is a restart. `GET /bridges` and `POST /bridges` join the surface at ten paths and twelve registrations (MR-13, FR-113, FR-116, FR-117). |
| PMC-04 | decided | **Tolerant address input.** The address an operator pastes is sanitised before it is used rather than refused for looking like a paste: whitespace trimmed, one leading `http://` stripped, a trailing slash and any path dropped, the host lower-cased, an optional `:80` accepted and stripped. What cannot be removed without changing which printer was meant is refused **by name**: `url-empty`, `url-scheme` (https included — stripping it would tell the operator a TLS address works), `url-port`, `url-userinfo`, `url-query`, `url-fragment`, `url-host`. A dotted value that is not a quad is a legal DNS host name and is accepted as one; the bind stage is what refuses a name no printer reports, and it refuses it on the slot rather than on the module. The host binds to the printer whose reported `lan_ipv4` equals it, a host two slots name refuses the later slot with the earlier one named, a host no printer reports shows `no printer reports this address` and binds the moment one does, and every empty slot carries the prepopulate hint the screen copies (FR-114, FR-115, FR-118; amends MR-8 and AC-20). |
| PMC-05 | decided | **Two tiers.** The **light** index — the listing walk, the print-history snapshot and what the file name encodes — publishes as soon as a pass completes and is what the UI is answered from. The **deep** tier — the `.bgcode` head read by default, the whole-file `.gcode` read only where a bridge turned it on — starts **after** that printer's light pass has completed and then fills continuously, one file at a time, carried across every generation; a version read once is never read again. The reason for the ordering is the failure it removes: a deep read of a file whose row has not been published has nothing to attach its answer to, and the screen cannot show a setting for a file it does not list (FR-119). |
| PMC-06 | decided | **A full rebuild is a generation, swapped by one pointer.** Each printer's index is a generation directory under its own data directory, `printers/<id>/gen/<n>/`, and the live one is named by an atomically written `current.json`. A rebuild — the nightly sweep and `POST /reindex` — builds a new generation end to end beside the live one: a fresh walk and history snapshot, the previous generation's raw metadata documents reused only where path, size and modified match, and the deep reads landing in it. Only then is it swapped in, in one write; the generation it replaced is kept as the rollback and everything older is pruned. The live generation keeps serving and keeps taking its event-driven folder updates, which the build also reads — carrying the live record's read state into the new generation where the version still matches. The reason is the one the acceptance run made concrete: a nightly rebuild that rewrites the live index answers from a half-built tree for the length of a walk, and on a real printer that is hours (FR-120; amends data-model §11). |
| PMC-07 | decided | **Nightly completion, and the two defects the run found.** A staged generation is swapped in when its light walk is complete, its history snapshot has landed, and **every eligible `.bgcode` version in it has been head-read** (read, or recorded as skipped for being larger than a day's budget). The whole-file `.gcode` read is deliberately outside the definition: it is opt-in and budgeted, so waiting on it would leave a generation staged for weeks, and what it has read carries across the swap because the enrichment document is per printer. Two defects are fixed under this ruling and each carries the test that would have caught it. **The building flag:** a pass is complete when **every folder it discovered has been read**, not when the event stream goes quiet — the host announces a `device.files.changed` frame for every folder of the module's own walk, so a pass that waited for quiet never ended while the index was in fact complete. An announcement is now queued and never discovered, a deferred folder counts as read, and `building` falls the moment the last discovered folder is read. **The `.bgcode` head read:** the reader closed the body as soon as *any* block decoded, and the file-metadata block is two keys in the first kilobyte, so every live head read stopped there with one or two keys while the slicer, printer and print blocks sat unread inside the same 64 KiB. The walker now records that it reached the first G-code block, and only that is a whole metadata prefix; the printer block (INI), the print block (INI) and the slicer block (INI or JSON by its own parameter) merge in the documented precedence, and the details answer carries model, material, nozzle, layer height, filament used and estimated time (FR-121, FR-122, FR-80, AC-13). |

