# Runtime configuration

At startup, `Load` reads `./mema.yaml` if it exists. Set `MEMA_CONFIG_FILE` to require a specific file instead; a missing explicit file, malformed YAML, unknown keys, and invalid settings return errors. Configuration errors do not include setting values.

| YAML key | Environment variable | Default |
| --- | --- | --- |
| `addr` | `ADDR` | `:18080` |
| `app_env` | `APP_ENV` | `development` |
| `web_dir` | `WEB_DIR` | `web/build` |
| `media_data_dir` | `MEDIA_DATA_DIR` | `.data/media` |
| `app_version` | `APP_VERSION` | `0.0.0-dev` |
| `app_commit` | `APP_COMMIT` | `dev` |
| `app_source_url` | `APP_SOURCE_URL` | `Not configured` |
| `session_ttl` | `SESSION_TTL` | `24h` |
| `database_url` | `DATABASE_URL` | Unset |
| `database.host` | `DB_HOST` | Unset |
| `database.port` | `DB_PORT` | `5432` for structured configuration |
| `database.name` | `DB_NAME` | Unset |
| `database.user` | `DB_USER` | Unset |
| `database.password` | `DB_PASSWORD` | Unset |
| `database.sslmode` | `DB_SSLMODE` | Unset; pgx defaults to `prefer` unless overridden by its environment |

Non-empty environment variables override the corresponding YAML fields; otherwise YAML values override defaults. An explicitly empty `DB_PASSWORD` clears a file password. `session_ttl` takes a positive Go duration, such as `2h30m`.

Use either `database_url` (a PostgreSQL URL or keyword/value connection string) or `database` in YAML, not both. A non-empty `DATABASE_URL` overrides all database settings, including `DB_*` variables. Otherwise, each `DB_*` variable overrides only its corresponding field, even when the file uses `database_url`. An absent database configuration, or structured settings without all of host, name, and user, leaves `DatabaseURL` empty.
