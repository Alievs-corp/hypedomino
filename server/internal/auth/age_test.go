package auth_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/auth"
	"github.com/Alievs-corp/hypedomino/server/internal/privacy"
)

type fakeAgeRecords struct {
	saved []string
	err   error
}

func (r *fakeAgeRecords) RecordAge(_ context.Context, account string, result privacy.AgeResult) error {
	if r.err != nil {
		return r.err
	}
	encoded, _ := json.Marshal(result)
	r.saved = append(r.saved, account+" "+string(encoded))
	return nil
}

type ageFixture struct {
	*fixture
	records *fakeAgeRecords
	config  privacy.Config
	now     time.Time
}

func newAgeFixture(t *testing.T, now time.Time) *ageFixture {
	t.Helper()
	f := &ageFixture{fixture: newFixture(t), records: &fakeAgeRecords{}, now: now}
	f.handler.SetCountryHeader("CF-IPCountry")
	f.handler.EnableAgeGate(auth.AgeGate{Config: func() privacy.Config { return f.config }, Records: f.records, Now: func() time.Time { return f.now }})
	return f
}

func (f *ageFixture) signIn(country, birth string) (int, map[string]any) {
	f.t.Helper()
	body := `{"provider":"google","id_token":"good","nonce":"n","device_id":"install-1"` + birth + `}`
	request, err := http.NewRequest(http.MethodPost, f.server.URL+"/auth/signin", strings.NewReader(body))
	if err != nil {
		f.t.Fatal(err)
	}
	if country != "" {
		request.Header.Set("CF-IPCountry", country)
	}
	resp, err := http.DefaultClient.Do(request)
	if err != nil {
		f.t.Fatal(err)
	}
	defer resp.Body.Close()
	var decoded map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		f.t.Fatal(err)
	}
	return resp.StatusCode, decoded
}

func at(year int, month time.Month) time.Time {
	return time.Date(year, month, 10, 9, 30, 0, 0, time.UTC)
}

func ageRecord(country string, year, month, limit int, now time.Time) string {
	encoded, _ := json.Marshal(privacy.AgeResult{Birth: privacy.Birth{Year: year, Month: month}, Country: country, MinAccountAge: limit, At: now})
	return "google-sub-1 " + string(encoded)
}

func TestTheAgeGateRefusesANewAccountBelowTheMinimumAge(t *testing.T) {
	tests := []struct {
		name    string
		now     time.Time
		config  privacy.Config
		country string
		birth   string
		ok      bool
		limit   int
	}{
		{"birth month of the thirteenth year", at(2026, time.November), privacy.Config{}, "AZ", `,"birth_year":2013,"birth_month":11`, false, 13},
		{"month after the birth month", at(2026, time.December), privacy.Config{}, "AZ", `,"birth_year":2013,"birth_month":11`, true, 13},
		{"December birth in December", at(2026, time.December), privacy.Config{}, "AZ", `,"birth_year":2013,"birth_month":12`, false, 13},
		{"December birth in January", at(2027, time.January), privacy.Config{}, "AZ", `,"birth_year":2013,"birth_month":12`, true, 13},
		{"January birth in January", at(2027, time.January), privacy.Config{}, "AZ", `,"birth_year":2014,"birth_month":1`, false, 13},
		{"country limit", at(2026, time.November), privacy.Config{MinAccountAges: map[string]int{"DE": 16}}, "DE", `,"birth_year":2011,"birth_month":6`, false, 16},
		{"default entry", at(2026, time.November), privacy.Config{MinAccountAges: map[string]int{"default": 14}}, "AZ", `,"birth_year":2013,"birth_month":6`, false, 14},
		{"country without a limit", at(2026, time.November), privacy.Config{MinAccountAges: map[string]int{"XK": 0}}, "XK", `,"birth_year":2020,"birth_month":3`, true, 0},
		{"unknown country uses the default", at(2026, time.November), privacy.Config{MinAccountAges: map[string]int{"default": 15, "AZ": 13}}, "", `,"birth_year":2012,"birth_month":1`, false, 15},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			f := newAgeFixture(t, test.now)
			f.config = test.config
			status, body := f.signIn(test.country, test.birth)
			if !test.ok {
				if status != http.StatusForbidden || body["error"] != "age_below_minimum" {
					t.Fatalf("answered %d %v, want 403 age_below_minimum", status, body)
				}
				if f.accounts.known["google-sub-1"] || len(f.tokens.issued) != 0 || len(f.records.saved) != 0 || len(f.accounts.adopted) != 0 {
					t.Fatalf("a refused sign-in left state: known %v tokens %v records %v adopted %v", f.accounts.known, f.tokens.issued, f.records.saved, f.accounts.adopted)
				}
				return
			}
			if status != http.StatusOK || body["created"] != true {
				t.Fatalf("answered %d %v, want a created account", status, body)
			}
			var birth struct {
				Year  int `json:"birth_year"`
				Month int `json:"birth_month"`
			}
			json.Unmarshal([]byte("{"+strings.TrimPrefix(test.birth, ",")+"}"), &birth)
			if want := []string{ageRecord(test.country, birth.Year, birth.Month, test.limit, test.now)}; !reflect.DeepEqual(f.records.saved, want) {
				t.Fatalf("records %v, want %v", f.records.saved, want)
			}
		})
	}
}

