# Acceptance run — 0.1.0

**What this is.** One row per acceptance criterion of `docs/product-requirements.md` §8, with the command or
the observation that closed it. It is written **during** the acceptance run against a live instance and the
tree as it will be tagged, not from the design. An empty row is an open criterion; a row is closed only when
its own cell names something a second person could repeat — a command with its output, or a thing seen on a
screen with where and when.

**Status: not run.** No implementation exists yet, so every row below is empty except its criterion. The
design that this run will verify is `docs/technical-design.md`; the rulings behind the criteria are in
`docs/decisions.md`.

**How to fill a row.** Put the command and its observed output, or the observation and where it was made, in
the *How it was closed* column, and the date. Leave it empty rather than writing "verified": a row that says
"passed" without a reproducible check is the failure mode this document exists to prevent. Where a criterion
cannot be closed — an environment limit, an unavailable printer, a quota — say so in the row and name what
blocked it; never leave the gap looking like a pass.

**The figures to re-derive while running**, because the design commits to them and the acceptance run is
where they are confirmed or corrected: the first-index totals (AC-1), the count-line arithmetic (AC-2), the
job-history collapse under the job's own id (AC-7), the resident memory at one printer, two printers and the
operator's real count (AC-4, R-5), and the guard capture's `captured_at` and the `operate` answer pair
(DSG-03, DSG-16).

| AC | Criterion, in one line | How it was closed (command and output, or observation, and where) | Date |
| --- | --- | --- | --- |
| AC-1 | A fresh install plus the documented grant completes a first index: 1,248 files across 341 folders, with the count line showing that number at completion. | | |
| AC-2 | A substring of a known filename returns that file on page 1, and the count line's number is asserted arithmetically against the page sizes. | | |
| AC-3 | Each of the five filters narrows the set, two combined narrow further, and clearing one restores the other's set. | | |
| AC-4 | A full index pass keeps resident memory at or below the NFR-1 figure, measured and recorded with the command — at 1 printer, at 2, and at the operator's real count. | | |
| AC-5 | A viewer can search, filter, sort, page and open a details page; a direct print request as that viewer is refused and the job state is unchanged. | | |
| AC-6 | A file with a preview renders it in the grid and on the details page at its own aspect ratio; a firmware file renders the placeholder with no layout shift. | | |
| AC-7 | The reference history dedupes to 102 distinct jobs over 53 files from 107 rows under the job's own id, newest first in the grid (re-derive and record the numbers). | | |
| AC-8 | An empty folder answer is retried at 2 s, at most three times, never recorded as empty, previous rows survive, and the pass finishes. | | |
| AC-9 | A file deleted on the printer disappears after its folder's next completed read, and no stale row survives the sweep. | | |
| AC-10 | Start Print from a row and from the details page both confirm, send nothing on Cancel, state the printer's own answer on confirm, and one confirmation sends one command. | | |
| AC-11 | With the grant withdrawn, the screen names the printer, shows the paste-ready request, and disables the print action with that reason. | | |
| AC-12 | A release cut from a `v*` tag installs, and the bundle at `/api/v1/modules/{namespace}/ui/<entry>` answers 200 with its bytes. | | |
| AC-13 | With the head read on, a `.bgcode` gains material, nozzle, layer height, model and duration inside 64 KiB; with the deep read off, the full-read request and byte counters are unchanged and no raw document exists for that version. | | |
| AC-14 | After a deep read the details page groups the slicer configuration and every key in the block appears on the page or in the everything-else table. | | |
| AC-15 | The deep read stops at its daily budget, resumes after a restart without re-reading, never runs during a print, and an unread file says so on its page. | | |
| AC-16 | A deep read leaves nothing behind, an interrupted download leaves no partial file after the next start, and a recorded SHA-256 equals an independent hash of the same file. | | |
| AC-17 | With PrusaLink configured a viewer sees the preview in the grid and on the details page; without it the operator sees it and the viewer sees the reason placeholder; an invisible printer's `/thumbnail` answers byte-identically to a nonexistent one; no image bytes on disk. | | |
| AC-18 | With a print running the stick is removed: rows and count unchanged, the screen says the stick is out, no read during the absence empties a folder, and re-inserting restores it after one pass. | | |
| AC-19 | With two printers visible the filter and the second-line prefix appear and with one they do not; totals exclude the invisible printer; a URL naming it answers as a nonexistent printer. | | |
| AC-20 | With `prusalink_url` set to each refused form in turn the module starts, serves and shows `PrusaLink is switched off: <reason>`; no exit, no loop, and a print start still works. | | |
| AC-21 | The module opens at `#/` with two panes; selection is in the URL; a running print shows the file's thumbnail, groups, configuration and history plus the live job; Start Print moves the pane within one refresh with no page reload. | | |
| AC-22 | Switching a printer off removes its rows and counts, stops its walk and enrichment, shows the reason, survives a restart, and switching it back on rebuilds only that printer. | | |
| AC-23 | With one of two printers failing or stick-out, the other's document, rows, history and counts are unchanged and its reads continue. | | |
| AC-24 | Across a pass over two printers no two listing requests are in flight at once, consecutive requests are ≥ 1 s apart module-wide, a printing printer is skipped, and a failing one backs off without delaying the other. | | |
