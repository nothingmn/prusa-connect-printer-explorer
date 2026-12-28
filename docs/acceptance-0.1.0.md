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

**Two things were open when this run was written up, and §4.5 and §5 close both:** the index held every
folder and file and answered every count correctly, but `/files` still reported `"building": true` while
the host kept announcing the folders of its own walk (AC-1) — nothing was missing from the index, the flag
was what was wrong; and the `.bgcode` head read stored a document but parsed only 1–2 keys off this
printer's files, so the slicer settings the module exists to show were not on the page (AC-13, AC-14,
AC-30 — first closed in §5 for the files whose chain the 64 KiB head reaches; superseded in scope by §7.1 and §7.7: at the 1 MiB ceiling 661 of 667 `.bgcode` versions read whole).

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
| AC-13 | With the head read on, a `.bgcode` gains material, nozzle, layer height, model and duration inside 64 KiB; with the deep read off, the full-read request and byte counters are unchanged and no raw document exists for that version. | **Closed, §5.3 and §5.4; scope superseded by §7.1/§7.7** (at 1 MiB, 661 of 667 versions whole). `GET /file` for `usb/fence/two_algiz_0.4n_0.2mm_PETG_MK4IS_20h42m.bgcode` answers `config_state: "head"`, `config_keys: 388`, `printer_model: "MK4IS"`, `filament_type: "PETG"`, `nozzle_diameter: "0.4"`, `layer_height: "0.2"`, `filament used [g]: "581.15"`, `estimated printing time (normal mode): "20h 42m 21s"` — every one off the printer's own bytes, where §4.7's five came off the file name. The head read that produced it was **59,187 bytes**, inside the 64 KiB cap; the pass was 1,938 requests and 127,008,768 bytes. With `enrich_gcode_full_read false`, `"full": {"requests": 0, "bytes": 0}`. **What the row also records:** 7 of the 659 `.bgcode` versions on this stick have a chain that fits the cap and the other 652 were re-read and skipped with `the read stopped before the file's metadata was whole` — the ordering measurement in §5.4, which is the operator's decision and not a closed criterion. The two earlier defects in this row (no version on the document, one or two keys a read) are fixed: §4.7 and §5.5. | 2026-12-27 |
| AC-14 | After a deep read the details page groups the slicer configuration and every key in the block appears on the page or in the everything-else table. | **Closed, §5.3.** The same answer carries `slicer.state: "head"`, `slicer.keys: 388`, eight groups (`adhesion` 4, `filament` 10, `layers` 8, `multi` 3, `speed` 7, `supports` 5, `surface` 5, `temperatures` 6 = 48 keys) and **340 keys in `everything_else`** — 388 in all, which is the number `config_keys` carries, so no key of the block is dropped. `TestEveryKeyLandsSomewhere` (`--- PASS`) holds the grouping itself. The same holds for `usb/rob/cable_box/lid_2_0.4n_0.2mm_PLA_MK4IS_2h59m.bgcode` (388 keys). **Scope at the time: the seven files whose chain the 64 KiB head reached; superseded by §7.1** — at 1 MiB 661 of 667 versions read whole, 388 keys each, and the six that are not read answer `the printer has no such path` (§7.7). | 2026-12-27 |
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
| AC-25 | With slot 1 carrying an address and a credential an earlier build saved, the upgrade keeps it: `GET /bridges` answers slot 1 bound with `password_set: true` and the address lower-cased, and the preview and settings reads still work. Slots 2 to 5 answer empty with a suggested host, and the manifest holds nineteen options and five egress entries. | **Closed on the live instance, §4.4 and §4.1.** After the reinstall and its restart, `GET /bridges` answered slot 1 `host: "10.0.0.114"`, `user: "maker"`, `password_set: true`, `state: "bound"`, `printer: {"name": "Hermes MK4"}`, `prefs: {enabled: true, head_read: true, full_read: false, daily_mb: 500}` — the address and credential the earlier build saved, with no migration and no settings write. Slots 2 to 5 answered `state: "empty"`. The installed `module.yaml` holds **19** `- key:` option declarations and **5** `option: prusalink*` egress entries (`grep -c`, §4.1). **The suggested host is absent, and that is the right answer here:** one printer is visible and its address is the one slot 1 already holds, so no address is free to suggest — FR-118's "absent rather than invented" (`'suggested_host' in slot2` → `False`). The preview and settings reads: `GET /thumbnail` → `200 image/png` and `GET /file` → `200` for a real file. | 2026-12-27 |
| AC-26 | Every refused form of FR-114 is answered by its own code on its own slot, opens no connection, and leaves the other four slots reading. A path is dropped rather than refused, and `http://10.0.0.114/usb/` binds as `10.0.0.114`. A second slot naming a host the first holds is refused by name. | **Tests, not live edits to the operator's settings.** `TestBridgesCarriesARefusedAddressAsAValue` (`--- PASS`) holds https refused on slot 1, a port refused on slot 2, and `http://10.0.0.116/usb/` sanitised to `10.0.0.116` on slot 3, with the other slots unaffected; `internal/prusalink`'s address table covers `url-empty`, `url-scheme`, `url-port`, `url-userinfo`, `url-query`, `url-fragment`, `url-host` and `url-duplicate` and asserts zero connections from a refused value. Live, the one configured slot sanitised correctly (`10.0.0.114`) and the other four stayed readable — nine settings edits to prove nine refusals on the operator's own config were not made. | 2026-12-27 |
| AC-27 | A viewer's `POST /bridges` is refused by a direct request, and so is an operator's change to a slot bound to a printer they may not operate; the store is unchanged after each refusal. An operator's change of all four values answers with them, is written to `bridges.json`, and is still there after a restart; an empty slot cannot be switched on; a budget outside 1 to 10240 answers the clamped value. | **Refusals and the clamp by test; the write and the restart on the live instance.** `TestBridgeMutationIsRefusedForAViewer`, `TestBridgeMutationRefusesACallerWithoutThatPrinter`, `TestBridgePreferencesAreStoredAndAnswered`, `TestAnEmptySlotCannotBeSwitchedOnThroughTheRoute`, `TestTheBridgeBudgetIsClamped` (`--- PASS`). Live: `POST /bridges {"slot":1,"daily_mb":600}` → `200` with `prefs.daily_mb: 600` in the answer, the same value after a fresh `GET`, and `500` after the restore `POST` — so the write lands, is read back, and survives; `bridges.json` at the data-directory root is that record. **The restart that proves persistence is the one §4.1's reinstall forced** (two restarts in all, §4.9), and the preference read back afterwards. | 2026-12-27 |
| AC-28 | The light index serves before the deep tier runs: with a printer whose first pass has completed, `/files` answers every row immediately, `building` is false within one pass of completion, and the first head read happens only after that completion. | **Closed live, §4.5.** After the restart the module answered `/files` from the index it held (`total: 1248`, 50 pages) while its pass ran, `building: true`; at **00:57:15** the pass completed and `building` fell to `false` with 1248 files — the host announced the folders of the module's own walk throughout (`218` `folder … changed on the printer` lines in six minutes), and the flag still fell, which is PMC-07's fix behaving on the live instance where the earlier run's defect was found. The deep tier's counters stayed `0` until that completion. | 2026-12-27 |
| AC-29 | A rebuild is a generation: during one, `/files` keeps answering the live index unchanged, `/status` and `/files` report the new generation as staged, and the swap makes all of the new tree appear at once with the previous generation kept for a rollback. | **Carried by test; the live swap was not pulled.** `TestFilesAndStatusCarryTheGeneration` and `TestPrinterRowCarriesItsGeneration` (`--- PASS`) hold the figures on both routes. Live, both answers carry the fields and agree: `/files` index `{"generation": 1, "full_pass_at": null, "rebuild_staged": false}` and `/status` printer `generation 1, full_pass_at null, rebuild_staged false`. **No staging was exercised:** a rebuild is `POST /reindex`, the operator's own trigger, and this run was authorised a deploy and a restart, not a rebuild of his live index. `full_pass_at` is `null` because generation 1 on this instance predates the pointer (§4.5). | 2026-12-27 |
| AC-30 | A rebuilt generation is not swapped in until its walk, its history and every eligible `.bgcode` head read have landed; a `.bgcode` head read of a real file answers every key its metadata blocks carry. | **Closed, §5.3 and §5.1.** The live half: `GET /file` for `usb/fence/two_algiz_0.4n_0.2mm_PETG_MK4IS_20h42m.bgcode` answers all 388 keys its blocks carry, including the six named values §4.7 could not get. The generation half: the swap's third condition was never wired (`walk.Options.DeepDone` was unset, so a staged generation answered it for itself) and is now the enrichment worker's own `Complete`, which asks the same whole-document question this wave wrote — `TestTheSwapWaitsForTheDeepReads` (`--- PASS`) and the walk's own gate tests. **No rebuild was staged**: `POST /reindex` is the operator's trigger (§5.7). | 2026-12-27 |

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

