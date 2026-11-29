package consent_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/consent"
	"github.com/Alievs-corp/hypedomino/server/internal/privacy"
)

func (w *world) ageRecords(account string) string {
	w.t.Helper()
	rows, err := w.pool.Query(context.Background(), `select birth_year, birth_month, coalesce(country, '-'), min_account_age, recorded_at from age_gate_records where account_id = $1 order by id`, account)
	if err != nil {
		w.t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var year, month, limit int
		var country string
		var at time.Time
		if err := rows.Scan(&year, &month, &country, &limit, &at); err != nil {
			w.t.Fatal(err)
		}
		out = append(out, fmt.Sprintf("%d-%02d %s %d %s", year, month, country, limit, at.UTC().Format(time.RFC3339)))
	}
	if err := rows.Err(); err != nil {
		w.t.Fatal(err)
	}
	return strings.Join(out, "; ")
}

func TestAnAgeResultIsStoredOncePerChangeOfTheBirthAnswer(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	player := w.player()
	other := w.player()
	first := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	results := []privacy.AgeResult{
		{Birth: privacy.Birth{Year: 2010, Month: 4}, Country: "AZ", MinAccountAge: 13, At: first},
		{Birth: privacy.Birth{Year: 2010, Month: 4}, Country: "AZ", MinAccountAge: 13, At: first.Add(time.Hour)},
		{Birth: privacy.Birth{Year: 2009, Month: 4}, Country: "", MinAccountAge: 14, At: first.Add(2 * time.Hour)},
		{Birth: privacy.Birth{Year: 2010, Month: 4}, Country: "DE", MinAccountAge: 16, At: first.Add(3 * time.Hour)},
	}
	for _, result := range results {
		if err := w.store.RecordAge(ctx, player, result); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.store.RecordAge(ctx, other, results[0]); err != nil {
		t.Fatal(err)
	}
	want := "2010-04 AZ 13 2026-11-29T10:00:00Z; 2009-04 - 14 2026-11-29T12:00:00Z; 2010-04 DE 16 2026-11-29T13:00:00Z"
	if got := w.ageRecords(player); got != want {
		t.Fatalf("records %s, want %s", got, want)
	}
	if got := w.ageRecords(other); got != "2010-04 AZ 13 2026-11-29T10:00:00Z" {
		t.Fatalf("other account records %s", got)
	}
}

func TestPurgeAlsoDeletesTheAgeResultsOfExpiredTombstones(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	expired := w.tombstone(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), 1)
	active := w.player()
	result := privacy.AgeResult{Birth: privacy.Birth{Year: 2000, Month: 1}, Country: "AZ", MinAccountAge: 13, At: now}
	for _, account := range []string{expired, active} {
		if err := w.store.RecordAge(ctx, account, result); err != nil {
			t.Fatal(err)
		}
	}
	purge := consent.NewPurge(w.store, func() (int, bool) { return 3, true }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if purged, err := purge.Once(ctx, time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)); err != nil || purged != 2 {
		t.Fatalf("purged %d %v, want the consent and the age record", purged, err)
	}
	if got := w.ageRecords(expired); got != "" {
		t.Fatalf("expired tombstone keeps %s", got)
	}
	if got := w.ageRecords(active); got == "" {
		t.Fatal("an active account lost its age record")
	}
}
