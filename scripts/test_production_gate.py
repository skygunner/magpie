"""Offline negative controls for production_gate.py."""

import json
import subprocess
import tempfile
import unittest
from datetime import UTC, datetime, timedelta
from pathlib import Path
from unittest.mock import patch

import production_gate as gate


class Gate(unittest.TestCase):
    def setUp(self):
        self.version = "0.1.2-p3"
        self.clock = datetime.now(UTC)
        self.r = {
            "outcome": "ACCEPTED",
            "version": self.version,
            "reason": "acceptance_only",
            "observation_seconds": 0,
            "new_id": "1" * 64,
            "target_image_id": "sha256:" + "2" * 64,
            "at": self.clock.isoformat(),
        }
        self.live = gate.identity(self.r, self.version)
        events = [
            {
                "event": "REAL_INFERENCE",
                "phase": "acceptance",
                "status": 200,
                "at": self.r["at"],
            },
            {
                "event": "ACCEPTANCE_COMPLETE_COMMITTING_RESULT",
                "version": self.version,
                "container_id": self.live[0],
                "at": self.r["at"],
            },
        ]
        self.j = (
            "\n".join(map(json.dumps, events)) + "\nunit: Deactivated successfully."
        )
        self.rows = [
            " ".join(
                [
                    (self.clock + timedelta(seconds=i * 60)).isoformat(),
                    str(i),
                    "OK",
                    "200",
                    *self.live,
                ]
            )
            for i in range(11)
        ]

    def check(self):
        return gate.verify(
            self.r, self.version, self.j, "\n".join(self.rows), self.live
        )

    def test_valid(self):
        self.assertEqual(self.check()[-1], 600)

    def test_no_inference_or_exit(self):
        for key in (
            "REAL_INFERENCE",
            "Deactivated successfully.",
            "ACCEPTANCE_COMPLETE_COMMITTING_RESULT",
        ):
            with (
                patch.object(self, "j", self.j.replace(key, "missing")),
                self.assertRaises(ValueError),
            ):
                self.check()

    def test_broken_sample(self):
        for needle in (
            " OK ",
            " 200 ",
            self.live[0],
            self.live[1],
            " healthy ",
            " 0 false",
            "running",
        ):
            with (
                patch.object(
                    self, "rows", [s.replace(needle, " missing ") for s in self.rows]
                ),
                self.assertRaises(ValueError),
            ):
                self.check()

    def test_missing_or_duplicate(self):
        self.rows[2] = self.rows[1]
        with self.assertRaises(ValueError):
            self.check()
        self.rows.pop()
        with self.assertRaises(ValueError):
            self.check()

    def test_short(self):
        self.rows[-1] = (
            (self.clock + timedelta(seconds=599)).isoformat()
            + " "
            + self.rows[-1].split(" ", 1)[1]
        )
        with self.assertRaises(ValueError):
            self.check()

    def test_wrong_receipt(self):
        for field in (
            "version",
            "outcome",
            "reason",
            "observation_seconds",
            "new_id",
            "target_image_id",
        ):
            with patch.dict(self.r, {field: "wrong"}), self.assertRaises(ValueError):
                self.check()

    def test_replaced(self):
        self.live[0] = "3" * 64
        with self.assertRaises(ValueError):
            self.check()

    def test_idempotent_and_no_tag_overwrite(self):
        with tempfile.TemporaryDirectory() as d, patch.object(gate, "ROOT", Path(d)):
            git = gate.git
            git("init", "-q", "-b", "integration/nightly")

            def commit():
                git(
                    "-c",
                    "user.name=Test",
                    "-c",
                    "user.email=test@example.invalid",
                    "commit",
                    "--allow-empty",
                    "-qm",
                    "example",
                )
                return git("rev-parse", "HEAD")

            old = commit()
            git("tag", "production/stable", old)
            build = commit()
            gate.publish_local(build, self.version)
            gate.publish_local(build, self.version)
            self.assertEqual(git("rev-parse", "refs/tags/production/stable"), old)
            with self.assertRaises(ValueError):
                gate.publish_local(commit(), self.version)
            self.assertEqual(git("rev-parse", gate.STABLE), build)
            self.assertEqual(
                git("rev-parse", "refs/tags/deployed/" + self.version), build
            )
            with self.assertRaises(subprocess.CalledProcessError):
                gate.publish_local(old, "0.1.2-p4")


if __name__ == "__main__":
    unittest.main()
