import tempfile
import unittest
from pathlib import Path

import test_changed as tc

HAVE = {"go": True, "npx": True, "python": True, "dpkg-deb": True, "desktop-file-validate": True}
NO_DEB = {**HAVE, "dpkg-deb": False}


def names(paths, **kw):
    plan = tc.plan_for(paths, have=kw.pop("have", HAVE), **kw)
    return [s.name for s in plan.steps], plan


DOC_STEPS = ["Document tests", "Document tests: CLI", "Document tests: desktop service"]


class PlanTests(unittest.TestCase):
    def test_no_go_test_may_answer_from_the_cache(self):
        # tests read documents outside their module, which the cache does not watch
        for paths, run_all in ((["docs/guides/cli/mcp.md"], False), (["apps/cli/run.go"], False), ([], True)):
            _, plan = names(paths, run_all=run_all)
            go = [s.cmd for s in plan.steps if s.cmd[:2] == ["go", "test"]]
            self.assertTrue(go)
            for cmd in go:
                self.assertIn("-count=1", cmd)

    def test_a_change_of_the_check_catalog_runs_the_test_that_compares_it(self):
        _, plan = names(["apps/desktop/wails/help/what-we-check.md"])
        self.assertTrue(any("./checks" in s.cmd for s in plan.steps))

    def test_a_document_runs_only_the_document_tests(self):
        got, plan = names(["docs/process/engineering-changelog.md"])
        self.assertEqual(got, DOC_STEPS)
        self.assertEqual(plan.unmapped, [])

    def test_go_code_runs_every_go_module_but_neither_frontend_nor_browser(self):
        got, _ = names(["apps/cli/run.go"])
        self.assertEqual(got, ["Go: formatting", "Go: core (tests)", "Go: CLI", "Go: desktop service"])
        self.assertNotIn("Document tests", got, "the core tests already contain them")
        self.assertFalse(any(n.startswith(("Frontend", "Browser")) for n in got))

    def test_a_go_type_of_the_service_also_runs_the_bindings_check(self):
        got, _ = names(["apps/desktop/wails/settings_service.go"])
        self.assertIn("Bindings check", got)

    def test_frontend_code_runs_type_check_unit_tests_and_browser_tests_but_no_go(self):
        got, _ = names(["apps/desktop/frontend/src/components/ActivityRail.tsx"])
        self.assertEqual(got, ["Frontend: type check", "Frontend: unit tests (changed files)", "Browser tests (not screenshots)"])

    def test_a_browser_test_alone_runs_only_the_browser_tests(self):
        got, _ = names(["apps/desktop/e2e/tests/frontend/app-shell.spec.ts"])
        self.assertEqual(got, ["Browser tests (not screenshots)"])

    def test_the_shared_colour_file_reaches_go_and_the_frontend(self):
        got, _ = names(["packages/core/httpmethod/colors.json"])
        self.assertIn("Go: core (tests)", got)
        self.assertIn("Frontend: type check", got)

    def test_a_script_runs_the_script_tests_and_the_document_tests(self):
        got, _ = names(["scripts/check_bindings.py"])
        self.assertEqual(sorted(got), sorted([*DOC_STEPS, "Script tests"]))

    def test_packaging_runs_its_test_where_the_tools_exist_and_says_so_where_they_do_not(self):
        got, _ = names(["packaging/linux/install.sh"])
        self.assertIn("Linux packages", got)
        got, plan = names(["packaging/linux/install.sh"], have=NO_DEB)
        self.assertNotIn("Linux packages", got)
        self.assertTrue(any("dpkg-deb" in note for note in plan.skipped))

    def test_a_path_nobody_mapped_is_reported_and_never_ignored(self):
        got, plan = names(["somewhere/new/thing.xyz"])
        self.assertEqual(got, [])
        self.assertEqual(plan.unmapped, ["somewhere/new/thing.xyz"])

    def test_pictures_and_files_no_test_reads_need_no_test_and_are_not_reported(self):
        got, plan = names(["docs/images/01-app-shell.png", "apps/desktop/frontend/public/tips/x.png", ".gitattributes"])
        self.assertEqual((got, plan.unmapped), ([], []))

    def test_windows_paths_are_understood(self):
        got, _ = names(["apps\\desktop\\frontend\\src\\App.tsx"])
        self.assertIn("Frontend: type check", got)

    def test_all_runs_everything_with_all_unit_tests_not_only_the_changed_ones(self):
        got, _ = names([], run_all=True)
        for want in ["Go: core (tests)", "Go: CLI", "Go: desktop service", "Document tests", "Frontend: unit tests",
                     "Browser tests (not screenshots)", "Bindings check", "Script tests", "Linux packages"]:
            self.assertIn(want, got)
        plan = tc.plan_for([], have=HAVE, run_all=True)
        vitest = next(s for s in plan.steps if s.name == "Frontend: unit tests")
        self.assertNotIn("--changed", vitest.cmd)

    def test_every_step_names_an_existing_directory(self):
        plan = tc.plan_for([], have=HAVE, run_all=True)
        for step in plan.steps:
            self.assertTrue((tc.ROOT / step.cwd).is_dir(), f"{step.name}: {step.cwd}")


class ResolveTests(unittest.TestCase):
    def test_playwright_is_started_through_node_with_its_arguments_untouched(self):
        # a `|` in an argument must reach Playwright as it is written: a Windows shell would make it a pipe
        with tempfile.TemporaryDirectory() as tmp:
            entry = Path(tmp) / "node_modules" / "@playwright" / "test" / "cli.js"
            entry.parent.mkdir(parents=True)
            entry.write_text("")
            cmd = ["npx", "playwright", "test", "--grep-invert", "smoke|@screenshot"]
            got = tc.resolve_command(cmd, Path(tmp))
            if tc.shutil.which("node"):
                self.assertEqual(got[1], str(entry))
                self.assertEqual(got[2:], ["test", "--grep-invert", "smoke|@screenshot"])
            else:
                self.assertEqual(got[-1], "smoke|@screenshot")

    def test_without_the_playwright_entry_file_the_command_is_kept(self):
        with tempfile.TemporaryDirectory() as tmp:
            got = tc.resolve_command(["npx", "playwright", "test", "x|y"], Path(tmp))
            self.assertEqual(got[1:], ["playwright", "test", "x|y"])

    def test_other_commands_are_not_changed(self):
        self.assertEqual(tc.resolve_command(["go", "test", "./..."], Path(".")), ["go", "test", "./..."])


if __name__ == "__main__":
    unittest.main()
