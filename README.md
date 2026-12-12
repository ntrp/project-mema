# Media Manager Codename

This repository is the scaffold for a self-hosted media manager. The current
name is only a codename; keep generated public identifiers neutral until the
final project name is chosen.

The first product slice is video-first: movies, TV, anime-specific metadata and
season handling, subtitles, indexer search, torrent/NZB download clients,
quality profiles, and MKV track sourcing/assembly.

## Current Stack

- Backend: Go, chi, pgx, River, contract-first OpenAPI.
- Frontend: SvelteKit/Svelte 5 as a browser-only SPA.
- Database: PostgreSQL.
- Production serving: Go serves the built SvelteKit static files.
- API client: generated TypeScript types from `api/openapi.yaml` with
  `openapi-typescript` and `openapi-fetch`.
- Media tools: Docker image includes ffmpeg, ffprobe, mkvmerge, mkvextract, and
  mediainfo. Local development uses host-installed tools.

## License

This project is licensed under the GNU Affero General Public License v3.0 or
later. See [LICENSE](LICENSE).

## Repository Layout

- `api/openapi.yaml`: source-of-truth API contract.
- `cmd/server`: Go entrypoint.
- `internal`: private Go application packages.
- `web`: SvelteKit app, built as static files.
- `docs/website`: Astro/Starlight documentation website.
- `docs/adr` and `docs/prd`: architecture decisions and product docs.
- `features`: PRDs, requirements, architecture decisions, and delivery notes.
- `tools/tools.go`: pinned code generation and CLI tool dependencies.

## First self-hosted preview

Use Docker with Compose and a checkout of this repository. The preview
runs the production web app and PostgreSQL on a private network. It binds
the app to localhost and keeps the database off host ports.

Set `MEMA_DB_PASSWORD` in your environment to a new random password from
your secret manager. Keep that value for subsequent starts. From the repo root run

```sh
docker compose -f compose.preview.yml up -d --build --wait
```

