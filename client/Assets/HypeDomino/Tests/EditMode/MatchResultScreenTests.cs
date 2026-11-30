using System;
using System.Collections.Generic;
using Google.Protobuf;
using HypeDomino.Game;
using HypeDomino.Game.Match;
using HypeDomino.Net;
using Hypedomino.V1;
using NUnit.Framework;

namespace HypeDomino.Tests.EditMode
{
    public sealed class MatchResultScreenTests
    {
        const string MatchId = "0b9f6c1e-4d2a-4f61-9a57-3c8e2d7b5a10";

        AppFlow flow;
        MatchSnapshot snapshot;
        MatchResultScreen screen;
        List<Action<MatchRewardsLoadResult>> loads;
        bool offered;
        int taps;
        int opened;
        int changed;

        [SetUp]
        public void StartInAMatch()
        {
            flow = new AppFlow();
            snapshot = new MatchSnapshot();
            loads = new List<Action<MatchRewardsLoadResult>>();
            offered = true;
            taps = 0;
            opened = 0;
            changed = 0;
            screen = new MatchResultScreen(flow, Load, () => offered, Tap);
            screen.Opened += () => opened++;
            screen.Changed += () => changed++;
            flow.Hello(new ServerHello { Status = HelloStatus.Accepted, InMatch = true });
        }

        bool Load(MatchResult result, Action<MatchRewardsLoadResult> done)
        {
            Assert.AreSame(screen.Result, result);
            loads.Add(done);
            return true;
        }

        bool Tap()
        {
            taps++;
            return true;
        }

        static MatchView View(MatchState state) => new()
        {
            State = state,
            Seat = Seat.X,
            Mode = Mode._1V1,
            Winner = state == MatchState.Finished ? Team.A : Team.Unspecified,
            HandsPlayed = 5,
            Scores = new TeamPoints { TeamA = 365, TeamB = 120 },
            MatchId = state == MatchState.Finished ? MatchId : string.Empty,
        };

        void Receive(MatchState state)
        {
            Assert.IsTrue(snapshot.TryRead(View(state).ToByteArray()));
            flow.View(snapshot.State);
            screen.Read(snapshot);
        }

        static MatchRewardsLoadResult Failed() => new(MatchRewardsLoadOutcome.Failed, null, true);

        [Test]
        public void AFinishedViewInTheMatchOpensTheResultOnceAndLoadsItsRewards()
        {
            Receive(MatchState.Playing);
            Assert.IsFalse(screen.Open);
            Assert.AreEqual(0, opened);

            Receive(MatchState.Finished);
            Receive(MatchState.Finished);

            Assert.IsTrue(screen.Open);
            Assert.AreEqual(1, opened);
            Assert.AreEqual(1, changed);
            Assert.AreEqual(1, loads.Count);
            Assert.AreEqual(MatchOutcome.Won, screen.Result.Outcome);
            Assert.AreEqual(365u, screen.Result.MyScore);
            Assert.AreEqual(120u, screen.Result.TheirScore);
        }

        [Test]
        public void AFinishedViewOutsideTheMatchOpensNothing()
        {
            flow.Hello(new ServerHello { Status = HelloStatus.Accepted });
            Assert.AreEqual(AppState.Lobby, flow.State);

            Receive(MatchState.Finished);

            Assert.IsFalse(screen.Open);
            Assert.AreEqual(0, opened);
            Assert.IsEmpty(loads);
        }

        [Test]
        public void EveryRewardsReplyRaisesChangedOnlyWhileOpen()
        {
            Receive(MatchState.Finished);
            loads[0](Failed());
            Assert.AreEqual(2, changed);

            Assert.IsTrue(screen.BackToLobby());
            Assert.AreEqual(3, changed);
            loads[0](Failed());
            Assert.AreEqual(3, changed);
        }

        [Test]
        public void BackToLobbyLeavesTheFinishedMatchAndClosesTheResult()
        {
            Assert.IsFalse(screen.BackToLobby());
            Assert.AreEqual(AppState.Match, flow.State);

            Receive(MatchState.Finished);
            Assert.IsTrue(screen.BackToLobby());

            Assert.AreEqual(AppState.Lobby, flow.State);
            Assert.IsFalse(screen.Open);
            Assert.IsFalse(screen.BackToLobby());
        }

        [Test]
        public void PlayAgainIsOfferedAndTappedOnlyWhileOpen()
        {
            Assert.IsFalse(screen.PlayAgainOffered);
            Assert.IsFalse(screen.PlayAgain());
            Assert.AreEqual(0, taps);

            Receive(MatchState.Finished);
            Assert.IsTrue(screen.PlayAgainOffered);
            offered = false;
            Assert.IsFalse(screen.PlayAgainOffered);
            Assert.IsTrue(screen.PlayAgain());
            Assert.AreEqual(1, taps);
        }

        [Test]
        public void TheNextMatchOpensItsOwnResult()
        {
            Receive(MatchState.Finished);
            Assert.IsTrue(screen.BackToLobby());

            Receive(MatchState.Playing);
            Assert.AreEqual(AppState.Match, flow.State);
            Assert.IsFalse(screen.Open);
            Receive(MatchState.Finished);

            Assert.IsTrue(screen.Open);
            Assert.AreEqual(2, opened);
            Assert.AreEqual(2, loads.Count);
        }
    }
}
