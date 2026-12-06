package kpi_test

import (
	"context"
	"errors"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Alievs-corp/hypedomino/server/internal/db/dbtest"
	"github.com/Alievs-corp/hypedomino/server/internal/kpi"
)

func TestMain(m *testing.M) {
	os.Exit(dbtest.Main(m))
}

type fixture struct {
	t    *testing.T
	pool *pgxpool.Pool
}

func (f fixture) exec(sql string, args ...any) {
	f.t.Helper()
	if _, err := f.pool.Exec(context.Background(), sql, args...); err != nil {
		f.t.Fatal(err)
	}
}

func (f fixture) analyticsID() string {
	f.t.Helper()
	var id string
	err := f.pool.QueryRow(context.Background(), `with account as (insert into accounts default values returning id)
		insert into analytics_ids (analytics_id, account_id, first_seen_at) select gen_random_uuid(), id, now() from account returning analytics_id::text`).Scan(&id)
	if err != nil {
		f.t.Fatal(err)
	}
	return id
}

func (f fixture) anotherIDOfTheSameAccount(analyticsID string) string {
	f.t.Helper()
	var id string
	err := f.pool.QueryRow(context.Background(), `insert into analytics_ids (analytics_id, account_id, first_seen_at)
		select gen_random_uuid(), account_id, now() from analytics_ids where analytics_id = $1 returning analytics_id::text`, analyticsID).Scan(&id)
	if err != nil {
		f.t.Fatal(err)
	}
	return id
}

func (f fixture) event(analyticsID any, name string, received time.Time) {
	f.t.Helper()
	f.exec(`insert into analytics_events (analytics_id, name, label, value, client_time_ms, received_at) values ($1, $2, '', 0, 1, $3)`, analyticsID, name, received)
}

func (f fixture) match(kind, mode string, ended time.Time, cancelled bool) {
	f.t.Helper()
	f.exec(`insert into matches (id, started_at, ended_at, mode, kind, config_version, seed, cancelled) values (gen_random_uuid(), $1, $2, $3, $4, 1, 1, $5)`,
		ended.Add(-10*time.Minute), ended, mode, kind, cancelled)
}

func (f fixture) matchEnd(analyticsID, label, recordKind string, ended time.Time, cancelled bool) {
	f.t.Helper()
	f.exec(`insert into analytics_events (analytics_id, name, label, value, received_at) values ($1, 'match_end', $2, 0, $3)`, analyticsID, label, ended)
	if recordKind == "" {
		return
	}
	f.exec(`with m as (insert into matches (id, started_at, ended_at, mode, kind, config_version, seed, cancelled)
			values (gen_random_uuid(), $1, $2, '1v1', $3, 1, 1, $4) returning id, started_at)
		insert into match_participants (match_id, started_at, seat, team, account_id, result)
		select m.id, m.started_at, 0, 0, i.account_id, case when $4 then 'cancelled' else 'loss' end from m, analytics_ids i where i.analytics_id = $5`,
		ended.Add(-10*time.Minute), ended, recordKind, cancelled, analyticsID)
}

func at(text string, hour int) time.Time {
	return day(text).Add(time.Duration(hour) * time.Hour)
}

