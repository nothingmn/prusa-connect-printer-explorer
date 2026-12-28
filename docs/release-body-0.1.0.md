# Printer file explorer 0.1.0

Searches the files on your printers' USB sticks, showing name, material, print history and slicer
settings, and starts a print — which needs an operator grant an administrator writes on that printer.

## Installing it

1. Add the module from its release: `module add -approve -from <release directory>
   github.com/nothingmn/prusa-connect-printer-explorer@0.1.0`.
2. Restart the core so it reads the record the installer wrote.
3. **Give it the operator grant on each printer you want indexed.** The install records `operate` and
   withholds it, because a module holds the viewer role on the organisation and no role above it. The
   module's own page prints this command with your printer's id and this instance's name already
   filled in; it is one command per printer:

   ```sh
   curl -s -X POST "http://localhost:8080/api/v1/grants/device/<device id>" \
     -H 'content-type: application/json' \
     -d '{"relation":"operator","subject":"sink:<this instance'"'"'s name>"}'
   ```

   **Without it the page lists nothing** and says why, on the printer's own row.

The module installs, starts and serves with no settings at all. PrusaLink is optional: with its
address, username and password set you also get the slicer settings inside each file and the preview
picture, and it is one address per printer.

## Reading a printer's files costs it time

The head read of a `.bgcode` is on by default: it reads each file's own prefix (42–256 KB, median 177 KB; ceiling 1 MiB) and closes at the G-code block — 661 of 667 files on the reference stick read whole, about 40 minutes for the pass.
The whole-file read of a `.gcode` is **off** until you turn it on: on the tree this was measured
against it is 571 files and about 10 GiB, roughly 23 hours of the printer's own time at 128 KB/s, so
it runs in the background under a daily budget and pauses while a print is running.

## What it never does

It reads the printer's storage and starts a print, and nothing else: no download, delete, rename,
move, upload or copy, no pause, stop, resume or tune, and no connection anywhere except the PrusaLink
address you type, on port 80.

## Upgrading

A reinstall of the same module keeps the per-printer grant, so a fix does not cost you the grant a
second time. A release that changes what the module checks — its `checks:` or its `egress:` — has to
be **re-added** rather than restarted, because an in-place upgrade keeps the declaration you approved.

## Settings

Seven, every one optional: `printer` (one device id, or empty for every printer you can see),
`prusalink_url`, `prusalink_user`, `prusalink_password`, `enrich_from_prusalink` (on),
`enrich_gcode_full_read` (off) and `enrich_gcode_daily_mb` (500).

## Licence

MIT.