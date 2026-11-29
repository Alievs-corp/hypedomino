-- +goose Up
alter table consent_records drop constraint consent_records_purpose_check;
alter table consent_records add constraint consent_records_purpose_check
    check (purpose in ('analytics', 'diagnostics', 'promotional_push', 'terms'));
alter table consent_records drop constraint consent_records_source_check;
alter table consent_records add constraint consent_records_source_check
    check (source in ('first_launch', 'settings', 'sign_in'));

-- +goose Down
delete from consent_records where purpose = 'terms' or source = 'sign_in';
alter table consent_records drop constraint consent_records_source_check;
alter table consent_records add constraint consent_records_source_check
    check (source in ('first_launch', 'settings'));
alter table consent_records drop constraint consent_records_purpose_check;
alter table consent_records add constraint consent_records_purpose_check
    check (purpose in ('analytics', 'diagnostics', 'promotional_push'));
