package kpi_test

import (
	"reflect"
	"testing"

	"github.com/Alievs-corp/hypedomino/server/internal/kpi"
)

func TestActiveDaysDivideCompletedMatchesByActiveAccounts(t *testing.T) {
	matches := []kpi.MatchDay{
		{Day: "2026-11-02", Mode: "1v1", Completed: 2},
		{Day: "2026-11-02", Mode: "2v2", Completed: 0},
		{Day: "2026-11-03", Mode: "1v1", Completed: 5},
		{Day: "2026-11-03", Mode: "2v2", Completed: 3},
		{Day: "2026-11-04", Mode: "1v1", Completed: 1},
		{Day: "2026-11-04", Mode: "2v2", Completed: 0},
	}
	accounts := map[string]int64{"2026-11-02": 4, "2026-11-03": 3}
	days := kpi.ActiveDays(matches, accounts, day("2026-11-02"), day("2026-11-05"))
	want := []kpi.ActiveDay{
		{Day: "2026-11-02", Accounts: 4, MatchesPerAccount: map[string]float64{"1v1": 0.5, "2v2": 0, kpi.TotalMatches: 0.5}},
		{Day: "2026-11-03", Accounts: 3, MatchesPerAccount: map[string]float64{"1v1": 1.67, "2v2": 1, kpi.TotalMatches: 2.67}},
		{Day: "2026-11-04", Accounts: 0, MatchesPerAccount: map[string]float64{}},
	}
	if !reflect.DeepEqual(days, want) {
		t.Fatalf("active days %+v, want %+v", days, want)
	}
}

func TestRevenueDaysDivideEachCurrencyByTheActiveAccountsOfItsDay(t *testing.T) {
	sums := []kpi.RevenueDay{
		{Day: "2026-11-02", Currency: "EUR", Purchases: 2, AmountMicros: 3980000},
		{Day: "2026-11-02", Currency: "TRY", Purchases: 1, AmountMicros: 59990000},
		{Day: "2026-11-03", Currency: "EUR", Purchases: 1, AmountMicros: 1990000},
	}
	days := kpi.RevenueDays(sums, map[string]int64{"2026-11-02": 3})
	eur, try := int64(1326667), int64(19996667)
	want := []kpi.RevenueDay{
		{Day: "2026-11-02", Currency: "EUR", Purchases: 2, AmountMicros: 3980000, ArpdauMicros: &eur},
		{Day: "2026-11-02", Currency: "TRY", Purchases: 1, AmountMicros: 59990000, ArpdauMicros: &try},
		{Day: "2026-11-03", Currency: "EUR", Purchases: 1, AmountMicros: 1990000},
	}
	if !reflect.DeepEqual(days, want) {
		t.Fatalf("revenue days %+v, want %+v", days, want)
	}
}