func TestTheReportCountsCompletedMatchesAndRetentionFromRawEvents(t *testing.T) {
	_, pool := dbtest.Fresh(t)
	f := fixture{t, pool}
	now := at("2026-11-21", 10)

	returnsNextDayAndAWeekLater := f.analyticsID()
	f.event(returnsNextDayAndAWeekLater, "app_open", at("2026-11-09", 23))
	f.event(returnsNextDayAndAWeekLater, "app_open", at("2026-11-09", 23))
	f.event(returnsNextDayAndAWeekLater, "app_open", at("2026-11-10", 0))
	f.event(returnsNextDayAndAWeekLater, "app_open", at("2026-11-16", 12))
	opensOnce := f.analyticsID()
	f.event(opensOnce, "app_open", at("2026-11-09", 8))
	f.event(opensOnce, "screen_view", at("2026-11-10", 8))
	returnsOnDayTwo := f.analyticsID()
	f.event(returnsOnDayTwo, "app_open", at("2026-11-12", 8))
	f.event(returnsOnDayTwo, "app_open", at("2026-11-14", 8))
	rotatesItsID := f.analyticsID()
	f.event(rotatesItsID, "app_open", at("2026-11-12", 9))
	rotated := f.anotherIDOfTheSameAccount(rotatesItsID)
	f.event(rotated, "app_open", at("2026-11-13", 9))
	f.event(rotated, "app_open", at("2026-11-19", 9))
	startedBeforeTheReport := f.analyticsID()
	f.event(startedBeforeTheReport, "app_open", at("2026-10-01", 8))
	f.event(startedBeforeTheReport, "app_open", at("2026-11-10", 8))
	startsToday := f.analyticsID()
	f.event(startsToday, "app_open", at("2026-11-21", 1))
	f.event(nil, "match_end", at("2026-11-09", 9))

	f.match("casual", "1v1", at("2026-11-20", 23), false)
	f.match("casual", "1v1", at("2026-11-20", 1), false)
	f.match("casual", "2v2", at("2026-11-20", 5), false)
	f.match("casual", "2v2", at("2026-11-20", 6), true)
	f.match("casual", "1v1", at("2026-11-21", 1), false)
	f.match("casual", "1v1", at("2026-11-08", 23), false)
	f.match("training", "1v1", at("2026-11-20", 2), false)
	f.match("training", "2v2", at("2026-11-20", 3), false)
	for _, active := range []string{"2026-11-08", "2026-11-20", "2026-11-21"} {
		f.exec(`insert into activity_days (day, account_id) select distinct $1::date, account_id from analytics_ids`, active)
	}
	f.exec(`insert into activity_days (day, account_id) select distinct '2026-11-19'::date, account_id from analytics_ids limit 2`)

	report, err := kpi.Build(context.Background(), pool, now, time.Time{}, 2, kpi.DefaultFunnelDays)
	if err != nil {
		t.Fatal(err)
	}
	if report.From != "2026-11-09" || report.To != "2026-11-21" {
		t.Fatalf("period %s to %s", report.From, report.To)
	}
	if len(report.Matches) != 24 || report.Matches[0] != (kpi.MatchDay{Day: "2026-11-09", Mode: "1v1"}) {
		t.Fatalf("match days %v", report.Matches)
	}
	last := report.Matches[22:]
	if last[0] != (kpi.MatchDay{Day: "2026-11-20", Mode: "1v1", Completed: 2}) || last[1] != (kpi.MatchDay{Day: "2026-11-20", Mode: "2v2", Completed: 1}) {
		t.Fatalf("completed matches on the last day %v", last)
	}
	active := report.ActiveAccounts
	if len(active) != 12 || active[0].Day != "2026-11-09" || active[0].Accounts != 0 || len(active[0].MatchesPerAccount) != 0 || active[10].Accounts != 2 {
		t.Fatalf("active accounts %+v", active)
	}
	lastActive := active[11]
	if lastActive.Day != "2026-11-20" || lastActive.Accounts != 6 || lastActive.MatchesPerAccount["1v1"] != 0.33 || lastActive.MatchesPerAccount["2v2"] != 0.17 || lastActive.MatchesPerAccount[kpi.TotalMatches] != 0.5 {
		t.Fatalf("active accounts on the last day %+v", lastActive)
	}

	cohorts := map[string]kpi.Cohort{}
	for _, cohort := range report.DailyCohorts {
		cohorts[cohort.Start] = cohort
	}
	if len(report.DailyCohorts) != 12 || cohorts["2026-11-10"].Size != 0 || cohorts["2026-11-13"].Size != 0 || cohorts["2026-11-21"].Start != "" {
		t.Fatalf("daily cohorts %v", report.DailyCohorts)
	}
	first, second := cohorts["2026-11-09"], cohorts["2026-11-12"]
	if first.Size != 2 || *first.D1 != 1 || *first.D7 != 1 || second.Size != 2 || *second.D1 != 1 || *second.D7 != 1 {
		t.Fatalf("cohorts %+v %+v", first, second)
	}
	week := report.WeeklyCohorts[0]
	if len(report.WeeklyCohorts) != 2 || week.Start != "2026-11-09" || week.Size != 4 || *week.D1 != 2 || week.D7 != nil {
		t.Fatalf("weekly cohorts %+v", report.WeeklyCohorts)
	}
}

