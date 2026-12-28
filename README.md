# Printer file explorer 0.1.0

Searches the files on your printers' USB sticks, showing name, material, print history and slicer
settings, and starts a print — which needs an operator grant an administrator writes on that printer.

## What it is

A search-first page over the files your printers hold. Type part of a name, narrow by material or by
when it was last printed, read the settings a file was sliced with, and start a print from a row or
from the file's own page. It only reads what is on the printer's storage and starts a print; it never
offers download, delete, rename, move, upload or copy.

It indexes **every printer you can see that is switched on**, one folder at a time, one request a
second, and joins the server's print history to the files by the printer's own short names.

The index is built in **two tiers**. The **light** index — the folder walk, the print history and what
each file's name encodes — publishes as soon as a pass completes, and every count, filter and page is
answered from it. The **deep** tier then reads the metadata from *inside* files: the start of each
`.bgcode` by default, the end of a `.gcode` only when that slot's whole-file read is switched on. The
landing page states both in one line: which generation is live, whether the light index is complete,
and how many deep reads have happened with how many are queued.

A full rebuild is a **generation**: the new tree is built beside the live one and swapped in by a single
pointer write, so a nightly sweep never answers a page from a half-built index. The count line says
`rebuilding` while a generation is being built and keeps serving the live one throughout.

## Before you start: the grant, once per printer

Reading a printer's folders takes the **operate** class, and an install records it and **withholds**
it: the install grants the module the viewer role on the organisation and no role above it. So the
first install needs one command per printer, written by a signed-in administrator.

**Without it the page lists nothing and says why**, with the request below already filled in with that
printer's device id and this instance's name — you can copy it from the page. The commands, if you
prefer to write them yourself:

```sh
CONNECT=http://localhost:8080
DEVICE=<the printer's device id, from Devices in the Connect app>
INSTANCE=<this instance's name, e.g. printer-explorer>

# 1. write the grant
curl -s -X POST "$CONNECT/api/v1/grants/device/$DEVICE" \
  -H 'content-type: application/json' \
  -d "{\"relation\":\"operator\",\"subject\":\"sink:$INSTANCE\"}"

# 2. read it back — the only proof short of a folder read
curl -s "$CONNECT/api/v1/grants/subject/sink:$INSTANCE/direct"
```

A reinstall of the same module keeps a direct device grant; only removing the module withdraws it, so
a fix does not cost you the grant twice. **A release that changes `checks:` or `egress:` has to be
re-added rather than restarted**, because an in-place upgrade keeps the declaration you approved.

## Settings — nineteen, every one optional

Five of the settings groups are the five PrusaLink slots. The first keeps the keys an existing install
already carries, so a saved address and credential survive the upgrade; the rest are numbered.

