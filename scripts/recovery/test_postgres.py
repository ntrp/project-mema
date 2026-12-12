import io
import json
import subprocess
from unittest import TestCase
from unittest.mock import patch

from postgres import Database, RecoveryError, compose_database, temporary_database


def success(value=""):
    return subprocess.CompletedProcess([], 0, stdout=value.encode())


@patch("postgres.subprocess.run")
class PostgresTest(TestCase):
    def test_running_app_blocks_compose_access(self, run):
        run.return_value = success("container_id")
        with self.assertRaisesRegex(RecoveryError, "Stop"):
            compose_database()
        run.assert_called_once()

    def test_dump_excludes_browser_sessions_and_suppresses_copy_data(self, run):
        run.side_effect = [success(), subprocess.CompletedProcess([], 1, stderr=b"secret-row")]
        with self.assertRaisesRegex(RecoveryError, "pg_dump") as err:
            compose_database().dump(io.BytesIO())
        self.assertNotIn("secret-row", str(err.exception))
        self.assertIn("--exclude-table-data=app.sessions", run.call_args.args[0])
        self.assertEqual(run.call_args.kwargs["stderr"], subprocess.DEVNULL)

    def test_version_and_empty_database_checked_before_restore(self, run):
        for responses in [[success("16")], [success("17"), success("f")]]:
            run.reset_mock()
            run.side_effect = responses
            with self.assertRaises(RecoveryError):
                Database().restore(io.BytesIO(), {})
            self.assertFalse(any("pg_restore" in call.args[0] for call in run.call_args_list))

    def test_atomic_restore_checks_schema_setup_counts_and_sessions(self, run):
        expected = {"setup_complete": True, "schema_version": 1, "users": 1}
        for change, sessions in [
            ({"schema_version": 2}, 0), ({"setup_complete": None}, 0),
            ({"users": 2}, 0), ({}, 1), ({}, 0),
        ]:
            run.reset_mock()
            run.side_effect = [
                success("17"), success("t"), success(),
                success(json.dumps({**expected, **change})), success(str(sessions)),
            ]
            archive = io.BytesIO()
            if change or sessions:
                with self.assertRaises(RecoveryError):
                    Database().restore(archive, expected)
            else:
                Database().restore(archive, expected)
            restore = run.call_args_list[2]
            self.assertIn("--single-transaction", restore.args[0])
            self.assertIn("--exit-on-error", restore.args[0])
            self.assertNotIn("--clean", restore.args[0])
            self.assertIs(restore.kwargs["stdin"], archive)

    @patch("postgres.time.sleep")
    def test_drill_is_offline_and_cleans_up_even_after_failure(self, sleep, run):
        run.side_effect = [
            success("scratch"), subprocess.CompletedProcess([], 1), success(), success(),
        ]
        with self.assertRaisesRegex(RecoveryError, "restore failed"):
            with temporary_database():
                raise RecoveryError("restore failed")
        start = run.call_args_list[0].args[0]
        self.assertIn("--network=none", start)
        self.assertIn("--rm", start)
        self.assertIn("--log-driver=none", start)
        self.assertEqual(run.call_args.args[0], ["docker", "stop", "scratch"])
        sleep.assert_called_once()
