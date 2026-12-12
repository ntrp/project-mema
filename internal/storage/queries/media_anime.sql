-- name: ListMediaProviderMappings :many
select sqlc.embed(m), array(
    select s.field from app.media_provider_selections s
    where s.media_item_id = m.media_item_id and s.mapping_id = m.id
)::text[] as selected_fields
from app.media_provider_mappings m
where m.media_item_id = $1
order by m.canonical desc, m.provider_name asc, m.entity_type asc, m.external_id asc;

-- name: UpsertMediaProviderMapping :one
insert into app.media_provider_mappings (
    id,
    media_item_id,
    season_id,
    episode_id,
    entity_type,
    provider_name,
    provider_entity_type,
    external_id,
    canonical,
    confidence,
    source,
    provider_facts
) values (
    sqlc.arg(id),
    sqlc.arg(media_item_id),
    sqlc.narg(season_id),
    sqlc.narg(episode_id),
    sqlc.arg(entity_type),
    sqlc.arg(provider_name),
    sqlc.arg(provider_entity_type),
    sqlc.arg(external_id),
    sqlc.arg(canonical)::boolean and not exists (
        select 1 from app.media_provider_mappings m
        where m.media_item_id = sqlc.arg(media_item_id)
          and m.entity_type = sqlc.arg(entity_type)
          and coalesce(m.episode_id, m.season_id, m.media_item_id)
            = coalesce(sqlc.narg(episode_id)::uuid, sqlc.narg(season_id)::uuid, sqlc.arg(media_item_id)::uuid)
          and m.canonical
    ),
    sqlc.narg(confidence),
    sqlc.arg(source)::jsonb,
    sqlc.arg(provider_facts)::jsonb
)
on conflict (
    media_item_id,
    (coalesce(season_id, '00000000-0000-0000-0000-000000000000'::uuid)),
    (coalesce(episode_id, '00000000-0000-0000-0000-000000000000'::uuid)),
    provider_name,
    provider_entity_type,
    external_id
) do update
set canonical = app.media_provider_mappings.canonical or excluded.canonical,
    confidence = excluded.confidence,
    source = excluded.source || app.media_provider_mappings.source,
    provider_facts = app.media_provider_mappings.provider_facts || excluded.provider_facts,
    updated_at = now()
returning *;

-- name: LockAnimeProviderReview :one
select media_type, content_kind from app.media_items where id = $1 for update;

-- name: GetReviewProviderMapping :one
select * from app.media_provider_mappings where media_item_id = $1 and id = $2;

-- name: ListMediaProviderSelections :many
select s.field, sqlc.embed(m)
from app.media_provider_selections s
join app.media_provider_mappings m on m.id = s.mapping_id
where s.media_item_id = $1;

-- name: SetMediaProviderSelection :exec
insert into app.media_provider_selections (media_item_id, field, mapping_id)
values ($1, $2, $3)
on conflict (media_item_id, field) do update set mapping_id = excluded.mapping_id;

-- name: ClearCanonicalMediaProvider :exec
update app.media_provider_mappings set canonical = false
where media_item_id = $1 and entity_type = 'media_item' and canonical;

-- name: SetCanonicalMediaProvider :execrows
update app.media_provider_mappings set canonical = true
where media_item_id = $1 and id = $2 and entity_type = 'media_item';

-- name: ApplyAnimeProviderSelections :exec
update app.media_items set
    external_provider = coalesce(sqlc.narg(external_provider)::text, external_provider),
    external_id = coalesce(sqlc.narg(external_id)::text, external_id),
    title = coalesce(sqlc.narg(title)::text, title),
    year = coalesce(sqlc.narg(year)::integer, year),
    release_date = coalesce(sqlc.narg(release_date)::text, release_date),
    first_air_date = coalesce(sqlc.narg(first_air_date)::text, first_air_date),
    poster_path = coalesce(sqlc.narg(poster_path)::text, poster_path),
    backdrop_path = coalesce(sqlc.narg(backdrop_path)::text, backdrop_path),
    numbering_strategy = coalesce(sqlc.narg(numbering_strategy)::text, numbering_strategy),
    updated_at = now()
where id = sqlc.arg(id);

-- name: ListMediaItemAliases :many
select a.*, (d.alias_id is not null)::boolean as disabled
from app.media_item_aliases a
left join app.disabled_media_item_aliases d on d.alias_id = a.id
where a.media_item_id = $1
order by a.alias_kind, a.alias, a.is_local desc, a.id;

