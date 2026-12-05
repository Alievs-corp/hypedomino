package kpi

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Alievs-corp/hypedomino/server/internal/matchreward"
	"github.com/Alievs-corp/hypedomino/server/internal/rules"
)

const (
	SessionEvent = "app_open"
	TotalMatches = "total"
	DefaultWeeks = 4
	MaxWeeks     = 13

	day  = 24 * time.Hour
	week = 7 * day
)

var (
	ErrInvalidWeeks = errors.New("kpi: weeks out of range")

	Modes = []string{rules.Mode1v1.String(), rules.Mode2v2.String()}
)

type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

type MatchDay struct {
	Day       string `json:"day"`
	Mode      string `json:"mode"`
	Completed int64  `json:"completed"`
}

type Cohort struct {
	Start string `json:"start"`
	Size  int64  `json:"size"`
	D1    *int64 `json:"d1"`
	D7    *int64 `json:"d7"`
}

type ActiveDay struct {
	Day               string             `json:"day"`
	Accounts          int64              `json:"accounts"`
	MatchesPerAccount map[string]float64 `json:"matchesPerAccount"`
}

type Report struct {
	From           string       `json:"from"`
	To             string       `json:"to"`
	Matches        []MatchDay   `json:"matches"`
	ActiveAccounts []ActiveDay  `json:"activeAccounts"`
	DailyCohorts   []Cohort     `json:"dailyCohorts"`
	WeeklyCohorts  []Cohort     `json:"weeklyCohorts"`
	FunnelDays     int          `json:"funnelDays"`
	WeeklyFunnels  []Funnel     `json:"weeklyFunnels"`
	Revenue        []RevenueDay `json:"revenue"`
}

func Build(ctx context.Context, db Querier, now time.Time, weeks, funnelDays int) (Report, error) {
	if weeks < 1 || weeks > MaxWeeks {
		return Report{}, ErrInvalidWeeks
	}
	if funnelDays < 1 || funnelDays > MaxFunnelDays {
		return Report{}, ErrInvalidFunnelDays
	}
	today := matchreward.EconomyDay(now)
	from := WeekStart(today).Add(-time.Duration(weeks-1) * week)
	report := Report{From: date(from), To: date(today), FunnelDays: funnelDays}
	matches, err := completedMatches(ctx, db, from, today)
	if err != nil {
		return report, err
	}
	report.Matches = matches
	accounts, err := activeAccounts(ctx, db, from, today)
	if err != nil {
		return report, err
	}
	report.ActiveAccounts = ActiveDays(matches, accounts, from, today)
	revenue, err := revenueSums(ctx, db, from, today)
	if err != nil {
		return report, err
	}
	report.Revenue = RevenueDays(revenue, accounts)
	counts, err := cohortCounts(ctx, db, from, today)
	if err != nil {
		return report, err
	}
	report.DailyCohorts = DailyCohorts(counts, from, today)
	report.WeeklyCohorts = WeeklyCohorts(counts, from, today)
	funnels, err := funnelCounts(ctx, db, from, today, funnelDays)
	if err != nil {
		return report, err
	}
	report.WeeklyFunnels = WeeklyFunnels(funnels, from, today, funnelDays)
	return report, nil
}

func WeekStart(economyDay time.Time) time.Time {
	sinceMonday := (int(economyDay.Weekday()) + 6) % 7
	return economyDay.Add(-time.Duration(sinceMonday) * day)
}

type CohortCount struct {
	Size, D1, D7 int64
}

func DailyCohorts(counts map[string]CohortCount, from, today time.Time) []Cohort {
	cohorts := []Cohort{}
	for start := from; start.Before(today); start = start.Add(day) {
		count := counts[date(start)]
		cohorts = append(cohorts, Cohort{
			Start: date(start),
			Size:  count.Size,
			D1:    measured(count.D1, start.Add(day), today),
			D7:    measured(count.D7, start.Add(7*day), today),
		})
	}
	return cohorts
}

func WeeklyCohorts(counts map[string]CohortCount, from, today time.Time) []Cohort {
	cohorts := []Cohort{}
	for start := from; start.Before(today); start = start.Add(week) {
		var total CohortCount
		for member := start; member.Before(start.Add(week)); member = member.Add(day) {
			count := counts[date(member)]
			total.Size += count.Size
			total.D1 += count.D1
			total.D7 += count.D7
		}
		lastDay := start.Add(week - day)
		cohorts = append(cohorts, Cohort{
			Start: date(start),
			Size:  total.Size,
			D1:    measured(total.D1, lastDay.Add(day), today),
			D7:    measured(total.D7, lastDay.Add(7*day), today),
		})
	}
	return cohorts
}

func measured(retained int64, returnDay, today time.Time) *int64 {
	if !returnDay.Before(today) {
		return nil
	}
	return &retained
}

