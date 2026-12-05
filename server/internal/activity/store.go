package activity

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Record(ctx context.Context, visits []Visit) error {
	if len(visits) == 0 {
		return nil
	}
	days := make([]string, len(visits))
	accounts := make([]string, len(visits))
	for i, v := range visits {
		days[i], accounts[i] = date(v.Day), v.Account
	}
	_, err := s.pool.Exec(ctx, `insert into activity_days (day, account_id)
		select v.day, v.account from unnest($1::date[], $2::uuid[]) as v(day, account)
		join accounts a on a.id = v.account
		on conflict do nothing`, days, accounts)
	return err
}

func (s *Store) Purge(ctx context.Context, before time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, `with counted as (
		insert into activity_daily (day, accounts) select day, count(*) from activity_days where day < $1::date group by day on conflict (day) do nothing
	)
	delete from activity_days where day < $1::date`, date(before))
	return tag.RowsAffected(), err
}

func date(t time.Time) string {
	return t.UTC().Format(time.DateOnly)
}
