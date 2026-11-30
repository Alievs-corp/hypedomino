package room

import (
	"context"
	"testing"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/bot"
	"github.com/Alievs-corp/hypedomino/server/internal/replay"
	"github.com/Alievs-corp/hypedomino/server/internal/rules"
)

func botRoster(mode rules.Mode, human rules.Seat) []Player {
	var roster []Player
	for _, seat := range mode.Seats() {
		roster = append(roster, Player{Seat: seat, Bot: seat != human})
	}
	return roster
}

func openRoom(t *testing.T, kind Kind, mode rules.Mode, human rules.Seat, grace time.Duration) (*Room, *fakeClock) {
	t.Helper()
	clock := newFakeClock()
	r := New(Options{Kind: kind, Mode: mode, Config: rules.DefaultConfig(), Bot: bot.DefaultConfig(), BotLevel: bot.Easy, Seed: 21, Clock: clock, Roster: botRoster(mode, human), ReconnectGrace: grace})
	ctx, cancel := context.WithCancel(context.Background())
	go r.Run(ctx)
	t.Cleanup(func() {
		cancel()
		<-r.Done()
	})
	return r, clock
}

func ended(r *Room) bool {
	select {
	case <-r.Finished():
		return true
	default:
		return false
	}
}

func TestATrainingMatchEndsWithoutAResultWhenThePlayerLeaves(t *testing.T) {
	cases := []struct {
		name      string
		kind      Kind
		mode      rules.Mode
		human     rules.Seat
		abandoned bool
	}{
		{"training 1v1", KindTraining, rules.Mode1v1, rules.SeatX, true},
		{"training 2v2", KindTraining, rules.Mode2v2, rules.SeatNorth, true},
		{"casual 1v1 is played on by the bot", KindCasual, rules.Mode1v1, rules.SeatX, false},
		{"custom 2v2 is played on by the bot", KindCustom, rules.Mode2v2, rules.SeatNorth, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, clock := openRoom(t, c.kind, c.mode, c.human, time.Hour)
			sink := make(chanSink, 4096)
			r.Join(c.human, sink)
			r.Loading(c.human, 100, true)
			snapshotOf(r, c.human)
			clock.fire()
			if v := snapshotOf(r, c.human); v.State == StateLoading || v.State == StateFinished {
				t.Fatalf("the loading deadline did not start play: state %v", v.State)
			}
			r.Leave(c.human)
			v := snapshotOf(r, c.human)
			reply := make(chan replay.Record, 1)
			r.Record(reply)
			record := <-reply
			if c.abandoned {
				if !ended(r) || v.State != StateFinished || v.HasWinner || record.HasResult {
					t.Fatalf("an abandoned training match: ended %v, state %v, winner %v, result %v", ended(r), v.State, v.HasWinner, record.HasResult)
				}
				return
			}
			if ended(r) && !record.HasResult {
				t.Fatalf("a %s match ended without a result after the player left", c.kind)
			}
		})
	}
}

func TestAnAbsenceLongerThanTheGraceEndsTrainingOnlyForThePlayer(t *testing.T) {
	cases := []struct {
		name   string
		kind   Kind
		absent rules.Seat
		away   time.Duration
		ended  bool
	}{
		{"the player past the grace", KindTraining, rules.SeatNorth, time.Hour, true},
		{"the player within the grace", KindTraining, rules.SeatNorth, 59 * time.Minute, false},
		{"the bot partner past the grace", KindTraining, rules.SeatSouth, time.Hour, false},
		{"a bot opponent past the grace", KindTraining, rules.SeatEast, time.Hour, false},
		{"a casual player past the grace", KindCasual, rules.SeatNorth, time.Hour, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			clock := newFakeClock()
			r := New(Options{Kind: c.kind, Mode: rules.Mode2v2, Config: rules.DefaultConfig(), Bot: bot.DefaultConfig(), Clock: clock, Roster: botRoster(rules.Mode2v2, rules.SeatNorth), ReconnectGrace: time.Hour})
			r.open()
			r.seats[c.absent].absentSince = clock.Now()
			clock.now = clock.now.Add(c.away)
			r.settleAbsences()
			if r.ended != c.ended {
				t.Fatalf("ended %v, want %v", r.ended, c.ended)
			}
			if c.ended && (r.state != StateFinished || r.timer != nil) {
				t.Fatalf("an abandoned room is in state %v with a timer %v", r.state, r.timer)
			}
		})
	}
}
