"""PostgreSQL operations for the bundled Compose service and an isolated drill."""

import json
import subprocess
import time
from contextlib import contextmanager


class RecoveryError(Exception):
    """Only operator-safe messages, never SQL output or container environment."""


TABLES = (
    "users", "library_folders", "media_items", "media_file_facts", "media_profiles",
    "download_clients", "indexers", "subtitle_providers", "metadata_providers",
)
COUNTS = ", ".join(f"'{table}', (SELECT count(*) FROM app.{table})" for table in TABLES)
SUMMARY = f"""
SELECT json_build_object(
    'setup_complete', (SELECT completed FROM app.setup_state WHERE singleton),
    'schema_version', (SELECT max(version_id) FROM app.goose_db_version WHERE is_applied),
    {COUNTS}
)
"""
EMPTY = """
SELECT NOT EXISTS (
    SELECT FROM pg_namespace
    WHERE nspname NOT IN ('information_schema', 'public') AND nspname !~ '^pg_'
) AND NOT EXISTS (SELECT FROM pg_class WHERE relnamespace = 'public'::regnamespace)
  AND NOT EXISTS (SELECT FROM pg_proc WHERE pronamespace = 'public'::regnamespace)
  AND NOT EXISTS (SELECT FROM pg_type WHERE typnamespace = 'public'::regnamespace)
"""


def docker(phase, *args, stdin=None, stdout=subprocess.PIPE):
    # A failed COPY can include complete rows. Keep tool diagnostics out of logs.
    result = subprocess.run(
        ["docker", *args], stdin=stdin, stdout=stdout, stderr=subprocess.DEVNULL
    )
    if result.returncode:
        raise RecoveryError(f"{phase} failed. Check Docker, PostgreSQL and available space.")
    if stdout == subprocess.PIPE:
        return result.stdout.decode().strip()


class Database:
    def __init__(self, *prefix):
        self.prefix = prefix

    def run(self, command, *args, **streams):
        return docker(
            command, *self.prefix, "sh", "-ec",
            'export PGPASSWORD="${POSTGRES_PASSWORD:-}"; '
            'exec "$@" --username="$POSTGRES_USER" --dbname="$POSTGRES_DB"',
            "sh", command, *args, **streams,
        )

    def query(self, sql):
        return self.run("psql", "-XAtq", "-v", "ON_ERROR_STOP=1", "-c", sql)

    def check_version(self):
        if self.query("SELECT current_setting('server_version_num')::int / 10000") != "17":
            raise RecoveryError("Recovery requires PostgreSQL 17.")

    def summary(self):
        summary = json.loads(self.query(SUMMARY))
        if summary["schema_version"] != 1 or summary["setup_complete"] is None:
            raise RecoveryError("Expected the preview schema and setup state.")
        return summary

    def dump(self, output):
        self.run("pg_dump", "--format=custom", "--no-acl", "--exclude-table-data=app.sessions",
                 stdout=output)

    def restore(self, archive, expected):
        self.check_version()
        if self.query(EMPTY) != "t":
            raise RecoveryError("Target is not empty. Use a fresh PostgreSQL volume.")
        self.run("pg_restore", "--single-transaction", "--exit-on-error", "--no-owner",
                 "--no-acl", stdin=archive, stdout=subprocess.DEVNULL)
        if self.summary() != expected or self.query("SELECT count(*) FROM app.sessions") != "0":
            raise RecoveryError("Restored data failed verification. Keep the app stopped.")


def compose_database():
    if docker("App status check", "compose", "ps", "--quiet", "app"):
        raise RecoveryError("Stop the Compose app service before backup or restore.")
    return Database("compose", "exec", "-T", "postgres")


@contextmanager
def temporary_database():
    container = docker(
        "Drill container startup", "run", "--pull=never", "--rm", "--detach",
        "--network=none", "--log-driver=none", "-e", "POSTGRES_HOST_AUTH_METHOD=trust",
        "-e", "POSTGRES_USER=media_manager", "-e", "POSTGRES_DB=media_manager", "postgres:17",
    )
    db = Database("exec", "-i", container)
    try:
        for _ in range(60):
            try:
                # The initialization server listens on a Unix socket only.
                db.run("pg_isready", "-h", "127.0.0.1")
                break
            except RecoveryError:
                time.sleep(1)
        else:
            raise RecoveryError("Drill database did not start in 60 seconds.")
        yield db
    finally:
        docker("Drill container cleanup", "stop", container)
