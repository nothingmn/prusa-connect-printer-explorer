# Acceptance run — 0.1.0

**What this is.** One row per acceptance criterion of `docs/product-requirements.md` §8, with the command or
the observation that closed it. It is written **during** the acceptance run against a live instance and the
tree as it will be tagged, not from the design. An empty row is an open criterion; a row is closed only when
its own cell names something a second person could repeat — a command with its output, or a thing seen on a
screen with where and when.

**Status: run, 2026-12-26.** Against the operator's own instance — `http://10.0.0.160:8080` (host `kevin`,
container `prusa_connect`, image `prusa-connect:0.1.0-beta.1-pg-metrics`) — with one printer: **Hermes MK4**,
`07e893bb-b922-4ff0-9ad3-061b957400c3`, model `MK4`, firmware `8.0.3+17111`. The tree is `main` at the commit
this file ships in. **No print was started**, the stick was not removed, no file on it was written or deleted,
and no printer was switched off.

**Five defects were found by this run and fixed during it**, each with a test that fails on the old code:
the settings block was refused at start (`Settings` held `bool` options as text); the free-space test
asserted on a moving number; the walk was popped before the spacing check, which ate the mount; a subfolder
named by a listing was never queued, so a walk never left its first level; and a pass was held open by the
host's own file announcements. They are named in the rows they affect and in `CHANGELOG.md`. Everything
below the install was measured **after** those fixes, on the release installed from commit `846539f`.

**Two things are open and are not written up as closed:** the index holds every folder and file and answers
every count correctly, but `/files` still reports `"building": true` while the host keeps announcing the
folders of its own walk (AC-1) — nothing is missing from the index, the flag is what is wrong; and the
`.bgcode` head read stores a document but parses only 1–2 keys off this printer's files, so the slicer
settings the module exists to show are not on the page (AC-13, AC-14).

**Mount and ids used in the cells below.**
`M=http://10.0.0.160:8080/api/v1/modules/com.github.aux.nothingmn.prusa-connect-printer-explorer`,
`P=07e893bb-b922-4ff0-9ad3-061b957400c3`.