## 4. The wave D redeploy — the Bridges screen, the tiers and the generations (2026-12-27)

A second pass over the same instance, because the module itself changed: five PrusaLink slots instead of
one, two index tiers, an index that is rebuilt as a generation and swapped in, and a browser bundle with a
third screen. Everything below was measured **after** that release was installed, against
`http://10.0.0.160:8080` (host `kevin`, container `prusa_connect`), one printer — **Hermes MK4**,
`07e893bb-b922-4ff0-9ad3-061b957400c3`. Two restarts of `prusa_connect` were made in all (§4.9), the
`prusa_connect_db` container was not touched, and no print, no rebuild and no settings save was started.

### 4.1 The release, the install, and what the manifest now holds

The release was built from a clean export of `HEAD` — **no tag** (§4.9) — with the bundle taken from the
committed `ui/dist`, and the four declared platforms compiled into it. It was built twice: once from
`6b1b4fd` (the UI and the Bridges screen) and once from `5194981` (that plus the fix in §4.8), the second
because the live run found a defect the first could not have shown. The commands below are the second:

```
$ git archive HEAD | tar -x -C /home/robchartier/work/pexp-5194981 && ln -sfn ../core .core
$ docker run … golang:1.26.11 sh -c 'for p in $(python3 scripts/platforms.py module.yaml); do … go build …'
built prusa-connect-printer-explorer_linux_amd64
built prusa-connect-printer-explorer_linux_arm64
built prusa-connect-printer-explorer_darwin_arm64
built prusa-connect-printer-explorer_windows_amd64.exe
ui/index.js: OK
ui/locales/en.json: OK
```

It was copied in and installed by the same full identifier and version as before, so the instance name —
and therefore the grant subject — did not change:

```
$ docker cp /tmp/pex-release-5194981 prusa_connect:/config/config.d/pex-release-5194981
$ docker exec -u 10001 prusa_connect sh -c 'cd /config/config.d/pex-release-5194981 && sha256sum -c checksums.txt'
… ui/index.js: OK   ui/locales/en.json: OK
$ docker exec prusa_connect /prusa_connect module add -approve \
    -from /config/config.d/pex-release-5194981 \
    github.com/nothingmn/prusa-connect-printer-explorer@0.1.0
installed com.github.aux.nothingmn.prusa-connect-printer-explorer/prusa-connect-printer-explorer as sink:prusa-connect-printer-explorer
  files       config/config.d/modules/prusa-connect-printer-explorer
  namespace   com.github.aux.nothingmn.prusa-connect-printer-explorer
  checksums   10 files verified against checksums.txt
  granted     org:local#viewer@sink:prusa-connect-printer-explorer for observe. …
  not granted operate. It needs the operator role on the organization, …
  may check   whether a person may operate_resource (checks)
  memory      64 MiB, set by the author (memory_mib)
  enabled     yes
```

`module add` printed the nineteen settings and **five** `connects to the host in the setting prusalink…`
lines, one per slot. Read off the installed manifest:

```
$ docker exec prusa_connect sh -c 'grep -c "^  - key:" …/bundle/module.yaml; grep -c "option: prusalink" …/bundle/module.yaml; grep -n "^version:" …/bundle/module.yaml'
19
5
7:version: 0.1.0
```

The operator's slot-1 keys are unchanged, which is why the credential survived with no migration: the
option names are `prusalink_url`, `prusalink_user`, `prusalink_password`, exactly as the earlier build
declared them.

### 4.2 The grant survives the reinstall

```
$ curl -s http://127.0.0.1:8080/api/v1/grants/subject/sink:prusa-connect-printer-explorer/direct
{"subject":"sink:prusa-connect-printer-explorer","items":[{"object":"device:07e893bb-b922-4ff0-9ad3-061b957400c3","relation":"operator","subject":"sink:prusa-connect-printer-explorer"}]}
```

Read back after **both** installs and both restarts. `/status` agrees on the module's side:
`"grant": {"held": true}`.

### 4.3 Health, readiness and the bundle

```
$ curl -s -o /dev/null -w '%{http_code}\n' http://10.0.0.160:8080/api/v1/health
200
$ curl -s http://10.0.0.160:8080/api/v1/readiness
{"app":"served","ready":true,"serving":8,"declared":8,"blocked":[], …}
$ docker ps --format '{{.Names}} {{.Status}}' | grep prusa_connect
prusa_connect Up 14 minutes (healthy)
prusa_connect_db Up 5 weeks (healthy)
$ curl -s -o /dev/null -w '%{http_code}\n' "$M/status"
200
```

The bundle the host serves is byte-identical to the committed build:

```
$ curl -s "$M/ui/ui/index.js" | wc -c
126995
$ curl -s "$M/ui/ui/index.js" | sha256sum
e521ea42dbc73bc49334cb46df4fe1551d352218908117210a99eef9b4db5455  -
$ sha256sum ui/dist/ui/index.js          # in the tree at the same commit
e521ea42dbc73bc49334cb46df4fe1551d352218908117210a99eef9b4db5455  ui/dist/ui/index.js
```

The `build` block `/status` answers is `{"version":"0.1.0","contract":1,"store_schema":1, …}`, and the
module's own log line names the new binary: `…/bin/prusa-connect-printer-explorer_linux_amd64 … paths=10`.

### 4.4 `GET /bridges` — the answer the screen draws