-- name: UpsertMediaItemAlias :one
insert into app.media_item_aliases (
    id,
    media_item_id,
    alias,
    normalized_alias,
    language,
    alias_kind,
    provider_name,
    provider_mapping_id,
    source
) values (
    sqlc.arg(id),
    sqlc.arg(media_item_id),
    sqlc.arg(alias),
    sqlc.arg(normalized_alias),
    sqlc.narg(language),
    sqlc.arg(alias_kind),
    sqlc.narg(provider_name),
    sqlc.narg(provider_mapping_id),
    sqlc.arg(source)::jsonb
)
on conflict (
    media_item_id,
    normalized_alias,
    alias_kind,
    (coalesce(language, '')),
    (coalesce(provider_name, ''))
) where not is_local do update
set alias = excluded.alias,
    provider_mapping_id = coalesce(excluded.provider_mapping_id, app.media_item_aliases.provider_mapping_id),
    source = app.media_item_aliases.source || excluded.source,
    updated_at = now()
returning *;

-- name: LockMediaForAliases :one
select content_kind from app.media_items where id = $1 for update;

-- name: LockMediaAlias :one
select is_local from app.media_item_aliases where media_item_id = $1 and id = $2 for update;

-- name: InsertLocalMediaAlias :exec
insert into app.media_item_aliases
    (media_item_id, id, is_local, alias, normalized_alias, language, alias_kind, source)
values ($1, $2, true, $3, $4, $5, $6, '{"source":"local"}');

-- name: UpdateLocalMediaAlias :exec
update app.media_item_aliases
set alias = $3, normalized_alias = $4, language = $5, alias_kind = $6, updated_at = now()
where media_item_id = $1 and id = $2 and is_local;

-- name: DeleteLocalMediaAlias :exec
delete from app.media_item_aliases
where media_item_id = $1 and id = $2 and is_local;

-- name: DisableMediaAlias :exec
insert into app.disabled_media_item_aliases (alias_id)
values ($1) on conflict do nothing;

-- name: EnableMediaAlias :exec
delete from app.disabled_media_item_aliases where alias_id = $1;

-- name: ListEpisodeNumberOverrides :many
select e.season_id, o.*
from app.media_episode_number_overrides o
join app.media_episodes e on e.id = o.episode_id
where e.media_item_id = $1
order by e.season_number, e.episode_number;

-- name: LockEpisodeForNumberOverride :one
select e.id from app.media_episodes e
join app.media_seasons s on s.id = e.season_id and s.media_item_id = e.media_item_id
where e.media_item_id = sqlc.arg(media_item_id)
    and e.season_id = sqlc.arg(season_id)
    and e.id = sqlc.arg(episode_id)
for update of s, e;

-- name: SetEpisodeNumberOverride :exec
insert into app.media_episode_number_overrides
    (episode_id, season_number, episode_number, absolute_number, note)
values ($1, $2, $3, $4, $5)
on conflict (episode_id) do update set
    season_number = excluded.season_number,
    episode_number = excluded.episode_number,
    absolute_number = excluded.absolute_number,
    note = excluded.note;

-- name: ClearEpisodeNumberOverride :exec
delete from app.media_episode_number_overrides where episode_id = $1;

-- name: ListMediaEpisodeNumbering :many
select *
from app.media_episode_numbering
where media_item_id = $1
order by provider_name asc, numbering_scheme asc, season_number asc, episode_number asc, absolute_number asc;

-- name: UpsertMediaEpisodeNumbering :one
insert into app.media_episode_numbering (
    id,
    media_item_id,
    season_id,
    episode_id,
    provider_name,
    numbering_scheme,
    season_number,
    episode_number,
    absolute_number,
    source
) values (
    sqlc.arg(id),
    sqlc.arg(media_item_id),
    sqlc.narg(season_id),
    sqlc.arg(episode_id),
    sqlc.arg(provider_name),
    sqlc.arg(numbering_scheme),
    sqlc.narg(season_number),
    sqlc.narg(episode_number),
    sqlc.narg(absolute_number),
    sqlc.arg(source)::jsonb
)
on conflict (episode_id, provider_name, numbering_scheme) do update
set season_id = excluded.season_id,
    season_number = excluded.season_number,
    episode_number = excluded.episode_number,
    absolute_number = excluded.absolute_number,
    source = excluded.source,
    updated_at = now()
returning *;