func completedMatches(ctx context.Context, db Querier, from, today time.Time) ([]MatchDay, error) {
	rows, err := db.Query(ctx, `select (ended_at at time zone 'UTC')::date, mode, count(*) from matches
		where ended_at >= $1 and ended_at < $2 and not cancelled and kind <> 'training' group by 1, 2`, from, today)
	if err != nil {
		return nil, err
	}
	completed := map[[2]string]int64{}
	var ended time.Time
	var mode string
	var count int64
	if _, err := pgx.ForEachRow(rows, []any{&ended, &mode, &count}, func() error {
		completed[[2]string{date(ended), mode}] = count
		return nil
	}); err != nil {
		return nil, err
	}
	matches := []MatchDay{}
	for start := from; start.Before(today); start = start.Add(day) {
		for _, mode := range Modes {
			matches = append(matches, MatchDay{Day: date(start), Mode: mode, Completed: completed[[2]string{date(start), mode}]})
		}
	}
	return matches, nil
}

func ActiveDays(matches []MatchDay, accounts map[string]int64, from, today time.Time) []ActiveDay {
	completed := map[string]map[string]int64{}
	for _, match := range matches {
		if completed[match.Day] == nil {
			completed[match.Day] = map[string]int64{}
		}
		completed[match.Day][match.Mode] += match.Completed
		completed[match.Day][TotalMatches] += match.Completed
	}
	days := []ActiveDay{}
	for start := from; start.Before(today); start = start.Add(day) {
		active := ActiveDay{Day: date(start), Accounts: accounts[date(start)], MatchesPerAccount: map[string]float64{}}
		if active.Accounts > 0 {
			for mode, count := range completed[active.Day] {
				active.MatchesPerAccount[mode] = math.Round(float64(count)*100/float64(active.Accounts)) / 100
			}
		}
		days = append(days, active)
	}
	return days
}

func activeAccounts(ctx context.Context, db Querier, from, today time.Time) (map[string]int64, error) {
	rows, err := db.Query(ctx, `select day, count(*) from activity_days where day >= $1::date and day < $2::date group by day`, date(from), date(today))
	if err != nil {
		return nil, err
	}
	accounts := map[string]int64{}
	var active time.Time
	var count int64
	_, err = pgx.ForEachRow(rows, []any{&active, &count}, func() error {
		accounts[date(active)] = count
		return nil
	})
	return accounts, err
}

type RevenueDay struct {
	Day          string `json:"day"`
	Currency     string `json:"currency"`
	Purchases    int64  `json:"purchases"`
	AmountMicros int64  `json:"amountMicros"`
	ArpdauMicros *int64 `json:"arpdauMicros"`
}

func RevenueDays(sums []RevenueDay, accounts map[string]int64) []RevenueDay {
	days := make([]RevenueDay, 0, len(sums))
	for _, sum := range sums {
		if active := accounts[sum.Day]; active > 0 {
			arpdau := int64(math.Round(float64(sum.AmountMicros) / float64(active)))
			sum.ArpdauMicros = &arpdau
		}
		days = append(days, sum)
	}
	return days
}

func revenueSums(ctx context.Context, db Querier, from, today time.Time) ([]RevenueDay, error) {
	rows, err := db.Query(ctx, `select (purchased_at at time zone 'UTC')::date, currency, count(*), sum(price_micros)::bigint from purchases
		where state = 'granted' and environment = 'production' and currency is not null and purchased_at >= $1 and purchased_at < $2
		group by 1, 2 order by 1, 2`, from, today)
	if err != nil {
		return nil, err
	}
	sums := []RevenueDay{}
	var purchased time.Time
	var sum RevenueDay
	_, err = pgx.ForEachRow(rows, []any{&purchased, &sum.Currency, &sum.Purchases, &sum.AmountMicros}, func() error {
		sum.Day = date(purchased)
		sums = append(sums, sum)
		return nil
	})
	return sums, err
}

func cohortCounts(ctx context.Context, db Querier, from, today time.Time) (map[string]CohortCount, error) {
	rows, err := db.Query(ctx, `with sessions as (
			select distinct i.account_id, (e.received_at at time zone 'UTC')::date as day from analytics_events e
			join analytics_ids i on i.analytics_id = e.analytics_id where e.name = $3),
		firsts as (select account_id, min(day) as day from sessions group by account_id)
		select f.day, count(*), count(d1.account_id), count(d7.account_id) from firsts f
		left join sessions d1 on d1.account_id = f.account_id and d1.day = f.day + 1
		left join sessions d7 on d7.account_id = f.account_id and d7.day = f.day + 7
		where f.day >= $1::date and f.day < $2::date group by f.day`, from, today, SessionEvent)
	if err != nil {
		return nil, err
	}
	counts := map[string]CohortCount{}
	var start time.Time
	var count CohortCount
	_, err = pgx.ForEachRow(rows, []any{&start, &count.Size, &count.D1, &count.D7}, func() error {
		counts[date(start)] = count
		return nil
	})
	return counts, err
}

func date(t time.Time) string {
	return t.UTC().Format(time.DateOnly)
}
