# Subtitle provider support

After setup, open **Settings → Subtitles → Add subtitle provider**. Choose a
supported service, enter its required credentials and use **Test configuration**.
For example, OpenSubtitles.com needs an API key. Keep secrets in the password,
API key and cookie fields. Names and base URLs are visible in settings.

Use a profile with subtitle targets for the languages and formats you want.
A successful test checks the provider connection. A title can still have no
results, require a particular media identifier, or need a current membership.
Check the account and credentials for HTTP 401 or 403, wait before retrying
HTTP 429 and check the endpoint or provider availability for HTTP 5xx.

## First preview audit

The generated catalog has 59 entries. When `APP_ENV` is anything other than
`development`, the catalog and configured provider lists show only the 56
providers with application support. The development picker includes three
additional entries.

| Entries | Status | What Mema allows |
| --- | --- | --- |
| 56 online or local services | Supported | Configure, test, enable, search and download when their prerequisites are met. |
| Mock | Supported in development | Generate local fixture subtitles without calling an external service. |
| Whisper | Catalog only | Audio extraction is unavailable in the application. Installing FFmpeg alone cannot enable it. |
| Subs4Free | Catalog only | The upstream is flagged as broken. The download flow needs verification before enabling it. |

No provider is configuration-only in this release. The legacy `opensubtitles`
key maps to `opensubtitlescom` and does not create another picker entry.
A registration without catalog approval, or a supported entry without an
installed adapter, cannot run. A missing adapter appears as **Unsupported**
in development.

These restrictions apply to disabled drafts, saved configurations and manual
and scheduled jobs. Changing from development to production leaves stored
rows intact. Unavailable entries cannot participate in searches or downloads.
In development, an old unavailable row is shown as disabled with its reason
and can be deleted. A saved mock row is usable again in development.

## Verification

Run `make verify-subtitle-catalog` to check the generated artifact against its
definitions. Run `go test ./internal/subtitles/...` for the registry, outbound
host rules and adapter fixtures. Tests use synthetic responses and a mock
transport. They do not measure live availability or validate real accounts.

The release audit checks each supported provider's default test endpoint
against the application host policy and simulates connection loss. Configuration
errors must exclude request URLs, secrets and upstream response bodies. New
adapters need fixture-backed tests for configuration, connection, search,
download, authorization failures and rate limits before being listed as supported.