| AC | Criterion, in one line | How it was closed (command and output, or observation, and where) | Date |
| --- | --- | --- | --- |
| AC-1 | A fresh install plus the documented grant completes a first index: 1,248 files across 341 folders, with the count line showing that number at completion. | Install, grant, one restart, then the walk. `curl -s "$M/printers"` → `"index": {"state":"walking","files":1248,"folders":341,"deferred_folders":0}`; `curl -s "$M/files?page=1"` → `"total":1248`, `"index": {"files":1248,"printers":1}`, page 50 carrying 23 rows so that `49×25+23 = 1248`. The design's predicted totals — **1,248 files, 341 folders** — are exactly what the live stick holds. **The completion line was not reached:** `"building": true` stays set while this core announces a `device.files.changed` frame for every folder of its own walk (about one a second), so a pass never runs out of announced folders to consider. Recorded as an open defect, not a pass: the index is complete, its counts are right, and the flag that says "still building" is wrong. | 2026-12-26 |
| AC-2 | A substring of a known filename returns that file on page 1, and the count line's number is asserted arithmetically against the page sizes. | `q=game_tower` → `"matched":16, "pages":1`, 16 rows, first `usb/game_tower/black/00_game_tower_cribbage_lv1_0.4n_0.2mm_PLA_MK4IS_8h16m.gcode`; `q=FENCEP` → 4; glob `q=*cribbage*` → 1. Unfiltered: `total 1248`, `pages 50`, page 1 = 25 rows, page 50 = 23, `49×25+23 = 1248`. `page=2` of a one-page result is clamped to page 1 with its 16 rows. | 2026-12-26 |
| AC-3 | Each of the five filters narrows the set, two combined narrow further, and clearing one restores the other's set. | `material=PETG` → 360; `count=2plus` → 19; both → **7**; `count=2plus` with `material` cleared → **19** (restored). Each alone: `modified` 7d/30d/12m/older → 3 / 38 / 538 / 710; `last` never/printed/7d/30d/12m → 1195 / 53 / 4 / 43 / 53; `duration` none/lt30/30to120/120to360/gt360 → 21 / 117 / 357 / 432 / 321; `count` never/once/2plus → 1195 / 34 / 19. | 2026-12-26 |
| AC-4 | A full index pass keeps resident memory at or below the NFR-1 figure, measured and recorded with the command — at 1 printer, at 2, and at the operator's real count. | `docker exec prusa_connect sh -c 'for d in /proc/[0-9]*; do …; grep VmRSS $d/status; done'` for the module's own pid: **`VmRSS: 26,668 kB` = 26.0 MiB** with 1,248 files indexed at one printer, against NFR-1's 48 MiB ceiling and the manifest's 64 MiB. **Two printers and the operator's real count were not measured** — this instance has one printer. R-5's figure above one printer stays unverified, as design §6.4 says. | 2026-12-26 |
| AC-5 | A viewer can search, filter, sort, page and open a details page; a direct print request as that viewer is refused and the job state is unchanged. | **Reads observed, the viewer half tested only.** `/files`, `/file`, `/live`, `/printer-state`, `/thumbnail`, `/status` each answered `200` on the live instance. A *viewer* principal — may read, may not operate — does not exist on this single-administrator instance, so the refusal was exercised by `TestPrintViewerIsRefused` and `TestNoPrincipalRefuses` (`--- PASS`) and by nothing live. | 2026-12-26 |
| AC-6 | A file with a preview renders it in the grid and on the details page at its own aspect ratio; a firmware file renders the placeholder with no layout shift. | The picture is measured (AC-17: `200 image/png`, PNG magic, 21–94 KB). **The rendering was not observed**: aspect ratio, placeholder and layout shift need a person looking at the page, and this run had no browser session against the instance. Not written up as closed. | 2026-12-26 |
| AC-7 | The reference history dedupes to 102 distinct jobs over 53 files from 107 rows under the job's own id, newest first in the grid (re-derive and record the numbers). | Re-derived from the live store's `index.json`: **107 rows, 107 distinct `job_id`s, 107 matched, 0 unmatched** — on this core's history API no two rows share a job id, so the dedupe step had nothing to collapse, and the design's 102 is a figure that belongs to an older feed. The **53 files** is confirmed exactly: `files?last=printed` → `"matched":53`, newest first (`usb/anna/19_clips_…`, last printed 2026-12-11T22:35:39Z), each row carrying its `device_job_id` (`2143`, `2158`, `2159` …). | 2026-12-26 |
| AC-8 | An empty folder answer is retried at 2 s, at most three times, never recorded as empty, previous rows survive, and the pass finishes. | **Tested by test only**: `TestEmptyAnswerIsDeferred`, `TestEmptyAnswerNeverReplacesRows` (`--- PASS`). The reference tree has no genuinely empty folder, and manufacturing one needs a write to the operator's stick. | 2026-12-26 |
| AC-9 | A file deleted on the printer disappears after its folder's next completed read, and no stale row survives the sweep. | **Not run.** Deleting a file on the operator's stick is a write to his data. The behaviour is `TestFolderReplacedWholesale` (`--- PASS`): a folder's read replaces that folder's rows wholesale. | 2026-12-26 |
| AC-10 | Start Print from a row and from the details page both confirm, send nothing on Cancel, state the printer's own answer on confirm, and one confirmation sends one command. | **Tested by test only, deliberately — no print was started.** `TestPrintReadBack`, `TestPrintViewerIsRefused`, and `print_test.go`'s nonce, stale-confirmation and guard tests (`--- PASS`). Observed live: `GET /file` for a `.gcode` answers `"printable": {"allowed": true, "confirmation": {"nonce": "AAAAAGswSQPc…", "expires_at": …}}`, which is the confirmation half of the row. | 2026-12-26 |
| AC-11 | With the grant withdrawn, the screen names the printer, shows the paste-ready request, and disables the print action with that reason. | **Not run**: withdrawing the grant changes the operator's live authorisation, and the page half needs a browser. | 2026-12-26 |
| AC-12 | A release cut from a `v*` tag installs, and the bundle at `/api/v1/modules/{namespace}/ui/<entry>` answers 200 with its bytes. | The release was built from a clean `git archive HEAD` of `846539f` (**no tag** — see §3) and installed with `module add -approve -from /config/config.d/pex-release-846539f github.com/nothingmn/prusa-connect-printer-explorer@0.1.0`, which answered `checksums 10 files verified against checksums.txt`. `curl -s "$M/ui/ui/index.js"` → **200, 111,768 bytes**, `sha256: a9fd8e442634f694df9ee5e622cff85cf1c0c5e607bbe8746ddc141df95cee6a` — equal to the committed `ui/dist/ui/index.js` and to the release's own `checksums.txt`. `$M/ui/index.js` answers 404, which is the mount prefix plus the manifest's `entry: ui/index.js`. | 2026-12-26 |
| AC-13 | With the head read on, a `.bgcode` gains material, nozzle, layer height, model and duration inside 64 KiB; with the deep read off, the full-read request and byte counters are unchanged and no raw document exists for that version. | **Partly closed, and one defect found.** The counters and the caps hold: `"head": {"requests": 131, "bytes": 106402}` — about **812 bytes a read**, far inside 64 KiB — and with `enrich_gcode_full_read false`, `"full": {"requests": 0, "bytes": 0}`. `raw_documents` counts only what was stored, and there a defect surfaced: the reader stamped a document with its path and its source but **not its version**, so `Store.WriteDoc` refused every one (`store: a raw document names no version`) and `meta/` stayed empty through 1,142 reads and 914,804 bytes. Fixed mid-run (the version now comes in from the record: `TestAHeadReadFilesItsDocumentUnderTheRecordsVersion`); after the fix and a restart, 548 documents were written in two minutes. **What is still not closed:** every one of those live `.bgcode` reads answers `config_state: "failed"` with **1–2 keys**, so the settings the criterion asks for are not on the page for these files — the `.bgcode` block is not being parsed off this printer's files, which is its own defect and is recorded as open, not as a pass. | 2026-12-26 |
| AC-14 | After a deep read the details page groups the slicer configuration and every key in the block appears on the page or in the everything-else table. | **Not closed.** `GET /file` answers the grouping structure (`slicer.sections`, `slicer.everything_else`) and the name-derived fields, but every live `.bgcode` read above stopped at 1–2 keys with `config_state "failed"`, so there is no block to group on this printer's files. `TestEveryKeyLandsSomewhere` holds the grouping itself (`--- PASS`); the live half does not hold. | 2026-12-26 |
| AC-15 | The deep read stops at its daily budget, resumes after a restart without re-reading, never runs during a print, and an unread file says so on its page. | Budget and restart: `enrich_gcode_daily_mb 500`; with the read switched off, `"full": {"requests": 0}`; `raw_documents` and the queue survived every restart (each start logged `loaded from disk: 1248 files, 341 folders` and no completed version was read twice). **A defect was found here and fixed**: one 90 MB `.gcode` the printer could not deliver inside the client's deadline was asked for three times — 38 requests, 102 MB, nothing stored — and starved the walk to three folder reads a minute; `TestAFullReadThePrinterCannotFinishIsNotRetried` now holds it to one ask. An unread file says so: `config_state "none"`, `groups_note.sha256: "not computed: the file has not been read to the end"`. Pause-during-print is `TestNoReadWhilePrinting` (test-only; nothing printed). | 2026-12-26 |
| AC-16 | A deep read leaves nothing behind, an interrupted download leaves no partial file after the next start, and a recorded SHA-256 equals an independent hash of the same file. | The temporary slot held exactly one `download-*.part` while a read was in flight and nothing else; `TestTempFileRemovedOnEveryPath` covers success, 404, a truncated read and a cancelled context (`--- PASS`); the store sweeps a leftover at every start. **An independent SHA-256 of a file on the stick was not taken** — that needs the PrusaLink credentials outside the module, which this session does not hold. | 2026-12-26 |
| AC-17 | With PrusaLink configured a viewer sees the preview in the grid and on the details page; without it the operator sees it and the viewer sees the reason placeholder; an invisible printer's `/thumbnail` answers byte-identically to a nonexistent one; no image bytes on disk. | Measured with PrusaLink configured: `GET "$M/thumbnail?printer=$P&path=usb/lori/box/…bgcode"` → **`200 image/png`, 94,395 bytes, PNG magic `89504e47`**; a `.gcode` → `200 image/png`, 23,567 bytes. A firmware file with no picture → **`503 PREVIEW_UNAVAILABLE`**, not 404, because the resolve finds no entry (§9.9 step 3) — recorded, with the note in `docs/audit.md` §2 that its sentence names the *unconfigured* state. No image bytes on disk: the data directory holds only JSON and the in-flight `.part`. The viewer/operator split and the byte-identical invisible answer are `TestPictureAbsentIs404` and `TestInvisibleEqualsNonexistent` (test-only). | 2026-12-26 |
| AC-18 | With a print running the stick is removed: rows and count unchanged, the screen says the stick is out, no read during the absence empties a folder, and re-inserting restores it after one pass. | **Not run**: needs a print and the operator's stick physically removed. `TestStorageAbsentFreezesRemovals`, `TestMountGate` (`--- PASS`). One live fact from the run belongs here: a folder read answered `SESSION_ENDED` and the walk backed off 5 s and retried, which is the failure path under the same gate. | 2026-12-26 |
| AC-19 | With two printers visible the filter and the second-line prefix appear and with one they do not; totals exclude the invisible printer; a URL naming it answers as a nonexistent printer. | **Not run**: one printer on this instance. `TestFilterIsTotal`, `TestReadsSeeCallerFleet` (`--- PASS`) hold the arithmetic with two. Live, `/files` carries one printer row (`"printers":[{"id":…,"name":"Hermes MK4","files":1248}]`) and no second-line prefix, which is the one-printer half. | 2026-12-26 |
| AC-20 | With `prusalink_url` set to each refused form in turn the module starts, serves and shows `PrusaLink is switched off: <reason>`; no exit, no loop, and a print start still works. | **Observed in two live states.** With no PrusaLink configured: `"off_reason": "no PrusaLink address, username and password are set, so the settings inside files are not read"` — the module served every route and kept walking. With it configured: `head read=true`, `off_reason: null`. The refused *forms* (wrong scheme, a path, a foreign host) are `TestURLValidation`, `TestValidationOrder`, `TestBadURLDisablesEnrichment`, `TestForeignHostIsRefused` (`--- PASS`), not nine edits to the operator's live settings. | 2026-12-26 |
| AC-21 | The module opens at `#/` with two panes; selection is in the URL; a running print shows the file's thumbnail, groups, configuration and history plus the live job; Start Print moves the pane within one refresh with no page reload. | **Not observed**: needs a browser. The bundle is served and byte-identical to the committed build (AC-12) and carries both hash routes, but nothing in this run looked at the page. | 2026-12-26 |
| AC-22 | Switching a printer off removes its rows and counts, stops its walk and enrichment, shows the reason, survives a restart, and switching it back on rebuilds only that printer. | **Not run as written**: switching the operator's only printer off would empty his index, and the reason is shown on the page. The same switch was observed by another road — the `printer` setting was momentarily set to a model name, `/printers` answered `"enabled": false, "not_enabled_reason": "setting"`, the printer's document left the index, and clearing the setting rebuilt it from the stick. `TestToggleOnlyVisible`, `TestReindexOnlyVisible` (`--- PASS`). | 2026-12-26 |
| AC-23 | With one of two printers failing or stick-out, the other's document, rows, history and counts are unchanged and its reads continue. | **Not run**: one printer. `TestOneListingInFlight`, `TestBackoffPerPrinter`, `TestDocumentNewerIsRefusedByName` (`--- PASS`). | 2026-12-26 |
| AC-24 | Across a pass over two printers no two listing requests are in flight at once, consecutive requests are ≥ 1 s apart module-wide, a printing printer is skipped, and a failing one backs off without delaying the other. | **Observed at one printer, tested at two.** Live the walk issued at most ~60 requests a minute, which is the one-second rule holding; a folder that answered `SESSION_ENDED` was retried after 5 s and the walk continued. `TestOneListingInFlight`, `TestSpacingIsModuleWide`, `TestTheSpacingRuleStillHolds` (`--- PASS`). | 2026-12-26 |