func TestTheReportCoversOneToThirteenWeeks(t *testing.T) {
	for _, weeks := range []int{0, kpi.MaxWeeks + 1} {
		if _, err := kpi.Build(context.Background(), nil, time.Now(), time.Time{}, weeks, kpi.DefaultFunnelDays); !errors.Is(err, kpi.ErrInvalidWeeks) {
			t.Errorf("%d weeks: %v", weeks, err)
		}
	}
	for _, funnelDays := range []int{0, kpi.MaxFunnelDays + 1} {
		if _, err := kpi.Build(context.Background(), nil, time.Now(), time.Time{}, kpi.DefaultWeeks, funnelDays); !errors.Is(err, kpi.ErrInvalidFunnelDays) {
			t.Errorf("%d funnel days: %v", funnelDays, err)
		}
	}
	if _, err := kpi.Build(context.Background(), nil, at("2026-11-21", 10), day("2026-11-22"), kpi.DefaultWeeks, kpi.DefaultFunnelDays); !errors.Is(err, kpi.ErrInvalidEnd) {
		t.Errorf("an end after today: %v", err)
	}
}

func TestDaysCountedIntoTheDailyAggregatesComeFromThemWithoutCohortsOrFunnels(t *testing.T) {
	_, pool := dbtest.Fresh(t)
	f := fixture{t, pool}
	now := at("2026-11-21", 10)
	leftover := f.analyticsID()
	f.event(leftover, "app_open", at("2026-11-09", 23))
	f.exec(`insert into activity_days (day, account_id) select '2026-11-09'::date, account_id from analytics_ids`)
	f.exec(`insert into activity_daily (day, accounts) values ('2026-11-09', 40)`)
	f.exec(`insert into analytics_daily (day, name, label, platform, app_version, events, value_sum, analytics_id_count) values
		('2026-11-09', 'app_open', '', 'ios', '1.0.0', 30, 0, 20),
		('2026-11-09', 'app_open', '', 'android', '2.0.0', 12, 0, 9),
		('2026-11-09', 'match_end', '1v1', '', '', 5, 3, 0)`)
	raw := f.analyticsID()
	f.event(raw, "app_open", at("2026-11-10", 8))
	f.event(raw, "app_open", at("2026-11-10", 9))
	f.event(raw, "screen_view", at("2026-11-10", 9))
	f.exec(`insert into activity_days (day, account_id) select '2026-11-10'::date, account_id from analytics_ids where analytics_id = $1`, raw)

	report, err := kpi.Build(context.Background(), pool, now, day("2026-11-12"), 1, kpi.DefaultFunnelDays)
	if err != nil {
		t.Fatal(err)
	}
	if report.From != "2026-11-09" || report.To != "2026-11-12" || !reflect.DeepEqual(report.AggregateDays, []string{"2026-11-09"}) {
		t.Fatalf("period %s to %s, aggregate days %v", report.From, report.To, report.AggregateDays)
	}
	accounts := map[string]int64{}
	for _, active := range report.ActiveAccounts {
		accounts[active.Day] = active.Accounts
	}
	if !reflect.DeepEqual(accounts, map[string]int64{"2026-11-09": 40, "2026-11-10": 1, "2026-11-11": 0}) {
		t.Fatalf("active accounts %v", accounts)
	}
	wantEvents := []kpi.EventDay{
		{Day: "2026-11-09", Name: "app_open", Events: 42},
		{Day: "2026-11-09", Name: "match_end", Events: 5},
		{Day: "2026-11-10", Name: "app_open", Events: 2},
		{Day: "2026-11-10", Name: "screen_view", Events: 1},
	}
	if !reflect.DeepEqual(report.Events, wantEvents) {
		t.Fatalf("events %+v, want %+v", report.Events, wantEvents)
	}
	if len(report.DailyCohorts) != 2 || report.DailyCohorts[0].Start != "2026-11-10" || report.DailyCohorts[0].Size != 1 || report.DailyCohorts[1].Start != "2026-11-11" {
		t.Fatalf("daily cohorts %+v", report.DailyCohorts)
	}
	if len(report.WeeklyCohorts) != 0 || len(report.WeeklyFunnels) != 0 {
		t.Fatalf("weekly cohorts %+v funnels %+v over an aggregate day", report.WeeklyCohorts, report.WeeklyFunnels)
	}
}

