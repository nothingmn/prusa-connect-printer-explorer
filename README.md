# prusa-connect-printer-explorer

A Prusa Connect module that indexes the files on your printers' own USB sticks and serves a
search-first page over them. Type part of a name, narrow by material or by when it was last
printed, read the settings a file was sliced with, and start a print from a row — with the
printers you can see listed beside it and the one you pick shown live.

It only reads what is on the printer's storage and starts a print, and never offers download,
delete, rename, move, upload or copy.

## What it does

The printer's screen lists one folder at a time, in whatever order the filesystem returns, with
8.3-truncated names and no way to search. This module builds one index per enabled printer —
every folder, every file, with the slicer's own convention read out of the name: material,
nozzle, layer height, printer model and estimated duration — joins the server's print history to
it, and serves a search-first grid over the whole fleet you can see.

It is a finder, not a file manager. Its only write is one print-start command, behind a
confirmation.

**This tree is not a release yet.** The manifest, the routes, the scheduler that walks the
printers, the enrichment worker and the store are here; the page under `ui/` is the one piece
still missing, and the module installs, starts and serves every route without it. The changelog
says the same thing in the same words.

## Install

The module installs like any other: build the release directory, then hand it to `module add`.

```sh
# 1. build
go build ./...
mkdir -p dist
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o dist/prusa-connect-printer-explorer .
cp module.yaml dist/

# 2. install, and read the line that says operate was withheld
/prusa_connect module add -from ./dist
```

## The grant step, once per printer

Reading a printer's folders takes the **operate** class, and an install records `operate` and
**withholds** it: `module add -approve` grants the viewer role on the organisation and no role
above it. So this step is not optional, and it is one command per printer:

```sh
# 1. install, and read the line that says operate was withheld
/prusa_connect module add -from ./dist

# 2. find the printer's device id (Devices, in the Connect app), then write the grant as a
#    signed-in administrator, once per printer, substituting the instance and the id
CONNECT=http://localhost:8080
DEVICE=<the printer's device id>
INSTANCE=<this instance's name>
curl -s -X POST "$CONNECT/api/v1/grants/device/$DEVICE" \
  -H 'content-type: application/json' \
  -d "{\"relation\":\"operator\",\"subject\":\"sink:$INSTANCE\"}"

# 3. read it back — the only proof short of a folder read
curl -s "$CONNECT/api/v1/grants/subject/sink:$INSTANCE/direct"
```

A reinstall of the same module keeps a direct device grant; only removing the module withdraws
it, so a fix does not cost you the grant twice.

## The first run without the grant

The module installs, serves, and lists nothing. The printer's row says *needs the operator
grant*, the grid says so, and the page prints the request above with the device id and the
instance's subject already substituted. Nothing crashes, nothing exits, and no screen blames the
printer.

## What it costs

| What | How much | Where it is stated |
| --- | --- | --- |
| First index of the reference tree | 476 listing requests, ~15 min at 1 s spacing, 0.44 MB of JSON | the index line and `/status` |
| `device.files` per folder | median 0.38 s, worst 1.35 s; 19.5 % answered from the server's cache at ~6 ms | this table |
| Head read (`.bgcode`) | 666 files, 43.6 MB, ~4 min, ~0.35 s a file | `enrich_from_prusalink`'s summary |
| Full read (`.gcode`) | 571 files, 10.04 GiB, ~23.4 h of printer time, ~22 days at 500 MB/day | `enrich_gcode_full_read`'s summary |
| The largest file | 690.8 MiB: ~90 min of the one temporary slot, 1.4 days of budget | the file's own page |
| Memory | 64 MiB declared, 48 MiB measured ceiling for the sum of every enabled printer | NFR-1 |
| Disk | under 1 MB of index per printer; one raw document of 200–400 keys per read version | NFR-13 |
| Temporary space | one file at a time, deleted immediately, refused unless 2× its size is free | NFR-14 |

The two PrusaLink switches are the two figures an order of magnitude apart: the head read is on
whenever the address and credentials are set and costs about four minutes once per file version;
the whole-file `.gcode` read is **off** and costs about 23 hours of the printer's time, so it
runs in the background at `enrich_gcode_daily_mb` (500 MB a day by default) per printer and
pauses while a print runs.

## Settings

Seven, every one optional:

