package backupdb

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
)

// TestFreshDefaults checks this against a newly migrated, seeded database.
// Compare the values themselves: startup refreshes some seed timestamps, and
// profile child rows have no timestamps to distinguish edits from defaults.
const freshDefaults = "bab318479d9d8a1160aa4b0d9295bc0b9198614ba0106d6da7d98a999e67b057"

var seedDigestSQL = func() string {
	var parts []string
	for _, name := range []string{
		"custom_formats", "dlna_renderer_profile_defaults", "dlna_renderer_profiles",
		"file_delete_settings", "file_naming_settings", "indexer_search_settings",
		"languages", "log_file_settings", "media_profile_audio_targets",
		"media_profile_custom_formats", "media_profile_qualities", "media_profile_subtitle_targets",
		"media_profile_video_targets", "media_profiles", "metadata_providers",
		"quality_size_settings", "system_event_settings", "system_job_history_settings",
	} {
		parts = append(parts, `SELECT jsonb_build_array('`+name+`', to_jsonb(t)-'created_at'-'updated_at') AS entry FROM app.`+name+` t`)
	}
	// Sorting fixed-length binary hashes makes the result independent of row
	// order and database collation. No settings values leave PostgreSQL.
	return `SELECT encode(sha256(string_agg(digest, ''::bytea ORDER BY digest)), 'hex')
		FROM (SELECT sha256(convert_to(entry::text,'UTF8')) AS digest
		FROM (` + strings.Join(parts, " UNION ALL ") + `) AS entries) AS hashes`
}()

// A temporary administrator and startup events, schedules and DLNA identity
// are expected. Guard every independent source of user data as well as the
// seed values, even if an administrator reset the setup flag.
var canRestoreSQL = `SELECT CASE WHEN
	EXISTS (SELECT FROM app.setup_state WHERE singleton AND NOT completed AND steps='[]')
	AND (SELECT count(*) FROM app.users) <= 1
	AND NOT EXISTS (SELECT FROM app.users WHERE role <> 'admin' OR updated_at <> created_at)
	AND NOT EXISTS (SELECT FROM app.media_items)
	AND NOT EXISTS (SELECT FROM app.library_folders)
	AND NOT EXISTS (SELECT FROM app.media_requests)
	AND NOT EXISTS (SELECT FROM app.media_file_history)
	AND NOT EXISTS (SELECT FROM app.download_activity)
	AND NOT EXISTS (SELECT FROM app.import_attempts)
	AND NOT EXISTS (SELECT FROM app.path_mappings)
	AND NOT EXISTS (SELECT FROM app.tags)
	AND NOT EXISTS (SELECT FROM app.indexer_proxies)
	AND NOT EXISTS (SELECT FROM app.indexers)
	AND NOT EXISTS (SELECT FROM app.download_clients)
	AND NOT EXISTS (SELECT FROM app.subtitle_providers)
	AND NOT EXISTS (SELECT FROM app.discover_blacklist)
	AND NOT EXISTS (SELECT FROM app.indexer_search_history)
	AND NOT EXISTS (SELECT FROM app.metadata_search_history)
	AND NOT EXISTS (SELECT FROM app.dlna_renderer_device_overrides)
	AND NOT EXISTS (SELECT FROM app.dlna_settings WHERE updated_at <> created_at OR enabled
		OR NOT media_renderer_enabled OR friendly_name <> 'Mema' OR interfaces <> '{}'
		OR allowed_cidrs <> '{10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,127.0.0.0/8,::1/128,fc00::/7,fe80::/10}'
		OR announce_interval_seconds <> 1800 OR NOT transcode_enabled OR NOT thumbnails_enabled
		OR NOT subtitles_enabled OR default_renderer_profile <> 'generic')
	AND NOT EXISTS (SELECT FROM app.system_job_schedules WHERE NOT automatic OR
		(id,interval_seconds,paused) NOT IN (('rss_sync',900,false), ('download_activity_sync',15,false),
			('release_blocklist_cleanup',3600,false), ('subtitle_retry',21600,false),
			('media_refresh',86400,false), ('media_fulfillment',21600,true)))
	AND NOT EXISTS (SELECT FROM app.system_job_executions
		WHERE classification='one_shot' AND finalized_at IS NULL)
	THEN coalesce((` + seedDigestSQL + `)=$1, false) ELSE false END`

func canRestore(ctx context.Context, db interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}) (bool, error) {
	var ok bool
	err := db.QueryRow(ctx, canRestoreSQL, freshDefaults).Scan(&ok)
	return ok, err
}

func (d *Database) CanRestore(ctx context.Context) (bool, error) {
	return canRestore(ctx, d.pool)
}
