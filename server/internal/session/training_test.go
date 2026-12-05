package session

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/Alievs-corp/hypedomino/server/internal/bot"
	"github.com/Alievs-corp/hypedomino/server/internal/gateway"
	pb "github.com/Alievs-corp/hypedomino/server/internal/pb/hypedomino/v1"
	"github.com/Alievs-corp/hypedomino/server/internal/room"
	"github.com/Alievs-corp/hypedomino/server/internal/rules"
)

type trainerLog struct {
	mu      sync.Mutex
	manager *Manager
	clock   *fakeClock
	t       *testing.T
	err     error
	started []string
}

func (l *trainerLog) Start(_ context.Context, account, session string, mode rules.Mode, level bot.Level) error {
	l.mu.Lock()
	l.started = append(l.started, account+"/"+session+"/"+mode.String()+"/"+level.String())
	l.mu.Unlock()
	if l.err != nil {
		return l.err
	}
	r := room.New(room.Options{Kind: room.KindTraining, Mode: mode, Config: rules.DefaultConfig(), Bot: bot.DefaultConfig(), BotLevel: level, Seed: 5, Clock: l.clock, Roster: []room.Player{{Seat: rules.SeatX}, {Seat: rules.SeatY, Bot: true}}})
	ctx, cancel := context.WithCancel(context.Background())
	go r.Run(ctx)
	l.t.Cleanup(func() { cancel(); <-r.Done() })
	return l.manager.Place(session, account, r, rules.SeatX)
}

func (l *trainerLog) calls() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.started)
}

func trainingTable(t *testing.T) (*table, *trainerLog, *queueLog) {
	t.Helper()
	tab, _ := newLobbyTable(t)
	trainer := &trainerLog{manager: tab.manager, clock: tab.clock, t: t}
	queue := &queueLog{}
	tab.manager.Train(trainer)
	tab.manager.Queue(queue)
	return tab, trainer, queue
}

func startTraining(mode pb.Mode, level pb.BotLevel) *pb.Envelope {
	return &pb.Envelope{ProtocolVersion: gateway.ProtocolVersion, Payload: &pb.Envelope_StartTrainingIntent{StartTrainingIntent: &pb.StartTrainingIntent{Mode: mode, Level: level}}}
}

func (p *player) trainingState() *pb.TrainingState {
	p.t.Helper()
	return p.until(func(f *pb.Envelope) bool { return f.GetTrainingState() != nil }).GetTrainingState()
}

func TestATrainingStartIsRefusedWithItsReason(t *testing.T) {
	cases := []struct {
		name    string
		mode    pb.Mode
		level   pb.BotLevel
		fail    error
		inLobby bool
		want    pb.TrainingRefusal
		started int
	}{
		{"unknown mode", pb.Mode_MODE_UNSPECIFIED, pb.BotLevel_BOT_LEVEL_EASY, nil, false, pb.TrainingRefusal_TRAINING_REFUSAL_INVALID_MODE, 0},
		{"unknown level", pb.Mode_MODE_1V1, pb.BotLevel_BOT_LEVEL_UNSPECIFIED, nil, false, pb.TrainingRefusal_TRAINING_REFUSAL_INVALID_LEVEL, 0},
		{"level out of range", pb.Mode_MODE_2V2, pb.BotLevel(9), nil, false, pb.TrainingRefusal_TRAINING_REFUSAL_INVALID_LEVEL, 0},
		{"in a friend lobby", pb.Mode_MODE_1V1, pb.BotLevel_BOT_LEVEL_HARD, nil, true, pb.TrainingRefusal_TRAINING_REFUSAL_IN_LOBBY, 0},
		{"room cannot open", pb.Mode_MODE_2V2, pb.BotLevel_BOT_LEVEL_MEDIUM, errors.New("draining"), false, pb.TrainingRefusal_TRAINING_REFUSAL_UNAVAILABLE, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tab, trainer, _ := trainingTable(t)
			trainer.err = c.fail
			p := tab.member("ana")
			if c.inLobby {
				p.lobby(command(pb.LobbyCommand_LOBBY_COMMAND_CREATE))
				p.lobbyState()
			}
			p.write(startTraining(c.mode, c.level))
			state := p.trainingState()
			if state.GetRefusal() != c.want || state.GetMode() != c.mode || state.GetLevel() != c.level {
				t.Fatalf("training state %v, want refusal %v", state, c.want)
			}
			if got := len(trainer.calls()); got != c.started {
				t.Fatalf("%d training starts, want %d", got, c.started)
			}
		})
	}
}

