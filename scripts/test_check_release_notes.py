import unittest

from check_release_notes import HELP, WAILS, problems

NOTES = "# Changelog\n\n## 1.2.0 — 2026-12-02\n\n- a change\n\n## 1.1.0 — 2026-11-01\n\n- an older one\n"
GUIDE = "# Guide\n\n**Version:** 1.2.0\n"


def wails(version):
    return '{"info": {"productVersion": "%s"}}' % version


BUILT = wails("1.2.0")


class ReleaseNotes(unittest.TestCase):
    def test_documents_that_name_the_tag_pass(self):
        self.assertEqual([], problems("v1.2.0", NOTES, GUIDE, BUILT))
        self.assertEqual([], problems("v1.2.0", NOTES.replace("\n", "\r\n"), GUIDE.replace("\n", "\r\n"), BUILT))

    def test_a_tag_without_notes_or_version_fails(self):
        # what happened with 0.27.0: everything agreed with the release before
        found = problems("v1.3.0", NOTES, GUIDE, BUILT)
        self.assertEqual(3, len(found), found)
        self.assertIn("## 1.3.0", found[0])
        self.assertIn("1.2.0", found[1])

    def test_an_older_entry_is_not_enough(self):
        self.assertTrue(problems("v1.1.0", NOTES, GUIDE.replace("1.2.0", "1.1.0"), wails("1.1.0")))

    def test_an_empty_entry_fails(self):
        empty = NOTES.replace("- a change\n", "")
        self.assertIn("lists no change", problems("v1.2.0", empty, GUIDE, BUILT)[0])

    def test_a_pre_release_needs_its_own_entry(self):
        self.assertTrue(problems("v1.2.0-rc.1", NOTES, GUIDE, BUILT))
        rc = NOTES.replace("## 1.2.0 ", "## 1.2.0-rc.1 ")
        self.assertEqual([], problems("v1.2.0-rc.1", rc, GUIDE.replace("1.2.0", "1.2.0-rc.1"), BUILT))
        self.assertTrue(problems("v1.2.0", rc, GUIDE, BUILT))

    def test_wails_json_must_name_the_version(self):
        for other in (wails("1.0.0"), "{}"):
            found = problems("v1.2.0", NOTES, GUIDE, other)
            self.assertEqual(1, len(found), found)
            self.assertIn("productVersion", found[0])

    def test_the_tree_agrees_with_its_newest_entry(self):
        changelog = (HELP / "changelog.md").read_text(encoding="utf-8")
        newest = next(line for line in changelog.splitlines() if line.startswith("## ")).split()[1]
        self.assertEqual([], problems("v" + newest, changelog,
                                      (HELP / "user-guide.md").read_text(encoding="utf-8"),
                                      (WAILS / "wails.json").read_text(encoding="utf-8")))

    def test_other_tags_are_refused(self):
        for tag in ("1.2.0", "v1.2", "vnext"):
            self.assertTrue(problems(tag, NOTES, GUIDE, BUILT), tag)


if __name__ == "__main__":
    unittest.main()