```
$ curl -s "$M/bridges"
{"slots":[
  {"slot":1,"host":"10.0.0.114","configured":true,"user":"maker","password_set":true,
   "state":"bound","status":"bound to the printer reporting this address","reason":null,
   "printer":{"id":"07e893bb-b922-4ff0-9ad3-061b957400c3","name":"Hermes MK4"},
   "prefs":{"enabled":true,"head_read":true,"full_read":false,"daily_mb":500}},
  {"slot":2,"configured":false,"password_set":false,"state":"empty",
   "status":"no address is set for this slot","reason":null,"printer":null,
   "prefs":{"enabled":false,"head_read":true,"full_read":false,"daily_mb":500}},
  … slots 3, 4 and 5 identical to slot 2 …
 ],"count":5,"bound":1,"configured":1,"can_change":true}
```

Four things this answer proves. The address is **sanitised** (`10.0.0.114`, lower-cased, no scheme, no
path). The credential is **present but not shown** — `password_set: true` and no field holding it. The
slot is **bound to the printer that reports that address**, by name. And **no `suggested_host` is
offered on slots 2 to 5**: one printer is visible and slot 1 already holds its address, so no address is
free to suggest, which is FR-118's absent-rather-than-invented case. The key is not merely empty, it is
not in the JSON (`'suggested_host' in slot2` → `False`).

### 4.5 The light index serves, and the pass that the host cannot hold open

Immediately after the restart the module answered from the index it already held while its own pass ran:

```
00:44:13 building=True  files=1248 gen=1 full_pass=None staged=False head=0 queue=5
00:51:54 building=True  files=1248 gen=1 full_pass=None staged=False head=0 queue=5
00:57:15 building=False files=1248 gen=1 full_pass=None staged=False head=0 queue=5
```

and then, on the live routes:

```
$ curl -s "$M/files?page=1" | …["index"]
{"files":1248,"printers":1,"building":false,"completed_at":"2026-12-27T00:54:34.882857854Z",
 "unmatched_history":0,"storage":"mounted","connection":"connected",
 "generation":1,"full_pass_at":null,"rebuild_staged":false}
total 1248   pages 50
$ curl -s "$M/status" | … printers[0]
files 1248, folders 341, generation 1, full_pass_at null, rebuild_staged false,
storage mounted, connection connected
```

`building` **fell on its own**, at 00:57:15, while the host was announcing a `device.files.changed` frame
for every folder of the module's own walk — 218 of those lines in a six-minute window. That is PMC-07's
fix, on the instance where the earlier run found the flag stuck (the correction is in §4.7). The three
generation figures agree between `/files` and `/status`, and `full_pass_at` is `null` because this
instance's generation 1 was written before the pointer existed: the count line falls back to the read
time rather than drawing a "last full pass" it does not have, and the tier line omits nothing it cannot
know.

### 4.6 The Bridges screen and the generation swap — the row set

The screen is a hash route of the same bundle (`#/bridges`), so what it draws is decided entirely by the
answer in §4.4. Each row below is a state of the screen and the live value it is drawn from.

| Screen state | What the live instance answers | Where it comes from |
| --- | --- | --- |
| Heading line | `1 of 5 slots configured · 1 bound` | `configured: 1`, `count: 5`, `bound: 1` |
| Slot 1's address | `10.0.0.114` | `host` — sanitised, never the typed value |
| Slot 1's credential | `maker · password set` | `user`, `password_set` — never the password |
| Slot 1's state | `bound to Hermes MK4` | `state: "bound"` and `printer.name` |
| Slot 1's four controls | enabled **on**, head read **on**, full gcode read **off**, daily budget **500** MiB | `prefs` |
| An empty slot | `no address` with `no address is set for this slot`, its four controls shown, and the line pointing at the extension settings form | `state: "empty"`, `status`, and the settings sentence |
| The empty slot's hint | **no hint** — no copy button, because no visible printer's address is free | `suggested_host` absent |
| A caller who may not change the module | every control disabled with `this needs the operator permission on this module` beside it | `can_change: false` — **answered `true` for the operator here**, which is what §4.8's fix restored |
| The footer line | `Changed values are kept by this extension and apply at once; an address and the password are set in the extension settings form.` | fixed text, no route |

The generation side of the same screen — the landing page's count line and tier line — is drawn from
§4.5's two answers. On this instance the count line takes its fallback form (`1,248 files · read N
minutes ago`, because no full pass is recorded to name) and the tier line reads
`generation 1 · light index complete · 5 deep reads queued`, the five being the stale paths above.
**The staged state was not exercised:** `rebuild_staged` is `false` and would only become `true` behind
`POST /reindex`, the operator's own trigger, which this run was not authorised to pull (§4.9).

**Drawn in a real browser against the live instance**, at a 780 × 380 viewport, and read off the page:

```
Bridges                                    ← the Explorer's header link, a text link, not an icon
‹ Back to files
PrusaLink bridges            1 of 5 slots configured · 1 bound
1  10.0.0.114  maker · password set  bound to Hermes MK4
   enabled ✓   head read ✓   full gcode read ☐  about 23 hours of the printer's time over a tree this size
   daily budget, MiB  500
2  no address
   enabled ☐ (disabled)   head read ✓   full gcode read ☐   daily budget, MiB  500
   no address is set, so there is nothing to switch on
   a module cannot write the address: enter it, the username and the password in the extension settings form