| Key | What it does |
| --- | --- |
| `printer` | The one printer to index, by device id, or empty for every printer you can see. |
| `prusalink_url` | The PrusaLink address of one printer: plain http, port 80, `http://10.0.0.114`. |
| `prusalink_user`, `prusalink_password` | That printer's Digest credentials. The password is never stored, logged or shown. |
| `enrich_from_prusalink` | `true` by default: read the start of each `.bgcode` file for its settings. |
| `enrich_gcode_full_read` | `false` by default: download each `.gcode` file once to read the settings at its end. |
| `enrich_gcode_daily_mb` | The full read's budget per printer per day, 1 to 10240, clamped and logged. |

One address serves one printer: the option is single while the module indexes a fleet, so every
other printer's pages say the settings inside a file have not been read rather than pretending.

## What it stores, and where

In the one writable directory the module's `needs.data` grant names:

- `printers/<device id>/index.json` — that printer's files, folders, walk state and deduped
  print history, one document per printer, each with its own schema version;
- `printers/<device id>/enrich.json` — the deep-read queue, the day's spend and the versions
  already read, written by the enrichment worker alone;
- `printers/<device id>/doc.json` — the scheduler's own record: its walk state and the next
  daily sweep, kept apart so publishing a folder rewrites the index and not this;
- `cursor.json` — where the host's event stream resumes from, so a restart resumes rather than
  replaying a day of frames;
- `printers/<device id>/meta/<version key>.json` — one raw metadata document per file version
  that has been read, loaded on demand and never resident;
- `enabled.json`, `materials.json`, `printer-models.json` — which printers you switched on, and
  the two name lists the reader matches against.

The two name lists are **data**: a material or a model the module has never seen is read as soon
as it is in the list, with no release.

Nothing else is kept. A downloaded file is deleted the moment its metadata has been extracted,
and a copy left behind by an interruption is removed at the next start.

## What it never does

- No download, delete, rename, move, upload or copy — no button, no route, no keyboard shortcut.
- No pause, stop, resume, tune or send-g-code. One print start is the only command.
- No connection anywhere except the one PrusaLink address you type, on port 80.
- No telemetry, no update check, no marketplace call at runtime.
- No stored image bytes: the preview is relayed from the printer for the in-flight response and
  nothing of it is kept.

## The page

The browser bundle under `ui/` — the two-pane Explorer and the file details page, Svelte 5 and
`@prusa/connect-ui` — is **pending wave B** and is not in this tree. The module installs, starts
and serves every route without it, which is why this is a missing page rather than a missing
module; the manifest's `ui:` block declares what the bundle will provide.

## Building it locally, with no Go toolchain and no Node

Neither is installed on the machine this module is written on. Every command runs in a container:

```sh
# the sdk is unpublished, so a build takes it from a checkout of Prusa Connect, at .core/sdk
ln -sfn ../core .core

docker run --rm --user $(id -u):$(id -g) \
  -e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOPATH=/tmp/gopath -e CGO_ENABLED=0 \
  -v "$PWD:/work" -v "$PWD/../core:/core:ro" -w /work \
  golang:1.26-bookworm go build ./...
```

`.core` is git-ignored: it is someone else's tree, and the marketplace builder makes its own
checkout there.

The gates, in the order they are read:

```sh
gofmt -l .                                  # read the list: it exits 0 while listing files
go build ./...
go vet ./...
for p in $(python3 scripts/platforms.py module.yaml); do
  GOOS=${p%_*} GOARCH=${p#*_} CGO_ENABLED=0 go build ./... || exit 1
done
go test ./... -count=1
CGO_ENABLED=1 go test ./... -race -count=1
python3 scripts/manifest-ceilings.py module.yaml
```

The cross-build comes before the tests on purpose: `module.yaml` declares `windows_amd64`, and
the free-space question behind the deep read has one implementation per platform, so a
Windows-only compile error is a red minute rather than a red release.

## Docs

The locked product documents and the technical design are in `docs/`: `product-requirements.md`
(what it must do), `ui-specification.md` (the two screens), `data-model.md` (every field and
where it comes from), `decisions.md` (every ruling behind them), and `technical-design.md` (the
repository, the packages, the routes, the readers, the tests and the gates).

## Licence

MIT. See `LICENSE`.
