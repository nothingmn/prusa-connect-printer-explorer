# Decisions — review 1, and the operator's two additions

**What this is.** The programme manager's ruling on every finding of the independent product-owner
review (`REV-01` to `REV-47`) and every open question (`OQ-1` to `OQ-10`), plus two requirements the
operator added after the review. Each line is one decision, and the three documents under `docs/` are
edited to it: `product-requirements.md`, `ui-specification.md`, `data-model.md`.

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

## What this means for the build

The documents are internally consistent after this pass: requirement IDs are unchanged, new ones are
appended (FR-91 to FR-112, MR-17, AC-17 to AC-24), the eight-column order and 25-row paging are
untouched, only two row actions exist, the print history is still at the bottom of a file's page, and no
download, delete, rename or upload control exists anywhere. The architecture can start from these three
documents; the five ⚑ decisions are the ones worth one conversation with the operator first.
