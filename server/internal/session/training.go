package session

import (
	"context"

	"github.com/Alievs-corp/hypedomino/server/internal/bot"
	"github.com/Alievs-corp/hypedomino/server/internal/gateway"
	"github.com/Alievs-corp/hypedomino/server/internal/liveops"
	pb "github.com/Alievs-corp/hypedomino/server/internal/pb/hypedomino/v1"
	"github.com/Alievs-corp/hypedomino/server/internal/rules"
)

type Trainer interface {
	Start(ctx context.Context, account, session string, mode rules.Mode, level bot.Level) error
}

func (m *Manager) Train(trainer Trainer) {
	m.trainer = trainer
}

func trainingMode(mode pb.Mode) (rules.Mode, bool) {
	switch mode {
	case pb.Mode_MODE_1V1:
		return rules.Mode1v1, true
	case pb.Mode_MODE_2V2:
		return rules.Mode2v2, true
	}
	return 0, false
}

func trainingLevel(level pb.BotLevel) (bot.Level, bool) {
	switch level {
	case pb.BotLevel_BOT_LEVEL_EASY:
		return bot.Easy, true
	case pb.BotLevel_BOT_LEVEL_MEDIUM:
		return bot.Medium, true
	case pb.BotLevel_BOT_LEVEL_HARD:
		return bot.Hard, true
	}
	return 0, false
}

func (c *connection) StartTraining(intent *pb.StartTrainingIntent) {
	refusal := c.startTraining(intent)
	if refusal == pb.TrainingRefusal_TRAINING_REFUSAL_UNSPECIFIED {
		return
	}
	c.conn.Send(gateway.TrainingStateFrame(&pb.TrainingState{Refusal: refusal, Mode: intent.GetMode(), Level: intent.GetLevel()}, c.Acked()))
}

func (c *connection) startTraining(intent *pb.StartTrainingIntent) pb.TrainingRefusal {
	mode, modeOK := trainingMode(intent.GetMode())
	level, levelOK := trainingLevel(intent.GetLevel())
	account := c.session.account
	switch {
	case c.manager.trainer == nil:
		return pb.TrainingRefusal_TRAINING_REFUSAL_UNAVAILABLE
	case c.manager.InMatch(account):
		return pb.TrainingRefusal_TRAINING_REFUSAL_IN_MATCH
	case c.manager.lobbyOf(c.session) != nil:
		return pb.TrainingRefusal_TRAINING_REFUSAL_IN_LOBBY
	case !c.enabled(liveops.FlagTraining):
		return pb.TrainingRefusal_TRAINING_REFUSAL_CLOSED
	case !modeOK:
		return pb.TrainingRefusal_TRAINING_REFUSAL_INVALID_MODE
	case !levelOK:
		return pb.TrainingRefusal_TRAINING_REFUSAL_INVALID_LEVEL
	case !c.trainingIntegrity(intent):
		return pb.TrainingRefusal_TRAINING_REFUSAL_INTEGRITY_FAILED
	}
	ctx := context.Background()
	if c.manager.queue != nil {
		c.manager.queue.Leave(ctx, account)
	}
	if err := c.manager.trainer.Start(ctx, account, c.session.token, mode, level); err != nil {
		return pb.TrainingRefusal_TRAINING_REFUSAL_UNAVAILABLE
	}
	return pb.TrainingRefusal_TRAINING_REFUSAL_UNSPECIFIED
}

func (c *connection) trainingIntegrity(intent *pb.StartTrainingIntent) bool {
	if c.manager.checker == nil {
		return true
	}
	refusal := c.manager.checker.MatchStart(context.Background(), c.session.account, c.session.token, pb.QueueKind_QUEUE_KIND_CASUAL, intent.GetIntegrity())
	return refusal == pb.QueueRefusal_QUEUE_REFUSAL_UNSPECIFIED
}
