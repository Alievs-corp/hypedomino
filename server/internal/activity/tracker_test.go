package activity_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/activity"
)

type recorder struct {
	batches [][]activity.Visit
	fail    error
}

func (r *recorder) Record(ctx context.Context, visits []activity.Visit) error {
	if r.fail != nil {
		return r.fail
	}
	r.batches = append(r.batches, visits)
	return nil
}

func day(text string) time.Time {
	parsed, err := time.Parse(time.DateOnly, text)
	if err != nil {
		panic(err)
	}
	return parsed
}

func TestTheTrackerWritesEachAccountOncePerEconomyDay(t *testing.T) {
	now := day("2026-11-28").Add(23 * time.Hour)
	store := &recorder{}
	tracker := activity.NewTracker(store, func() time.Time { return now })
	ctx := context.Background()

	tracker.Active("ayla")
	tracker.Active("ben")
	tracker.Active("ayla")
	if err := tracker.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	tracker.Active("ayla")
	if err := tracker.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Hour)
	tracker.Active("ayla")
	tracker.Active("ayla")
	if err := tracker.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	want := [][]activity.Visit{
		{{Day: day("2026-11-28"), Account: "ayla"}, {Day: day("2026-11-28"), Account: "ben"}},
		{{Day: day("2026-11-29"), Account: "ayla"}},
	}
	if !reflect.DeepEqual(store.batches, want) {
		t.Fatalf("written %v, want %v", store.batches, want)
	}
}

func TestAFailedWriteIsRetriedOnTheNextFlush(t *testing.T) {
	now := day("2026-11-28").Add(23 * time.Hour)
	store := &recorder{fail: errors.New("database down")}
	tracker := activity.NewTracker(store, func() time.Time { return now })
	ctx := context.Background()

	tracker.Active("ayla")
	if err := tracker.Flush(ctx); err == nil {
		t.Fatal("flush with the database down succeeded")
	}
	now = now.Add(time.Hour)
	tracker.Active("ben")
	store.fail = nil
	if err := tracker.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if err := tracker.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	want := [][]activity.Visit{{{Day: day("2026-11-28"), Account: "ayla"}, {Day: day("2026-11-29"), Account: "ben"}}}
	if !reflect.DeepEqual(store.batches, want) {
		t.Fatalf("written %v, want %v", store.batches, want)
	}
}

func TestRunFlushesWhatIsPendingWhenItStops(t *testing.T) {
	store := &recorder{}
	tracker := activity.NewTracker(store, func() time.Time { return day("2026-11-28") })
	tracker.Active("ayla")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	tracker.Run(ctx, time.Hour, func(err error) { t.Error(err) })
	if len(store.batches) != 1 || store.batches[0][0].Account != "ayla" {
		t.Fatalf("written %v", store.batches)
	}
}