… slots 3, 4 and 5 identical …
Changed values are kept by this extension and apply at once; an address and the password are set in the
extension settings form.
```

The screen's one `POST` was exercised through its own control — the slot-1 budget re-sent with the value
it already held — and the answer replaced the state with no failure line drawn. Its `GET /bridges` was
measured at **9.7 s** in the browser's own resource timing, during which the screen said
`reading the five slots…`; that is the module answering, not the page. The Explorer beside it still draws
**25 rows, eight columns and two actions**, and one file's details page still draws its four groups, its
slicer-configuration states and its history — the parts this wave was told not to change.

### 4.7 The head read: a correction to AC-13 and AC-14, and one thing left open

AC-13 and AC-14 above were left open on the earlier run because every live `.bgcode` read answered
`config_state: "failed"` with one or two keys. The reader was fixed in the wave D build, and
`TestFileAnswerCarriesTheHeadReadsFields` holds that: a `.bgcode` head read now answers
`printer_model`, `filament_type`, `nozzle_diameter`, `layer_height`, the filament in grams and the
estimated time, merged from the printer, print and slicer blocks.

**It does not reach this instance's files, and that is the correction.** Every `.bgcode` version on this
stick was already read by the pre-fix build:

```
$ docker exec prusa_connect sh -c 'ls …/gen/1/meta | wc -l'
661
$ head -c 400 …/gen/1/meta/0019db5d….json
{"schema_version":1,"printer_id":"","path":"usb/rob/lobo/July26/case/gasket_POTVCase_slicer_0.4n_0.2mm_FLEX_MK4IS_18m.bgcode",
 "read_at":"0001-01-01T00:00:00Z","read_bytes":810,"source":"prusalink-head","complete":false,
 "comments":{},"config":{"Produced on":"2025-07-27…
```

`read_bytes: 810` is the old reader stopping at the first block. A stored document counts as read
(`rebuild` skips every version in `completed`, `internal/enrich/worker.go`), and a version read once is
never read twice (FR-83, FR-119), so the queue is down to the five paths the printer no longer has —
`"last_error": "prusalink: the printer has no such path"` — and `head.requests` stayed `0` across both
restarts. `GET /file` for
`usb/battery_box/18350_3x2_sealed_SEAL_4_0.4n_0.2mm_FLEX_MK4IS_4m.bgcode` therefore still answers:

```
{"material":"FLEX","nozzle_mm":0.4,"layer_height_mm":0.2,"printer_model":"MK4",
 "estimated_seconds":240,"filament_g":null,"config_state":"failed","config_keys":1}
```

Name-derived values are there and the parsed ones are not. **Closing it was a decision, not a fix**: either
the operator clears this printer's enrichment record so the 666 versions are read again (about four
minutes of the printer's time, the module's own data and nothing on the stick), or FR-83 gains a clause —
a stored document that is not `complete` does not count as read. The second was taken (`PMC-08`), the
record was left in place, and §4.10 is what happened when the fixed reader was finally allowed to run:
the values above are the file's settings now, and the reading also found that the 64 KiB head fits seven
of the 659 versions on this stick.

Also corrected here, from §4.5: **AC-1's open defect is closed.** `building` fell by itself at 00:57:15
over a full index while the host announced every folder of the module's own walk.

**AC-21's page half is closed too.** It was left as "not observed: needs a browser". The Explorer drew
both panes, its printer list with `Hermes MK4 FINISHED connected`, its count and tier lines, the grid at 25
rows and the paging band; a row's **View Details** opened `#/details?printer=…&path=…` and the page drew
its identity block, four groups, slicer-configuration state and the live state line
`The printer reports FINISHED as of 17:59.` The live job half of that row still needs a print, and no
print was started.

### 4.8 The defect this redeploy found, and the fix

`GET /bridges` answered `"can_change": false` on a caller that `POST /bridges` had just accepted a change
from. The field was declared on the answer and never assigned, so the Bridges screen would have drawn all
five rows with every control disabled and `this needs the operator permission on this module` beside
them — for the person holding the permission. Fixed in `5194981`: both `/bridges` handlers now ask the
caller's own `operate_resource` on `resource_kind: sink`, by the same `accessapi.Check` with the same
parameters as `routes.go`'s gate, and `TestBridgesCarriesTheCallersOwnAnswer` holds three callers to
three answers. On the old code it fails with `user:alice: can_change = false, want true`; on the new one
it passes and the live answer is `"can_change": true` (§4.4). The release was rebuilt from the fixed
commit and installed again, which is the second of the two restarts.

### 4.9 What was not done, and why

- **No tag, no GitHub release, no marketplace publish.** `module.yaml`, the binary's literal and
  `CHANGELOG.md`'s newest heading all still read `0.1.0`, and the number was **not** bumped: MR-3's four
  strings include the tag's tail, and a version with no tag would break the fourth. The release is the
  operator's to cut.
- **No rebuild and no print.** `POST /reindex` and `POST /print` were not called: both change the
  operator's live index or his printer, and this run was authorised a deploy and a restart.
- **Two restarts, both accounted for**: one to make the core read the new record, one for the fix in
  §4.8. Nothing else on the host was restarted, and `prusa_connect_db` was not touched.
- **The operator's stick was not written**, no file renamed, moved or deleted, and no printer switched
  off.
- **One printer only**, so the suggested-host case with a free address, and the per-bridge
  printer-permission case (a second printer a caller may not operate), are held by tests rather than seen
  live.
- **The head-read sample was open** when §4.9 was written (§4.7); §5 closes it, and leaves the head
  read's 64 KiB ceiling where FR-88 put it.

## 5. The wave E redeploy — an incomplete document stops counting as a read (2026-12-27)

The ruling §4.7 left with the operator was taken as `PMC-08`: a stored document that is not the whole
of the file's metadata does not count as a read. This section is what the fixed reader answered once it
was allowed to run — the values §4.7 could not get — and the measurement that came out with them.

Three installs and three restarts, each from a clean `git archive` of `main` and each with the same
identifier and version, so the instance name and the grant subject never moved. The first was the rule
itself; the second carried a reader change that the live run proved wrong (§5.4); the third is what is
running now, from `1a9f10d`. `prusa_connect_db` was not touched, no printer job was started, nothing on
the operator's stick was written, and no tag, release or publish was made.

### 5.1 What the rule does, and the test that fails without it

A version counts as read only when its stored document carries the whole metadata prefix: for a head
read `saw_gcode`, for a whole-file read `complete`. Three things follow, all in `internal/enrich`:

- a read that is not whole is stored and marked, what it holds still lands on the record, and the
  version keeps its place in the queue and is asked again — after three attempts it is recorded as
  skipped with `the read stopped before the file's metadata was whole, so it is not read again`;
- the completed list is a cache of that answer, so the first pass after a start reconciles it with the
  documents on disk and a version it holds whose document is not whole goes back on the queue;
- a staged generation's swap asks the same question (`walk.Options.DeepDone`, which had never been
  wired: a rebuilt generation answered that condition for itself).

```
$ docker run … golang:1.26.11 sh -c 'go test ./internal/enrich/... -count=1 -run "StoredDocument|NotWholeIsNotCounted" -v'
--- PASS: TestAStoredDocumentThatIsNotWholeIsReadAgain
--- PASS: TestAStoredDocumentThatIsWholeIsLeftAlone
--- PASS: TestAReadThatIsNotWholeIsNotCounted
$ # with Whole() reverted to "a stored document counts as read":
--- FAIL: TestAStoredDocumentThatIsNotWholeIsReadAgain
    worker_test.go:942: a version whose stored document is not whole was not queued again
--- FAIL: TestAReadThatIsNotWholeIsNotCounted
    worker_test.go:1023: attempt 1 counted as a read: [dae3ad7abb507c7e3c7359baecdc6185]
```

### 5.2 The re-read, as the counters show it

The queue refilled from the stored documents and drained over about twenty-five minutes, at the
printer's own pace and behind a light pass the restart had started:

```
$ curl -s "$M/status" | … printers[0].enrich
01:29:30Z  head 0     queue 5    skipped 8      ← after the restart, before the light pass
01:30:30Z  head 133   queue 607  skipped 52
01:32:30Z  head 464   queue 497  skipped 162
01:39:53Z  head 1543  queue 137  skipped 522    ← building fell to false at 01:39:34
01:43:14Z  head 1938  queue 5    skipped 654
```

`queue_depth: 5` is the five paths the printer no longer has, which have been in that queue since the
first run and are dropped by the next rebuild. **654 of the 659 versions were re-read and skipped**, and
**7 were read whole**:

```
$ docker exec prusa_connect cat …/07e893bb…/enrich.json | python3 -c '…'
completed 7
queue 5
skipped 654
skip reasons [("the read stopped before the file's metadata was whole, so it is not read again", 654)]
$ docker exec prusa_connect sh -c 'cd …/gen/1/meta; grep -l saw_gcode *.json | wc -l'
7
```

### 5.3 The answer AC-13 and AC-14 were waiting for

`GET /file` for `usb/fence/two_algiz_0.4n_0.2mm_PETG_MK4IS_20h42m.bgcode`, whose head document is one of
the seven — `read_bytes` 59,187, `saw_gcode` true, 388 configuration keys:

```
$ curl -s "$M/file?printer=$P&path=usb/fence/two_algiz_0.4n_0.2mm_PETG_MK4IS_20h42m.bgcode"
 file.config_state         head          (was "failed")
 file.config_keys          388           (was 1)
 file.printer_model        MK4
 file.material             PETG
 file.nozzle_mm            0.4
 file.layer_height_mm      0.2
 file.estimated_seconds    74520
 slicer.state / .keys      head / 388
 slicer.sections           adhesion 4, filament 10, layers 8, multi 3, speed 7, supports 5, surface 5,
                           temperatures 6
 slicer.everything_else    340 keys
   printer_model                    MK4IS
   filament_type                    PETG
   nozzle_diameter                  0.4
   layer_height                     0.2
   filament used [g]                581.15
   estimated printing time (normal mode)  20h 42m 21s
```

The same answer for `usb/rob/cable_box/lid_2_0.4n_0.2mm_PLA_MK4IS_2h59m.bgcode` reads `config_keys: 388`,
`filament used [g] = 116.89`, `estimated printing time (normal mode) = 2h 58m 37s`, `filament_type = PLA`.
Every one of those six values is off the printer's own bytes, and §4.7's five were off the file name.

### 5.4 The measurement: the head read's 64 KiB does not fit this stick

FR-83's rule and the reader are right; the ceiling is what fails. The writer emits the file, printer and
print blocks, then the pictures, then the slicer block — the several hundred settings — then the G-code
block. A chain on this stick runs 60–150 KB, so **7 of 659 versions fit inside FR-88's 64 KiB** and the
rest stop before their slicer block. The second install of this wave tried the opposite assumption — that
the pictures come last, so a picture could end the walk — and answered 24 keys of about 300 for 646
files while calling the document whole. It was reverted in `1a9f10d`.

The measured numbers: a file that fits read 59,187–60,218 bytes; the ones that do not were still reading
at the 65,536-byte ceiling, 1,938 head requests and 127,008,768 bytes for the pass. **Raising the ceiling
is the operator's decision and was not taken here** (FR-88, NFR-12): at 256 KiB a 60–150 KB chain is read
in full, the read still closes at the G-code block so the cost is each file's own prefix — about 100 MB
and ten minutes of printer time for this tree instead of 43.6 MB and four — and the 654 entries recorded
as skipped would have to be cleared in the module's own `enrich.json` for them to be read again, exactly
as a raised daily budget does not clear a file skipped as too large.

### 5.5 Two defects the run found in the reader and the index, both fixed with a test

- **A cut-short head read named no version**, so the store refused it (`store: a raw document names no
  version`), the printer was asked three times for an answer this module would not keep, and nothing was
  written. `TestACutShortHeadReadNamesItsVersion` fails with `version "", want "v1"` on the code before
  the fix.
- **The module died mid-pass**: `fatal error: concurrent map iteration and map write` at 01:19:45, with
  650 reads in flight, in `store.Write` reached from `walk.publish` from the enrichment worker. `publish`
  built the snapshot and encoded the document outside the lock the walk writes that document under. The
  core restarted the module and its counters began again from zero — that is why the first install's
  request count reappears in §5.2's timeline. Both reads now happen under the lock;
  `TestAPublishDuringAReadIsNotAFatalError` reports `WARNING: DATA RACE` on the code before the fix.

### 5.6 The state the instance is left in

```
$ curl -s "$M/files?page=1" | …      total 1248 · pages 50 · 25 rows
  index {"files":1248,"printers":1,"building":false,
         "completed_at":"2026-12-27T01:39:34.018428439Z","generation":1,
         "full_pass_at":null,"rebuild_staged":false,"storage":"mounted","connection":"connected"}
$ curl -s "$M/printers" | …          index {"state":"idle","files":1248,"folders":341,
                                      "deferred_folders":0,"building":false,"generation":1}
$ curl -s "$M/bridges" | …           can_change true · configured 1 · count 5 · bound 1
  slot1 {"state":"bound","host":"10.0.0.114","user":"maker","password_set":true,
         "prefs":{"enabled":true,"head_read":true,"full_read":false,"daily_mb":500}}
$ docker exec prusa_connect sh -c '… grep VmRSS /proc/<module>/status'
VmRSS: 22908 kB                       ← 22.4 MiB, against NFR-1's 48 MiB and the manifest's 64 MiB
$ docker ps | grep prusa_connect
prusa_connect Up 18 minutes (healthy)
$ docker exec prusa_connect sha256sum …/bin/prusa-connect-printer-explorer_linux_amd64
49847827e8900f69f25a8788afae11c50b9043b2f6c8b082e6abacc860532b56   ← the binary built from 1a9f10d
$ curl -s …/grants/subject/sink:prusa-connect-printer-explorer/direct
{"subject":"sink:prusa-connect-printer-explorer","items":[{"object":"device:07e893bb-…","relation":"operator","subject":"sink:prusa-connect-printer-explorer"}]}
```

The counts, the folders, the generation and every `full_pass_at`/`rebuild_staged` field are what they were
before the wave; the grant survived all three installs; `building` fell by itself at 01:39:34 over the
pass the restart had started.

### 5.7 What was not done

- **No tag, no release, no publish.** `module.yaml`, the binary's literal and `CHANGELOG.md`'s newest
  heading still read `0.1.0`, and the number was not bumped.
- **The head read's ceiling was left where FR-88 put it** (§5.4). It is the one change that would make
  this feature work for the whole tree and it is the operator's to take — **taken as PMC-09 and measured
  in §6**: 256 KiB reads 445 of 661 versions whole, and 216 still do not fit.
- **`POST /reindex` and `POST /print` were not called**; the module's own enrichment document was reset
  once, under §5.1's rule, and nothing else in it was edited by hand.
- **One leftover defect, recorded and not fixed here:** a folder read carries `config_state`,
  `config_keys`, `raw_doc`, `sha256` and the tool counts forward, but not the header-derived fields — so a
  file whose name carries no grams answers `filament_g: null` on the record although its block holds
  `filament used [g] = 581.15`. The page still shows the value in the slicer table; the grid's grams
  column is what is empty. **Fixed as PMC-10 and proved live in §6.5.**

## 6. The wave F redeploy — the ceiling is 256 KiB, and a folder read keeps what a header said (2026-12-27)

Two rulings taken from this run, one deploy, one restart. `PMC-09` raises FR-88's head-read ceiling from
64 KiB to 256 KiB; `PMC-10` makes a folder read carry the fields a header fills. The deploy was one
`git archive` of `91e3c51`, installed by the same identifier and version, and the instance kept its grant,
its index, its history and its one printer throughout. `prusa_connect_db` was not touched, no print was
started, and nothing on the operator's stick was written.

**What this section changes about the earlier ones.** §5.4 projected that 256 KiB would read the whole
tree. It does not: **445 of 661 versions read whole and 216 are still over the ceiling**, and the pass
cost 233 MiB and forty minutes rather than the projected 100 MB and ten. The projection was drawn from the
seven files that fitted in 64 KiB; the census below is the measurement, and the documents were corrected
to it. Raising it again is the operator's decision and was not taken here.

### 6.1 The release, the install, the grant and the health checks

```
$ git rev-parse HEAD
91e3c516dd90d2791cd6045f1b02a0bc59b41916
$ git archive HEAD | tar -x -C /home/robchartier/work/pexp-91e3c51 && ln -sfn ../core .core
$ docker run … golang:1.26.11 sh -c 'for p in $(python3 scripts/platforms.py module.yaml); do … go build -trimpath -o release/…'
built prusa-connect-printer-explorer_linux_amd64
built prusa-connect-printer-explorer_linux_arm64
built prusa-connect-printer-explorer_darwin_arm64
built prusa-connect-printer-explorer_windows_amd64.exe
$ docker exec -u 10001 prusa_connect sh -c 'cd /config/config.d/pex-release-91e3c51 && sha256sum -c checksums.txt'
… 10 lines, every one OK
$ docker exec prusa_connect /prusa_connect module add -approve -from /config/config.d/pex-release-91e3c51 \
    github.com/nothingmn/prusa-connect-printer-explorer@0.1.0
installed com.github.aux.nothingmn.prusa-connect-printer-explorer/prusa-connect-printer-explorer as sink:prusa-connect-printer-explorer
  checksums   10 files verified against checksums.txt
  setting     enrich_from_prusalink (bool, default true). Reads the start of each .bgcode file for the settings it carries — up to 256 KiB a file, ten minutes for a thousand files. …
  connects … The printer sends back the first 256 KiB of a .bgcode even with the deep read off, …
  granted     org:local#viewer@sink:prusa-connect-printer-explorer for observe. …
  enabled     yes
$ docker restart prusa_connect && docker ps --format '{{.Names}} {{.Status}}' | grep prusa_connect
prusa_connect Up 20 seconds (healthy)
$ curl -s -o /dev/null -w '%{http_code}' http://10.0.0.160:8080/api/v1/health        → 200
$ curl -s http://10.0.0.160:8080/api/v1/readiness | …  {"ready":true,"serving":8,"declared":8,"blocked":[]}
$ curl -s http://10.0.0.160:8080/api/v1/grants/subject/sink:prusa-connect-printer-explorer/direct
{"subject":"sink:prusa-connect-printer-explorer","items":[{"object":"device:07e893bb-b922-4ff0-9ad3-061b957400c3","relation":"operator","subject":"sink:prusa-connect-printer-explorer"}]}
$ docker exec prusa_connect sha256sum …/modules/prusa-connect-printer-explorer/bin/prusa-connect-printer-explorer_linux_amd64
73574b1fe877b2e3330f87d3afbf1980fc100ecd2ee61d1550246742ae332f1d   ← the release's own checksums.txt says the same
$ docker exec prusa_connect grep -c '^  - key:' …/bundle/module.yaml     → 19
$ docker exec prusa_connect grep -c 'option: prusalink' …/bundle/module.yaml → 5
$ curl -s "$M/bridges" | …  can_change true · count 5 · bound 1
  slot1 {"state":"bound","host":"10.0.0.114","user":"maker","password_set":true,
         "printer":{"id":"07e893bb-…","name":"Hermes MK4"},
         "prefs":{"enabled":true,"head_read":true,"full_read":false,"daily_mb":500}}
```

One install, one restart, the grant unchanged, the slot-1 address and credential unchanged with no
migration.

### 6.2 The 654 skipped entries, cleared in the module's own document

A version in the skipped list is never asked again, so the new ceiling reaches nothing until those entries
go. The instance's `enrich.json` was backed up beside itself as `enrich.json.before-256k` (77,395 bytes,
the file as the previous build left it), and the `skipped` map was emptied — nothing else in the document
was touched: the 7 completed versions stayed completed and the 5 paths the printer no longer has stayed
queued and unasked.

