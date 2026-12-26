#!/usr/bin/env python3
"""Print module.yaml's declared platforms, one GOOS_GOARCH pair per line.

The cross-build step of the release gate reads this list rather than a second copy
of it in the workflow: a platform added to the manifest is built, and a platform
the code no longer compiles for fails in a minute instead of at publish.

Standard library only, and no YAML dependency: the block this reads is four lines
of `  - pair` under `platforms:`, and a reader that understood more would be a
reader that could disagree with the SDK's own parser.
"""

import re
import sys

PAIR = re.compile(r"^[a-z0-9]+_[a-z0-9]+$")


def platforms(text):
    """Return the platforms list from one module.yaml as written."""
    found = []
    inside = False

    for number, line in enumerate(text.splitlines(), 1):
        stripped = line.split("#", 1)[0].rstrip()
        if not stripped:
            continue

        if not line.startswith((" ", "\t")):
            inside = stripped == "platforms:"
            continue

        if not inside:
            continue

        item = stripped.strip()
        if not item.startswith("- "):
            raise SystemExit(
                "module.yaml:%d: platforms: holds a line that is not a list entry: %r"
                % (number, line)
            )

        pair = item[2:].strip().strip('"').strip("'")
        if not PAIR.match(pair):
            raise SystemExit(
                "module.yaml:%d: %r is not a GOOS_GOARCH pair" % (number, pair)
            )

        found.append(pair)

    return found


def main(argv):
    if len(argv) != 2:
        raise SystemExit("usage: platforms.py <module.yaml>")

    with open(argv[1], encoding="utf-8") as handle:
        held = platforms(handle.read())

    if not held:
        raise SystemExit("%s declares no platforms" % argv[1])

    for pair in held:
        print(pair)

    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
