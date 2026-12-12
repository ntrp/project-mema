# Recover a self-hosted preview

Admins can use **System → Backups** for an encrypted application snapshot.
Follow the [in-app backup guide](website/src/content/docs/user-guide/using/backups.md)
to download, preview and restore a `.mema` file during setup on a fresh installation.
Both methods require a separate copy of the media files and deployment configuration.

## Offline PostgreSQL recovery

Use the following steps for a full database dump, large installations or an
offline recovery drill. Only the command-line tools read this archive format.
Use [the preview Compose stack](../compose.preview.yml), a
local Docker daemon with Compose v2 or newer, Python 3.9+, `tar` and `shasum`.
Run the commands from the same Mema checkout that built the running app.

## What to protect

- **Database** — `database.dump` is a PostgreSQL 17 custom archive of the
  whole application database. It includes setup state, user accounts and
  password hashes, settings, provider and download credentials, profiles,
  indexers, library records, history and queued jobs. Browser sessions in
  `app.sessions` are excluded. Sign in again after recovery. PostgreSQL
  cluster roles, database passwords and grants are supplied by the new stack.
- **Media** — files under the host directory mounted at `/data` need a matching
  filesystem snapshot. The example uses a separate tar archive. Back up
  additional mounts, symlink targets and external download client state
  separately, preserving paths and permissions.
- **Installation** — keep the exact release or source revision, Compose
  overrides and environment settings in your protected deployment records.
  Store `MEMA_DB_PASSWORD` and other host secrets in your secret manager.
  The database dump does not collect host files such as `.env` or `mema.yaml`.

**The backup contains unencrypted secrets.** Use an encrypted destination
outside the repository and all media roots. Keep an encrypted, access-controlled
copy off the machine. The CLI creates a private directory (0700) and files
(0600 on POSIX). Preserve those permissions. Never attach backups to issues or
send them to a public service. Rotate exposed credentials if a copy is lost.
Only restore trusted archives. A PostgreSQL archive can execute SQL and
checksums detect damage but cannot prove who created a backup.

## Take a consistent snapshot

Load the installation's `MEMA_DB_PASSWORD` into the environment. Export the
actual media path, port and project name if customized, including values
normally read from an env file. Verify `docker compose ps` shows the expected
stack. Set `BACKUP_ROOT` to an existing protected directory on the encrypted
destination. Ensure space for both the database and all media.

```sh
export COMPOSE_FILE=compose.preview.yml
export COMPOSE_PROJECT_NAME=mema-preview
export MEMA_MEDIA_DIR="${MEMA_MEDIA_DIR:-$PWD/.data/preview/media}"
docker compose ps
snapshot="${BACKUP_ROOT:?set BACKUP_ROOT}/mema-$(date -u +%Y%m%dT%H%M%SZ)"
```

Wait for imports and external downloads to finish. Pause other writers and
keep them paused until the snapshot finishes. Stop any host-run API too.

```sh
(
  set -eu
  umask 077
  mkdir "$snapshot"
  docker compose stop app
  python3 -B scripts/recovery/manage.py backup "$snapshot/db"
  tar -C "$MEMA_MEDIA_DIR" -cf "$snapshot/media.tar" .
  (cd "$snapshot" && shasum -a 256 media.tar > media.sha256)
  docker compose up -d --wait app
  printf 'Snapshot saved in %s\n' "$snapshot"
)
```

If a command fails, keep the previous verified backup. Treat the new directory
as incomplete. Check free space, mounts and `docker compose ps -a`. The source
database is read-only throughout the backup. Restart the original app with
`docker compose up -d --wait app` when ready, then retry with a new path.

## Rehearse the restore

Run this after each backup and periodically against the off-machine copy.
Set `snapshot` to the absolute snapshot directory when using a new shell.
The drill uses the locally cached `postgres:17` image. It creates a disposable
container with no external network, no published ports and no source mounts,
restores the dump, verifies the result and stops the container. Docker removes
the container and its temporary volume. Allow disk space for a second database.

```sh
(cd "$snapshot" && shasum -a 256 -c media.sha256) &&
  python3 -B scripts/recovery/manage.py drill "$snapshot/db"
```

Expect `media.tar: OK` and `Drill verified. Sessions excluded.` The format is
`mema-postgres` version 1. Before loading, the CLI checks the manifest, secret
policy, initial schema file SHA-256, archive header, dump SHA-256 and server
major version. After loading, it checks migration version 1, setup completion,
counts for users, roots, media items, file facts, profiles, clients, indexers
and providers, and zero login sessions. Use the original release for recovery
even if a newer checkout has the same schema hash. Upgrade separately after
verifying recovery.

## Recover to a new installation

Use a new Compose project name and an unused absolute host directory. Keep
the original volume and media untouched. Stop the old app and other writers
before cutover. Restored jobs and integrations can resume on startup, so use
an isolated VM with outbound access restricted for a full rehearsal. Load
`MEMA_DB_PASSWORD` from the secret manager or provision a fresh value for the
new PostgreSQL volume. Select the matching `snapshot` and run the drill first.

```sh
export COMPOSE_FILE=compose.preview.yml
export COMPOSE_PROJECT_NAME=mema-recovered
export MEMA_MEDIA_DIR="$HOME/mema-recovered-media"
(
  set -eu
  umask 077
  (cd "$snapshot" && shasum -a 256 -c media.sha256)
  mkdir "$MEMA_MEDIA_DIR"
  tar -C "$MEMA_MEDIA_DIR" -xf "$snapshot/media.tar"
  docker compose up -d --wait postgres
  python3 -B scripts/recovery/manage.py restore "$snapshot/db"
  docker compose up -d --build --wait app
  docker compose ps
)
```

The CLI refuses a running Compose app or a populated target database and
uses a single transaction for `pg_restore`. A failed restore exits nonzero.
Do not start the app if verification fails. Check the release, backup integrity,
image and Docker storage, then retry in another fresh project. Avoid printing
database logs containing row data in shared terminals.

After both services are healthy, open [Mema](http://127.0.0.1:18080) or the
configured port. Sign in with an existing admin account, confirm the expected
setup state and library roots, inspect provider settings and play an imported
file. Restart the app and check playback again. Retain the original installation
and snapshot until those checks pass. To roll back, stop the recovered app,
restore the old project name, media path and environment, then start the
original app. Changes made after the snapshot need separate reconciliation.
