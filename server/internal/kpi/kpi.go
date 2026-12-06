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
	ErrInvalidEnd   = errors.New("kpi: end after today")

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

type EventDay struct {
	Day    string `json:"day"`
	Name   string `json:"name"`
	Events int64  `json:"events"`
}

type Report struct {
	From           string       `json:"from"`
	To             string       `json:"to"`
	AggregateDays  []string     `json:"aggregateDays"`
	Matches        []MatchDay   `json:"matches"`
	ActiveAccounts []ActiveDay  `json:"activeAccounts"`
	Events         []EventDay   `json:"events"`
	DailyCohorts   []Cohort     `json:"dailyCohorts"`
	WeeklyCohorts  []Cohort     `json:"weeklyCohorts"`
	FunnelDays     int          `json:"funnelDays"`
	WeeklyFunnels  []Funnel     `json:"weeklyFunnels"`
	Revenue        []RevenueDay `json:"revenue"`
}

func Build(ctx context.Context, db Querier, now, end time.Time, weeks, funnelDays int) (Report, error) {
	if weeks < 1 || weeks > MaxWeeks {
		return Report{}, ErrInvalidWeeks
	}
	if funnelDays < 1 || funnelDays > MaxFunnelDays {
		return Report{}, ErrInvalidFunnelDays
	}
	today := matchreward.EconomyDay(now)
	if end.IsZero() {
		end = today
	}
	end = matchreward.EconomyDay(end)
	if end.After(today) {
		return Report{}, ErrInvalidEnd
	}
	from := WeekStart(end).Add(-time.Duration(weeks-1) * week)
	report := Report{From: date(from), To: date(end), FunnelDays: funnelDays}
	aggregated, err := aggregateDays(ctx, db, from, end)
	if err != nil {
		return report, err
	}
	report.AggregateDays = AggregateDayList(aggregated, from, end)
	matches, err := completedMatches(ctx, db, from, end)
	if err != nil {
		return report, err
	}
	report.Matches = matches
	accounts, err := activeAccounts(ctx, db, from, end)
	if err != nil {
		return report, err
	}
	report.ActiveAccounts = ActiveDays(matches, accounts, from, end)
	if report.Events, err = eventCounts(ctx, db, from, end); err != nil {
		return report, err
	}
	revenue, err := revenueSums(ctx, db, from, end)
	if err != nil {
		return report, err
	}
	report.Revenue = RevenueDays(revenue, accounts)
	counts, err := cohortCounts(ctx, db, from, end)
	if err != nil {
		return report, err
	}
	report.DailyCohorts = WithRawRows(DailyCohorts(counts, from, end, today), cohortStart, 1, aggregated)
	report.WeeklyCohorts = WithRawRows(WeeklyCohorts(counts, from, end, today), cohortStart, 7, aggregated)
	funnels, err := funnelCounts(ctx, db, from, end, today, funnelDays)
	if err != nil {
		return report, err
	}
	report.WeeklyFunnels = WithRawRows(WeeklyFunnels(funnels, from, end, today, funnelDays), funnelStart, 7, aggregated)
	return report, nil
}

func cohortStart(cohort Cohort) string { return cohort.Start }

func funnelStart(funnel Funnel) string { return funnel.Start }

func WithRawRows[T any](rows []T, start func(T) string, days int, aggregated map[string]bool) []T {
	kept := make([]T, 0, len(rows))
	for _, row := range rows {
		if !coversAggregateDay(start(row), days, aggregated) {
			kept = append(kept, row)
		}
	}
	return kept
}

func coversAggregateDay(start string, days int, aggregated map[string]bool) bool {
	first, err := time.Parse(time.DateOnly, start)
	if err != nil {
		return false
	}
	for offset := range days {
		if aggregated[date(first.Add(time.Duration(offset)*day))] {
			return true
		}
	}
	return false
}

func AggregateDayList(aggregated map[string]bool, from, end time.Time) []string {
	days := []string{}
	for start := from; start.Before(end); start = start.Add(day) {
		if aggregated[date(start)] {
			days = append(days, date(start))
		}
	}
	return days
}

func aggregateDays(ctx context.Context, db Querier, from, end time.Time) (map[string]bool, error) {
	rows, err := db.Query(ctx, `select day from activity_daily where day >= $1::date and day < $2::date
		union select day from analytics_daily where day >= $1::date and day < $2::date`, date(from), date(end))
	if err != nil {
		return nil, err
	}
	aggregated := map[string]bool{}
	var counted time.Time
	_, err = pgx.ForEachRow(rows, []any{&counted}, func() error {
		aggregated[date(counted)] = true
		return nil
	})
	return aggregated, err
}

func eventCounts(ctx context.Context, db Querier, from, end time.Time) ([]EventDay, error) {
	rows, err := db.Query(ctx, `with counted as (select distinct day from analytics_daily where day >= $1::date and day < $2::date)
		select day, name, sum(events)::bigint from (
			select day, name, events from analytics_daily where day >= $1::date and day < $2::date
			union all
			select (received_at at time zone 'UTC')::date, name, count(*) from analytics_events
			where received_at >= $3 and received_at < $4 and (received_at at time zone 'UTC')::date not in (select day from counted)
			group by 1, 2) e
		group by 1, 2 order by 1, 2`, date(from), date(end), from, end)
	if err != nil {
		return nil, err
	}
	events := []EventDay{}
	var counted time.Time
	var event EventDay
	_, err = pgx.ForEachRow(rows, []any{&counted, &event.Name, &event.Events}, func() error {
		event.Day = date(counted)
		events = append(events, event)
		return nil
	})
	return events, err
}

func WeekStart(economyDay time.Time) time.Time {
	sinceMonday := (int(economyDay.Weekday()) + 6) % 7
	return economyDay.Add(-time.Duration(sinceMonday) * day)
}

type CohortCount struct {
	Size, D1, D7 int64
}

func DailyCohorts(counts map[string]CohortCount, from, end, today time.Time) []Cohort {
	cohorts := []Cohort{}
	for start := from; start.Before(end); start = start.Add(day) {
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

func WeeklyCohorts(counts map[string]CohortCount, from, end, today time.Time) []Cohort {
	cohorts := []Cohort{}
	for start := from; start.Before(end); start = start.Add(week) {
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

func activeAccounts(ctx context.Context, db Querier, from, end time.Time) (map[string]int64, error) {
	rows, err := db.Query(ctx, `select day, accounts from activity_daily where day >= $1::date and day < $2::date
		union all
		select day, count(*) from activity_days where day >= $1::date and day < $2::date
			and day not in (select day from activity_daily where day >= $1::date and day < $2::date)
		group by day`, date(from), date(end))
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
