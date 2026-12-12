package backupdb_test

import (
	"errors"
	"testing"

	"media-manager/internal/backupdb"
	"media-manager/internal/storage"
)

func TestFreshDefaults(t *testing.T) {
	ctx := t.Context()
	db, pool := fresh(t, "temporary")
	if err := storage.EnsureSchema(ctx, pool.Config().ConnString()); err != nil {
		t.Fatal(err)
	}
	var digest string
	if err := pool.QueryRow(ctx, backupdb.SeedDigestSQL).Scan(&digest); err != nil {
		t.Fatal(err)
	}
	if digest != backupdb.ExpectedDefaults {
		t.Fatalf("review seed changes before updating freshDefaults to %q", digest)
	}
	if _, err := storage.NewSettingsStore(pool).GetDLNASettings(ctx); err != nil {
		t.Fatal(err)
	}
	execute(t, pool, `
		INSERT INTO app.system_events (id,severity,category,message)
			VALUES (gen_random_uuid(),'info','startup','started');
		INSERT INTO app.system_job_schedules (id,name,kind,queue,interval_seconds,paused)
			VALUES ('rss_sync','RSS sync','rss_sync','test',900,false),
				('media_fulfillment','Media Fulfillment','media_fulfillment','test',21600,true)`)
	if ok, err := db.CanRestore(ctx); err != nil || !ok {
		t.Fatalf("restart and startup defaults should not prevent restore: %t %v", ok, err)
	}
	execute(t, pool, "UPDATE app.system_job_schedules SET paused=false WHERE id='media_fulfillment'")
	if ok, err := db.CanRestore(ctx); err != nil || ok {
		t.Fatalf("manually enabled fulfillment schedule accepted: %t %v", ok, err)
	}
	execute(t, pool, "UPDATE app.system_job_schedules SET paused=true WHERE id='media_fulfillment'; UPDATE app.system_job_schedules SET interval_seconds=1800 WHERE id='rss_sync'")
	if ok, err := db.CanRestore(ctx); err != nil || ok {
		t.Fatalf("custom schedule accepted: %t %v", ok, err)
	}
}

func TestProtectPartiallyConfiguredTargets(t *testing.T) {
	data, _ := sample(t)
	for name, query := range map[string]string{
		"blacklist": `INSERT INTO app.discover_blacklist(id,media_type,title)
			VALUES (gen_random_uuid(),'movie','keep')`,
		"renderer override": `INSERT INTO app.dlna_renderer_device_overrides(id,renderer_uuid,profile_id,allowed)
			SELECT gen_random_uuid(),'keep',id,false FROM app.dlna_renderer_profiles LIMIT 1`,
		"indexer history": `INSERT INTO app.indexer_search_history(id,indexer_name,media_type,query,cache_hit,success,response)
			VALUES (gen_random_uuid(),'keep','movie','keep',false,true,'[]')`,
		"metadata history": `INSERT INTO app.metadata_search_history(id,provider_name,provider_type,media_type,query,cache_hit,success,response)
			VALUES (gen_random_uuid(),'keep','tmdb','movie','keep',false,true,'[]')`,
		"custom format":  "UPDATE app.custom_formats SET include_in_rename_template=NOT include_in_rename_template",
		"language":       "UPDATE app.languages SET display_name='keep' WHERE code='EN'",
		"quality order":  "DELETE FROM app.media_profile_qualities WHERE profile_id='any'",
		"file logging":   "UPDATE app.log_file_settings SET enabled=NOT enabled",
		"setup progress": `UPDATE app.setup_state SET steps='["keep"]'`,
	} {
		t.Run(name, func(t *testing.T) {
			db, pool := fresh(t, "temporary")
			execute(t, pool, query)
			if ok, err := db.CanRestore(t.Context()); err != nil || ok {
				t.Fatalf("modified target accepted: %t %v", ok, err)
			}
			if err := db.Restore(t.Context(), data); !errors.Is(err, backupdb.ErrNotEmpty) {
				t.Fatalf("restore did not reject modified target: %v", err)
			}
			checkTemporary(t, pool)
		})
	}
}
