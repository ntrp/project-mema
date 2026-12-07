-- name: GetSetupState :one
select not exists (select 1 from app.users) as bootstrap_required, completed, steps
from app.setup_state
where singleton;

-- name: GetSetupStateForUpdate :one
select not exists (select 1 from app.users) as bootstrap_required, completed, steps
from app.setup_state
where singleton
for update;

-- name: IsSetupCompleted :one
select completed and exists (select 1 from app.users) from app.setup_state where singleton;

-- name: SaveSetupAttempt :one
update app.setup_state
set steps = sqlc.arg(checked_steps)::jsonb,
    completed = sqlc.arg(passed)::boolean
where singleton
returning completed, steps;

-- name: ResetSetupState :execrows
update app.setup_state set completed = false, steps = default where singleton;

-- name: CreateBootstrapAdmin :execrows
insert into app.users (id, username, password_hash, role)
select $1, $2, $3, 'admin'
where not exists (select 1 from app.users);