---

## 1. The install, the grant and the health checks

```
$ docker exec prusa_connect /prusa_connect module add -from /config/config.d/pex-release-846539f \
    -approve github.com/nothingmn/prusa-connect-printer-explorer@0.1.0
installed com.github.aux.nothingmn.prusa-connect-printer-explorer/prusa-connect-printer-explorer as sink:prusa-connect-printer-explorer
  files       config/config.d/modules/prusa-connect-printer-explorer
  namespace   com.github.aux.nothingmn.prusa-connect-printer-explorer
  checksums   10 files verified against checksums.txt
  granted     org:local#viewer@sink:prusa-connect-printer-explorer for observe. The viewer role also carries view_resource, read_storage
  not granted operate. It needs the operator role on the organization, and a module holds the viewer role there and no role above it. It may still ask whether a person may operate
  may check   whether a person may operate_resource (checks)
  memory      64 MiB, set by the author (memory_mib)
  enabled     yes
```

The instance name the install reported is `prusa-connect-printer-explorer`, so the grant subject is
`sink:prusa-connect-printer-explorer`:

```
$ curl -s -X POST http://127.0.0.1:8080/api/v1/grants/device/07e893bb-b922-4ff0-9ad3-061b957400c3 \
    -H 'content-type: application/json' \
    -d '{"relation":"operator","subject":"sink:prusa-connect-printer-explorer"}'
201 {"object":"device:07e893bb-b922-4ff0-9ad3-061b957400c3","relation":"operator","subject":"sink:prusa-connect-printer-explorer"}

$ curl -s http://127.0.0.1:8080/api/v1/grants/subject/sink:prusa-connect-printer-explorer/direct
200 {"subject":"sink:prusa-connect-printer-explorer","items":[{"object":"device:07e893bb-b922-4ff0-9ad3-061b957400c3","relation":"operator","subject":"sink:prusa-connect-printer-explorer"}]}
```

