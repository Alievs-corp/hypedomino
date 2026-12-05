package activity_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/activity"
	"github.com/Alievs-corp/hypedomino/server/internal/db/dbtest"
)

func TestMain(m *testing.M) {
	os.Exit(dbtest.Main(m))
}

func TestTheStoreKeepsOneRowPerAccountAndDayAndPurgesOldDays(t *testing.T) {
	_, pool := dbtest.Fresh(t)
	store := activity.NewStore(pool)
	ctx := context.Background()
	var ayla string
	if err := pool.QueryRow(ctx, `insert into accounts default values returning id::text`).Scan(&ayla); err != nil {
		t.Fatal(err)
	}
	deleted := "11111111-1111-4111-8111-111111111111"
	visits := []activity.Visit{
		{Day: day("2026-11-27"), Account: ayla},
		{Day: day("2026-11-28"), Account: ayla},
		{Day: day("2026-11-28"), Account: deleted},
	}
	for range 2 {
		if err := store.Record(ctx, visits); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.Record(ctx, nil); err != nil {
		t.Fatal(err)
	}
	var rows int
	if err := pool.QueryRow(ctx, `select count(*) from activity_days`).Scan(&rows); err != nil || rows != 2 {
		t.Fatalf("rows %d %v", rows, err)
	}
	for _, want := range []int64{1, 0} {
		purged, err := store.Purge(ctx, day("2026-11-28").Add(5*time.Hour))
		if err != nil || purged != want {
			t.Fatalf("purged %d %v, want %d", purged, err, want)
		}
	}
	var kept string
	if err := pool.QueryRow(ctx, `select day::text from activity_days where account_id = $1`, ayla).Scan(&kept); err != nil || kept != "2026-11-28" {
		t.Fatalf("kept %q %v", kept, err)
	}
	var aggregated string
	if err := pool.QueryRow(ctx, `select string_agg(day::text || '/' || accounts, ',' order by day) from activity_daily`).Scan(&aggregated); err != nil || aggregated != "2026-11-27/1" {
		t.Fatalf("daily counts kept %q %v", aggregated, err)
	}
}
