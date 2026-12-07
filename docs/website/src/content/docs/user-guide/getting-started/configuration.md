---
title: Configuration
description: Runtime environment variables and local development paths.
---

## YAML and environment variables

Mema loads `mema.yaml` from the process working directory when present. To use
another path, set `MEMA_CONFIG_FILE`. An explicitly named file must exist. In a
container you can mount your file read-only at `/app/mema.yaml`. Keep this
file private if it contains a database password.

```yaml
addr: ':18080'
session_ttl: 24h
database:
  host: db.example.org
  port: 5432
  name: mema
  user: mema
  sslmode: verify-full
```

Supply the password as `DB_PASSWORD` or as `database.password` in YAML.
Environment values override the corresponding YAML properties, so changing
`DB_HOST` does not discard the other database fields. The supported database
variables are `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`, and
`DB_SSLMODE`. For compatibility you can supply `database_url` instead of the
`database` mapping. An explicit `DATABASE_URL` environment variable takes
precedence over the separate database fields. YAML keys for the other runtime
variables below are their lowercase names, for example `media_data_dir`.

## Runtime Variables

| Variable | Purpose | Default |
| --- | --- | --- |
| `ADDR` | Go API bind address | `:18080` |
| `APP_ENV` | Runtime environment name | `development`; Docker image uses `production` |
| `DATABASE_URL` | Optional legacy PostgreSQL connection string | None; Compose supplies database settings |
| `MEDIA_DATA_DIR` | Media working directory | `.data/media`; Docker image uses `/data` through compose |
| `WEB_DIR` | Static web build served by Go | `web/build`; Docker image uses `/app/web` |
| `APP_VERSION` | Version shown in system status | `0.0.0-dev` |
| `APP_COMMIT` | Commit shown in system status | `dev` |
| `APP_SOURCE_URL` | Source repository URL shown in status | `Not configured` |
| `SESSION_TTL` | Session cookie lifetime | `24h` |

## Development Database Commands

| Command | Purpose |
| --- | --- |
| `make db-clean` | Drop and recreate the `app` schema. |
| `make db-reset` | Clean, migrate, apply defaults, apply dev defaults, then try local dev seed. |
| `make db-seed-local` | Apply only the ignored local development seed. |

The local development seed path is `scripts/seeds/dev.local.sql`. It is ignored
by git and can contain machine-local providers, paths, or credentials.

## Media Tools

The application probes and processes media through installed command-line tools.
Local development should have these available when testing file details,
preview, track deletion, subtitles, or assembly flows:

- `ffmpeg`
- `ffprobe`
- `mkvmerge`
- `mkvextract`
- `mediainfo`

For in-app setup after the server is running, use the
[Setup Guide](/user-guide/using/setup-guide/) instead of editing files by hand.

## API Docs

The backend exposes Swagger UI at `/api/docs`. The viewer loads the current
OpenAPI contract from `/api/openapi.yaml`.
