package privacy_test

import (
	"testing"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/privacy"
)

func month(year int, m time.Month) time.Time {
	return time.Date(year, m, 15, 12, 0, 0, 0, time.UTC)
}

func TestAnAgeIsReachedOnlyFromTheMonthAfterTheBirthMonth(t *testing.T) {
	tests := []struct {
		name  string
		birth privacy.Birth
		age   int
		now   time.Time
		want  bool
	}{
		{"birth month of the year the age is reached", privacy.Birth{Year: 2013, Month: 11}, 13, month(2026, time.November), false},
		{"month after the birth month", privacy.Birth{Year: 2013, Month: 11}, 13, month(2026, time.December), true},
		{"month before the birth month", privacy.Birth{Year: 2013, Month: 11}, 13, month(2026, time.October), false},
		{"December birth in December", privacy.Birth{Year: 2013, Month: 12}, 13, month(2026, time.December), false},
		{"December birth in the next January", privacy.Birth{Year: 2013, Month: 12}, 13, month(2027, time.January), true},
		{"January birth in the previous December", privacy.Birth{Year: 2014, Month: 1}, 13, month(2026, time.December), false},
		{"January birth in January", privacy.Birth{Year: 2014, Month: 1}, 13, month(2027, time.January), false},
		{"January birth in February", privacy.Birth{Year: 2014, Month: 1}, 13, month(2027, time.February), true},
		{"last instant of the birth month", privacy.Birth{Year: 2013, Month: 11}, 13, time.Date(2026, time.November, 30, 23, 59, 59, 0, time.UTC), false},
		{"first instant of the next month", privacy.Birth{Year: 2013, Month: 11}, 13, time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC), true},
		{"UTC month, not the local month", privacy.Birth{Year: 2013, Month: 11}, 13, time.Date(2026, time.December, 1, 2, 0, 0, 0, time.FixedZone("UTC+4", 4*3600)), false},
		{"well above the age", privacy.Birth{Year: 1980, Month: 6}, 13, month(2026, time.November), true},
		{"no limit, born this month", privacy.Birth{Year: 2026, Month: 11}, 0, month(2026, time.November), true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.birth.Reached(test.age, test.now); got != test.want {
				t.Fatalf("Reached(%d) at %s = %v, want %v", test.age, test.now, got, test.want)
			}
		})
	}
}

func TestParseBirthAcceptsOnlyAPastOrCurrentMonth(t *testing.T) {
	now := month(2026, time.November)
	tests := []struct {
		year, month int
		ok          bool
	}{
		{2013, 11, true},
		{2026, 11, true},
		{2026, 12, false},
		{2027, 1, false},
		{1900, 1, true},
		{1899, 12, false},
		{2013, 0, false},
		{2013, 13, false},
		{0, 0, false},
		{-2013, 5, false},
	}
	for _, test := range tests {
		birth, ok := privacy.ParseBirth(test.year, test.month, now)
		if ok != test.ok || (ok && birth != (privacy.Birth{Year: test.year, Month: test.month})) {
			t.Fatalf("ParseBirth(%d, %d) = %+v, %v, want ok %v", test.year, test.month, birth, ok, test.ok)
		}
	}
}

func TestMinAccountAgeFallsBackToTheDefaultEntryThenThirteen(t *testing.T) {
	configured := privacy.Config{MinAccountAges: map[string]int{privacy.DefaultAgeCountry: 14, "DE": 16, "XK": 0}}
	tests := []struct {
		name    string
		config  privacy.Config
		country string
		want    int
	}{
		{"listed country", configured, "DE", 16},
		{"country without a limit", configured, "XK", 0},
		{"unlisted country", configured, "AZ", 14},
		{"unknown country", configured, "", 14},
		{"the default key is not a country", configured, privacy.DefaultAgeCountry, 14},
		{"nothing published", privacy.Config{}, "DE", privacy.DefaultMinAccountAge},
		{"no default entry", privacy.Config{MinAccountAges: map[string]int{"DE": 16}}, "AZ", privacy.DefaultMinAccountAge},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.config.MinAccountAge(test.country); got != test.want {
				t.Fatalf("MinAccountAge(%q) = %d, want %d", test.country, got, test.want)
			}
		})
	}
}
