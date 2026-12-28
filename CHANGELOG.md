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
print behind a confirmation. The browser bundle is in the tree and the host serves it.
**Nothing here is tagged yet** — the release is cut after `docs/audit.md` and the
acceptance run, and the tag is the operator's to make.

### Added

- `module.yaml`, `openapi.json` and the Go process: the module installs as a
  `sink`, asks for `observe` and `operate`, for the `operate_resource` check, for a
  data directory and 64 MiB, and declares five egress entries — the five PrusaLink
  addresses, on port 80.
- The settings: `printer`, the five PrusaLink slots' three keys each, and
  `enrich_from_prusalink`, `enrich_gcode_full_read` and `enrich_gcode_daily_mb` —
  nineteen options in all. Every one is optional; the module starts and serves with
  none of them set.
- **Five PrusaLink slots instead of one.** Slot 1 keeps `prusalink_url`,
  `prusalink_user` and `prusalink_password`, so an address and credential an earlier
  install saved survive the upgrade with no migration; slots 2 to 5 add
  `prusalink2_*` … `prusalink5_*`. The manifest grows to **nineteen** options and
  **five** egress entries, one per slot's address, so the install approves five
  addresses rather than one declaration stretched over five dial sites.
- The **Bridges screen** (`#/bridges`): the five slots with their sanitised host, the
  username, whether a password is set — never the value — the printer each address is
  bound to, and four working choices per slot (**enabled**, **head read**, **full
  gcode read**, **daily budget in MiB**), each saved by `POST /bridges` and applied at
  once. An empty slot offers the reported address of a visible printer no slot holds,
  with a copy button; an address and a password are entered in the settings form,
  because a module cannot write its own settings.
- **Tolerant address input.** A pasted `http://10.0.0.114/usb/` is trimmed to its host;
  https, a port other than 80, a username inside the URL, a query, a fragment and a
  value that names nothing are each refused on their own slot with their own code, and
  the other slots keep reading.
- **Two tiers.** The light index — the walk, the print history and the file name —
  publishes as soon as a pass completes and answers every route; the deep tier reads
  metadata from inside files afterwards. The landing page's count line states the last
  full pass and the word `rebuilding` while a rebuild is under way, and one line under
  it states the live generation, whether the light index is complete, and how many
  deep reads have happened with how many queued (`GET /status`).
- **A rebuild is a generation.** Each printer's index is a generation directory swapped
  in by one atomic pointer write, with the previous generation kept as the rollback and
  everything older pruned; the live generation serves and takes its event-driven folder
  reads throughout, and a staged generation is swapped in only when its walk, its
  history and every eligible `.bgcode` head read have landed.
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
- The enrichment worker: the `.bgcode` head read capped at 1 MiB, the whole-file
  `.gcode` read streamed once under a per-printer daily budget reset at 00:00 UTC,
  the per-file ceiling skip, the pause during a print, and one temporary file deleted
  on every path.
- The store: one document per printer written whole and renamed into place, the
  enrichment queue beside it, the enabled set where absence means enabled, the two
  name lists, one raw metadata document per file version, and one leftover download
  swept at every start.
- The browser bundle: the two-pane Explorer and the file details page in Svelte 5
  over `@prusa/connect-ui`, registered as the `files` page and served by the host at
  `/api/v1/modules/{namespace}/ui/ui/index.js`. It is committed built, so what the
  host serves is what the source compiles to.
- CI and release: gofmt's list, build, vet, a cross-build of all four declared
  platforms before the tests, the tests uncached and under the race detector, the two
  egress ceilings, a release directory per platform, and a dry-run marketplace publish
  signed with a throwaway key.

### Fixed, found by the first live install

- **`can_change` was a constant, and every Bridges control said so.** The answer
  declared the caller's own answer on the module and never assigned it, so the screen
  disabled all four controls per slot and printed `this needs the operator permission
  on this module` to the person who holds it. The answer now asks the question
  `POST /bridges` asks, with the same parameters, and a test holds three callers to
  three answers.
- **The module refused its own first start.** `enrich_from_prusalink` and
  `enrich_gcode_full_read` are declared `bool` in the manifest and the host sends them
  typed; the settings were held as text, so the start died with `cannot unmarshal bool
  into Go struct field` and the instance sat `failed` while every test was green.
- **The walk never left the level it started on.** A subfolder named by a listing was
  discarded instead of queued, so a pass read the mount's own level and stopped: a
  tree of 341 folders indexed one folder and no files.
- **The spacing rule ate the folder it had just queued.** The queue was popped before
  the one-second spacing question, so a turn inside the window discarded the mount it
  had just been handed, and a fresh install could index nothing at all.
- **A pass could be held open by the host's own file announcements** while `/files`
  said `building` over a complete index; a frame naming a folder this pass has already
  read is read by the pass that follows, and a pass with nothing left to read ends.
- **A whole-file read that cannot finish was asked for three times**, re-downloading
  the same file from the beginning each time and starving the walk; a full read the
  printer cannot deliver inside the client's deadline is now answered on the first ask.
- **The device-state capture is a real capture.** The shipped table was a
  transcription of six states; the live core's vocabulary holds ten, and `STOPPED`
  accepts a print start, which the transcription would have refused.