Open [Mema](http://127.0.0.1:18080/) locally and create the first administrator.
Create movie and series folders under `/data` in the wizard and configure
TMDB with working credentials. Indexers and download clients are optional.
Choose `MEMA_PORT` to change the host port or set `MEMA_MEDIA_DIR` to the
absolute path of a dedicated writable directory before starting. The default
media path is `./.data/preview/media`. Use a fresh directory for evaluation.

Stop with `docker compose -f compose.preview.yml down`. The named database
volume and host files persist. Admins can [download an encrypted backup](docs/website/src/content/docs/user-guide/using/backups.md)
from **System → Backups** and restore it during first-run setup on a fresh instance.
Copy media separately. The [recovery runbook](docs/recovery.md) also covers
offline PostgreSQL backups and restore drills. **Database backups include credentials.**
See the [subtitle conversion limits](docs/subtitle-conversion.md) and
[provider support](docs/subtitle-providers.md) for preview limitations.

### Rehearse a release

Run `make test-preview` with Python 3.9+ and Docker Compose supporting
`!reset` and `up --wait`. The manual Quality workflow runs this check too.
It builds the app, creates disposable installations on private Docker
networks, and uses a mock TMDB endpoint and a generated H.264 movie.
It checks setup, the production provider list, import, range requests,
FFmpeg decoding, restart persistence and recovery to fresh database and
media volumes. It also checks encrypted backup and restore, rejected uploads,
account access and playback after recovery. No live provider account or existing library is used.
The test cleans up its own containers, networks, volumes and image tag.

Run `make test-recovery` for fast backup checks. With a local `postgres:17`
image, `MEMA_RECOVERY_TEST_DOCKER=1 make test-recovery` also exercises an
offline PostgreSQL round trip, including refusal to overwrite populated data.

## Local Development Prerequisites

- Go 1.26 or newer.
- Node.js 24 or newer with pnpm through Corepack.
- Docker or a local PostgreSQL 17 instance.
- Optional local media tools: `ffmpeg`, `ffprobe`, `mkvmerge`, `mkvextract`,
  `mediainfo`.

## First Development Run

Install frontend dependencies:

```sh
make web-install
```

Install documentation website dependencies:

```sh
make docs-install
```

Start PostgreSQL:

```sh
docker compose up -d postgres
```

PostgreSQL is exposed on host port `15432` by default so it can run alongside
other local PostgreSQL instances. If that port is already in use, choose another
host port:

```sh
POSTGRES_PORT=16432 docker compose up -d postgres
export DATABASE_URL=postgres://media_manager:media_manager@localhost:16432/media_manager?sslmode=disable
```

Optional Transmission over PIA OpenVPN setup:

```sh
cp docker/transmission-openvpn.env.example .data/secrets/transmission-openvpn.env
$EDITOR .data/secrets/transmission-openvpn.env
docker compose up -d transmission-openvpn
```

Transmission is exposed at `http://localhost:19091` by default. The service uses
PIA via `haugene/transmission-openvpn`, stores its ignored local config under
`.data/transmission-openvpn/config`, and stores downloads under
`.data/media/transmission`. Override the PIA region with
`TRANSMISSION_OPENVPN_CONFIG`, for example:

```sh
TRANSMISSION_OPENVPN_CONFIG=sweden docker compose up -d transmission-openvpn
```

The server reads `mema.yaml` from its working directory, or the file named by
`MEMA_CONFIG_FILE`. Environment variables override matching YAML settings.
See [`mema.example.yaml`](mema.example.yaml) for a host-run development example.

Configure PostgreSQL through environment variables or the YAML file and make sure
it’s reachable before starting Mema. Open a fresh installation on a trusted
network and create the first administrator; you are signed in immediately.
There are no production default credentials. To finish setup,
Library (accessible movie and series roots, plus any saved path mappings) and
Metadata must pass. Indexer and Downloads can be skipped
and configured later in Settings. Select any step in the left sidebar to visit it.

After setup, each signed-in user gets a [five-step guided tour](docs/website/src/content/docs/user-guide/getting-started/first-run.md#take-the-guided-tour).
Progress follows the account across browsers. Select **Skip** to dismiss it or
**Profile → Restart tour** to start again.

To test first-run setup again, stop the API, run `make db-wipe`, then restart
it. This deletes the local application data, including users and settings,
without loading development fixtures. Media files and River jobs are not removed.

For **development fixtures only**, reset the local database instead (destructive):

```sh
make db-reset
```

Run the Go API:

```sh
make dev-api
```

The API listens on `18080` by default. If that port is already in use:

```sh
ADDR=:19080 make dev-api
```

Run the SvelteKit dev server in another terminal:

```sh
make dev-web
```

Vite listens on `15173` by default and proxies `/api` to
`http://127.0.0.1:18080`. When the Go API uses a non-default port, point the
Vite proxy at it:

```sh
VITE_API_PROXY_TARGET=http://127.0.0.1:19080 make dev-web
```

Open the frontend URL printed by Vite. The dev frontend calls the Go API at
`/api`; for full same-origin behavior, use the built app served by Go.

Run the documentation website:

```sh
make docs-dev
```

The documentation website listens on `15174` by default.

## Build And Check

Generate OpenAPI clients and server code:

```sh
make api-generate
```

Verify committed OpenAPI generated artifacts without rewriting them:

```sh
make verify-generated
```

Run backend tests, Svelte checks, linting, and formatting checks:

```sh
make check
```

Run the behavior-backed API/integration and E2E suites:

```sh
make test-api
make test-e2e
```

For E2E, install Go, Node/pnpm, Docker Compose with `up --wait` support,
and the web dependencies (`make web-install`). Install Chromium with
`pnpm --dir web exec playwright install chromium` (add `--with-deps` on Linux CI).
From the repository root, `make test-e2e` starts the bundled PostgreSQL and
waits for its TCP healthcheck, then starts the API and waits for HTTP 200 from
`/api/health`. Direct `pnpm run e2e` from `web/` uses the same startup. Keep
ports 18080 and 15173 free so Playwright can start its own servers. Set `POSTGRES_PORT` if the
default 15432 is taken, or supply `DATABASE_URL` for an already running test
database. The launcher prints Compose diagnostics if PostgreSQL fails to start;
Playwright streams API startup logs.

The production image reports its own Docker health status via `/api/health`,
independent of PostgreSQL's container status. The API only listens after
startup completes and returns HTTP 503 if it loses database connectivity.

Behavior scenarios live in `features/behavior` and use stable IDs such as
`SCN-AUTH-001`. Gherkin scenarios drive API/integration and E2E tests; focused
Go and TypeScript unit tests remain normal code tests and reference the relevant
scenario ID when they cover cataloged behavior.

Reproduce the GitHub Actions jobs from the repository root (Go from `go.mod`,
Node 24, pnpm 12.11.2, Python 3, Docker with Compose):

```sh
make web-install-frozen
pnpm --dir web exec playwright install chromium
make check-coverage-tool verify-generated verify-sqlc-generated verify-subtitle-catalog test-recovery
make coverage-backend
make check-web coverage-web
make test-e2e
```

CI installs Chromium with `--with-deps` on Linux. No private credentials or
development seed are required. CI publishes per-file coverage without enforcing
a minimum for now. Go measures executable statements, and web coverage combines
covered lines from Vitest unit and browser profiles without double counting. Generated
API/SQL code, declarations, generic frontend UI primitives, and test code
(including `internal/testdb` and `internal/testmocks`) are excluded.
Data-only files have no measurable statements or lines. Do not add business
logic exclusions to make a run pass.

Per-file reports are written to `coverage/backend.txt` and `web/coverage/per-file.txt`
and uploaded with the raw profiles as workflow artifacts.

Build the static web app and Go server binary:

```sh
make build
```

Run the built server after `make build`:

```sh
WEB_DIR=web/build ./bin/server
```

Build the unified Docker image with the Go backend, built SvelteKit files, and
required media tools:

```sh
make docker-build
```

Run the app image with the compose-managed PostgreSQL service:

```sh
docker compose up --build app
```

For a direct container run, put your `DB_*` settings in a private env file
and mount media storage at `/data`. Use a database host reachable from inside
the container. Alternatively, mount `mema.yaml` at `/app/mema.yaml:ro`.

```sh
docker run --rm -p 18080:18080 \
  --env-file .env \
  -v "$PWD/.data/media:/data" \
  project-mema:local
```

## Contract-First Workflow

1. Update `api/openapi.yaml`.
2. Run `make api-generate`.
3. Implement or refactor the Go backend to satisfy the generated server
   interface.
4. Update the Svelte UI against the generated TypeScript API types.
5. Run `make check` before continuing. It includes `make verify-generated`, so
   stale generated Go or TypeScript artifacts fail the check instead of being
   rewritten silently.

OpenAPI is currently pinned to 3.0.3 because the selected Go generator has
better support for OpenAPI 3.0 than 3.1.

## File Naming Templates

File naming settings are edited in the web UI at `/settings/library`.
Templates use tokens wrapped in braces, for example
`{movie_title} ({release_year}) {quality_full}`.

When typing inside a template token, the UI shows an autocomplete list
fuzzy-filtered by parameter name. Each suggestion displays the parameter and an
example value. Press Up or Down to move through the filtered suggestions; after
one second, the highlighted row shows the parameter description in a tooltip.
Press Enter or Tab to insert the highlighted parameter.

Season and episode numbers expose padded variants such as `{season:0}`,
`{season:00}`, `{episode:0}`, `{episode:00}`, and `{episode:000}`.

## Database Workflow

The application applies schema migrations and production defaults on startup.
Development-only database cleanup, reset, and local seed application live outside
the server command:

```sh
make db-clean
make db-reset
make db-seed-local
```

`make db-reset` drops and recreates the `app` schema, runs migrations, applies
tracked defaults, applies tracked development defaults, and then tries the
gitignored `scripts/seeds/dev.local.sql`. Missing or invalid local seed files
are skipped with a warning. Destructive reset commands only run against local
database hosts unless `ALLOW_REMOTE_DEV_DB_RESET=true` is set.

The application also applies River's job schema migrations on startup. To run
them manually without starting the server:

```sh
make river-migrate
```

## Storage Access

Application storage is being converted from handwritten pgx to `sqlc` behind
the `internal/storage.SettingsStore` facade. Converted query files live under
`internal/storage/queries`, with generated code committed under
`internal/storage/generated`.

Storage changes should follow
[`docs/adr/0001-storage-access-strategy.md`](docs/adr/0001-storage-access-strategy.md):
keep existing pgx code stable, make transaction ownership explicit, and only add
generated storage code behind storage wrappers.

Regenerate sqlc storage artifacts after editing schema or storage queries:

```sh
make sqlc-generate
```

Verify committed sqlc artifacts without rewriting them:

```sh
make verify-sqlc-generated
```

## Quality Baseline

- `gofmt` is the Go formatter.
- Go code stays in `internal` until there is a proven public package boundary.
- Svelte code uses Svelte 5 syntax and `svelte-check`.
- Generated files are committed only after regenerating from the contract.
- Backend API changes start at OpenAPI, then regenerate Go and TypeScript.

Useful development assistance found during setup:

- Official Svelte docs MCP: use for SvelteKit/Svelte 5 docs and autofixes.
- Browser/Playwright skills: use once the app has meaningful UI flows.
- GitHub app tools: useful after the repository is pushed and PRs/checks exist.
- Candidate Go skills to consider installing later:
  `samber/cc-skills-golang@golang-code-style`,
  `samber/cc-skills-golang@golang-error-handling`,
  `samber/cc-skills-golang@golang-testing`,
  `samber/cc-skills-golang@golang-security`, and
  `samber/cc-skills-golang@golang-performance`.

## Next Feature Slice

Start with persisted local authentication and app settings, then add indexer and
download-client configuration. That gives the UI a real protected workflow and
sets up the first end-to-end search/download/import path.
