package kpi_test

import (
	"reflect"
	"testing"

	"github.com/Alievs-corp/hypedomino/server/internal/kpi"
)

func TestWeeklyFunnelsSumTheirDaysAndAreFinalOnceTheLastMembersWindowHasEnded(t *testing.T) {
	counts := map[string]kpi.FunnelCount{
		"2026-11-02": {Installs: 10, Logins: 8, FirstMatches: 5, Purchases: 1},
		"2026-11-08": {Installs: 6, Logins: 4, FirstMatches: 2},
		"2026-11-09": {Installs: 3, Logins: 3, FirstMatches: 1, Purchases: 1},
	}
	funnels := kpi.WeeklyFunnels(counts, day("2026-11-02"), day("2026-11-16"), day("2026-11-16"), 7)
	want := []kpi.Funnel{
		{Start: "2026-11-02", Installs: 16, Logins: 12, FirstMatches: 7, Purchases: 1, Final: true},
		{Start: "2026-11-09", Installs: 3, Logins: 3, FirstMatches: 1, Purchases: 1},
	}
	if !reflect.DeepEqual(funnels, want) {
		t.Fatalf("weekly funnels %+v, want %+v", funnels, want)
	}
	if funnels := kpi.WeeklyFunnels(counts, day("2026-11-02"), day("2026-11-15"), day("2026-11-15"), 7); funnels[0].Final {
		t.Fatalf("a window that ends tomorrow is final %+v", funnels[0])
	}
	if funnels := kpi.WeeklyFunnels(counts, day("2026-11-02"), day("2026-11-10"), day("2026-11-10"), 1); !funnels[0].Final || funnels[1].Final {
		t.Fatalf("one day windows %+v", funnels)
	}
}