func TestATrainingStartWithoutATrainerIsUnavailable(t *testing.T) {
	tab, _ := newLobbyTable(t)
	p := tab.member("ana")
	p.write(startTraining(pb.Mode_MODE_1V1, pb.BotLevel_BOT_LEVEL_EASY))
	if state := p.trainingState(); state.GetRefusal() != pb.TrainingRefusal_TRAINING_REFUSAL_UNAVAILABLE {
		t.Fatalf("training state %v", state)
	}
}

func TestARunningTrainingMatchBlocksTheQueueAndAnotherStart(t *testing.T) {
	tab, trainer, queue := trainingTable(t)
	token := tab.manager.Create("ana")
	p := tab.connect(token, true)
	p.write(startTraining(pb.Mode_MODE_1V1, pb.BotLevel_BOT_LEVEL_EASY))
	if view := p.view(); view.GetState() != pb.MatchState_MATCH_STATE_LOADING {
		t.Fatalf("the training start answered %v", view)
	}
	if got := trainer.calls(); !slices.Equal(got, []string{"ana/" + token + "/1v1/easy"}) {
		t.Fatalf("training starts %v", got)
	}
	p.write(&pb.Envelope{ProtocolVersion: gateway.ProtocolVersion, Payload: &pb.Envelope_JoinQueueIntent{JoinQueueIntent: &pb.JoinQueueIntent{Mode: pb.Mode_MODE_1V1, Queue: pb.QueueKind_QUEUE_KIND_CASUAL}}})
	if state := p.queueState(); state.GetRefusal() != pb.QueueRefusal_QUEUE_REFUSAL_IN_MATCH {
		t.Fatalf("a queue join during training answered %v", state)
	}
	p.write(startTraining(pb.Mode_MODE_2V2, pb.BotLevel_BOT_LEVEL_HARD))
	if state := p.trainingState(); state.GetRefusal() != pb.TrainingRefusal_TRAINING_REFUSAL_IN_MATCH {
		t.Fatalf("a second training start answered %v", state)
	}
	queue.mu.Lock()
	defer queue.mu.Unlock()
	if !slices.Equal(queue.left, []string{"ana"}) || len(queue.joined) != 0 {
		t.Fatalf("queue left %v joined %v", queue.left, queue.joined)
	}
}

func TestATrainingStartIsCheckedForDeviceIntegrityLikeACasualEntry(t *testing.T) {
	tab, trainer, queue := trainingTable(t)
	checks := &integrityLog{}
	tab.manager.CheckIntegrity(checks)
	token := tab.manager.Create("ana")
	p := tab.connect(token, true)
	start := startTraining(pb.Mode_MODE_1V1, pb.BotLevel_BOT_LEVEL_MEDIUM)
	start.GetStartTrainingIntent().Integrity = &pb.IntegrityProof{Proof: &pb.IntegrityProof_PlayIntegrityToken{PlayIntegrityToken: "proof"}}
	p.write(start)
	if state := p.trainingState(); state.GetRefusal() != pb.TrainingRefusal_TRAINING_REFUSAL_INTEGRITY_FAILED || state.GetLevel() != pb.BotLevel_BOT_LEVEL_MEDIUM {
		t.Fatalf("a refused device answered %v", state)
	}
	if got := trainer.calls(); len(got) != 0 {
		t.Fatalf("training started for a refused device: %v", got)
	}
	checks.setAllow(true)
	p.write(start)
	if view := p.view(); view.GetState() != pb.MatchState_MATCH_STATE_LOADING {
		t.Fatalf("an allowed device answered %v", view)
	}
	checks.mu.Lock()
	defer checks.mu.Unlock()
	casual := "ana/" + token + "/QUEUE_KIND_CASUAL"
	if !slices.Equal(checks.started, []string{casual, casual}) || !slices.Equal(checks.proofs, []string{"proof", "proof"}) {
		t.Fatalf("checked %v with proofs %v", checks.started, checks.proofs)
	}
	queue.mu.Lock()
	defer queue.mu.Unlock()
	if !slices.Equal(queue.left, []string{"ana"}) {
		t.Fatalf("queue left %v", queue.left)
	}
}

