-- +goose Up
alter table push_devices add column time_zone text not null default '';

-- +goose Down
alter table push_devices drop column time_zone;
