-- +goose Up
alter table matches drop constraint matches_kind_check;
alter table matches add constraint matches_kind_check
    check (kind in ('ranked', 'casual', 'custom', 'training'));

-- +goose Down
delete from match_events e using matches m where e.match_id = m.id and e.started_at = m.started_at and m.kind = 'training';
delete from match_participants p using matches m where p.match_id = m.id and p.started_at = m.started_at and m.kind = 'training';
delete from matches where kind = 'training';
alter table matches drop constraint matches_kind_check;
alter table matches add constraint matches_kind_check
    check (kind in ('ranked', 'casual', 'custom'));
