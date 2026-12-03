import unittest

from check_release_notes import problems

NOTES = "# Changelog\n\n## 1.2.0 — 2026-12-02\n\n- a change\n\n## 1.1.0 — 2026-11-01\n\n- an older one\n"
GUIDE = "# Guide\n\n**Version:** 1.2.0\n"


class ReleaseNotes(unittest.TestCase):
    def test_documents_that_name_the_tag_pass(self):
        self.assertEqual([], problems("v1.2.0", NOTES, GUIDE))
        self.assertEqual([], problems("v1.2.0", NOTES.replace("\n", "\r\n"), GUIDE.replace("\n", "\r\n")))

    def test_a_tag_without_notes_or_version_fails(self):
        # what happened with 0.27.0: everything agreed with the release before
        found = problems("v1.3.0", NOTES, GUIDE)
        self.assertEqual(2, len(found), found)
        self.assertIn("## 1.3.0", found[0])
        self.assertIn("1.2.0", found[1])

    def test_an_older_entry_is_not_enough(self):
        self.assertTrue(problems("v1.1.0", NOTES, GUIDE.replace("1.2.0", "1.1.0")))

    def test_an_empty_entry_fails(self):
        empty = NOTES.replace("- a change\n", "")
        self.assertIn("lists no change", problems("v1.2.0", empty, GUIDE)[0])

    def test_a_pre_release_needs_its_own_entry(self):
        self.assertTrue(problems("v1.2.0-rc.1", NOTES, GUIDE))
        rc = NOTES.replace("## 1.2.0 ", "## 1.2.0-rc.1 ")
        self.assertEqual([], problems("v1.2.0-rc.1", rc, GUIDE.replace("1.2.0", "1.2.0-rc.1")))
        self.assertTrue(problems("v1.2.0", rc, GUIDE))

    def test_other_tags_are_refused(self):
        for tag in ("1.2.0", "v1.2", "vnext"):
            self.assertTrue(problems(tag, NOTES, GUIDE), tag)


if __name__ == "__main__":
    unittest.main()
