-- +goose Up
create table sign_in_networks (
    network_hash bytea not null,
    account_id uuid not null references accounts (id),
    seen_at timestamptz not null,
    primary key (network_hash, account_id)
);
create index sign_in_networks_account_idx on sign_in_networks (account_id);
create index sign_in_networks_seen_idx on sign_in_networks (seen_at);
create index auth_sessions_device_idx on auth_sessions (device_id, last_seen_at);

-- +goose Down
drop index auth_sessions_device_idx;
drop table sign_in_networks;
