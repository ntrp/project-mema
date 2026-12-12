-- name: GetUserProfile :one
select id, username, display_name, picture_url, role, updated_at
from app.users
where id = $1;

-- name: UpdateUserProfile :one
update app.users
set display_name = $2,
    picture_url = $3,
    updated_at = now()
where id = $1
returning id, username, display_name, picture_url, role, updated_at;

-- name: GetUserTour :one
select coalesce(t.step, 1)::integer as step, coalesce(t.status, 'active')::text as status
from app.users u
left join app.user_tours t on t.user_id = u.id
where u.id = $1;

-- name: UpsertUserTour :one
insert into app.user_tours (user_id, step, status)
select id, sqlc.arg(step)::integer, sqlc.arg(status)::text
from app.users where id = sqlc.arg(user_id)
on conflict (user_id) do update
set step = excluded.step, status = excluded.status
returning step, status;