```
$ docker exec -u 10001 prusa_connect cat …/07e893bb…/enrich.json     # before
completed 7   queue 5   skipped 654
skipped reasons [("the read stopped before the file's metadata was whole, so it is not read again", 654)]
$ docker exec -u 10001 prusa_connect ls -ln …
-rw------- 1 10001 10001  77395 … enrich.json.before-256k
$ … the edited document written back as uid 10001, mode 600 …
{"schema_version":1,"queue":[…5…],"skipped":{},…}
```

The restart is what makes the module read it: on the first tick every eligible `.bgcode` version was back
on the queue.

### 6.3 The re-read, as the counters show it

Reads began 01:55:17 and the queue was empty (bar the five dead paths) at 02:34:48 — **about forty
minutes**, 1,079 head requests, 244,567,202 bytes:

```
$ curl -s "$M/status" | …
01:55:30Z  head   58  MB   8.4  queue 598  skipped   3
01:57:30Z  head  121  MB  18.8  queue 537  skipped   4
02:05:39Z  head  280  MB  46.5  queue 414  skipped  20
02:16:46Z  head  574  MB 114.3  queue 252  skipped  87
02:24:10Z  head  772  MB 159.6  queue 144  skipped 131
02:34:48Z  head 1079  MB 233.2  queue   5  skipped 216
```

