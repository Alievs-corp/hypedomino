package risk_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Alievs-corp/hypedomino/server/internal/anticheat"
	"github.com/Alievs-corp/hypedomino/server/internal/db/dbtest"
	"github.com/Alievs-corp/hypedomino/server/internal/risk"
)

var networkKey = bytes.Repeat([]byte{7}, 32)

func farmAccount(t *testing.T, pool *pgxpool.Pool, bot bool) string {
	t.Helper()
	var account string
	if err := pool.QueryRow(context.Background(), `insert into accounts (created_at, is_bot) values (now(), $1) returning id`, bot).Scan(&account); err != nil {
		t.Fatal(err)
	}
	return account
}

func usedDevice(t *testing.T, pool *pgxpool.Pool, account, device string, at time.Time) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `insert into auth_sessions (account_id, device_id, refresh_hash, created_at, last_seen_at, expires_at) values ($1, $2, '\x00', $3, $3, $4)`,
		account, device, at, at.Add(30*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
}

func farmSignals(t *testing.T, store *risk.Store, account string) []risk.Signal {
	t.Helper()
	signals, err := store.Signals(context.Background(), account)
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(signals, func(s risk.Signal) bool { return s.Kind != risk.KindFarm })
}

func TestFourAccountsOnOneDeviceInTheWindowEachGetOneFarmSignal(t *testing.T) {
	_, pool := dbtest.Fresh(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	store := risk.NewStore(pool)
	rule := anticheat.Farm{Device: anticheat.FarmLink{Accounts: 4, Window: 30 * 24 * time.Hour}}
	links := risk.NewFarmLinks(store, func() anticheat.Farm { return rule }, 10, nil, &fixedClock{now: now}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	first, second, third, late := farmAccount(t, pool, false), farmAccount(t, pool, false), farmAccount(t, pool, false), farmAccount(t, pool, false)
	bot, stale, elsewhere := farmAccount(t, pool, true), farmAccount(t, pool, false), farmAccount(t, pool, false)
	for _, account := range []string{first, second, third, bot} {
		usedDevice(t, pool, account, "install-1", now.Add(-time.Hour))
	}
	usedDevice(t, pool, stale, "install-1", now.Add(-31*24*time.Hour))
	usedDevice(t, pool, elsewhere, "install-2", now)
	links.ObserveSignIn(ctx, third, "install-1", "")
	if got := farmSignals(t, store, third); len(got) != 0 {
		t.Fatalf("three people and a bot on one device raised %+v", got)
	}

	usedDevice(t, pool, late, "install-1", now)
	links.ObserveSignIn(ctx, late, "install-1", "")
	links.ObserveSignIn(ctx, late, "install-1", "")
	for _, account := range []string{first, second, third, late} {
		got := farmSignals(t, store, account)
		if len(got) != 1 || got[0].Weight != 10 || got[0].Evidence["link"] != "device" || got[0].Evidence["accounts"] != float64(4) || got[0].Evidence["window_minutes"] != float64(43200) {
			t.Fatalf("account on the shared device has %+v", got)
		}
	}
	for _, account := range []string{bot, stale, elsewhere} {
		if got := farmSignals(t, store, account); len(got) != 0 {
			t.Fatalf("account outside the link has %+v", got)
		}
	}

	rule.Device.Accounts = 0
	newcomer := farmAccount(t, pool, false)
	usedDevice(t, pool, newcomer, "install-1", now)
	links.ObserveSignIn(ctx, newcomer, "install-1", "")
	if got := farmSignals(t, store, newcomer); len(got) != 0 {
		t.Fatalf("a device link turned off raised %+v", got)
	}
}

func TestTenAccountsOnOneNetworkInADayEachGetOneFarmSignalFromAKeyedHash(t *testing.T) {
	_, pool := dbtest.Fresh(t)
	ctx := context.Background()
	clock := &fixedClock{now: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}
	store := risk.NewStore(pool)
	rule := anticheat.Farm{Network: anticheat.FarmLink{Accounts: 3, Window: 24 * time.Hour}}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	links := risk.NewFarmLinks(store, func() anticheat.Farm { return rule }, 10, networkKey, clock, logger)

	yesterday := farmAccount(t, pool, false)
	clock.now = clock.now.Add(-25 * time.Hour)
	links.ObserveSignIn(ctx, yesterday, "", "203.0.113.7")
	clock.now = clock.now.Add(25 * time.Hour)
	first, second, third := farmAccount(t, pool, false), farmAccount(t, pool, false), farmAccount(t, pool, false)
	links.ObserveSignIn(ctx, first, "", "203.0.113.7")
	links.ObserveSignIn(ctx, second, "", "::ffff:203.0.113.7")
	links.ObserveSignIn(ctx, second, "", "198.51.100.1")
	if got := farmSignals(t, store, second); len(got) != 0 {
		t.Fatalf("two accounts on one network raised %+v", got)
	}
	links.ObserveSignIn(ctx, third, "", "203.0.113.7")
	links.ObserveSignIn(ctx, third, "", "203.0.113.7")
	for _, account := range []string{first, second, third} {
		got := farmSignals(t, store, account)
		if len(got) != 1 || got[0].Evidence["link"] != "network" || got[0].Evidence["accounts"] != float64(3) || got[0].Evidence["window_minutes"] != float64(1440) {
			t.Fatalf("account on the shared network has %+v", got)
		}
	}
	if got := farmSignals(t, store, yesterday); len(got) != 0 {
		t.Fatalf("an account seen before the window has %+v", got)
	}

	var rows, plain int
	if err := pool.QueryRow(ctx, `select count(*), count(*) filter (where position(convert_to('203.0.113.7', 'UTF8') in network_hash) > 0 or length(network_hash) <> 32) from sign_in_networks`).Scan(&rows, &plain); err != nil || rows != 5 || plain != 0 {
		t.Fatalf("network rows %d, %d not a 32-byte keyed hash: %v", rows, plain, err)
	}

	unkeyed := risk.NewFarmLinks(store, func() anticheat.Farm { return rule }, 10, nil, clock, logger)
	unkeyed.ObserveSignIn(ctx, farmAccount(t, pool, false), "", "192.0.2.1")
	links.ObserveSignIn(ctx, farmAccount(t, pool, false), "", "not an address")
	rule.Network.Accounts = 0
	links.ObserveSignIn(ctx, farmAccount(t, pool, false), "", "192.0.2.2")
	if err := pool.QueryRow(ctx, `select count(*) from sign_in_networks`).Scan(&rows); err != nil || rows != 5 {
		t.Fatalf("a node without a key, a link turned off or a bad address stored a network: %d %v", rows, err)
	}

	deleted, err := store.PurgeNetworks(ctx, clock.now.Add(-24*time.Hour))
	if err != nil || deleted != 1 {
		t.Fatalf("purge deleted %d: %v", deleted, err)
	}
}
