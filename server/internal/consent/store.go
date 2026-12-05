package consent

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Alievs-corp/hypedomino/server/internal/push"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (s *Store) Choices(ctx context.Context, account string) (Choices, error) {
	return latest(ctx, s.pool, account)
}

func (s *Store) Granted(ctx context.Context, account string, purpose Purpose) (bool, error) {
	choices, err := s.Choices(ctx, account)
	return choices.Of(purpose), err
}

func (s *Store) Save(ctx context.Context, account string, change Change, now time.Time) (Choices, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Choices{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `select 1 from accounts where id = $1 for no key update`, account); err != nil {
		return Choices{}, err
	}
	current, err := latest(ctx, tx, account)
	if err != nil {
		return Choices{}, err
	}
	next := current.With(change)
	changed := current.Changed(next)
	if len(changed) == 0 {
		return current, nil
	}
	if change.PolicyVersion == "" || change.AppVersion == "" {
		return Choices{}, ErrContext
	}
	for _, purpose := range changed {
		if _, err := tx.Exec(ctx, `insert into consent_records (account_id, purpose, granted, policy_version, source, app_version, recorded_at)
			values ($1, $2, $3, $4, 'settings', $5, $6)`, account, string(purpose), next.Of(purpose), change.PolicyVersion, change.AppVersion, now); err != nil {
			return Choices{}, err
		}
	}
	return next, tx.Commit(ctx)
}

func (s *Store) Record(ctx context.Context, account string) (Record, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return Record{}, err
	}
	defer tx.Rollback(ctx)
	choices, err := latest(ctx, tx, account)
	if err != nil {
		return Record{}, err
	}
	record := Record{Choices: choices}
	err = tx.QueryRow(ctx, `select
		coalesce((select policy_version from consent_records where account_id = $1 and purpose = $2 order by recorded_at desc, id desc limit 1), ''),
		coalesce((select policy_version from consent_records where account_id = $1 and purpose = $3 order by recorded_at desc, id desc limit 1), '')`,
		account, string(PrivacyPolicy), string(Terms)).Scan(&record.PolicyVersion, &record.TermsVersion)
	return record, err
}

func (s *Store) SaveFirstLaunch(ctx context.Context, account string, first FirstLaunch, now time.Time) (Choices, error) {
	if len(first.Choices) == 0 && first.TermsVersion == "" && first.PolicyVersion == "" {
		return s.Choices(ctx, account)
	}
	if first.AppVersion == "" || (len(first.Choices) > 0 && first.PolicyVersion == "") {
		return Choices{}, ErrContext
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Choices{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `select 1 from accounts where id = $1 for no key update`, account); err != nil {
		return Choices{}, err
	}
	if err := accept(ctx, tx, account, Terms, first.TermsVersion, first, now); err != nil {
		return Choices{}, err
	}
	if err := accept(ctx, tx, account, PrivacyPolicy, first.PolicyVersion, first, now); err != nil {
		return Choices{}, err
	}
	if err := recordFirstChoices(ctx, tx, account, first, now); err != nil {
		return Choices{}, err
	}
	choices, err := latest(ctx, tx, account)
	if err != nil {
		return Choices{}, err
	}
	return choices, tx.Commit(ctx)
}

func accept(ctx context.Context, tx pgx.Tx, account string, purpose Purpose, version string, first FirstLaunch, now time.Time) error {
	if version == "" {
		return nil
	}
	_, err := tx.Exec(ctx, `insert into consent_records (account_id, purpose, granted, policy_version, source, app_version, recorded_at)
		select $1::uuid, $2::text, true, $3::text, $4::text, $5::text, $6::timestamptz
		where (select policy_version from consent_records where account_id = $1 and purpose = $2 order by recorded_at desc, id desc limit 1) is distinct from $3`,
		account, string(purpose), version, first.RecordSource(), first.AppVersion, now)
	return err
}

func recordFirstChoices(ctx context.Context, tx pgx.Tx, account string, first FirstLaunch, now time.Time) error {
	if len(first.Choices) == 0 {
		return nil
	}
	var recorded bool
	if err := tx.QueryRow(ctx, `select exists (select 1 from consent_records where account_id = $1 and purpose not in ('terms', 'privacy_policy') and policy_version = $2)`, account, first.PolicyVersion).Scan(&recorded); err != nil {
		return err
	}
	if recorded {
		return nil
	}
	for _, choice := range first.Choices {
		if _, err := tx.Exec(ctx, `insert into consent_records (account_id, purpose, granted, policy_version, source, app_version, recorded_at)
			values ($1, $2, $3, $4, $5, $6, $7)`, account, string(choice.Purpose), choice.Granted, first.PolicyVersion, first.RecordSource(), first.AppVersion, now); err != nil {
			return err
		}
	}
	return applyPromotional(ctx, tx, account, first, now)
}

func applyPromotional(ctx context.Context, tx pgx.Tx, account string, first FirstLaunch, now time.Time) error {
	granted, chosen := first.Promotional()
	if !chosen {
		return nil
	}
	_, err := tx.Exec(ctx, `insert into push_settings (account_id, gameplay, promotional, updated_at) values ($1, $2, $3, $4)
		on conflict (account_id) do update set promotional = excluded.promotional, updated_at = excluded.updated_at`,
		account, push.DefaultSettings.Gameplay, granted, now)
	return err
}

func latest(ctx context.Context, q querier, account string) (Choices, error) {
	rows, err := q.Query(ctx, `select distinct on (purpose) purpose, granted from consent_records
		where account_id = $1 and purpose in ('analytics', 'diagnostics') order by purpose, recorded_at desc, id desc`, account)
	if err != nil {
		return Choices{}, err
	}
	defer rows.Close()
	var choices Choices
	for rows.Next() {
		var purpose string
		var granted bool
		if err := rows.Scan(&purpose, &granted); err != nil {
			return Choices{}, err
		}
		choices.set(Purpose(purpose), granted)
	}
	return choices, rows.Err()
}
