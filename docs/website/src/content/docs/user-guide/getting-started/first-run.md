---
title: First Run
description: Run the self-hosted preview or set up a local development environment.
---

## Self-hosted preview

From the Mema checkout, set `MEMA_DB_PASSWORD` in your environment to a
private, randomly generated password. Save it for future starts. Run

```sh
docker compose -f compose.preview.yml up -d --build --wait
```

Open [the local app](http://127.0.0.1:18080/) and
[claim the installation](#claim-a-fresh-installation). The preview serves the
production UI, keeps PostgreSQL private and mounts `./.data/preview/media`
at `/data`. Use `MEMA_MEDIA_DIR` to select another writable media directory.
See [Backup and Recovery](/user-guide/using/backups/) for encrypted
admin backups. Follow `docs/recovery.md` in your checkout for offline
database backups and media copies.

Skip the development instructions below when using the preview.

## Development prerequisites

- Go 1.26 or newer.
- Node.js 24 or newer with pnpm through Corepack.
- Docker or a local PostgreSQL 17 instance.
- Optional local media tools: `ffmpeg`, `ffprobe`, `mkvmerge`, `mkvextract`,
  and `mediainfo`.

## Install Frontend Dependencies

```sh
make web-install
```

## Start PostgreSQL

```sh
docker compose up -d postgres
```

The default local database URL is:

```txt
postgres://media_manager:media_manager@localhost:15432/media_manager?sslmode=disable
```

## Optional: Load Development Fixtures

Skip this step for a fresh installation. The server creates the schema and
production defaults at startup. The following command **replaces local data**:

```sh
make db-reset
```

Development database cleanup, reset, and local seed application are external
tools. They are not part of the production server command.

## Run The App

Mema requires a reachable PostgreSQL database at startup. Set the database
connection using [environment variables or a YAML configuration file](/user-guide/getting-started/configuration/)
before starting the server. Changing databases does not migrate existing users
or settings.

Start the Go API:

```sh
make dev-api
```

Start the browser app in another terminal:

```sh
make dev-web
```

The API listens on port `18080` and the frontend listens on port `15173` by
default.

## Claim a Fresh Installation

Keep Mema on a trusted network until you have created its first administrator.
Open the frontend and choose the first administrator’s username and password.
Only the first successful request creates the account and signs it in; there
are no default credentials or second login prompt. Existing installations
continue to use normal login.

To [restore an encrypted backup](/user-guide/using/backups/#restore-on-a-fresh-installation),
use this first administrator as a temporary account. Choose **Restore backup**
on the Library step before adding any folders or changing settings.

The sidebar lists **Library → Metadata → Indexer → Downloads**.
Select any step to open it. Selecting a step does not run its check; use
**Continue** beside its title to validate the saved settings.

Library needs at least one accessible movie root and one accessible series root.
Path mappings are optional, but every saved mapping must point to a directory
Mema can access. Metadata tests the TMDB connection. Indexer and Downloads each
offer **Skip** and can be configured later in Settings. Each step has its own
URL; opening `/setup` resumes at the first unfinished step.

See the [Setup Guide](/user-guide/using/setup-guide/) for configuration examples.

## Take the guided tour

Once setup is complete, sign in to see a short tour at the bottom left.
Use **Next** and **Back** to visit each stop, or keep browsing on your own.
Select the title in the tour to return to the current stop. You can use
**Tab** to move between controls and **Enter** to activate them.

1. **Discover** helps you find a movie or series.
2. **Movies and Series** opens your movie library. Select **Series** in the
   tour to see your shows.
3. **Activity** shows the download queue and history.
4. **Settings** opens the configuration page for administrators. Other users
   see their personal account settings in Profile.
5. **Profile** lets you change your name or picture. Select **Finish** to
   close the tour.

Mema remembers your step when you reload or sign in from another browser.
**Skip** and **Finish** keep the tour closed for your account. To start over,
open the user menu and select **Profile → Restart tour**. Other users keep
their own progress.
