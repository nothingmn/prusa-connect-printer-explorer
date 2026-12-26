# Changelog

What an operator sees change when they upgrade this module, newest release first.
`version:` in `module.yaml` is the newest heading below.

Write the entry in the same change as the code. One bullet per behaviour a person
outside this repository can observe: a route, a setting, a screen, a refusal. Name
the route and the setting key, never a function or a file.

A change that has landed but has not been released sits under `Unreleased` at the
top, and `version:` in `module.yaml` is the newest released heading below it.

## 0.1.0 — unreleased

The first release of the module: it installs, serves, and lists nothing until the
per-printer operator grant is written. **Nothing below is tagged yet** — the release
is cut after the review, and the sections marked *not yet* are the work still between
this tree and a page somebody can use.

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

### Not yet in this tree

- The nine routes answer their refusals and nothing else: the walk, the enrichment
  worker, the printer list and the grid arrive in the next wave.
- The page under `ui/`. The module serves without it, as the manifest says.
- No tag, no release, no marketplace submission.
