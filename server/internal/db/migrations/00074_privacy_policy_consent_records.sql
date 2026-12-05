-- +goose Up
alter table consent_records drop constraint consent_records_purpose_check;
alter table consent_records add constraint consent_records_purpose_check
    check (purpose in ('analytics', 'diagnostics', 'promotional_push', 'terms', 'privacy_policy'));

-- +goose Down
delete from consent_records where purpose = 'privacy_policy';
alter table consent_records drop constraint consent_records_purpose_check;
alter table consent_records add constraint consent_records_purpose_check
    check (purpose in ('analytics', 'diagnostics', 'promotional_push', 'terms'));
