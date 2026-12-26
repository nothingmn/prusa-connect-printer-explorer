# Changelog

What an operator sees change when they upgrade this module, newest release first.
`version:` in `module.yaml` is the newest heading below.

Write the entry in the same change as the code. One bullet per behaviour a person
outside this repository can observe: a route, a setting, a screen, a refusal. Name
the route and the setting key, never a function or a file.

A change that has landed but has not been released sits under `Unreleased` at the
top, and `version:` in `module.yaml` is the newest released heading below it.

## 0.1.0 — unreleased

The first release of the module: it indexes the files on the printers you can see and
serves them as a grid, a printer list and one printer's live view, and it starts a
print behind a confirmation. **Nothing below is tagged yet** — the release is cut after
the review, and the page under `ui/` is the one piece still missing.

### Added

- `module.yaml`, `openapi.json` and the Go process: the module installs as a
  `sink`, asks for `observe` and `operate`, for the `operate_resource` check, for a
  data directory and 64 MiB, and declares one egress entry — the optional PrusaLink
  address on port 80.
- The seven settings: `printer`, `prusalink_url`, `prusalink_user`,
  `prusalink_password`, `enrich_from_prusalink`, `enrich_gcode_full_read` and
  `enrich_gcode_daily_mb`. Every one is optional; the module starts and serves with
  none of them set.
- The file-name reader: material, nozzle, layer height, printer model and estimated
  duration from the slicer's own naming convention, with the material and model
  lists held as data so a new value needs no release.
- The search matcher: a case-insensitive substring, or one glob over the whole
  display name when the query carries `*` or `?`.
- The print-history reader: rows grouped by the job's own id, joined to the files
  by folder and 8.3 short name, and the five aggregates the grid shows.
- The two metadata readers: the `; key = value` comments and the `prusaslicer_config`
  block of a `.gcode` file, and the block prefix of a `.bgcode` file.
- The PrusaLink address rule and its Digest request, and the two-switch enrichment
  policy: the `.bgcode` head read on whenever the address and credentials are set,
  the whole-file `.gcode` read off until an operator turns it on.
- The listing scheduler: one request in flight for the whole module, one second
  apart, round robin over the printers you switched on, a per-printer backoff, the
  daily sweep, and a pause on any printer that is printing. An empty answer from a
  printer is a deferred read and never an empty folder, so a flushed cache cannot
  empty a grid.
- The printer list and its index lines: `GET /printers` answers, per printer, the
  state word, the connection, the index state, the storage state and this module's own
  grant — and, for a printer whose grant is missing, the exact `curl` command an
  administrator writes to give it.
- The grid: `GET /files` with the query, the five filters, the printer filter, the
  eight sort keys, 25 rows a page, the count line's own index block, and a per-row
  answer for whether Start Print is offered and why not.
- The file details: `GET /file` answers one file, its slicer configuration in the
  eight groups, its print history, and the confirmation a print start needs.
- The live pane: `GET /live` answers one printer as the host reports it now, the job
  on the bed, and the identity of the file that job names; `GET /printer-state`
  answers one device's state word, read now.
- The preview: `GET /thumbnail` relays the picture PrusaLink renders from a file,
  and answers a named refusal when PrusaLink is not configured, so the page can ask
  the host's own route instead.
- The print start: `POST /print` behind a five-minute, single-use, signed
  confirmation bound to the caller, the printer, the path and the file version. The
  printer's own state is read again at the send, a printer whose guard refuses quotes
  its own word, and one press is one command.
- The rebuild trigger: `POST /reindex` queues a full pass over the printers you can
  see. `GET /status` answers the counters — files, folders, deferred folders, the
  metadata reads and their bytes — per printer and across the fleet.
- The enrichment worker: the `.bgcode` head read capped at 64 KiB, the whole-file
  `.gcode` read streamed once under a per-printer daily budget reset at 00:00 UTC,
  the per-file ceiling skip, the pause during a print, and one temporary file deleted
  on every path.
- The store: one document per printer written whole and renamed into place, the
  enrichment queue beside it, the enabled set where absence means enabled, the two
  name lists, one raw metadata document per file version, and one leftover download
  swept at every start.
- CI and release: gofmt's list, build, vet, a cross-build of all four declared
  platforms before the tests, the tests uncached and under the race detector, the two
  egress ceilings, a release directory per platform, and a dry-run marketplace publish
  signed with a throwaway key.

### Not yet in this tree

- The page under `ui/`. The module installs, starts and serves every route without it,
  as the manifest says; the sidebar entry arrives with the bundle.
- No tag, no release, no marketplace submission.
