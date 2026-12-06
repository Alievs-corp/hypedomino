package adminapi_test

import (
	"net/http"
	"testing"

	"github.com/Alievs-corp/hypedomino/server/internal/rbac"
)

func TestKpisCoverWholeEconomyWeeksUpToToday(t *testing.T) {
	a := newAPI(t)
	a.create("orxan@example.com", rbac.Analyst)
	analyst := a.signIn("orxan")

	status, body := a.call("GET", "/admin/analytics/kpis", analyst, nil)
	if status != http.StatusOK || body["from"] != "2026-10-05" || body["to"] != "2026-11-01" || len(body["dailyCohorts"].([]any)) != 27 || len(body["weeklyCohorts"].([]any)) != 4 || len(body["matches"].([]any)) != 54 || len(body["revenue"].([]any)) != 0 {
		t.Fatalf("default kpis %d %v", status, body)
	}
	status, body = a.call("GET", "/admin/analytics/kpis?weeks=1", analyst, nil)
	if status != http.StatusOK || body["from"] != "2026-10-26" || len(body["weeklyCohorts"].([]any)) != 1 {
		t.Fatalf("one week %d %v", status, body)
	}
	for _, weeks := range []string{"0", "14", "x"} {
		status, body = a.call("GET", "/admin/analytics/kpis?weeks="+weeks, analyst, nil)
		expect(t, status, body, http.StatusBadRequest, "invalid")
	}
	status, body = a.call("GET", "/admin/analytics/kpis", analyst, nil)
	if status != http.StatusOK || body["funnelDays"] != float64(7) || len(body["weeklyFunnels"].([]any)) != 4 {
		t.Fatalf("default funnel %d %v", status, body)
	}
	status, body = a.call("GET", "/admin/analytics/kpis?weeks=1&funnelDays=28", analyst, nil)
	if status != http.StatusOK || body["funnelDays"] != float64(28) || len(body["weeklyFunnels"].([]any)) != 1 {
		t.Fatalf("28 day funnel %d %v", status, body)
	}
	for _, funnelDays := range []string{"0", "29", "x"} {
		status, body = a.call("GET", "/admin/analytics/kpis?funnelDays="+funnelDays, analyst, nil)
		expect(t, status, body, http.StatusBadRequest, "invalid")
	}
	status, body = a.call("GET", "/admin/analytics/kpis?weeks=1&to=2025-10-01", analyst, nil)
	if status != http.StatusOK || body["from"] != "2025-09-29" || body["to"] != "2025-10-01" || len(body["aggregateDays"].([]any)) != 0 || len(body["events"].([]any)) != 0 {
		t.Fatalf("an earlier end %d %v", status, body)
	}
	for _, end := range []string{"2026-11-02", "2026-13-01", "yesterday"} {
		status, body = a.call("GET", "/admin/analytics/kpis?to="+end, analyst, nil)
		expect(t, status, body, http.StatusBadRequest, "invalid")
	}
}
