import subprocess
import sys
import tempfile
import unittest
from pathlib import Path


class ReleaseChangelogTest(unittest.TestCase):
    def test_new_entry_passes_lint_without_rewriting_history(self):
        repository = "https://github.com/ae-ignatiev/ai-for-developers-project-387"
        links = [f"([#{number}]({repository}/issues/{number}))" for number in (41, 42)]
        entry = "* **ci:** exempt Release Please PRs from browser evidence"
        header = "# Changelog\n\n"
        history = "## 0.6.0\n\n* Keep the original formatting.\n"
        release = "## 0.6.1\n\n### Bug Fixes\n\n"
        with tempfile.TemporaryDirectory() as directory:
            base = Path(directory, "base.md")
            changelog = Path(directory, "CHANGELOG.md")
            base.write_text(header + history)
            generated = header + release + " ".join([entry, *links]) + "\n\n" + history
            changelog.write_text(generated)
            command = [
                sys.executable, Path(__file__).with_name("format-release-changelog.py"),
                base, changelog,
            ]
            subprocess.run(command, check=True)
            formatted = changelog.read_bytes()
            self.assertEqual(formatted.decode().split(), generated.split())
            self.assertTrue(formatted.endswith(history.encode()))
            checker = Path(__file__).with_name("check-release-changelog.sh")
            subprocess.run(["bash", checker, changelog], check=True)
            subprocess.run(command, check=True)
            self.assertEqual(changelog.read_bytes(), formatted)


if __name__ == "__main__":
    unittest.main()
