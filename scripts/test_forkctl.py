"""Offline checks, including a clean merge that still needs semantic review."""

import tempfile
from pathlib import Path
from unittest import TestCase, main
from unittest.mock import patch

import forkctl as ctl
import watch_magpie as watch


class Registry(TestCase):
    def test_unregistered(self):
        with self.assertRaises(ValueError):
            ctl.scope(["internal/gateway/new.go"], [])
        with self.assertRaises(ValueError):
            ctl.scope(["a.go"], [{"status": "suspended", "paths": ["a.go"]}])
        ctl.scope(["a.go"], [{"status": "active", "paths": ["a.go"]}])

    def test_removed_regression(self):
        with tempfile.TemporaryDirectory() as d:
            f = Path(d) / "fixture.go"
            f.write_text("func TestOne(t *testing.T) {}")
            ctl.check_test(str(f) + "#TestOne")
            with self.assertRaises(ValueError):
                ctl.check_test(str(f) + "#TestTwo")

    def test_same_path_changed(self):
        data = {
            "commit": "a",
            "patches": [{"id": "timeout", "status": "active", "paths": ["f.go"]}],
        }
        with patch.object(ctl, "git", return_value=":100644 100644 abc def M\tf.go"):
            a = ctl.fingerprints(data)
        with patch.object(ctl, "git", return_value=":100644 100644 abc 999 M\tf.go"):
            self.assertNotEqual(a, ctl.fingerprints(data))

    def test_missing_ack(self):
        with (  # noqa: SIM117
            tempfile.TemporaryDirectory() as d,
            patch.object(ctl, "LOCK", Path(d) / "file"),
        ):
            with self.assertRaisesRegex(ValueError, "review required"):
                ctl.validate(
                    {"commit": "abc"}, {"patches": {"sub": "changed"}}, True, []
                )

    def test_keywords_and_paths(self):
        p = {"paths": ["gateway/a.go"], "terms": ["10412", "first token"]}
        self.assertEqual(
            watch.candidates(
                p,
                ["gateway/a.go", "b.go"],
                [("1", "First Token"), ("2", "#104125"), ("3", "fix #10412")],
            ),
            (["gateway/a.go"], ["1", "3"]),
        )

    def test_record_rejects_insufficient_window(self):
        with patch.object(ctl, "git"), self.assertRaises(ValueError):
            ctl.verify_record(
                {
                    "version": "0.1.1-p1",
                    "build": "a" * 40,
                    "image": "sha256:" + "a" * 64,
                    "receipt": "ACCEPTED",
                    "https": 200,
                    "restarts": 0,
                    "oom": False,
                    "sample_offsets": [0, 600],
                }
            )


if __name__ == "__main__":
    main()
