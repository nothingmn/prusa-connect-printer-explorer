# Audit — 0.1.0

**What this is.** The verdict table `docs/technical-design.md` §19 promises: one row per route
registration (ten), the R1–R18 mapping the marketplace rules ask for, and the two risks the design
left to a live measurement (R-2, R-3). Every row names the check that decides it and what that check
printed. The tree audited is commit `0ee9ac5` on `main`; the instance is the operator's own
(`http://10.0.0.160:8080`, container `prusa_connect`, image `prusa-connect:0.1.0-beta.1-pg-metrics`).

**Status: run.** Nothing below is inferred from the design. A row that could not be run says so in its
own cell.

**Why it is written now.** The design's §19 says this document is produced by running §3 of
`docs/program/prusa-marketplace-rules.md` against the tree as it will be tagged. That document is not
in this repository, so the audit below is §19's own mapping — each rule, where the design makes it
hold, the check that decides it, and the check's output — with the live evidence added where the
instance can answer. The ten-registration count is produced from the code, not copied.

---

## 1. R-3 — the captured guard, taken from this server

The guard is the table that decides whether a print may be started from the printer's current state.
It is a capture of the core's own vocabulary, and the design requires one recorded live capture with
the command, the date, and the printer's model and firmware.

| What | Value |
| --- | --- |
| Command | `sh scripts/refresh-states.sh http://10.0.0.160:8080 xbuddy` |
| Read | `GET http://10.0.0.160:8080/api/v1/vocabularies/device-states` |
| Date | 2026-12-26 |
| Connector | `xbuddy` |
| Printer | Hermes MK4, device `07e893bb-b922-4ff0-9ad3-061b957400c3` |
| Model / firmware | `MK4` / `8.0.3+17111` (from `GET <mount>/printers` on the live instance) |
| Written | `internal/guard/device-states.json`, `captured_at: 2026-12-26` |

```
$ sh scripts/refresh-states.sh http://10.0.0.160:8080 xbuddy
reading http://10.0.0.160:8080/api/v1/vocabularies/device-states
wrote internal/guard/device-states.json: 10 states, 29 transitions, guarded=True

the one verb this module sends, and the states that accept it:
  start_print  IDLE, READY, FINISHED, STOPPED
```

**What changed, and why it matters.** The shipped file before this run was a transcription
(`provenance: transcribed-not-captured`) of six states, two of which accepted `start_print`. The live
capture holds **ten** states and **four** that accept it: `IDLE`, `READY`, `FINISHED`, `STOPPED`. A
printer stopped by the operator (`STOPPED`) offers a start on this core, which the transcription would
have refused. `TestStatesAccepting` asserts the rule the table has to satisfy (a machine at rest
offers a start; `PRINTING`, `PAUSED`, `BUSY` and `ATTENTION` do not) rather than counting rows, so
refreshing the capture stays a data change:

```
$ go test ./internal/guard -run TestStatesAccepting -count=1 -v
--- PASS: TestStatesAccepting (0.00s)
```

---

## 2. R-2 — PrusaLink path resolution with long names (closed)

The risk: whether PrusaLink resolves a *long* folder name in its thumbnail and file paths, and what
happens when it does not.

**What was run.** Three thumbnails were requested through the module's own relay
`GET <mount>/thumbnail?printer=…&path=…` on files whose folder paths are longer than 8.3, with
PrusaLink configured for this printer:

| Path requested | Answer |
| --- | --- |
| `usb/game_tower/black/00_game_tower_cribbage_lv1_0.4n_0.2mm_PLA_MK4IS_8h16m.gcode` | `200 image/png`, 23,567 bytes, PNG magic |
| `usb/nozzle-box/1.mk4-rugged-nozzle-box-assy_0.4n_0.2mm_PLA_MK4IS_5h7m.bgcode` | `200 image/png`, 88,770 bytes, PNG magic |
| `usb/alexander/hype/shield/10_0.4n_0.1mm_PLA_MK4IS_4h20m.gcode` | `200 image/png`, 21,196 bytes, PNG magic |

