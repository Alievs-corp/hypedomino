package matchreward_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/db/dbtest"
	"github.com/Alievs-corp/hypedomino/server/internal/matchreward"
	"github.com/Alievs-corp/hypedomino/server/internal/matchstore"
	"github.com/Alievs-corp/hypedomino/server/internal/rules"
	"github.com/Alievs-corp/hypedomino/server/internal/wallet"
)

func TestMain(m *testing.M) {
	os.Exit(dbtest.Main(m))
}

var start = time.Date(2026, 11, 3, 10, 0, 0, 0, time.UTC)

func TestMatchCoinsStopAtTheDailyCapAndTheFirstWinPaysOncePerDay(t *testing.T) {
	_, pool := dbtest.Fresh(t)
	ctx := context.Background()
	walletStore := wallet.NewStore(pool)
	store := matchreward.NewStore(pool, matchreward.NewWatcher(pool, slog.New(slog.NewTextHandler(io.Discard, nil))), walletStore)
	var account string
	if err := pool.QueryRow(ctx, `insert into accounts (created_at) values ($1) returning id`, start.Add(-time.Hour)).Scan(&account); err != nil {
		t.Fatal(err)
	}
	win := func(id string, at time.Time) matchreward.Match {
		return matchreward.Match{ID: id, Account: account, Mode: rules.Mode1v1, Kind: matchstore.KindRanked, Won: true, EndedAt: at}
	}
	first, err := store.Award(ctx, win("m0", start))
	if err != nil || first.Coins != 30 || first.FirstWin != 100 {
		t.Fatalf("first win %+v, %v", first, err)
	}
	if replay, err := store.Award(ctx, win("m0", start)); err != nil || replay.Coins != 0 || replay.FirstWin != 0 {
		t.Fatalf("replay %+v, %v", replay, err)
	}
	var total int64
	for i := 1; i <= 13; i++ {
		result, err := store.Award(ctx, win(fmt.Sprintf("m%d", i), start.Add(time.Duration(i)*time.Minute)))
		if err != nil || result.FirstWin != 0 {
			t.Fatalf("match %d %+v, %v", i, result, err)
		}
		total += result.Coins
	}
	if total != 370 {
		t.Fatalf("13 more wins paid %d, want the 370 left under the cap", total)
	}
	if custom, err := store.Award(ctx, matchreward.Match{ID: "c1", Account: account, Mode: rules.Mode1v1, Kind: matchstore.KindCustom, Won: true, EndedAt: start}); err != nil || custom != (matchreward.Result{}) {
		t.Fatalf("custom room %+v, %v", custom, err)
	}
	nextDay, err := store.Award(ctx, win("n1", start.Add(14*time.Hour)))
	if err != nil || nextDay.Coins != 30 || nextDay.FirstWin != 100 {
		t.Fatalf("next economy day %+v, %v", nextDay, err)
	}
	if balance, err := walletStore.Balance(ctx, account, wallet.Coin); err != nil || balance != 630 {
		t.Fatalf("balance %d, %v", balance, err)
	}
}

func TestTrainingPaysFiveMatchesADayInsideTheCapAndNoFirstWin(t *testing.T) {
	_, pool := dbtest.Fresh(t)
	ctx := context.Background()
	walletStore := wallet.NewStore(pool)
	store := matchreward.NewStore(pool, matchreward.NewWatcher(pool, slog.New(slog.NewTextHandler(io.Discard, nil))), walletStore)
	var account string
	if err := pool.QueryRow(ctx, `insert into accounts (created_at) values ($1) returning id`, start.Add(-time.Hour)).Scan(&account); err != nil {
		t.Fatal(err)
	}
	match := func(kind, id string, at time.Time) matchreward.Match {
		return matchreward.Match{ID: id, Account: account, Mode: rules.Mode2v2, Kind: kind, Won: true, BotSeat: kind == matchstore.KindTraining, EndedAt: at}
	}
	paid := []int64{}
	for i := 1; i <= 6; i++ {
		result, err := store.Award(ctx, match(matchstore.KindTraining, fmt.Sprintf("t%d", i), start.Add(time.Duration(i)*time.Minute)))
		if err != nil || result.FirstWin != 0 {
			t.Fatalf("training %d %+v, %v", i, result, err)
		}
		paid = append(paid, result.Coins)
	}
	if fmt.Sprint(paid) != "[6 6 6 6 6 0]" {
		t.Fatalf("six training wins paid %v, want five of 6 and then 0", paid)
	}
	if replay, err := store.Award(ctx, match(matchstore.KindTraining, "t5", start.Add(5*time.Minute))); err != nil || replay != (matchreward.Result{}) {
		t.Fatalf("a redelivered training match %+v, %v", replay, err)
	}
	var source string
	if err := pool.QueryRow(ctx, `select source_type from ledger_entries where account_id = $1 and idempotency_key = 'match:t1'`, account).Scan(&source); err != nil || source != matchreward.SourceTraining {
		t.Fatalf("training entry source %q, %v", source, err)
	}
	var ranked int64
	for i := 1; i <= 13; i++ {
		result, err := store.Award(ctx, match(matchstore.KindRanked, fmt.Sprintf("r%d", i), start.Add(time.Hour+time.Duration(i)*time.Minute)))
		if err != nil {
			t.Fatal(err)
		}
		if i == 1 && result.FirstWin != 100 {
			t.Fatalf("training used up the first win: %+v", result)
		}
		ranked += result.Coins
	}
	if ranked != 370 {
		t.Fatalf("ranked wins after training paid %d, want the 370 left under the cap", ranked)
	}
	nextDay, err := store.Award(ctx, match(matchstore.KindTraining, "t7", start.Add(15*time.Hour)))
	if err != nil || nextDay.Coins != 6 {
		t.Fatalf("training on the next economy day %+v, %v", nextDay, err)
	}
}