func TestAnInvalidTrainingStartIsRefusedBeforeTheIntegrityCheck(t *testing.T) {
	tab, _, _ := trainingTable(t)
	checks := &integrityLog{}
	tab.manager.CheckIntegrity(checks)
	p := tab.member("ana")
	p.write(startTraining(pb.Mode_MODE_UNSPECIFIED, pb.BotLevel_BOT_LEVEL_EASY))
	if state := p.trainingState(); state.GetRefusal() != pb.TrainingRefusal_TRAINING_REFUSAL_INVALID_MODE {
		t.Fatalf("an invalid start answered %v", state)
	}
	checks.mu.Lock()
	defer checks.mu.Unlock()
	if len(checks.started) != 0 {
		t.Fatalf("an invalid start was checked: %v", checks.started)
	}
}

func TestTheTrainingFlagClosesTrainingStartsForTheConnectionsPlatformAndVersion(t *testing.T) {
	tab, trainer, queue := trainingTable(t)
	var asked []string
	var mu sync.Mutex
	tab.manager.FollowFlags(func(name string, platform pb.Platform, appVersion string) bool {
		mu.Lock()
		defer mu.Unlock()
		asked = append(asked, name+"/"+platform.String()+"/"+appVersion)
		return platform != pb.Platform_PLATFORM_IOS
	})
	ios := tab.connectWith(&pb.ClientHello{AppVersion: "1.2.0", Platform: pb.Platform_PLATFORM_IOS, SessionToken: tab.manager.Create("ana")}, true)
	androidToken := tab.manager.Create("ben")
	android := tab.connectWith(&pb.ClientHello{AppVersion: "1.2.0", Platform: pb.Platform_PLATFORM_ANDROID, SessionToken: androidToken}, true)
	ios.write(startTraining(pb.Mode_MODE_2V2, pb.BotLevel_BOT_LEVEL_HARD))
	if state := ios.trainingState(); state.GetRefusal() != pb.TrainingRefusal_TRAINING_REFUSAL_CLOSED || state.GetMode() != pb.Mode_MODE_2V2 || state.GetLevel() != pb.BotLevel_BOT_LEVEL_HARD {
		t.Fatalf("a training start with the flag off answered %v", state)
	}
	android.write(startTraining(pb.Mode_MODE_1V1, pb.BotLevel_BOT_LEVEL_EASY))
	if view := android.view(); view.GetState() != pb.MatchState_MATCH_STATE_LOADING {
		t.Fatalf("a training start outside the flag's audience answered %v", view)
	}
	if got := trainer.calls(); !slices.Equal(got, []string{"ben/" + androidToken + "/1v1/easy"}) {
		t.Fatalf("training starts %v", got)
	}
	queue.mu.Lock()
	defer queue.mu.Unlock()
	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(queue.left, []string{"ben"}) || !slices.Equal(asked, []string{"training.enabled/PLATFORM_IOS/1.2.0", "training.enabled/PLATFORM_ANDROID/1.2.0"}) {
		t.Fatalf("queue left %v asked %v", queue.left, asked)
	}
}
