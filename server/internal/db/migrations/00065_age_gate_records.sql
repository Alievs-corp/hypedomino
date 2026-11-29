-- +goose Up
create table age_gate_records (
    id bigint generated always as identity primary key,
    account_id uuid not null references accounts (id),
    birth_year smallint not null check (birth_year >= 1900),
    birth_month smallint not null check (birth_month between 1 and 12),
    country text check (country ~ '^[A-Z]{2}$'),
    min_account_age smallint not null check (min_account_age between 0 and 21),
    recorded_at timestamptz not null
);
create index age_gate_records_account_idx on age_gate_records (account_id, recorded_at);

-- +goose Down
drop table age_gate_records;
