package push_test

import (
	"strings"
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

func TestAPushInTheQuietHoursIsHeldUntilTheyEndUnlessItIsASev1Notice(t *testing.T) {
	hours := push.Hours{QuietStart: 22, QuietEnd: 9, Scheduled: 18}
	baku := time.FixedZone("UTC+4", 4*60*60)
	reward := push.Message{Category: push.Gameplay, TitleKey: "push.reward.title"}
	incident := push.Message{Category: push.Gameplay, TitleKey: "push.incident.title", IgnoresQuietHours: true}
	tests := []struct {
		name    string
		message push.Message
		local   time.Time
		want    time.Time
	}{
		{"afternoon goes at once", reward, time.Date(2026, 11, 29, 15, 0, 0, 0, baku), time.Date(2026, 11, 29, 15, 0, 0, 0, baku)},
		{"late evening waits for the next morning", reward, time.Date(2026, 11, 29, 23, 30, 0, 0, baku), time.Date(2026, 11, 30, 9, 0, 0, 0, baku)},
		{"after midnight waits for the same morning", reward, time.Date(2026, 11, 30, 2, 0, 0, 0, baku), time.Date(2026, 11, 30, 9, 0, 0, 0, baku)},
		{"the quiet end hour goes at once", reward, time.Date(2026, 11, 30, 9, 0, 0, 0, baku), time.Date(2026, 11, 30, 9, 0, 0, 0, baku)},
		{"a SEV1 notice goes at once", incident, time.Date(2026, 11, 29, 23, 30, 0, 0, baku), time.Date(2026, 11, 29, 23, 30, 0, 0, baku)},
	}
	for _, test := range tests {
		got, live := hours.SendAt(test.message, test.local)
		if !live || !got.Equal(test.want) {
			t.Errorf("%s: %v %v, want %v", test.name, got, live, test.want)
		}
	}
}

func TestAPushThatExpiresBeforeItsSendTimeIsDropped(t *testing.T) {
	hours := push.Hours{QuietStart: 22, QuietEnd: 9, Scheduled: 18}
	baku := time.FixedZone("UTC+4", 4*60*60)
	late := time.Date(2026, 11, 29, 23, 30, 0, 0, baku)
	tests := []struct {
		name      string
		expiresAt time.Time
		live      bool
	}{
		{"never expires", time.Time{}, true},
		{"ends before the morning", time.Date(2026, 11, 30, 8, 59, 0, 0, baku), false},
		{"ends at the quiet end", time.Date(2026, 11, 30, 9, 0, 0, 0, baku), false},
		{"still running in the morning", time.Date(2026, 11, 30, 12, 0, 0, 0, baku), true},
	}
	for _, test := range tests {
		message := push.Message{Category: push.Gameplay, TitleKey: "push.event.title", ExpiresAt: test.expiresAt}
		if _, live := hours.SendAt(message, late); live != test.live {
			t.Errorf("%s: live %v, want %v", test.name, live, test.live)
		}
	}
	expired := push.Message{Category: push.Gameplay, ExpiresAt: time.Date(2026, 11, 29, 15, 0, 0, 0, baku), IgnoresQuietHours: true}
	if _, live := hours.SendAt(expired, late); live {
		t.Error("an expired SEV1 notice was sent")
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

func TestAQuietEndInTheSpringForwardGapSendsAtTheFirstInstantAfterIt(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	hours := push.Hours{QuietStart: 0, QuietEnd: 2, Scheduled: 2}
	local := time.Date(2026, 3, 8, 1, 30, 0, 0, newYork)
	afterTheGap := time.Date(2026, 3, 8, 7, 0, 0, 0, time.UTC)
	at, live := hours.SendAt(push.Message{Category: push.Gameplay}, local)
	if !live || !at.Equal(afterTheGap) {
		t.Fatalf("held until %v (%v), want %v", at, live, afterTheGap)
	}
	if got := hours.ScheduledOn(local); !got.Equal(afterTheGap) {
		t.Fatalf("scheduled at %v, want %v", got, afterTheGap)
	}
	dayAfter := time.Date(2026, 3, 9, 1, 30, 0, 0, newYork)
	if at, _ := hours.SendAt(push.Message{Category: push.Gameplay}, dayAfter); !at.Equal(time.Date(2026, 3, 9, 6, 0, 0, 0, time.UTC)) {
		t.Fatalf("a day without a gap held until %v", at)
	}
}

func TestADeviceWithAnUnknownTimeZoneKeepsItsTokenAndCountsAsUtc(t *testing.T) {
	for _, zone := range []string{"Azerbaijan Standard Time", "Local", "Mars/Olympus", "asia/baku", strings.Repeat("A/", 33)} {
		device, known := push.Device{Token: "t1", Platform: push.Android, TimeZone: zone}.WithKnownTimeZone()
		if known || device.TimeZone != "" || device.Token != "t1" || device.Location() != time.UTC {
			t.Errorf("%q: kept as %+v, known %v", zone, device, known)
		}
	}
	baku := push.Device{Token: "t1", Platform: push.Android, TimeZone: "Asia/Baku"}
	if device, known := baku.WithKnownTimeZone(); !known || device != baku {
		t.Fatalf("a known zone was cleared: %+v", device)
	}
	if baku.Location() != baku.Location() || baku.Location().String() != "Asia/Baku" {
		t.Fatal("the location of a zone is not reused")
	}
}
