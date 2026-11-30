using System;
using HypeDomino.Net;

namespace HypeDomino.Game.Match
{
    public sealed class MatchResultScreen
    {
        readonly AppFlow flow;
        readonly Func<MatchResult, Action<MatchRewardsLoadResult>, bool> loadRewards;
        readonly Func<bool> playAgainOffered;
        readonly Func<bool> playAgain;
        readonly Action<MatchRewardsLoadResult> rewardsRead;

        public MatchResultScreen(AppFlow flow, Func<MatchResult, Action<MatchRewardsLoadResult>, bool> loadRewards, Func<bool> playAgainOffered, Func<bool> playAgain)
        {
            this.flow = flow ?? throw new ArgumentNullException(nameof(flow));
            this.loadRewards = loadRewards ?? throw new ArgumentNullException(nameof(loadRewards));
            this.playAgainOffered = playAgainOffered ?? throw new ArgumentNullException(nameof(playAgainOffered));
            this.playAgain = playAgain ?? throw new ArgumentNullException(nameof(playAgain));
            rewardsRead = RewardsRead;
            flow.Changed += FlowChanged;
        }

        public MatchResult Result { get; } = new();

        public bool Open { get; private set; }

        public bool PlayAgainOffered => Open && playAgainOffered();

        public event Action Opened;

        public event Action Changed;

        public void Read(MatchSnapshot view)
        {
            if (!Result.Read(view) || flow.State != AppState.Match) return;
            Open = true;
            loadRewards(Result, rewardsRead);
            Opened?.Invoke();
            Changed?.Invoke();
        }

        public bool PlayAgain() => Open && playAgain();

        public bool BackToLobby() => Open && flow.LeaveMatch();

        void FlowChanged(AppState state)
        {
            if (!Open || state == AppState.Match) return;
            Open = false;
            Changed?.Invoke();
        }

        void RewardsRead(MatchRewardsLoadResult read)
        {
            if (Open) Changed?.Invoke();
        }
    }
}
