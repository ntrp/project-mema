-- name: ListQualitySizeSettings :many
select
    quality_id,
    minimum_size_mb_per_minute,
    preferred_size_mb_per_minute,
    maximum_size_mb_per_minute,
    created_at,
    updated_at
from app.quality_size_settings;

-- name: UpsertQualitySizeSettings :exec
insert into app.quality_size_settings (
    quality_id,
    minimum_size_mb_per_minute,
    preferred_size_mb_per_minute,
    maximum_size_mb_per_minute
)
select
    incoming.quality_id,
    incoming.minimum_size_mb_per_minute,
    incoming.preferred_size_mb_per_minute,
    incoming.maximum_size_mb_per_minute
from jsonb_to_recordset(sqlc.arg(settings)::jsonb) as incoming(
    quality_id text,
    minimum_size_mb_per_minute numeric,
    preferred_size_mb_per_minute numeric,
    maximum_size_mb_per_minute numeric
)
on conflict (quality_id) do update
set minimum_size_mb_per_minute = excluded.minimum_size_mb_per_minute,
    preferred_size_mb_per_minute = excluded.preferred_size_mb_per_minute,
    maximum_size_mb_per_minute = excluded.maximum_size_mb_per_minute,
    updated_at = now()
where sqlc.arg(overwrite)::boolean;
