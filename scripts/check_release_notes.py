#!/usr/bin/env python3
"""Fail when a release tag is not the version the documents and wails.json in the tagged commit name.

The desktop app reports the first entry of help/changelog.md as its version. 0.27.0 was tagged
without a new entry, so that app says 0.26.0. No ordinary test can see this, because a tag does
not exist when they run; the release workflow runs this before it builds anything.

wails.json gives the version that macOS and Windows show for the app's file. It holds numbers only,
because macOS accepts nothing else: a pre-release 1.2.3-rc.1 is written 1.2.3.
"""

import json
import re
import sys
from pathlib import Path

WAILS = Path(__file__).resolve().parent.parent / "apps" / "desktop" / "wails"
HELP = WAILS / "help"


def problems(tag: str, changelog: str, guide: str, wails: str) -> list[str]:
    if not re.fullmatch(r"v\d+\.\d+\.\d+(-[0-9A-Za-z.]+)?", tag):
        return [f"{tag!r} is not a release tag: write it as v1.2.3 or v1.2.3-rc.1"]
    version = tag[1:]
    found = []

    lines = changelog.splitlines()
    top = next((i for i, line in enumerate(lines) if line.startswith("## ")), None)
    if top is None:
        found.append("help/changelog.md has no release entry")
    elif not re.fullmatch(rf"## {re.escape(version)} — \d{{4}}-\d{{2}}-\d{{2}}\s*", lines[top]):
        found.append(f"the first entry of help/changelog.md is {lines[top]!r}; for {tag} write '## {version} — <date>' above it")
    else:
        rest = lines[top + 1:]
        end = next((i for i, line in enumerate(rest) if line.startswith("## ")), len(rest))
        if not any(line.startswith("- ") for line in rest[:end]):
            found.append(f"the entry for {version} in help/changelog.md lists no change")

    named = re.search(r"^\*\*Version:\*\* (\S+)\s*$", guide, re.MULTILINE)
    if named is None:
        found.append("help/user-guide.md has no '**Version:**' line")
    elif named.group(1) != version:
        found.append(f"help/user-guide.md says version {named.group(1)}; for {tag} it must say {version}")

    number = version.split("-")[0]
    built = json.loads(wails).get("info", {}).get("productVersion")
    if built != number:
        found.append(f"wails.json has info.productVersion {built!r}; for {tag} it must be {number!r}")
    return found


def main(argv: list[str]) -> int:
    if len(argv) != 1:
        print("usage: check_release_notes.py <tag>", file=sys.stderr)
        return 2
    found = problems(argv[0], (HELP / "changelog.md").read_text(encoding="utf-8"),
                     (HELP / "user-guide.md").read_text(encoding="utf-8"),
                     (WAILS / "wails.json").read_text(encoding="utf-8"))
    if not found:
        print(f"The release notes, the user guide and wails.json name {argv[0]}.")
        return 0
    for p in found:
        print(f"::error::{p}")
    print(f"Nothing was released. Fix the documents, commit, delete the tag ({argv[0]}) and tag the new commit.")
    return 1


if __name__ == "__main__":
    # the messages hold a dash that a Windows console may not be able to write
    sys.stdout.reconfigure(errors="replace")
    sys.exit(main(sys.argv[1:]))
