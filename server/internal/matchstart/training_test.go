package matchstart_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/bot"
	"github.com/Alievs-corp/hypedomino/server/internal/matchmaking"
	"github.com/Alievs-corp/hypedomino/server/internal/matchstart"
	"github.com/Alievs-corp/hypedomino/server/internal/matchstore"
	"github.com/Alievs-corp/hypedomino/server/internal/room"
	"github.com/Alievs-corp/hypedomino/server/internal/rules"
)

type refusingSeats struct{ *fakes }

func (refusingSeats) Place(id, account string, r *room.Room, seat rules.Seat) error {
	return errors.New("already seated")
}

func trainer(f *fakes, seats matchstart.Seater) *matchstart.Trainer {
	roster := func(ctx context.Context, match matchmaking.Match) ([]room.Player, error) {
		players := make([]room.Player, 0, len(match.Seats))
		for _, seat := range match.Seats {
			players = append(players, room.Player{Seat: seat.Seat, Bot: seat.Bot})
		}
		return players, nil
	}
	return matchstart.NewTrainer(f, seats, f, roster, starterTable, 90*time.Second, clock{}, rand.New(rand.NewPCG(3, 4)), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestATrainingStartSeatsThePlayerAgainstBotsOfTheChosenLevel(t *testing.T) {
	cases := []struct {
		mode   rules.Mode
		level  bot.Level
		player rules.Seat
	}{
		{rules.Mode1v1, bot.Easy, rules.SeatX},
		{rules.Mode2v2, bot.Medium, rules.SeatNorth},
		{rules.Mode2v2, bot.Hard, rules.SeatNorth},
	}
	for _, c := range cases {
		t.Run(c.mode.String()+" "+c.level.String(), func(t *testing.T) {
			f := &fakes{seated: map[string]rules.Seat{}}
			if err := trainer(f, f).Start(context.Background(), "a", "sa", c.mode, c.level); err != nil {
				t.Fatal(err)
			}
			if f.options.Kind != room.KindTraining || f.options.Mode != c.mode || f.options.BotLevel != c.level || f.options.ReconnectGrace != 90*time.Second || f.options.Table != "table.starter" {
				t.Fatalf("room options %+v", f.options)
			}
			if seat, ok := f.seated["sa"]; !ok || seat != c.player {
				t.Fatalf("seated %v", f.seated)
			}
			if len(f.begun) != 1 || f.begun[0].Kind != matchstore.KindTraining || f.begun[0].ID != f.options.MatchID || len(f.begun[0].Participants) != c.mode.Players() {
				t.Fatalf("begun %+v", f.begun)
			}
			for _, p := range f.begun[0].Participants {
				if human := p.Seat == c.player; p.Bot == human || (human && p.Account != "a") {
					t.Fatalf("participant %+v", p)
				}
			}
		})
	}
}

func TestATrainingRoomThatCannotOpenWritesNoMatch(t *testing.T) {
	f := &fakes{seated: map[string]rules.Seat{}, openErr: errors.New("draining")}
	if err := trainer(f, f).Start(context.Background(), "a", "sa", rules.Mode1v1, bot.Easy); err == nil {
		t.Fatal("a room that cannot open started")
	}
	if len(f.seated) != 0 || len(f.begun) != 0 || len(f.finished) != 0 {
		t.Fatalf("seated %v begun %+v finished %+v", f.seated, f.begun, f.finished)
	}
}

func TestATrainingMatchThatCannotBeWrittenClosesItsRoom(t *testing.T) {
	f := &fakes{seated: map[string]rules.Seat{}, beginErr: errors.New("database down")}
	if err := trainer(f, f).Start(context.Background(), "a", "sa", rules.Mode2v2, bot.Medium); err == nil {
		t.Fatal("an unwritten training match started")
	}
	if len(f.seated) != 0 || len(f.finished) != 0 {
		t.Fatalf("seated %v finished %+v", f.seated, f.finished)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go f.opened.Run(ctx)
	select {
	case <-f.opened.Finished():
	case <-time.After(5 * time.Second):
		t.Fatal("the room of an unwritten training match kept running")
	}
}

func TestATrainingPlayerWhoCannotBeSeatedLeavesTheRoom(t *testing.T) {
	f := &fakes{seated: map[string]rules.Seat{}}
	if err := trainer(f, refusingSeats{f}).Start(context.Background(), "a", "sa", rules.Mode2v2, bot.Hard); err == nil {
		t.Fatal("an unseated player started training")
	}
	if f.options.Kind != room.KindTraining || len(f.begun) != 1 {
		t.Fatalf("options %+v begun %+v", f.options, f.begun)
	}
}