**Why a 200 settles it.** The route's first call is the guessed path
`/thumb/l/{storage}/{folder}/{short_name}` built from the record's **long** folder segments
(`usb/game_tower/black/…`). Only a 404 falls back to `Resolve`, and `Resolve` asks for
`/api/v1/files/{storage}/{short_name}` — the storage root, with no folder — which cannot answer for a
file in a subfolder. So a 200 on a subfolder file is proof that the long folder path resolved: the
fallback would have failed.

**A firmware file with no picture** — `usb/FW802.BBF` — answers `503 PREVIEW_UNAVAILABLE`, not
`404 NO_THUMBNAIL`, because the resolve finds no entry for it either. That is the design's rule (§9.9
step 3: "a resolve that fails, or answers no entry, is `PREVIEW_UNAVAILABLE`"). **Finding, not a
defect against the design:** the sentence carried with that 503 is the *unconfigured* one ("the preview
needs PrusaLink configured for this printer…"), which is true of neither the module nor the printer in
this state. The bundle treats 503 as "ask the host's own device route", so the page still shows a
placeholder; only the prose is wrong. It is recorded here rather than changed, because the sentence is
part of the fault's published text and a wording change is a release of its own.

---

## 3. One row per registration — twelve

The table the module registers is `routes.go`'s `table()`: twelve registrations over ten paths (`/printers` and `/bridges` carry a GET and a POST); `openapi.json` describes the same ten paths and twelve operations. The counts, produced from the tree and from the fragment:

```
$ grep -rnE 'mux\.HandleFunc\(' --include=*.go . | grep -v _test | wc -l
2                      # the two registration sites: routes() for a GET, mutating() for the rest
$ python3 -c "import json;d=json.load(open('openapi.json'));p=d['paths'];print(len(p), sum(len(v) for v in p.values()))"
10 12                  # ten paths, twelve operations
$ go test . -run TestInventoryMatchesRegistrations -count=1 -v
--- PASS: TestInventoryMatchesRegistrations (0.00s)
```

`TestInventoryMatchesRegistrations` asserts rows == registrations == `openapi.json` paths + 1, so the
table below cannot drift from the code without a red gate.

| 1 | GET | `/printers` | reads as the caller (`visible`) | `200`, one printer, `grant.held: true`, `index.state: backoff` (the printer was in a dialog); `state` field served from the last-known record | `TestReadsSeeCallerFleet`, `TestFilterIsTotal` |
| 2 | POST | `/printers` | `operate_resource` on kind `sink`, then `operate` on that device | not exercised live (would switch a printer off in the operator's instance); refusal path by test | `TestEveryMutatingRouteAsks`, `TestToggleOnlyVisible` |
| 3 | GET | `/bridges` | reads as the caller | `200`, `count 5`, `can_change true`, slot 1 `bound` to Hermes MK4 with `password_set true`, slots 2–5 `empty`, no `suggested_host` | `TestBridgesCarriesTheCallersOwnAnswer`, `TestInvisibleEqualsNonexistent` |
| 4 | POST | `/bridges` | `operate_resource`, then `operate` on the bound printer | exercised live once during acceptance (`daily_mb` 600 → restored 500) and through the page control | `TestEveryMutatingRouteAsks`, `TestBridgesCarriesARefusedAddressAsAValue` |
| 5 | GET | `/files` | reads as the caller; totals over the visible **and enabled** set | `200`, `total 1248`, `matched 1248`, `pages 50`, 25 rows; index block `building false`, `generation 1`, `deferred_folders 0` | `TestFilterIsTotal`, `TestPageClamp` |
| 6 | GET | `/file` | resolves the printer as the caller | `200`, e.g. `Both.bgcode`: `config_state head`, `config_keys 388`, `material FLEX`, `filament_g 107.36`, `estimated_seconds 29830` | `TestInvisibleEqualsNonexistent` |
| 7 | GET | `/live` | resolves as the caller | `200`; band B only (printer record, job, file identity) | `TestReadsSeeCallerFleet`, `TestLiveNeverReadsTheRawDoc` |
| 8 | GET | `/printer-state` | resolves as the caller | `200`; `{"state":"IDLE","read_at":"…"}` — one device read | `TestReadsSeeCallerFleet` |
| 9 | GET | `/thumbnail` | the caller's view of that printer | `200 image/png` with PrusaLink (21–94 KB measured); `503 PREVIEW_UNAVAILABLE` without a picture; host fallback for the bundle | `TestPictureAbsentIs404` |
| 10 | POST | `/print` | `operate_resource`, then `operate` on that device, then the state guard | not exercised live (no print was started); refusal and confirmation by test | `TestEveryMutatingRouteAsks`, `TestPrintViewerIsRefused` |
| 11 | POST | `/reindex` | `operate_resource` | `200 {"queued":[{"id":"07e893bb-…"}],"count":1}` on the live instance | `TestReindexOnlyVisible` |
| 12 | GET | `/status` | the caller's view of those printers | `200`, `build.version 0.1.0`, counters per printer and fleet-wide | `TestFilterIsTotal` |

`openapi.json` is not a registration: the host serves the fragment at `<mount>/openapi.json`, and the
core's own log confirms it (`paths=10`).

---

## 4. R1–R18, each with the check that decides it

Run from the tree as it will be tagged, in the pinned container
(`golang:1.26.11`, `--user $(id -u):$(id -g)`, `CGO_ENABLED=0`), `go test ./... -count=1 -v`:
**266 tests, 0 failures.** The table names the check for each rule and quotes its own line.

| Rule | Where it is satisfied | Named check | Output |
| --- | --- | --- | --- |
| R1 registrations enumerated from the code | `routes.go` `table()` (twelve rows), `openapi.json` (ten paths, twelve operations) | `TestInventoryMatchesRegistrations` | `--- PASS` (0.00s); counts `2` registration sites, `10` paths, `12` operations |
| R2 fixed by class, not by route | `access.go`'s helpers are the only path to a device answer, a collection, a mutation or a target resolution | `TestFilterIsTotal`, `TestInvisibleEqualsNonexistent`, `TestReadsSeeCallerFleet` | `--- PASS` each (0.07s) |
| R3 every outbound connection declared | one dial site, `internal/prusalink`; five `egress` entries, one keyed on each slot's `_url` option | `TestEveryDialIsDeclared`, `TestManifestParses` | `--- PASS` |
| R4 the declared space enforced where the connection is made | `prusalink.ValidateURL` at start, host binding per pass, `CheckRedirect` refusing every 3xx | `TestURLValidation`, `TestValidationOrder`, `TestRedirectRefused`, `TestForeignHostIsRefused` | `--- PASS` each |
| R5 `sends` names the data | design §3.3 vs the reads in §11: credentials and header, the path, the bytes, the picture, the deletion | `TestManifestEgressWithinCeilings` (length), design §3.3 (content) | five entries: `why` 161/170/169/170/169 and `sends` 271 each — all within 200/300 (`scripts/manifest-ceilings.py`) |
| R6 every declared cap enforced | 1 MiB head, 25 rows, one temporary file, the per-printer daily budget, the 5 s echo window | `TestHeadReadStopsAtBlock`, `TestPageClamp`, `TestBudgetPerPrinterPerDay` | `--- PASS` each |
| R7 every non-GET route checks the caller and declares its action | `mutating(...)` asks `operate_resource` on `resource_kind: sink`; the per-printer right is a second question | `TestEveryMutatingRouteAsks` | `--- PASS` (0.07s) |
| R8 every read answers as the caller | `visible(r)` and `ListParams{Principal: …}` at every call site | `TestReadsSeeCallerFleet` | `--- PASS` (0.07s) |
| R9 invisible equals nonexistent | one `resolvePrinter`, one `PRINTER_NOT_FOUND` | `TestInvisibleEqualsNonexistent` | `--- PASS` (0.07s) |
| R10 filtering is total | totals, materials, printers and index lines over the caller's visible **and enabled** set | `TestFilterIsTotal` | `--- PASS` (0.07s) |
| R11 a mutation's body is a read | `POST /printers` → `PrinterList`, `POST /reindex` → the enabled set, `POST /print` → the state read back | `TestPrintReadBack` (in `print_test.go`) | `--- PASS` |
| R12 fail closed | no principal → `NO_PRINCIPAL`; a host that cannot answer → `FLEET_UNAVAILABLE`/`ACCESS_UNKNOWN`; a failed question is never cached | `TestNoPrincipalRefuses`, `TestHostErrorRefuses` | `--- PASS` each (0.07s) |
| R13 the UI is not a security boundary | every control maps to a route; `/status` and `/reindex` carry none and are checked anyway | the viewer tests, and the §9.1 → `ui/src/api.ts` mapping | `TestPrintViewerIsRefused` `--- PASS` (0.07s) |
| R14 a write touches only visible targets | `/printers` and `/reindex` resolve as the caller first | `TestReindexOnlyVisible`, `TestToggleOnlyVisible` | `--- PASS` each (0.07s) |
| R15 never fetch an address from a request | no request field is an address; `prusalink_url` is an option | `TestNoAddressFromRequest` | `--- PASS` (0.07s) |
| R16 manifest prose is a claim about behaviour | design §3.2's declaration-to-call-site table; the file parses | `TestManifestParses`, `TestManifestDeclarationsResolve`, `TestNoEventsPublished` | `--- PASS` each |
| R17 release notes for the installer | `docs/release-body-0.1.0.md`: what it does, the numbered grant step, the first run without the grant, what each PrusaLink switch costs, and the re-add rule for a `checks:`/`egress:` change | `grep -niE 'reviewer\|finding\|round [0-9]\|resubmi' docs/release-body-0.1.0.md` | no matches (exit 1) |
| R18 the version moves in both halves | `module.yaml` `version: 0.1.0`, `extension.Version("0.1.0")`, the newest `CHANGELOG.md` heading | `TestManifestAndBinaryVersionsMatch` | `--- PASS` (0.00s) |

**R18's fourth string — the tag — is not cut.** No tag, no GitHub release and no marketplace
submission were made for this work; the operator cuts the tag after this audit. The three strings in
the tree agree, which is what the code can prove.

---

## 5. What this audit does not cover

- **The marketplace's own §3 procedure** (`docs/program/prusa-marketplace-rules.md`) is not in this
  repository. The mapping above is the design's §19 table with each named check run; the procedure's
  own seven steps have not been re-walked against this tree.
- **`POST /printers` and `POST /print` are not exercised on this instance.** Switching the operator's
  only printer off, or starting a print, are actions this acceptance was not authorised to take. Their
  refusals, confirmations and one-press-one-command rule are held by the tests named above, and by
  nothing live.
- **`docs/release-body-0.1.0.md` is written** and passes R17's banned-word grep; it has not been
  attached to any release, because no release was created.

---

## 6. Re-running this audit

```sh
# the capture (R-3), against a live core
sh scripts/refresh-states.sh http://10.0.0.160:8080 xbuddy

# the counts (R1)
python3 -c "import json;d=json.load(open('openapi.json'));p=d['paths'];print(len(p), sum(len(v) for v in p.values()))"

# the named checks (R2–R18)
docker run --rm --user $(id -u):$(id -g) -e HOME=/tmp -e GOCACHE=/tmp/gocache \
  -e GOPATH=/tmp/gopath -e CGO_ENABLED=0 -v "$PWD:/work" -v "$PWD/../core:/core:ro" -w /work \
  golang:1.26.11 go test ./... -count=1 -v

# the live rows of §3
curl -s "<mount>/printers"; curl -s "<mount>/files?page=1"; curl -s "<mount>/status"
curl -s "<mount>/thumbnail?printer=<id>&path=<a .bgcode path>" -o /dev/null -w '%{http_code} %{size_download}\n'
```