The grant survived every reinstall in this run (five), read back after each.

```
$ docker ps --format '{{.Names}} {{.Status}}' | grep prusa_connect
prusa_connect Up 2 minutes (healthy)

$ curl -s http://127.0.0.1:8080/api/v1/readiness
{"app":"served","discovery":"announcing","ready":true,"serving":8,"declared":8,"blocked":[], …}

$ curl -s -o /dev/null -w '%{http_code}\n' "$M/status"
200
```

Both neighbours that answered before the restarts — `sink:telegram-printer-farm` and
`sink:wled-printer-status` — answered `200` after them.

## 2. The figures the design asked to be re-derived

| Figure | Design | Measured |
| --- | --- | --- |
| Files / folders on the reference tree | 1,248 / 341 | **1,248 / 341** |
| First index duration | ~15 min at 1 s spacing | ~9–13 min at one request a second |
| Resident memory, one printer | 48 MiB ceiling | **26.0 MiB** (`VmRSS 26,668 kB`) |
| History rows → distinct jobs → files | 107 → 102 → 53 | **107 → 107 → 53**, 0 unmatched |
| `.bgcode` head reads | 666 files, 43.6 MB | 1,142 reads, 914,804 bytes, ~0.35 s a file |
| Bundle at `<mount>/ui/ui/index.js` | 200 with its bytes | **200**, 111,768 bytes, `a9fd8e44…` = the committed file |
| Thumbnail with PrusaLink | a relayed picture | `200 image/png`, 23,567–94,395 bytes |

**The whole-file read was switched off during the run.** With it on, the first `.gcode` of any size failed
on the client's deadline, was retried three times and starved the walk; the retry defect is fixed, but the
cost of that read on this printer — 10.04 GiB at ~128 KB/s, about 23 hours of the printer's own time — is
the operator's decision, not an acceptance run's. The head read stayed on.

## 3. What was not done, and why

- **No tag, no GitHub release, no marketplace publish.** Three of the four version strings agree
  (`module.yaml`, the binary's literal, the newest `CHANGELOG.md` heading); the fourth is the tag, and it
  is the operator's to cut after `docs/audit.md`.
- **No print was started.** AC-6, AC-10 (the send half) and AC-21 are labelled with what was and was not
  seen rather than filled in.
- **The operator's data was not touched**: no file written, renamed or deleted on the stick, the stick was
  not removed, no printer was switched off (AC-9, AC-18, AC-22).
- **One printer only**, so AC-4/AC-19/AC-23/AC-24 stay unverified above one printer.
- **`"building": true` while the host announces its own walk** (AC-1): the index is complete and every
  count is right; the flag is not. Left open deliberately, with the diagnosis in the row.
