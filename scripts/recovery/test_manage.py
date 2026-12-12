import io
import json
import stat
from contextlib import redirect_stderr, redirect_stdout
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import TestCase
from unittest.mock import patch

import manage
from postgres import TABLES, RecoveryError


class RecoveryTest(TestCase):
    def setUp(self):
        temp = TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.path = Path(temp.name) / "backup"
        self.archive = self.path / "database.dump"
        self.manifest = self.path / "manifest.json"
        self.db = self.patch("manage.compose_database").return_value
        self.db.dump.side_effect = lambda output: output.write(b"PGDMPfake-secret")
        self.db.summary.return_value = {
            "schema_version": 1, "setup_complete": True, **dict.fromkeys(TABLES, 1)
        }

    def patch(self, name):
        mock = patch(name)
        self.addCleanup(mock.stop)
        return mock.start()

    def command(self, operation, status=0):
        with redirect_stdout(io.StringIO()) as out, redirect_stderr(io.StringIO()) as err:
            result = manage.main([operation, str(self.path)])
        message = out.getvalue() + err.getvalue()
        self.assertNotIn("fake-secret", message)
        self.assertEqual(result, status, message)
        return message

    def test_backup_is_private_and_never_overwrites(self):
        self.assertIn("unencrypted", self.command("backup"))
        for path, mode in [(self.path, 0o700), (self.archive, 0o600), (self.manifest, 0o600)]:
            self.assertEqual(stat.S_IMODE(path.stat().st_mode), mode)
        self.assertNotIn("fake-secret", self.manifest.read_text())
        self.assertIn("exists", self.command("backup", 1))
        self.db.dump.assert_called_once()

    def test_bad_backup_is_rejected_before_target_access(self):
        self.command("backup")
        manifest = json.loads(self.manifest.read_text())
        with patch("manage.compose_database") as target:
            for key in manifest:
                self.manifest.write_text(json.dumps({**manifest, key: "fake-secret"}))
                self.command("restore", 1)
            self.manifest.write_text("invalid json fake-secret")
            self.command("restore", 1)
            self.manifest.write_text(json.dumps(manifest))
            self.archive.write_bytes(b"bad format")
            self.assertIn("custom archive", self.command("restore", 1))
            self.archive.write_bytes(b"PGDMPcorrupted")
            self.assertIn("checksum", self.command("restore", 1))
            target.assert_not_called()

    def test_strict_version_and_summary_checks_precede_database_access(self):
        self.command("backup")
        manifest = json.loads(self.manifest.read_text())
        summary = manifest["summary"]
        with patch("manage.compose_database") as target:
            for change in (
                {"version": True}, {"postgres_major": 17.0},
                {"summary": {**summary, "schema_version": True}},
                {"summary": {**summary, "unexpected": 0}},
                {"summary": {**summary, "users": False}},
            ):
                self.manifest.write_text(json.dumps({**manifest, **change}))
                self.command("restore", 1)
            target.assert_not_called()

    def test_failed_or_empty_dump_never_gets_a_manifest(self):
        self.db.dump.side_effect = RecoveryError("dump failed")
        self.assertIn("dump failed", self.command("backup", 1))
        self.assertFalse(self.manifest.exists())
        self.path = self.path.with_name("empty")
        self.db.dump.side_effect = None
        self.assertIn("Empty", self.command("backup", 1))
        self.assertFalse((self.path / "manifest.json").exists())

    def test_drill_uses_only_disposable_database_and_restore_rewinds_dump(self):
        self.command("backup")
        with patch("manage.temporary_database") as temporary:
            drill_db = temporary.return_value.__enter__.return_value
            self.assertIn("verified", self.command("drill"))
            drill_db.restore.assert_called_once()
            self.db.restore.assert_not_called()

        def verify(archive, summary):
            self.assertEqual(archive.read(), b"PGDMPfake-secret")
            self.assertEqual(summary, self.db.summary.return_value)

        self.db.restore.side_effect = verify
        self.assertIn("verified", self.command("restore"))
        self.db.restore.assert_called_once()
