"""Opt-in integration test using only disposable, offline PostgreSQL containers."""

import json
import os
import secrets
import subprocess
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import TestCase, skipUnless
from unittest.mock import patch

import manage
from postgres import RecoveryError, temporary_database


FIXTURE = """
CREATE TABLE app.goose_db_version(version_id bigint, is_applied boolean);
INSERT INTO app.goose_db_version VALUES (1, true);
UPDATE app.setup_state SET completed = true;
INSERT INTO app.users(id, username, password_hash, role)
    VALUES ('863fddf8-d65a-446a-a37c-f349da2f0612', 'fixture', 'fake-hash', 'admin');
INSERT INTO app.sessions(id, user_id, expires_at)
    VALUES ('fake-session', '863fddf8-d65a-446a-a37c-f349da2f0612', now() + interval '1 hour');
INSERT INTO app.subtitle_providers(id, name, type, api_key)
    VALUES ('bf2e60cf-9ed1-4ad4-8e09-8592db7e53cb', 'Fixture', 'mock', 'fake-token');
INSERT INTO app.media_items(id, media_type, title)
    VALUES ('3ef0bab5-9d99-43fa-b2f4-665b9480316f', 'movie', 'Sample Film');
"""


@skipUnless(os.getenv("MEMA_RECOVERY_TEST_DOCKER") == "1", "requires local postgres:17")
class LiveTest(TestCase):
    def test_preview_requires_one_password_for_both_services(self):
        command = ["docker", "compose", "-f", "compose.preview.yml", "config", "--format", "json"]
        variable = "MEMA_DB_PASSWORD"
        env = dict(os.environ, COMPOSE_DISABLE_ENV_FILE="1")
        env.pop(variable, None)
        for case in (env, {**env, variable: ""}):
            missing = subprocess.run(command, cwd=manage.ROOT, env=case, capture_output=True)
            self.assertNotEqual(missing.returncode, 0)
            self.assertIn(variable.encode(), missing.stderr)
        supplied = secrets.token_hex(24)
        env[variable] = supplied
        config = subprocess.check_output(command, cwd=manage.ROOT, env=env)
        services = json.loads(config)["services"]
        self.assertEqual(services["app"]["environment"]["DB_PASSWORD"], supplied)
        self.assertEqual(services["postgres"]["environment"]["POSTGRES_PASSWORD"], supplied)

    def test_round_trip_preserves_credentials_and_media_but_never_sessions(self):
        with TemporaryDirectory() as temp:
            path = Path(temp) / "backup"
            with temporary_database() as source, patch("manage.compose_database", return_value=source):
                with manage.SCHEMA.open("rb") as schema:
                    source.run("psql", "-Xq", "-v", "ON_ERROR_STOP=1", stdin=schema)
                source.query(FIXTURE)
                manage.backup(path)
            with temporary_database() as target, patch("manage.compose_database", return_value=target):
                manage.recover(path, drill=False)
                with self.assertRaisesRegex(RecoveryError, "not empty"):
                    manage.recover(path, drill=False)
                self.assertEqual(target.query("SELECT password_hash FROM app.users"), "fake-hash")
                self.assertEqual(target.query("SELECT api_key FROM app.subtitle_providers"), "fake-token")
                self.assertEqual(target.query("SELECT title FROM app.media_items"), "Sample Film")
                self.assertEqual(target.query("SELECT count(*) FROM app.sessions"), "0")