Every read that reached its file's G-code block logged `read its head metadata (388 keys)` — 388 keys, not
the 24 the 64 KiB ceiling had left, on file after file:

```
… file="usb/rich/work/Rich Boss Cup Holder_0.4n_0.2mm_PETG_MK4IS_7h21m.bgcode": read its head metadata (388 keys)
… file="usb/rob/potv/inserts/FIXED_POTV Lobo_slicer_0.4n_0.2mm_FLEX_MK4IS_21h31m.bgcode": read its head metadata (388 keys)
```

### 6.4 The census: 445 read whole, 216 still over the ceiling

Read off the 661 raw documents the pass left in `gen/1/meta/` (`read_bytes`, and `saw_gcode` for a whole
document):

```
whole documents   445        ← was 7 under the 64 KiB ceiling
cut documents     216        ← 213 stopped exactly at 262,144 bytes, 3 stopped at 65,536
read_bytes of the whole:  min 41,782 · median 176,930 · p90 242,459 · max 261,943
  under 64 KiB    7
  64–128 KiB     95
  128–192 KiB   172
  192–256 KiB   171
```

So the chains on this stick are **not** 60–150 KB, as §5.4 estimated from the seven files that fitted: the
median is 177 KB and a third run past 256 KiB. The three that stopped at 65,536 are the printer closing at
64 KiB on three large files (1.5 MB, 2.7 MB and 4.7 MB), which no ceiling this module sets will change.

The 216 are recorded as skipped with the same sentence they carried before, and their pages say so — that
is the designed outcome for a file whose metadata prefix does not fit in one head, not a silent gap.

### 6.5 The record keeps what the header said — the same file, before and after a folder read

`usb/rob/r4/enclosure/Both.bgcode` is the clean case: its display name is `Both.bgcode`, so it carries no
material, no nozzle, no layer height, no model, no duration and never a gram. Everything below is off its
own blocks.