- **Every head read was written where nothing would keep it.** The reader stamped a
  raw document with its path and its source but not its version, so the store refused
  every one (`store: a raw document names no version`) and `meta/` stayed empty
  through 1,142 reads. The version now comes in from the record, and the document is
  filed under the key the index prunes by.
- **A read that stopped short counted as read, so a fixed reader never reached the
  files.** A version was recorded as read when a document was stored for it, whatever
  the document held — so 661 `.bgcode` files read by the earlier build, each with two
  keys and `complete: false`, were never asked for again and their pages showed no
  settings at all. A version now counts as read only when its document carries the whole
  of the file's metadata: a read that stopped short goes back on the queue and is read
  again, and after three attempts it is recorded as skipped with the sentence its page
  shows (`the read stopped before the file's metadata was whole, so it is not read
  again`). `GET /status` shows the queue refilling and the head-read counters climbing as
  it happens.
- **A read that stopped short was refused by the store, and the module could die
  mid-pass.** A head read that never reached the metadata named no version, so the store
  refused it (`store: a raw document names no version`), the printer was asked three times
  for an answer the module would not keep, and nothing was written; the version comes in
  from the record on that path too. And the index was published outside the lock the walk
  writes it under, which is `fatal error: concurrent map iteration and map write` — it
  killed the module once during a pass over the stick. Both are fixed, both have the test
  that fails on the code before them, and the second is a `-race` test.
- **A rebuilt generation could go live before its files had been read.** The swap's
  third condition asked nothing, so a staged index was swapped in with none of its
  `.bgcode` files read; it now waits for the head reads that reached the metadata
  prefix.

- **The head read reaches the slicer block.** The cap was 64 KiB, and PrusaSlicer writes
  the pictures before the slicer settings, so a chain is each file's own prefix: on the
  measured stick 42 KB to 256 KB, median 177 KB, and only 7 of 661 versions fitted in
  64 KiB — the rest answered 24 keys of about 300. The cap is now **256 KiB** — a
  ceiling, not a cost, because the read still closes at the first G-code block — and
  **445 of 661 versions** read whole at it, each page showing the model, material,
  nozzle, layer height, filament in grams and the estimated time. The measured pass was
  233 MiB and about forty minutes, and the 216 versions longer even than 256 KiB are
  marked, skipped and explained on their own pages. `enrich_from_prusalink`'s summary and
  the egress sentence state the new ceiling and the install approves it.
- **A read file keeps its grams on the grid.** The folder read carried the read's state
  forward but not the fields the file's own header fills, so a record's `filament_g` was
  empty while the stored block held `581.15`, and the grid's material and duration fell
  back to the name alone. Every derived field now survives a folder read — on the live
  index and on a staged generation alike — and the name still wins where the name has a
  value.
- **The head read's ceiling is 1 MiB, so the files the old cap cut are read.** At 256 KiB
  **445 of 661 versions** read whole and 216 did not, and 213 of those 216 stopped exactly
  on the cap — a chain that ends just past it, not a file too large to read. The cap is
  now **1 MiB**, still a ceiling rather than a cost: the read closes at the first G-code
  block, so a file that already fitted costs what it cost before and only the cut ones are
  read further. `enrich_from_prusalink`'s summary and the egress sentence state the new
  ceiling, so the install approves it; a version longer even than 1 MiB is still marked,
  skipped and explained on its own page rather than half-read.
- **A raw read's record says when it was read and which printer it describes.** Two
  fields data model §7.4 declares — `printer_id` and `read_at` — were written empty and
  zero by every read, so a stored document named neither the printer it came from nor the
  minute it was read. Both are now set on every raw document either read writes. Existing
  documents keep the old zeros: a version is read once, and rewriting one would claim its
  read happened now.

- **A storage state that said absent recovered by a root probe.** After a printer reboot a storage-change
  frame could leave the mount state `absent` on an already-rooted pass, and nothing read the storage root
  again: every folder read was deferred by the mount gate and the host's own one-a-second announcements
  re-queued folders — 23 hours of the live instance with the index serving but nothing new read. While the
  mount is not mounted the scheduler now probes the storage root (a real absence is bounded by the
  per-printer backoff), a folder announcement while it is absent queues nothing, and a resync frame re-reads
  the root first.
- **A folder's own read echo no longer re-queues it.** The host announces a folder as changed when a read
  of it lands, including the cache-answered reads this module makes, so every read queued the same folder
  again: the live instance re-read the whole tree once a second (about 1,900 log lines an hour). A
  folder-changed frame for a folder this module read in the last five seconds is dropped; one after the
  window is read as before.
- **A printer showing a dialog is left alone.** While the printer waits on a screen dialog the host refuses
  folder listings; the module now logs one line, backs off (5 s, then minutes, at most every five minutes)
  and keeps answering from its index. It never sends `core.command.dialog_action` (the firmware refuses it
  remotely, `COMMAND_REFUSED_WITHOUT_REASON`).

### Not yet done

- No tag, no GitHub release, no marketplace submission. The three version strings in the
tree agree (`module.yaml`, the process's literal, the newest heading here); the fourth
is the tag, cut by the operator after `docs/audit.md`.
