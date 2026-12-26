#!/usr/bin/env python3
"""Refuse an egress `why` over 200 characters or a `sends` over 300.

`manifest.Parse` enforces both ceilings itself, so a breach never reaches a gate:
the file does not parse and `module add` refuses it. This measures the same two
numbers from the file as written, so the release build says so in its own words
before a reviewer reads a sentence nobody can install.

Both are counted in characters, not bytes, because the SDK counts characters.

Standard library only, and no YAML dependency: an egress entry is a list of
`    key: value` lines, and the two sentences this reads are on one line each.
"""

import sys

WHY_CEILING = 200
SENDS_CEILING = 300


def fields(text):
    """Return every `why` and `sends` value in the file, with the line number."""
    held = []

    for number, line in enumerate(text.splitlines(), 1):
        stripped = line.strip()
        for key in ("why", "sends"):
            prefix = key + ":"
            if stripped.startswith(prefix):
                held.append((key, number, stripped[len(prefix):].strip().strip('"').strip("'")))

    return held


def main(argv):
    if len(argv) != 2:
        raise SystemExit("usage: manifest-ceilings.py <module.yaml>")

    with open(argv[1], encoding="utf-8") as handle:
        held = fields(handle.read())

    if not held:
        raise SystemExit("%s declares no egress entry, and this module dials one" % argv[1])

    failed = False

    for key, number, value in held:
        ceiling = WHY_CEILING if key == "why" else SENDS_CEILING
        length = len(value)
        verdict = "ok" if length <= ceiling else "OVER"

        print("%s:%d: %s %d characters, ceiling %d: %s" % (argv[1], number, key, length, ceiling, verdict))

        if length > ceiling:
            failed = True

    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
