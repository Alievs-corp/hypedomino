-- +goose Up
create table activity_days (
    day date not null,
    account_id uuid not null references accounts (id),
    primary key (day, account_id)
);
create index activity_days_account_idx on activity_days (account_id);

-- +goose Down
drop table activity_days;
