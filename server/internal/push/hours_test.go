package push_test

import (
	"testing"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/push"
)

func TestQuietHoursWrapAroundMidnight(t *testing.T) {
	hours := push.Hours{QuietStart: 22, QuietEnd: 9, Scheduled: 18}
	for hour, quiet := range map[int]bool{21: false, 22: true, 23: true, 0: true, 8: true, 9: false, 12: false, 18: false} {
		if got := hours.QuietAt(hour); got != quiet {
			t.Errorf("hour %d: quiet %v, want %v", hour, got, quiet)
		}
	}
}

func TestQuietHoursWithinOneDay(t *testing.T) {
	hours := push.Hours{QuietStart: 1, QuietEnd: 6}
	for hour, quiet := range map[int]bool{0: false, 1: true, 5: true, 6: false, 23: false} {
		if got := hours.QuietAt(hour); got != quiet {
			t.Errorf("hour %d: quiet %v, want %v", hour, got, quiet)
		}
	}
}

func TestEqualBoundsMeanNoQuietHours(t *testing.T) {
	hours := push.Hours{QuietStart: 22, QuietEnd: 22}
	for hour := range 24 {
		if hours.QuietAt(hour) {
			t.Fatalf("hour %d quiet with equal bounds", hour)
		}
	}
}

func TestOnlySev1NoticesPassQuietHoursInThePlayersLocalTime(t *testing.T) {
	hours := push.Hours{QuietStart: 22, QuietEnd: 9, Scheduled: 18}
	baku := time.FixedZone("UTC+4", 4*60*60)
	lateInBaku := time.Date(2026, 11, 29, 19, 30, 0, 0, time.UTC).In(baku)
	reward := push.Message{Category: push.Gameplay, TitleKey: "push.reward.title"}
	incident := push.Message{Category: push.Gameplay, TitleKey: "push.incident.title", IgnoresQuietHours: true}
	if hours.Allows(reward, lateInBaku) {
		t.Error("a reward push at 23:30 local was allowed")
	}
	if !hours.Allows(incident, lateInBaku) {
		t.Error("a SEV1 notice at 23:30 local was held")
	}
	if !hours.Allows(reward, lateInBaku.In(time.UTC)) {
		t.Error("19:30 in UTC is outside the quiet hours")
	}
}

func TestScheduledPushesGoAtTheLocalHourOfTheDay(t *testing.T) {
	hours := push.Hours{QuietStart: 22, QuietEnd: 9, Scheduled: 18}
	baku := time.FixedZone("UTC+4", 4*60*60)
	got := hours.ScheduledOn(time.Date(2026, 12, 1, 2, 0, 0, 0, baku))
	if want := time.Date(2026, 12, 1, 14, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("scheduled at %v, want %v", got, want)
	}
}
