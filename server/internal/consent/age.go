package consent

import (
	"context"

	"github.com/Alievs-corp/hypedomino/server/internal/privacy"
)

func (s *Store) RecordAge(ctx context.Context, account string, result privacy.AgeResult) error {
	_, err := s.pool.Exec(ctx, `insert into age_gate_records (account_id, birth_year, birth_month, country, min_account_age, recorded_at)
		select $1::uuid, $2::smallint, $3::smallint, nullif($4::text, ''), $5::smallint, $6::timestamptz
		where not exists (select 1 from (select birth_year, birth_month from age_gate_records where account_id = $1 order by recorded_at desc, id desc limit 1) latest
			where latest.birth_year = $2 and latest.birth_month = $3)`,
		account, result.Birth.Year, result.Birth.Month, result.Country, result.MinAccountAge, result.At)
	return err
}