| Key | What it does |
| --- | --- |
| `printer` | The one printer to index, by device id, or empty for every printer you can see. |
| `prusalink_url` | That printer's PrusaLink address: plain http, port 80, `http://10.0.0.114`. A pasted `http://10.0.0.114/usb/` is trimmed to the host; https, another port, a username inside the URL, a query and a fragment are each refused by name and only that slot stops. |
| `prusalink_user`, `prusalink_password` | Its Digest credentials. The password is never stored, logged or shown: the Bridges screen says `password set` or `no password` and nothing more. |
| `prusalink2_url` … `prusalink5_url` | Slots 2 to 5, the same rule each: one address, one printer. |
| `prusalink2_user`, `prusalink2_password` … `prusalink5_user`, `prusalink5_password` | Their credentials. |
| `enrich_from_prusalink` | `true` by default: read the start of each `.bgcode` for its settings (each file's own prefix, 42–256 KB, median 177 KB, read once; ceiling 1 MiB — 661 of 667 files read whole on the reference stick in about 40 minutes). |
| `enrich_gcode_full_read` | `false` by default: download each `.gcode` once to read the settings at its end. |
| `enrich_gcode_daily_mb` | The full read's budget per printer per day, 1 to 10240, clamped and logged. |

Nineteen options in all: `printer`, three keys for each of the five slots, and the three enrichment
values. The manifest declares **five** egress entries, one per slot's `_url` option, so an install is
approving five addresses rather than one declaration stretched over five dial sites.

**An address binds to the printer that reports it.** The module matches each slot's host against the
address Connect reports for each printer and binds the two; a host no visible printer reports reads
`no printer reports this address` and binds the moment one does; a host two slots name refuses the
later slot and the earlier one keeps it.

PrusaLink is optional and one address serves one printer: with it set you get the settings inside
files and the preview picture; without it you get names, dates and print history, and the page says so
on each file rather than pretending.

## The Bridges screen — five slots, four choices each

`#/bridges`, reachable from the `Bridges` link on the landing page, shows the five addresses the
module holds: the sanitised host, the username, whether a password is set, which printer each address
is bound to, and four working choices per address — **enabled**, **head read**, **whole-file gcode
read** and the **daily megabyte budget**. They are saved in the module's own store and apply at once,
with no settings save and no restart.

An address, a username and a password are **not** changed from that screen: a module cannot write its
own settings, so those three live in the extension's settings form, and the screen says so beside every
empty slot. An empty slot shows the address of a visible printer no slot holds yet, with a copy button
— a hint to paste into the settings, never a write.

**The full read is off by default for a reason.** On the measured tree it is 571 `.gcode` files,
10.04 GiB, about 23.4 hours of the printer's own time at ~128 KB/s, so it runs in the background under
the daily budget and pauses while a print runs. Turn it on if you want the configuration of files that
are not `.bgcode`; leave it off if you want the printer free.

## Installing a release you built

The release layout is `module.yaml` at the root, one binary per platform named
`<name>_<goos>_<goarch>` (`.exe` on Windows), the `ui/` bundle beside it, and a `checksums.txt`
listing every file.

```sh
# 1. build the release from the tree as it will be tagged (see "Building it locally")
# 2. copy it where the core can read it, as the core's own user
docker cp dist/. prusa_connect:/tmp/release
docker exec -u 10001 prusa_connect sh -c \
  'cp -R /tmp/release /config/config.d/release-$(git rev-parse --short HEAD)'
docker exec -u 10001 prusa_connect sh -c 'cd /config/config.d/release-* && sha256sum -c checksums.txt'

# 3. install it by its repository identity, with -approve
docker exec prusa_connect /prusa_connect module add -approve \
  -from /config/config.d/release-<sha> \
  github.com/nothingmn/prusa-connect-printer-explorer@0.1.0

# 4. the CLI writes the record; the running core has to read it again
docker restart prusa_connect

# 5. prove it: healthy, ready, serving
docker ps --format '{{.Names}} {{.Status}}' | grep prusa_connect
curl -s http://127.0.0.1:8080/api/v1/readiness
curl -s http://127.0.0.1:8080/api/v1/modules/com.github.aux.nothingmn.prusa-connect-printer-explorer/status
```

`module add` prints every setting, the connection it declares, and the line that matters:

```
granted     org:local#viewer@sink:prusa-connect-printer-explorer for observe. …
not granted operate. It needs the operator role on the organization, and a module holds the viewer
            role there and no role above it. It may still ask whether a person may operate
memory      64 MiB, set by the author (memory_mib)
enabled     yes
```

## What it costs

| What | How much | Where it is stated |
| --- | --- | --- |
| First index of the reference tree | 341 folders, 1,248 files, ~9 min at one request a second | the index line and `/status` |
| `device.files` per folder | median 0.38 s, worst 1.35 s; 19.5 % answered from the server's cache at ~6 ms | this table |
| A nightly rebuild | a second generation built beside the live one, served from the live one until the swap; two generations on disk, everything older pruned | the count line's `rebuilding`, `/status` |
| Head read (`.bgcode`) | 667 versions: **661 read whole** at the 1 MiB ceiling (388 config keys each, median 379); 6 refused by name through PrusaLink (names carrying `+` or parentheses answer "the printer has no such path"). The 256 KiB pass read 445 whole and cost 233 MiB / ~40 min; the 1 MiB re-read of the 216 it cut cost 219 requests / 69 MB | `enrich_from_prusalink`'s summary, the tier line |
| Full read (`.gcode`) | 571 files, 10.04 GiB, ~23.4 h of printer time, ~22 days at 500 MB/day | `enrich_gcode_full_read`'s summary, the Bridges screen |
| The largest file | 690.8 MiB: ~90 min of the one temporary slot, 1.4 days of budget | the file's own page |
| A bridge's daily budget | 1 to 10240 MiB per slot per day, clamped on save, shared by the whole-file read | the Bridges screen |
| Memory | 64 MiB declared; **26.5 MiB resident measured** (27,116 kB, 2026-12-28) at one printer and 1,248 files | NFR-1, §6.4 |
| Disk | under 1 MB of index per printer per generation; one raw document of 200–400 keys per read version | NFR-13 |
| Temporary space | one file at a time, deleted immediately, refused unless 2× its size is free | NFR-14 |

## What it stores, and where

In the one writable directory the module's `needs.data` grant names:

- `printers/<device id>/current.json` — the pointer that names the live generation, written atomically;
  the swap is that one write and nothing else moves;
- `printers/<device id>/staging.json` — present only while a rebuild is being built;
- `printers/<device id>/gen/<n>/index.json` — that generation's files, folders, walk state and deduped
  print history, one document per printer, each with its own schema version;
- `printers/<device id>/gen/<n>/doc.json` — the scheduler's own record: its walk state and the next
  daily sweep, kept apart so publishing a folder rewrites the index and not this;
- `printers/<device id>/gen/<n>/meta/<version key>.json` — one raw metadata document per file version
  that has been read, loaded on demand and never resident;
- `printers/<device id>/enrich.json` — the deep-read queue, the day's spend and the versions already
  read, **per printer and not per generation**, so a version read once is never read again;
- `bridges.json` — the four per-bridge choices an operator changed from the Bridges screen, and nothing
  else: an address and a credential are settings, not stored data;
- `cursor.json` — where the host's event stream resumes from, so a restart resumes rather than
  replaying a day of frames;
- `enabled.json`, `materials.json`, `printer-models.json` — which printers you switched on, and the two
  name lists the reader matches against.

The two name lists are **data**: a material or a model the module has never seen is read as soon as it
is in the list, with no release. Nothing else is kept: a downloaded file is deleted the moment its
metadata has been extracted, and a copy left behind by an interruption is removed at the next start.

## When the printer misbehaves

- **A folder's own read echo is not a change.** The host announces a folder as changed when a read of it
  lands, including the cache-answered reads this module makes; an announcement inside five seconds of the
  module's own read of that folder is dropped, so the module never re-reads the tree on an echo.
- **A storage that is not mounted is probed, not assumed gone.** While `storage` is not `mounted` the
  scheduler reads the storage root again instead of handing out folders the mount gate would refuse, and
  per-printer backoff bounds the retries; announcements queue nothing until the mount is back.
- **A printer waiting on its own dialog is left alone.** While the printer shows a dialog (for example
  `Steel sheet not detected`) the host refuses folder listings; the module keeps serving the index
  unchanged, retries at most every five minutes, and never answers a dialog — this firmware refuses
  `core.command.dialog_action` remotely for it.

## What it never does

- No download, delete, rename, move, upload or copy — no button, no route, no keyboard shortcut.
- No pause, stop, resume, tune, send-g-code or dialog answer. One print start is the only command.
- No connection anywhere except the five PrusaLink addresses you type, on port 80, and only to a slot
  that is switched on.
- No write to its own settings: an address, a username and a password are yours to type in the settings
  form, which is why the Bridges screen offers the four working choices and the password only as
  `password set`.
- No telemetry, no update check, no marketplace call at runtime.
- No stored image bytes: the preview is relayed from the printer for the in-flight response and
  nothing of it is kept.

## The page

The browser bundle lives in `ui/` — the two-pane Explorer and the file details page, Svelte 5 and
`@prusa/connect-ui` — and is **committed built**, so what the host serves is what the source compiles
to: `ui/dist/ui/index.js` and `ui/dist/ui/locales/en.json`. There are three hash routes, `#/` for the
Explorer, `#/details?printer=<id>&path=<path>` for one file and `#/bridges` for the Bridges screen.

To check the host is serving it, ask for the entry the manifest names:

```sh
curl -s -o /tmp/ui.js -w '%{http_code} %{size_download}\n' \
  http://127.0.0.1:8080/api/v1/modules/com.github.aux.nothingmn.prusa-connect-printer-explorer/ui/ui/index.js
sha256sum /tmp/ui.js ui/dist/ui/index.js      # the two hashes are equal
```

## Building it locally, with no Go toolchain and no Node

Neither is installed on the machine this module is written on. Every command runs in a container:

```sh
# the sdk is unpublished, so a build takes it from a checkout of Prusa Connect, at .core/sdk
ln -sfn ../core .core

docker run --rm --user $(id -u):$(id -g) \
  -e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOPATH=/tmp/gopath -e CGO_ENABLED=0 \
  -v "$PWD:/work" -v "$PWD/../core:/core:ro" -w /work \
  golang:1.26.11 go build ./...
```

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

The cross-build comes before the tests on purpose: `module.yaml` declares `windows_amd64`, and the
free-space question behind the deep read has one implementation per platform, so a Windows-only
compile error is a red minute rather than a red release. The bundle is built in `node:22-bookworm` with
`pnpm install --frozen-lockfile && pnpm run build`, twice, and the two trees are compared with `diff -r`.

## Docs

`docs/`: `product-requirements.md` (what it must do), `ui-specification.md` (the three screens),
`data-model.md` (every field and where it comes from), `decisions.md` (every ruling behind them),
`technical-design.md` (the repository, the packages, the routes, the readers, the tests and the gates),
`acceptance-0.1.0.md` (the acceptance run, with the command and output beside each criterion) and
`audit.md` (the verdict table: one row per route, the R1–R18 mapping, and the two risks closed by a
live measurement).

## Licence

MIT. See `LICENSE`.
