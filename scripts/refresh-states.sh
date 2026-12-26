#!/bin/sh
# Capture the device-state vocabulary this build holds, from a live Connect server.
#
#   sh scripts/refresh-states.sh [base-url] [connector]
#
#   base-url    where the core answers; default http://127.0.0.1:8080
#   connector   the connector type's short name, as the device record's driver
#               spells it; default xbuddy
#
# What it does, and why it is a script rather than a call in the module:
#
#   GET /api/v1/vocabularies/device-states publishes, per connector type, every
#   state a printer reports and the verbs each state accepts. That table is the
#   guard: it is what decides whether a print can be started from the printer's
#   current state. A module cannot ask for it at run time — the route is a
#   person's HTTP surface and a module has no address for it and no principal to
#   ask with — so the module carries a capture, and this script re-takes it.
#
# It is a read. It writes nothing on the server, sends no verb to any printer, and
# needs no credential: the route answers without one.
#
# Afterwards:
#   1. read the line this prints for core.command.start_print and check it against
#      what the firmware actually does
#   2. commit internal/guard/device-states.json with the date it now carries, and
#      record the command, the date and the printer's model and firmware in
#      docs/audit.md (the design's R-3, closed before the build)
#   3. run the gates: go build, go vet, the four cross-builds, go test -count=1
set -eu

BASE=${1:-http://127.0.0.1:8080}
CONNECTOR=${2:-xbuddy}

HERE=$(cd "$(dirname "$0")/.." && pwd)
TARGET=$HERE/internal/guard/device-states.json
RAW=$(mktemp)
trap 'rm -f "$RAW"' EXIT

echo "reading $BASE/api/v1/vocabularies/device-states"

if ! curl -fsS "$BASE/api/v1/vocabularies/device-states" > "$RAW"; then
	echo "FAIL  the server did not answer. Is the core running, and is the address right?" >&2
	exit 1
fi

mkdir -p "$(dirname "$TARGET")"

python3 - "$RAW" "$CONNECTOR" "$TARGET" "$BASE" <<'PY'
import datetime
import json
import sys

raw, connector, target, base = sys.argv[1:5]

document = json.load(open(raw))
items = document.get("items") or []

wanted = [item for item in items if connector in (item.get("connectors") or [])]
if not wanted:
    names = sorted({name for item in items for name in (item.get("connectors") or [])})
    sys.exit(f"FAIL  no entry names the connector {connector!r}; this build serves {names or 'none'}")

item = wanted[0]

capture = {
    "vocabulary": "device-states",
    "captured_at": datetime.date.today().isoformat(),
    "source": f"GET {base}/api/v1/vocabularies/device-states",
    "connector": connector,
    "guarded": bool(item.get("guarded")),
    "states": [
        {key: state[key] for key in ("state", "display_name", "accepts") if key in state}
        for state in item.get("states") or []
    ],
    "transitions": item.get("transitions") or [],
}

if not capture["states"]:
    sys.exit("FAIL  that entry declares no state")

with open(target, "w") as handle:
    json.dump(capture, handle, indent=2)
    handle.write("\n")

print(f"wrote {target}: {len(capture['states'])} states, {len(capture['transitions'])} transitions, guarded={capture['guarded']}")
print()
print("the one verb this module sends, and the states that accept it:")

verb = "core.command.start_print"
states = [state["state"] for state in capture["states"] if verb in (state.get("accepts") or [])]
print(f"  start_print  {', '.join(states) or 'none'}")
PY

cat <<'NEXT'

next:
  1. check the line above against what the firmware actually does
  2. commit internal/guard/device-states.json with the date it now carries
  3. the gates: go build ./..., go vet ./..., the four cross-builds, go test -count=1
NEXT
