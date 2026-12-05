-- +goose Up
alter table analytics_events
    add column platform text not null default '' check (platform in ('', 'android', 'ios')),
    add column app_version text not null default '';

create table analytics_daily (
    day date not null,
    name text not null,
    label text not null,
    platform text not null,
    app_version text not null,
    events bigint not null,
    value_sum bigint not null,
    analytics_id_count bigint not null,
    primary key (day, name, label, platform, app_version)
);

create table activity_daily (
    day date primary key,
    accounts bigint not null
);

-- +goose Down
drop table activity_daily;
drop table analytics_daily;
alter table analytics_events
    drop column app_version,
    drop column platform;
