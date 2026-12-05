using HypeDomino.Core.Config;
using HypeDomino.Game.Training;

namespace HypeDomino.Game.Lobby
{
    public sealed class LobbyTraining
    {
        readonly MatchQueue queue;
        readonly LobbyPlay play;
        readonly ITrainingGame game;
        readonly FeatureFlags flags;

        public LobbyTraining(MatchQueue queue, LobbyPlay play, ITrainingGame game, FeatureFlags flags = null)
        {
            this.queue = queue;
            this.play = play;
            this.game = game;
            this.flags = flags;
        }

        public bool Offered => flags.IsOn(FeatureFlagKeys.Training);

        public PlayCardState State => QueueBusy ? PlayCardState.Locked : PlayCardState.Ready;

        bool QueueBusy => play.ProvingDevice || queue.AwaitingReply || queue.Phase == QueuePhase.Searching || queue.Phase == QueuePhase.MatchFound;

        public bool Start() => Offered && State == PlayCardState.Ready && game.TryStart();
    }
}
