package matchstart

import (
	"context"
	"log/slog"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/bot"
	"github.com/Alievs-corp/hypedomino/server/internal/matchmaking"
	"github.com/Alievs-corp/hypedomino/server/internal/matchstore"
	"github.com/Alievs-corp/hypedomino/server/internal/panics"
	"github.com/Alievs-corp/hypedomino/server/internal/replay"
	"github.com/Alievs-corp/hypedomino/server/internal/room"
	"github.com/Alievs-corp/hypedomino/server/internal/rules"
)

type Trainer struct {
	rooms   Rooms
	seats   Seater
	archive Archive
	roster  RosterFunc
	tables  TableFunc
	grace   time.Duration
	clock   room.Clock
	random  Random
	logger  *slog.Logger
}

func NewTrainer(rooms Rooms, seats Seater, archive Archive, roster RosterFunc, tables TableFunc, grace time.Duration, clock room.Clock, random Random, logger *slog.Logger) *Trainer {
	return &Trainer{rooms: rooms, seats: seats, archive: archive, roster: roster, tables: tables, grace: grace, clock: clock, random: random, logger: logger}
}

func trainingMatch(account string, mode rules.Mode) matchmaking.Match {
	match := matchmaking.Match{Mode: mode}
	for at, seat := range mode.Seats() {
		if at == 0 {
			match.Seats = append(match.Seats, matchmaking.Seat{Seat: seat, Account: account})
			continue
		}
		match.Seats = append(match.Seats, matchmaking.Seat{Seat: seat, Bot: true})
	}
	return match
}

func (t *Trainer) Start(ctx context.Context, account, session string, mode rules.Mode, level bot.Level) error {
	err := t.start(ctx, account, session, mode, level)
	if err != nil {
		t.logger.Error("starting a training match failed", "account", account, "mode", mode, "level", level, "error", err)
	}
	return err
}

func (t *Trainer) start(ctx context.Context, account, session string, mode rules.Mode, level bot.Level) error {
	match := trainingMatch(account, mode)
	roster, err := t.roster(ctx, match)
	if err != nil {
		return err
	}
	seed := t.random.Uint64()
	begun := started(match, roster, seed, t.clock.Now())
	begun.Kind = matchstore.KindTraining
	if err := t.archive.Begin(ctx, begun); err != nil {
		return err
	}
	options := room.Options{Kind: room.KindTraining, MatchID: begun.ID, Mode: mode, Config: rules.DefaultConfig(), Bot: bot.DefaultConfig(), BotLevel: level, Seed: seed, Clock: t.clock, Roster: roster, ReconnectGrace: t.grace}
	chooseTable(&options, t.tables)
	r, err := t.rooms.Open(options)
	if err != nil {
		t.finish(matchstore.FinishedFrom(begun, replay.Record{}, t.clock.Now()))
		return err
	}
	go t.archived(r, begun)
	player := match.Seats[0].Seat
	if err := t.seats.Place(session, account, r, player); err != nil {
		r.Leave(player)
		return err
	}
	return nil
}

func (t *Trainer) archived(r *room.Room, s matchstore.Started) {
	defer func() { panics.Caught("training archive", recover(), "match", s.ID) }()
	record, recorded := r.FinalRecord()
	byBot := map[rules.Seat]bool{}
	for _, p := range s.Participants {
		if !p.Bot {
			byBot[p.Seat] = r.FinalPresence(p.Seat).ByBot
		}
	}
	t.finish(trainingFinished(s, record, recorded, byBot, t.clock.Now()))
}

func trainingFinished(s matchstore.Started, record replay.Record, recorded bool, byBot map[rules.Seat]bool, now time.Time) matchstore.Finished {
	unpaid := func(seat rules.Seat) (bool, bool) {
		return byBot[seat], false
	}
	return finishedWith(s, record, recorded, unpaid, nil, now)
}

func (t *Trainer) finish(f matchstore.Finished) {
	if err := t.archive.Finish(context.Background(), f); err != nil {
		t.logger.Error("archiving a finished training match failed", "match", f.ID, "error", err)
	}
}
