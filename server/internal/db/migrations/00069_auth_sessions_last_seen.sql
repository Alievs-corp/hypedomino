-- +goose Up
create index auth_sessions_last_seen_idx on auth_sessions (last_seen_at);

-- +goose Down
drop index auth_sessions_last_seen_idx;