func TestTheFunnelCountsAccountsThatReachEveryStepWithinTheWindowFromTheirFirstAppOpen(t *testing.T) {
	_, pool := dbtest.Fresh(t)
	f := fixture{t, pool}
	now := at("2026-11-21", 10)

	completes := f.analyticsID()
	f.event(completes, "app_open", at("2026-11-09", 10))
	f.event(completes, "nickname_set", at("2026-11-09", 10).Add(5*time.Minute))
	f.matchEnd(completes, "casual_1v1", "casual", at("2026-11-10", 9), false)
	f.event(completes, "purchase_complete", at("2026-11-15", 9))
	matchesTooLate := f.analyticsID()
	f.event(matchesTooLate, "app_open", at("2026-11-10", 8))
	f.event(matchesTooLate, "sign_in", at("2026-11-10", 8))
	f.event(matchesTooLate, "purchase_complete", at("2026-11-11", 8))
	f.matchEnd(matchesTooLate, "ranked_1v1", "ranked", at("2026-11-17", 8), false)
	neverLogsIn := f.analyticsID()
	f.event(neverLogsIn, "app_open", at("2026-11-11", 8))
	f.matchEnd(neverLogsIn, "casual_1v1", "casual", at("2026-11-11", 9), false)
	f.event(neverLogsIn, "purchase_complete", at("2026-11-11", 10))
	rotatesItsID := f.analyticsID()
	f.event(rotatesItsID, "app_open", at("2026-11-12", 9))
	rotated := f.anotherIDOfTheSameAccount(rotatesItsID)
	f.event(rotated, "sign_in", at("2026-11-13", 8))
	f.matchEnd(rotated, "custom_2v2", "custom", at("2026-11-14", 8), false)
	f.event(rotated, "purchase_complete", at("2026-11-14", 9))
	f.event(nil, "purchase_complete", at("2026-11-14", 9))
	logsInBeforeItsFirstAppOpen := f.analyticsID()
	f.event(logsInBeforeItsFirstAppOpen, "nickname_set", at("2026-11-13", 11))
	f.event(logsInBeforeItsFirstAppOpen, "app_open", at("2026-11-13", 12))
	f.matchEnd(logsInBeforeItsFirstAppOpen, "casual_1v1", "casual", at("2026-11-13", 13), false)
	startedBeforeTheReport := f.analyticsID()
	f.event(startedBeforeTheReport, "app_open", at("2026-10-01", 8))
	f.event(startedBeforeTheReport, "sign_in", at("2026-11-10", 8))
	secondWeek := f.analyticsID()
	f.event(secondWeek, "app_open", at("2026-11-17", 8))
	f.event(secondWeek, "nickname_set", at("2026-11-17", 8))
	f.matchEnd(secondWeek, "casual_2v2", "casual", at("2026-11-20", 8), false)
	f.event(secondWeek, "purchase_complete", at("2026-11-21", 1))
	finishesNoMatch := f.analyticsID()
	f.event(finishesNoMatch, "app_open", at("2026-11-09", 12))
	f.event(finishesNoMatch, "sign_in", at("2026-11-09", 12))
	f.matchEnd(finishesNoMatch, "casual_1v1", "casual", at("2026-11-09", 13), true)
	f.matchEnd(finishesNoMatch, "training_1v1", "casual", at("2026-11-09", 14), false)
	f.matchEnd(finishesNoMatch, "ranked_1v1", "", at("2026-11-09", 15), false)
	f.event(finishesNoMatch, "purchase_complete", at("2026-11-09", 16))

	report, err := kpi.Build(context.Background(), pool, now, time.Time{}, 2, kpi.DefaultFunnelDays)
	if err != nil {
		t.Fatal(err)
	}
	want := []kpi.Funnel{
		{Start: "2026-11-09", Installs: 6, Logins: 4, FirstMatches: 2, Purchases: 2},
		{Start: "2026-11-16", Installs: 1, Logins: 1, FirstMatches: 1},
	}
	if report.FunnelDays != 7 || !reflect.DeepEqual(report.WeeklyFunnels, want) {
		t.Fatalf("seven day funnel %d %+v, want %+v", report.FunnelDays, report.WeeklyFunnels, want)
	}

	report, err = kpi.Build(context.Background(), pool, now, time.Time{}, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	want = []kpi.Funnel{
		{Start: "2026-11-09", Installs: 6, Logins: 4, FirstMatches: 1, Final: true},
		{Start: "2026-11-16", Installs: 1, Logins: 1},
	}
	if report.FunnelDays != 1 || !reflect.DeepEqual(report.WeeklyFunnels, want) {
		t.Fatalf("one day funnel %d %+v, want %+v", report.FunnelDays, report.WeeklyFunnels, want)
	}
}

func (f fixture) purchase(transaction, environment, state string, purchased time.Time, micros any, currency any) {
	f.t.Helper()
	f.exec(`with account as (insert into accounts default values returning id)
		insert into purchases (platform, transaction_id, account_id, offer_id, product_id, environment, state, purchased_at, price_micros, currency)
		select 'google', $1, id, 'offer.crystals_tier1', 'crystals_tier1', $2, $3, $4, $5, $6 from account`, transaction, environment, state, purchased, micros, currency)
}

func TestRevenueSumsGrantedProductionPurchasesPerCurrencyNetOfRefunds(t *testing.T) {
	_, pool := dbtest.Fresh(t)
	f := fixture{t, pool}
	now := at("2026-11-21", 10)
	f.purchase("tok-1", "production", "granted", at("2026-11-19", 9), 1990000, "EUR")
	f.purchase("tok-2", "production", "granted", at("2026-11-19", 23), 1990000, "EUR")
	f.purchase("tok-3", "production", "granted", at("2026-11-19", 12), 59990000, "TRY")
	f.purchase("tok-4", "production", "refunded", at("2026-11-19", 13), 1990000, "EUR")
	f.purchase("tok-5", "production", "pending", at("2026-11-19", 14), 1990000, "EUR")
	f.purchase("tok-6", "sandbox", "granted", at("2026-11-19", 15), 1990000, "EUR")
	f.purchase("tok-7", "production", "granted", at("2026-11-19", 16), nil, nil)
	f.purchase("tok-8", "production", "granted", at("2026-11-20", 8), 4990000, "EUR")
	f.purchase("tok-9", "production", "granted", at("2026-11-21", 1), 4990000, "EUR")
	f.exec(`insert into activity_days (day, account_id) select '2026-11-19'::date, id from accounts limit 4`)

	report, err := kpi.Build(context.Background(), pool, now, time.Time{}, 1, kpi.DefaultFunnelDays)
	if err != nil {
		t.Fatal(err)
	}
	eur, try := int64(995000), int64(14997500)
	want := []kpi.RevenueDay{
		{Day: "2026-11-19", Currency: "EUR", Purchases: 2, AmountMicros: 3980000, ArpdauMicros: &eur},
		{Day: "2026-11-19", Currency: "TRY", Purchases: 1, AmountMicros: 59990000, ArpdauMicros: &try},
		{Day: "2026-11-20", Currency: "EUR", Purchases: 1, AmountMicros: 4990000},
	}
	if !reflect.DeepEqual(report.Revenue, want) {
		t.Fatalf("revenue %+v, want %+v", report.Revenue, want)
	}
}
