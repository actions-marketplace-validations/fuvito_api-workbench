#!/usr/bin/env python3
"""Runs the tests that the files you changed can affect, for a fast loop while developing.

    python scripts/test_changed.py            what changed since origin/main (committed, edited, new)
    python scripts/test_changed.py --list     only print the plan
    python scripts/test_changed.py --base HEAD~3
    python scripts/test_changed.py --all      everything: the gate before a push or a tag

This is the fast loop, not the gate. CI on main and every release run everything. A selection can be
wrong (a type check that skips test files once passed everything), so a path this script does not
know is reported, never ignored, and --all is always right.

Go's own test cache keeps this honest for Go: a package whose code and imports did not change is not
run again. So the Go step is "all modules, cached", not a guess about which package matters.
"""
from __future__ import annotations

import argparse
import shutil
import subprocess
import sys
from dataclasses import dataclass, field
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent


@dataclass
class Step:
    name: str
    cwd: str  # relative to the repository root
    cmd: list[str]
    why: str = ""


@dataclass
class Plan:
    steps: list[Step] = field(default_factory=list)
    unmapped: list[str] = field(default_factory=list)
    skipped: list[str] = field(default_factory=list)

    def add(self, step: Step) -> None:
        if all(s.name != step.name for s in self.steps):
            self.steps.append(step)


GO_FILES = ("go.work", "go.work.sum")
# -count=1: many tests read documents outside their module, which Go's test cache does not watch; a cached
# "ok" once let a failing catalog test reach main
GO_TEST = ("go", "test", "-count=1")
# the core packages with tests that read documents
DOC_PACKAGES = ("./doccheck", "./checks", "./conformance", "./domain", "./openapi", "./reporting")
DOC_PREFIXES = ("docs/", "apps/desktop/wails/help/", ".github/", "scripts/", "packaging/", "clrsig-action/", "examples/")
DOC_FILES = ("action.yml", "README.md", "README-DEVELOPER.md", "CLAUDE.md", "LICENSE")
FRONTEND = "apps/desktop/frontend/"
E2E = "apps/desktop/e2e/"
# imported by the frontend and by the Go HTML reports
SHARED_DATA = ("packages/core/httpmethod/colors.json",)
PACKAGING = ("packaging/", "scripts/package-linux.sh", "scripts/test-package-linux.sh")
# changes that touch nothing a test reads
IGNORED_PREFIXES = ("docs/images/", "apps/desktop/frontend/public/", "apps/desktop/e2e/test-results/", "apps/desktop/e2e/playwright-report/")


def _is_go(path: str) -> bool:
    return path.endswith((".go", "go.mod", "go.sum")) or path in GO_FILES or path in SHARED_DATA


def plan_for(paths: list[str], base: str = "origin/main", run_all: bool = False, have: dict[str, bool] | None = None) -> Plan:
    """The steps the paths call for. `have` says which tools exist (for tests); by default, which are on PATH."""
    if have is None:
        have = {tool: shutil.which(tool) is not None for tool in ("go", "npx", "dpkg-deb", "desktop-file-validate")}
        have["python"] = True  # this script is running in it; some systems only have python3
    plan = Plan()
    paths = [p.replace("\\", "/") for p in paths if p]

    def go_steps() -> None:
        plan.add(Step("Go: formatting", ".", ["gofmt", "-l", "."], "a file is not formatted"))
        plan.add(Step("Go: core (tests)", "packages/core", [*GO_TEST, "./..."], "Go code changed"))
        plan.add(Step("Go: CLI", "apps/cli", [*GO_TEST, "./..."], "Go code changed"))
        plan.add(Step("Go: desktop service", "apps/desktop/wails", [*GO_TEST, "./..."], "Go code changed"))

    def doc_steps() -> None:
        why = "a document, workflow or script changed"
        plan.add(Step("Document tests", "packages/core", [*GO_TEST, *DOC_PACKAGES], why))
        plan.add(Step("Document tests: CLI", "apps/cli", [*GO_TEST, "./..."], why))
        plan.add(Step("Document tests: desktop service", "apps/desktop/wails", [*GO_TEST, "./..."], why))

    def frontend_steps() -> None:
        plan.add(Step("Frontend: type check", FRONTEND.rstrip("/"), ["npx", "tsc", "-b"], "frontend code changed"))
        plan.add(Step("Frontend: unit tests (changed files)", FRONTEND.rstrip("/"), ["npx", "vitest", "run", "--changed", base], "frontend code changed"))

    def e2e_steps() -> None:
        plan.add(Step("Browser tests (not screenshots)", E2E.rstrip("/"), ["npx", "playwright", "test", "--project=frontend", "--grep-invert", "smoke|@screenshot"], "the frontend or its browser tests changed"))

    def script_steps(bindings: bool, unit: bool) -> None:
        if bindings:
            plan.add(Step("Bindings check", ".", [sys.executable, "scripts/check_bindings.py"], "a Go type or a TypeScript type of the bridge changed"))
        if unit:
            plan.add(Step("Script tests", ".", [sys.executable, "-m", "unittest", "discover", "-s", "scripts"], "a script changed"))

    def packaging_step() -> None:
        if have.get("dpkg-deb") and have.get("desktop-file-validate"):
            plan.add(Step("Linux packages", ".", ["sh", "scripts/test-package-linux.sh"], "packaging changed"))
        else:
            plan.skipped.append("Linux packages: needs dpkg-deb and desktop-file-validate (Linux or a Ubuntu container); CI runs it")

    if run_all:
        go_steps()
        doc_steps()
        frontend_steps()
        plan.steps[-1].cmd = ["npx", "vitest", "run"]  # everything, not only what changed
        plan.steps[-1].name = "Frontend: unit tests"
        e2e_steps()
        script_steps(True, True)
        packaging_step()
        return plan

    for path in paths:
        if path.startswith(IGNORED_PREFIXES):
            continue
        known = False
        if _is_go(path):
            go_steps()
            known = True
        if path.startswith(FRONTEND) or path.startswith(E2E) or path in SHARED_DATA:
            if path.startswith(FRONTEND) or path in SHARED_DATA:
                frontend_steps()
            e2e_steps()
            known = True
        if path.startswith(DOC_PREFIXES) or path in DOC_FILES or path.endswith(".md"):
            doc_steps()
            known = True
        if path.startswith("scripts/") and path.endswith(".py"):
            script_steps(False, True)
            known = True
        if path.startswith(("apps/desktop/wails/", "apps/desktop/frontend/src/lib/bridge")) and path.endswith((".go", ".ts")):
            script_steps(True, False)
            known = True
        if path.startswith(PACKAGING):
            packaging_step()
            known = True
        if path in (".gitattributes", ".gitignore", "pnpm-workspace.yaml", "package.json") or path.startswith(("apps/desktop/e2e/test-results/",)):
            known = True  # nothing a test reads
        if not known:
            plan.unmapped.append(path)

    # the Go step already runs the document tests (they are part of core)
    if any(s.name.startswith("Go: core") for s in plan.steps):
        plan.steps = [s for s in plan.steps if not s.name.startswith("Document tests")]
    return plan


