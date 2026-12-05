-- +goose Up
alter table purchases
    add column price_micros bigint check (price_micros >= 0),
    add column currency text check (currency ~ '^[A-Z]{3}$'),
    add constraint purchases_price_currency_check check ((price_micros is null) = (currency is null));

-- +goose Down
alter table purchases
    drop column currency,
    drop column price_micros;
