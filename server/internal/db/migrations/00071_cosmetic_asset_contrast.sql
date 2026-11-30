-- +goose Up
alter table cosmetic_assets add column contrast jsonb;

-- +goose Down
alter table cosmetic_assets drop column contrast;
