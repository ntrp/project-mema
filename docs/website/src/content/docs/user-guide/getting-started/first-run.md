---
title: First Run
description: Start the local database, reset the development schema, and run the app.
---

## Prerequisites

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

The sidebar lists **Library → Metadata → Indexer → Downloads**.
Select any step to open it. Selecting a step does not run its check; use
**Continue** beside its title to validate the saved settings.

Library needs at least one accessible movie root and one accessible series root.
Path mappings are optional, but every saved mapping must point to a directory
Mema can access. Metadata tests the TMDB connection. Indexer and Downloads each
offer **Skip** and can be configured later in Settings. Each step has its own
URL; opening `/setup` resumes at the first unfinished step.

See the [Setup Guide](/user-guide/using/setup-guide/) for configuration examples.
