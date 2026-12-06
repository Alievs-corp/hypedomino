package analytics_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/analytics"
	"github.com/Alievs-corp/hypedomino/server/internal/db/dbtest"
)

func TestPurgeRawDeletesOnlyEventsReceivedBeforeTheCutoff(t *testing.T) {
	_, pool := dbtest.Fresh(t)
	store := analytics.NewStore(pool)
	ctx := context.Background()
	var ayla string
	if err := pool.QueryRow(ctx, `insert into accounts default values returning id::text`).Scan(&ayla); err != nil {
		t.Fatal(err)
	}
	cutoff := now.Add(-395 * 24 * time.Hour)
	for i, received := range []time.Time{cutoff.Add(-time.Second), cutoff.Add(-24 * time.Hour), cutoff, now} {
		event := analytics.Event{Name: "app_open", ClientTimeMs: int64(i + 1)}
		if err := store.Record(ctx, ayla, analytics.Batch{AnalyticsID: id, Events: []analytics.Event{event}}, received); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range []int64{2, 0} {
		_, deleted, err := store.PurgeRaw(ctx, cutoff)
		if err != nil || deleted != want {
			t.Fatalf("purge deleted %d %v, want %d", deleted, err, want)
		}
	}
	var kept []int64
	rows, err := pool.Query(ctx, `select client_time_ms from analytics_events order by client_time_ms`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var clientTime int64
		if err := rows.Scan(&clientTime); err != nil {
			t.Fatal(err)
		}
		kept = append(kept, clientTime)
	}
	var owners int
	if err := pool.QueryRow(ctx, `select count(*) from analytics_ids where account_id = $1`, ayla).Scan(&owners); err != nil {
		t.Fatal(err)
	}
	if len(kept) != 2 || kept[0] != 3 || kept[1] != 4 || owners != 1 {
		t.Fatalf("kept events %v and %d analytics ids", kept, owners)
	}
}

func TestPurgeRawKeepsDailyAggregatesWithoutIDsOfEachWholeDayOnce(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	store := analytics.NewStore(w.pool)
	ayla, kamal := w.player(), w.player()
	cutoff := time.Date(2025, 10, 18, 12, 0, 0, 0, time.UTC)
	record := func(account, analyticsID, platform, appVersion string, received time.Time, events ...analytics.Event) {
		t.Helper()
		batch := analytics.Batch{AnalyticsID: analyticsID, Events: events, Platform: platform, AppVersion: appVersion}
		if err := store.Record(ctx, account, batch, received); err != nil {
			t.Fatal(err)
		}
	}
	record(ayla, id, "android", "1.4.0", cutoff.Add(-2*time.Hour), analytics.Event{Name: "app_open", ClientTimeMs: 1}, analytics.Event{Name: "screen_view", Label: "shop", ClientTimeMs: 2})
	record(kamal, othersID, "android", "1.4.0", cutoff.Add(-time.Hour), analytics.Event{Name: "app_open", ClientTimeMs: 3})
	record(ayla, id, "android", "1.4.0", cutoff.Add(time.Hour), analytics.Event{Name: "app_open", ClientTimeMs: 4})
	record(kamal, othersID, "ios", "1.3.0", cutoff.Add(-25*time.Hour), analytics.Event{Name: "app_open", ClientTimeMs: 5})
	if _, err := w.pool.Exec(ctx, `insert into analytics_events (analytics_id, name, label, value, received_at) values (null, 'match_end', 'ranked_1v1', 1, $1), ($2, 'match_end', 'ranked_1v1', 1, $1)`, cutoff.Add(-3*time.Hour), id); err != nil {
		t.Fatal(err)
	}

	for _, step := range []struct {
		cutoff  time.Time
		days    int64
		deleted int64
	}{{cutoff, 2, 6}, {cutoff, 0, 0}, {cutoff.Add(24 * time.Hour), 0, 1}} {
		days, deleted, err := store.PurgeRaw(ctx, step.cutoff)
		if err != nil || days != step.days || deleted != step.deleted {
			t.Fatalf("purge before %v: %d days %d deleted %v, want %d and %d", step.cutoff, days, deleted, err, step.days, step.deleted)
		}
	}

	rows, err := w.pool.Query(ctx, `select day::text, name, label, platform, app_version, events, value_sum, analytics_id_count from analytics_daily order by day, name, label, platform`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var day, name, label, platform, appVersion string
		var events, valueSum, ids int64
		if err := rows.Scan(&day, &name, &label, &platform, &appVersion, &events, &valueSum, &ids); err != nil {
			t.Fatal(err)
		}
		got = append(got, fmt.Sprintf("%s/%s/%s/%s/%s/%d/%d/%d", day, name, label, platform, appVersion, events, valueSum, ids))
	}
	want := strings.Join([]string{
		"2025-10-17/app_open//ios/1.3.0/1/0/1",
		"2025-10-18/app_open//android/1.4.0/3/0/2",
		"2025-10-18/match_end/ranked_1v1///2/2/1",
		"2025-10-18/screen_view/shop/android/1.4.0/1/0/1",
	}, ",")
	if strings.Join(got, ",") != want {
		t.Fatalf("aggregates\n%s\nwant\n%s", strings.Join(got, ","), want)
	}
	var left int
	if err := w.pool.QueryRow(ctx, `select count(*) from analytics_events`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d raw events left, %v", left, err)
	}
}