```
$ curl -s "$M/file?printer=$P&path=usb/rob/r4/enclosure/Both.bgcode"
 file.display_name        Both.bgcode
 file.config_state        head        (was "failed" with 24 keys)
 file.config_keys         388
 file.material            FLEX
 file.nozzle_mm           0.4
 file.layer_height_mm     0.2
 file.printer_model       MK4IS
 file.estimated_seconds   29830       ← 8h 17m 10s, off the block
 file.filament_g          107.36      ← off the block, and the field that used to be null
 file.folder_read_at      2026-12-27T02:35:15.069744578Z   ← a folder read **after** the head read
```

`folder_read_at` is the proof of `PMC-10`: the pass' folder read rebuilt that row at 02:35:15, seven minutes
after the head read landed at ~02:28, and the derived fields are still on it. Before the fix that rebuild
dropped all six and the record answered `filament_g: null` while the document on disk held the value.

The same file on the grid, which is what a person actually sees:

```
$ curl -s "$M/files?q=Both.bgcode" | …
{"path":"usb/rob/r4/enclosure/Both.bgcode","display_name":"Both.bgcode","material":"FLEX",
 "duration_seconds":29830,"duration_source":"estimate","extension":"bgcode","size_bytes":2115803}
```

Material and duration, on a name that carries neither: the row's two fields are the record's, and the
record's are the header's.

### 6.6 The two tests that fail without each fix

```
$ docker run … golang:1.26.11 sh -c 'go test ./internal/walk/... -count=1 -run "Derived|NamesValue" -v'
--- PASS: TestADerivedFieldSurvivesTheFolderRead
--- PASS: TestTheFolderReadKeepsTheNamesValueOverTheHeaders
$ # with the carry reverted to the six fields it had:
--- FAIL: TestADerivedFieldSurvivesTheFolderRead
    enrichment_test.go:78: after the folder read: printer_model = <nil>, want the header's MK4IS
--- FAIL: TestTheFolderReadKeepsTheNamesValueOverTheHeaders
    enrichment_test.go:125: filament = <nil>, want the header's 12.5 grams beside the name's material
```

The ceiling has its own gate: `TestAChainPastTheCeilingIsNotAWholeRead` builds a chain larger than the
ceiling (a 300 KiB picture before the slicer block) and asserts the read stops, is not whole and is not
recorded as read; `TestHeadReadStopsAtBlock` asserts no read passes 256 KiB.

### 6.7 What the measurement corrected in the documents

The projection in §5.4 — "256 KiB fits every chain, about 100 MB and ten minutes" — is wrong, and the
documents were edited to the census in §6.4 rather than left to age:

- the requirements' FR-82, FR-88, NFR-12 and §4 table now state a census, not a sample: 445 of 661 whole,
  216 over, median 177 KB, and the pass' measured 233 MiB and forty minutes;
- the design's §11.1, §11.3 and §12.2 and its §16 cost table say the same;
- data-model §7.1 and §8 state the bands measured here;
- `PMC-09` in `decisions.md` keeps its ruling and records what the run answered, including that its own
  projection was too optimistic;
- `enrich_from_prusalink`'s summary and the README's cost line are corrected to "about forty minutes for a
  thousand files". **That wording reaches the instance at the next install**, not this one: the manifest
  this deploy installed still says ten minutes, which is why the correction is recorded here rather than
  presented as live.

### 6.8 What was not done

- **No tag, no release, no publish**, and the version is still `0.1.0` in all four places.
- **`POST /reindex` and `POST /print` were not called.** The index, its one generation and its history are
  what the restart left.
- **The 216 over-ceiling versions were not raised again.** 256 KiB is the ruling; a further raise (512 KiB
  or 1 MiB) is a new decision with its own cost, and the census above is what it would be taken on.
- **Every raw document carries a zero `read_at` and an empty `printer_id`.** Both fields are declared by
  data-model §7.4 and the reader never sets them. Neither is rendered — the slicer header prints `read_at`
  only for a whole-file read (`ui/src/slicer-config.svelte`), and `printer_id` is in no answer — so this is
  a record defect and not a behaviour one. It predates this deploy: the 65,536-byte documents the earlier
  build wrote carry it too. Recorded, not fixed under this wave.
- **A skipped version's page says `the read failed`, not the skip sentence.** FR-83 requires the version
  to be "recorded as skipped with the sentence its own page shows", and the sentence is recorded — in
  `enrich.json` and as the count on `/status` — but no route answers it, so a file over the ceiling reads
  `config_state: failed` and the slicer header draws "the read failed". What the page does carry is honest
  and useful: `usb/rob/weeds/MiqroFullCase_seal_FLEX_MK4IS_18m.bgcode` answers `config_state: failed`,
  `config_keys: 24`, `material: FLEX`, `filament_g: 4.31` — the partial document's own values — with
  `groups_note.sha256: "not computed: the file has not been read to the end"`. Surfacing the sentence is a
  route-and-screen change and was not made here.

## 7. The 1 MiB head read, and the day the mount state stuck (2026-12-27 – 28)

### 7.1 The 1 MiB deploy and its re-read

Commit `a3d164d` raised the head ceiling to 1 MiB (PMC-11) and stamped `printer_id` and `read_at` in
`store.WriteDoc` (PMC-12). It was installed at 02:50 UTC on 2026-12-27 by the documented path (clean
`git archive`, `module add -approve`, one restart). The skipped map in the instance's `enrich.json` was
cleared with `enrich.json.before-1mib` beside it, and the 216 versions the 256 KiB pass had left over were
re-asked: **219 head requests, 69,330,334 bytes**, queue down to the 5 paths the printer no longer has,
**skipped 0**. Every read that reached its file logged `read its head metadata (388 keys)` — the 1 MiB
ceiling closed all 216 (each stopped at its own first G-code block, so their cost was their own prefix,
not the cap). The 661 documents in `gen/1/meta/` stand; the largest are ~39 KB of parsed keys.

### 7.2 The incident

The light pass that ran after that install completed at 03:01:29 UTC (`files=1248 folders=341 requests=342
deferred=0`). At **07:39 UTC** the printer had rebooted onto firmware 9.2.0 and the host failed one folder
read (`deviceapi: the host could not answer`, `-32603`); a `device.storages.changed` frame left the
module's per-printer storage state `absent` **while the pass was already rooted**. From then until 02:17
UTC the next day:

- `/status` answered `storage: "absent"`, `connection: "not answering"`, `deferred_folders: 341`; the row
  said `backoff`. Connect itself saw the printer connected (`IDLE`) and its file listing API answered
  normally; the device's storages reported `/usb` present.
