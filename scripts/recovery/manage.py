#!/usr/bin/env python3
"""Back up, rehearse and recover a Mema preview Compose database."""

import argparse
import hashlib
import json
import os
import sys
from contextlib import nullcontext
from pathlib import Path

from postgres import RecoveryError, TABLES, compose_database, temporary_database


ROOT = Path(__file__).resolve().parents[2]
SCHEMA = ROOT / "internal/storage/migrations/00001_initial_schema.sql"


def compatibility():
    return {
        "format": "mema-postgres",
        "version": 1,
        "postgres_major": 17,
        "schema_sha256": hashlib.sha256(SCHEMA.read_bytes()).hexdigest(),
        "secrets": "included-unencrypted-except-app-sessions",
    }


def digest(archive):
    checksum = hashlib.sha256()
    archive.seek(0)
    while chunk := archive.read(1024 * 1024):
        checksum.update(chunk)
    archive.seek(0)
    return checksum.hexdigest()


def backup(directory):
    db = compose_database()
    db.check_version()
    manifest = {**compatibility(), "summary": db.summary()}
    directory.mkdir(mode=0o700)
    with (directory / "database.dump").open("x+b") as archive:
        db.dump(archive)
        if archive.tell() == 0:
            raise RecoveryError("Empty PostgreSQL dump. Do not use this backup.")
        manifest["dump_sha256"] = digest(archive)
    with (directory / "manifest.json").open("x") as output:
        json.dump(manifest, output, indent=2)
        output.write("\n")


def validate(manifest, archive):
    expected = compatibility()
    if not isinstance(manifest, dict) or any(
        type(manifest.get(k)) is not type(v) or manifest[k] != v for k, v in expected.items()
    ):
        raise RecoveryError("Incompatible backup format, schema or secret policy.")
    summary = manifest.get("summary")
    if (not isinstance(summary, dict) or set(summary) != {"schema_version", "setup_complete", *TABLES}
            or type(summary["schema_version"]) is not int or summary["schema_version"] != 1
            or not isinstance(summary.get("setup_complete"), bool)
            or any(type(summary.get(k)) is not int or summary[k] < 0 for k in TABLES)):
        raise RecoveryError("Invalid database summary in manifest.")
    if archive.read(5) != b"PGDMP":
        raise RecoveryError("Expected a PostgreSQL custom archive.")
    if manifest.get("dump_sha256") != digest(archive):
        raise RecoveryError("Backup checksum mismatch. Use a known good copy.")
    return summary


def recover(directory, drill):
    manifest = json.loads((directory / "manifest.json").read_text())
    with (directory / "database.dump").open("rb") as archive:
        expected = validate(manifest, archive)
        with temporary_database() if drill else nullcontext(compose_database()) as db:
            db.restore(archive, expected)


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("operation", choices=("backup", "drill", "restore"))
    parser.add_argument("directory", type=Path, help="private backup directory (new for backup)")
    args = parser.parse_args(argv)
    previous_mask = os.umask(0o077)
    try:
        if args.operation == "backup":
            backup(args.directory)
            print("Backup complete. Protect this unencrypted directory and run a drill.")
        else:
            recover(args.directory, args.operation == "drill")
            print(f"{args.operation.capitalize()} verified. Sessions excluded.")
    except RecoveryError as error:
        print(error, file=sys.stderr)
        return 1
    except FileExistsError:
        print("Backup directory exists. Choose a new path.", file=sys.stderr)
        return 1
    except (OSError, ValueError):
        print("Check paths, permissions, free space, manifest and Docker CLI.", file=sys.stderr)
        return 1
    finally:
        os.umask(previous_mask)
    return 0


if __name__ == "__main__":
    sys.exit(main())