func TestTheAgeGateUsesTheCountryOfAnExistingAccount(t *testing.T) {
	f := newAgeFixture(t, at(2026, time.November))
	f.config = privacy.Config{MinAccountAges: map[string]int{"DE": 16, "AZ": 13}}
	f.accounts.known["google-sub-1"] = true
	f.accounts.countries = map[string]string{"google-sub-1": "DE"}
	if status, body := f.signIn("AZ", `,"birth_year":2012,"birth_month":3`); status != http.StatusForbidden || body["error"] != "age_below_minimum" {
		t.Fatalf("answered %d %v, want the DE limit to refuse", status, body)
	}
	if status, body := f.signIn("AZ", `,"birth_year":2010,"birth_month":3`); status != http.StatusOK || body["created"] != nil {
		t.Fatalf("answered %d %v", status, body)
	}
	if want := []string{ageRecord("DE", 2010, 3, 16, f.now)}; !reflect.DeepEqual(f.records.saved, want) {
		t.Fatalf("records %v, want %v", f.records.saved, want)
	}
}

func TestANewAccountNeedsTheBirthAnswerAndAnExistingOneDoesNot(t *testing.T) {
	f := newAgeFixture(t, at(2026, time.November))
	if status, body := f.signIn("AZ", ""); status != http.StatusBadRequest || body["error"] != "birth_required" {
		t.Fatalf("new account without an answer answered %d %v", status, body)
	}
	if f.accounts.known["google-sub-1"] || len(f.tokens.issued) != 0 {
		t.Fatalf("a sign-in without an answer created %v or issued %v", f.accounts.known, f.tokens.issued)
	}
	f.accounts.known["google-sub-1"] = true
	if status, body := f.signIn("AZ", ""); status != http.StatusOK || body["account_id"] != "google-sub-1" {
		t.Fatalf("existing account without an answer answered %d %v", status, body)
	}
	if len(f.records.saved) != 0 {
		t.Fatalf("a sign-in without an answer stored %v", f.records.saved)
	}
}

func TestAnInvalidBirthAnswerIsRefusedBeforeTheTokenIsVerified(t *testing.T) {
	f := newAgeFixture(t, at(2026, time.November))
	for _, birth := range []string{
		`,"birth_year":2000`,
		`,"birth_month":5`,
		`,"birth_year":2000,"birth_month":0`,
		`,"birth_year":2000,"birth_month":13`,
		`,"birth_year":1899,"birth_month":12`,
		`,"birth_year":2026,"birth_month":12`,
		`,"birth_year":-2000,"birth_month":5`,
	} {
		if status, body := f.signIn("AZ", birth); status != http.StatusBadRequest || body["error"] != "birth_invalid" {
			t.Fatalf("%s answered %d %v", birth, status, body)
		}
	}
	if status, body := f.signIn("AZ", `,"birth_year":"2000","birth_month":5`); status != http.StatusBadRequest || body["error"] != "malformed" {
		t.Fatalf("a text year answered %d %v", status, body)
	}
	if len(f.verifier.seen) != 0 {
		t.Fatalf("an invalid answer reached the verifier: %v", f.verifier.seen)
	}
}

func TestAFailedAgeRecordIssuesNoTokens(t *testing.T) {
	f := newAgeFixture(t, at(2026, time.November))
	f.records.err = errors.New("database down")
	if status, body := f.signIn("AZ", `,"birth_year":2000,"birth_month":5`); status != http.StatusInternalServerError || body["error"] != "internal" {
		t.Fatalf("answered %d %v", status, body)
	}
	if len(f.tokens.issued) != 0 {
		t.Fatalf("tokens issued %v", f.tokens.issued)
	}
}