- The module's log carried one line a second: `folder "…" changed on the printer, so it is queued for a
  read` → `answered nothing after 3 attempts: kept its 1248 rows and deferred it to the next pass` —
  the mount gate refusing every folder read, the host's own announcements re-queueing one folder a
  second. About **86,000 lines in 23 hours**.
- The index was never damaged: `/files` answered 1,248 rows from generation 1 throughout, and `/file`
  for `usb/rob/r4/enclosure/Both.bgcode` still answered `config_state: head`, `config_keys: 388`,
  `material: FLEX`, `filament_g: 107.36`, `estimated_seconds: 29830`.

**Cause.** `nextFolder` only asked for the storage root when `!work.rooted`; nothing else re-read it.
Once the storage state went absent on an already-rooted pass, every folder was deferred for ever, and
`QueueFolder` accepted the host's announcements in a loop that could not make progress. A resync frame
(`lost continuity`) queued folders without clearing `rooted`, so even a reconnect did not re-read the
mount.

### 7.3 The fix and its live proof

Commit `b9df838` (pushed to `main`):

- `nextFolder` probes the storage root whenever the mount is not mounted, instead of handing out folders
  the gate will refuse; a real absence is bounded by the per-printer backoff.
- `QueueFolder` drops a folder announcement while the storage is absent — the root probe is the
  recovery path, and a mounted storage re-queues the pass.
- `SetStorage` clears the waiting retry; a mounted storage clears the mount so the root read
  re-establishes it. A resync frame sets `rooted=false` so the root is read again first.
- `TestStorageAbsentRecoversByRootProbe` fails on the code before the fix and passes after.

Installed 02:16 UTC on 2026-12-28 (one install, one restart, grant unchanged, health 200, readiness
`ready true, 8/8`). The recovery, from the module's own answers and log:

```
02:17:00  pass over storage usb, 341 folder(s) queued
02:25:55  index completed files=1248 folders=341 requests=342 deferred=0 pruned=0
          /printers: state idle, building false, deferred_folders 0, storage mounted, connection connected
          /files: total 1248, completed_at 2026-12-28T02:25:55Z
          log lines in the following 60 s: 0        (the one-a-second loop is gone)
          /file Both.bgcode: material FLEX, filament_g 107.36, estimated_seconds 29830, config_keys 388
          /bridges: slot 1 bound, password_set true, can_change true, count 5
          bundle sha256 e521ea42… = the committed ui/dist/ui/index.js
          module VmRSS 27,116 kB (26.5 MiB) against the 48 MiB ceiling
```

### 7.4 What §7 leaves open

- **`printer_id` and `read_at` are zero on the 661 documents written before `a3d164d`.** PMC-12 stamps
  every new write; the existing documents are not rewritten, because a version is read once (FR-83) and
  rewriting one would assert its read happened now. Not rendered today.
- **`full_pass_at` is null** until the first nightly generation rebuild (PMC-06) completes and swaps.
- **Six `.bgcode` files cannot be head-read through PrusaLink** — their names carry `+` or
  parentheses and PrusaLink answers `the printer has no such path` (404) for them. They share the queue
  with five dead paths, so 6 of 667 `.bgcode` versions have no metadata document (§7.7).
- **The `.gcode` full read was turned on by the operator** (`enrich_gcode_full_read true`,
  `enrich_gcode_daily_mb 10240`) and **176 of 571 `.gcode` files were read whole** (380–381 keys each)
  between 05:45 and 07:22 UTC on 2026-12-28 before the module was switched off (§7.7).
- **The printer entered `ATTENTION`** with dialog code 13109 (steel sheet) and stayed there; the host
  refuses folder listings while a dialog is open, and the printer refuses remote `dialog_action`
  (`COMMAND_REFUSED_WITHOUT_REASON` for Retry, Ignore and Abort alike). A pass finishes and the
  nightly rebuild runs once the dialog is cleared on the MK4.
- **No tag, release or publish**; version `0.1.0` in all four places.

### 7.5 The echo loop, found the next morning

At 05:16 UTC on 2026-12-28 the log was writing about 350 lines in ten minutes — one
`folder "…" changed on the printer, so it is queued for a read` a second across the whole tree,
with the index idle, 1,248 files unchanged and no error line. The cause: the host announces a
folder as changed when a read of it lands, **including the reads this module makes from the
host's cache**, so every read queued the same folder again and the scheduler re-read the whole
tree once a second, for ever (about 1,900 lines an hour since the fix of §7.3).

Commit `bc6a3ce`: `QueueFolder` ignores a folder-changed frame for a folder this module read in
the last five seconds (`EchoWindow`); an announcement after the window is queued as before, and
the tests that simulate a host announcement now advance the clock past the window.
`TestAnOwnReadEchoDoesNotQueueTheFolderAgain` fails on the code before the guard and passes
after. Installed 05:19 UTC, one restart: the recovery pass started (341 folders queued) and the
log rate fell from ~350 lines per ten minutes to **0–1 lines a minute**.

### 7.6 The printer's own ATTENTION dialog blocks folder reads

During that pass the module logged `did not answer (fleet: read usb/fence/models … deviceapi:
the host could not answer)` and backed off 5 s → 1 min → 5 min. The host's own answer explains
it: `GET /api/v1/devices/<id>/files?path=usb%2Ffence` carries
`fault.code: core.printer/LISTING_REFUSED`, and the device is in `/state: ATTENTION` with a
dialog open (`/dialog/code: 13109`, buttons Retry / Ignore / Abort) — the printer refuses to
report folder contents while the dialog is on its screen. Nothing in the module is wrong here:
the index stands at 1,248 files / 341 folders with the storage mounted, the state is `backoff`,
and the next probe is at most five minutes away. Clearing the dialog on the printer is what
resumes the pass; no deploy is needed.

## 8. State at the close of this document (2026-12-28 15:36 UTC)

Gathered from the instance and the module's own store, not from memory:

```
printer  ATTENTION, dialog 13109 ['Retry','Ignore','Abort'], connected true
module   resource sink:prusa-connect-printer-explorer state=disabled, enabled=false, serving=false
         readiness ready true, serving 7 of 8 (the module is the one not serving)
         stopped 2026-12-28T07:22:48Z: "prusa-connect-printer-explorer was asked to stop" — an
         operator/host stop, not a crash; no failure line precedes it
settings at the stop: enrich_gcode_full_read true, enrich_gcode_daily_mb 10240,
         prusalink_url "http://10.0.0.114/" (sanitised by the module to 10.0.0.114)
index    printers/07e893bb…/gen/1/index.json: 1,248 files, 341 folders, generation 1;
         walk state backoff (attempts 25, last 07:14:51Z, reason not-answering);
         storage mounted; connection not answering
deep     .bgcode: 661 head-parsed, 5 + 1 (.bgc) never read (names with '+' or parentheses, PrusaLink 404)
         .gcode:  176 full-read (380–381 keys each), 395 not yet read
         meta documents on disk: 837 (= 661 + 176)
budget   daily 10240 MiB, UTC day 2026-12-28; the module stopped mid-queue
```

**What this means for the remaining work.** The 5 s echo window and the root-probe recovery are
deployed (`bc6a3ce`, `b9df838`) and proven live. The `.gcode` full tier works — 176 files read whole
before the stop — and the 1 MiB `.bgcode` ceiling reads every file PrusaLink can name. What is left is
operational, not code: clear the printer's dialog (13109, Retry/Ignore/Abort on the MK4 screen — the
printer refuses remote answers), switch the module back on, let the pass finish, and let one nightly
generation rebuild run and swap.

**One observed limit on the full tier, recorded not fixed.** While the printer dialog was up, full
reads failed with `context deadline exceeded` at the client's 20-second timeout, and reads of names
with `+` failed as `the printer has no such path`. Both are the printer's answer, not a module fault;
the queue keeps those items and retries after the printer answers again.