def resolve_command(cmd: list[str], cwd: Path) -> list[str]:
    """The command as it is started. On Windows `npx` is a .cmd file, which the shell reads: the `|` of
    `smoke|@screenshot` becomes a pipe. Playwright is therefore started through node and its own entry
    file, with the arguments exactly as written; anything else goes through npx when it is there."""
    if cmd[:2] == ["npx", "playwright"]:
        entry = cwd / "node_modules" / "@playwright" / "test" / "cli.js"
        node = shutil.which("node")
        if node and entry.is_file():
            return [node, str(entry), *cmd[2:]]
    if cmd[0] == "npx" and shutil.which("npx"):
        return [shutil.which("npx"), *cmd[1:]]
    return list(cmd)


def changed_files(base: str) -> list[str]:
    def git(*args: str) -> list[str]:
        out = subprocess.run(["git", *args], cwd=ROOT, capture_output=True, text=True, check=True).stdout
        return [line for line in out.splitlines() if line]

    try:
        files = git("diff", "--name-only", base)
    except subprocess.CalledProcessError:
        sys.exit(f"cannot compare with {base}: no such revision (try --base HEAD~1 or --all)")
    return sorted(set(files + git("ls-files", "--others", "--exclude-standard")))


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--base", default="origin/main", help="what to compare with (default origin/main)")
    parser.add_argument("--all", action="store_true", help="run everything: the gate before a push or a tag")
    parser.add_argument("--list", action="store_true", help="print the plan and run nothing")
    args = parser.parse_args(argv)

    files = [] if args.all else changed_files(args.base)
    plan = plan_for(files, base=args.base, run_all=args.all)
    print(f"{'everything' if args.all else str(len(files)) + ' changed file(s) since ' + args.base}:")
    for step in plan.steps:
        print(f"  run   {step.name}" + (f"  ({step.why})" if step.why else ""))
    for note in plan.skipped:
        print(f"  skip  {note}")
    if plan.unmapped:
        print("  not mapped to any test (run with --all if one of these could matter):")
        for p in plan.unmapped:
            print(f"        {p}")
    if not plan.steps:
        print("  nothing to run.")
    if args.list:
        return 0

    for step in plan.steps:
        cmd = resolve_command(step.cmd, ROOT / step.cwd)
        print(f"\n== {step.name}: {' '.join(step.cmd)}  [{step.cwd}]", flush=True)
        if step.cmd[0] == "gofmt":
            result = subprocess.run(cmd, cwd=ROOT / step.cwd, capture_output=True, text=True)
            if result.stdout.strip():
                print("not formatted:\n" + result.stdout)
                return 1
            continue
        if subprocess.run(cmd, cwd=ROOT / step.cwd).returncode != 0:
            print(f"\nFAILED: {step.name}")
            return 1
    print("\nAll the planned steps passed. This is the fast loop; run with --all before a push or a tag.")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
