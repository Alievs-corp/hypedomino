package kpi

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Alievs-corp/hypedomino/server/internal/analytics"
)

const (
	DefaultFunnelDays = 7
	MaxFunnelDays     = 28
)

var (
	ErrInvalidFunnelDays = errors.New("kpi: funnel days out of range")

	LoginEvents     = []string{"sign_in", "nickname_set"}
	FirstMatchKinds = []string{"ranked", "casual", "custom"}
)

type Funnel struct {
	Start        string `json:"start"`
	Installs     int64  `json:"installs"`
	Logins       int64  `json:"logins"`
	FirstMatches int64  `json:"firstMatches"`
	Purchases    int64  `json:"purchases"`
	Final        bool   `json:"final"`
}

type FunnelCount struct {
	Installs, Logins, FirstMatches, Purchases int64
}

func WeeklyFunnels(counts map[string]FunnelCount, from, end, today time.Time, funnelDays int) []Funnel {
	funnels := []Funnel{}
	window := time.Duration(funnelDays) * day
	for start := from; start.Before(end); start = start.Add(week) {
		funnel := Funnel{Start: date(start), Final: !start.Add(week + window).After(today)}
		for member := start; member.Before(start.Add(week)); member = member.Add(day) {
			count := counts[date(member)]
			funnel.Installs += count.Installs
			funnel.Logins += count.Logins
			funnel.FirstMatches += count.FirstMatches
			funnel.Purchases += count.Purchases
		}
		funnels = append(funnels, funnel)
	}
	return funnels
}

func funnelCounts(ctx context.Context, db Querier, from, end, today time.Time, funnelDays int) (map[string]FunnelCount, error) {
	rows, err := db.Query(ctx, `with installs as (
			select i.account_id, min(e.received_at) as at from analytics_events e
			join analytics_ids i on i.analytics_id = e.analytics_id where e.name = $3 group by i.account_id),
		members as (select account_id, at from installs where at >= $1 and at < $2),
		steps as (
			select m.account_id, bool_or(e.name = any($4)) as login,
				bool_or(e.name = $5 and split_part(e.label, '_', 1) = any($8) and exists (
					select 1 from match_participants p join matches r on r.id = p.match_id and r.started_at = p.started_at
					where p.account_id = m.account_id and r.ended_at = e.received_at and not r.cancelled and r.kind = any($8))) as first_match,
				bool_or(e.name = $6) as purchase
			from members m
			join analytics_ids i on i.account_id = m.account_id
			join analytics_events e on e.analytics_id = i.analytics_id
			where (e.name = any($4) or e.name = $5 or e.name = $6)
				and e.received_at >= m.at and e.received_at < least(m.at + make_interval(days => $7), $9)
			group by m.account_id)
		select (m.at at time zone 'UTC')::date, count(*),
			count(*) filter (where s.login),
			count(*) filter (where s.login and s.first_match),
			count(*) filter (where s.login and s.first_match and s.purchase)
		from members m left join steps s on s.account_id = m.account_id group by 1`,
		from, end, SessionEvent, LoginEvents, analytics.MatchEnd, analytics.PurchaseComplete, funnelDays, FirstMatchKinds, today)
	if err != nil {
		return nil, err
	}
	counts := map[string]FunnelCount{}
	var start time.Time
	var count FunnelCount
	_, err = pgx.ForEachRow(rows, []any{&start, &count.Installs, &count.Logins, &count.FirstMatches, &count.Purchases}, func() error {
		counts[date(start)] = count
		return nil
	})
	return counts, err
}
