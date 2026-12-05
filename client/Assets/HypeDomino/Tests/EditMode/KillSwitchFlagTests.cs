using System;
using System.Collections.Generic;
using Google.Protobuf;
using HypeDomino.Core.Config;
using HypeDomino.Game;
using HypeDomino.Game.FriendLobby;
using HypeDomino.Game.Lobby;
using HypeDomino.Game.Shop;
using HypeDomino.Game.Training;
using HypeDomino.Game.Tutorial;
using HypeDomino.Net;
using HypeDomino.Net.Api;
using HypeDomino.Net.Integrity;
using Hypedomino.V1;
using NUnit.Framework;
using UnityEngine;
using Object = UnityEngine.Object;

namespace HypeDomino.Tests.EditMode
{
    public sealed class KillSwitchFlagTests
    {
        const ulong Nonce = 0x5EED_0145_0000_0007;
        const int Ranked1V1 = 0;
        const int Ranked2V2 = 1;
        const int Casual1V1 = 2;
        const int Casual2V2 = 3;
        const int Unset = -1;
        const string RoomUrl = "hypedomino://room/K7QM3X";

        const string ShopJson = @"{""version"":3,""sections"":[
{""section"":""featured"",""offers"":[{""id"":""offer.starter"",""kind"":""bundle"",""name_key"":""shop.offer.starter"",""product_id"":""offer_starter"",""cosmetics"":[],""owned"":[],""purchasable"":true},{""id"":""offer.pass_levels"",""kind"":""pass_levels"",""name_key"":""shop.offer.pass_levels"",""price_coins"":300,""cosmetics"":[],""owned"":[],""purchasable"":true}]},
{""section"":""pass"",""offers"":[{""id"":""offer.pass_premium"",""kind"":""pass"",""name_key"":""shop.offer.pass_premium"",""product_id"":""pass_premium"",""cosmetics"":[],""owned"":[],""purchasable"":true}]}]}";

        sealed class FakeTransport : IFrameTransport
        {
            readonly Queue<byte[]> incoming = new();

            public List<byte[]> Sent { get; } = new();

            public void Send(ReadOnlySpan<byte> frame) => Sent.Add(frame.ToArray());

            public bool TryReceive(out ReadOnlySpan<byte> frame)
            {
                frame = default;
                if (incoming.Count == 0) return false;
                frame = incoming.Dequeue();
                return true;
            }

            public void Deliver(Envelope.PayloadOneofCase payload, IMessage message) =>
                incoming.Enqueue(new FrameWriter(Session.MaxSentFrameBytes).Write(new FrameHeader(Session.ProtocolVersion, 0, 0, Nonce), payload, message).ToArray());
        }

        sealed class BotGame : ITrainingGame
        {
            public int Starts;

            public bool TryStart()
            {
                Starts++;
                return true;
            }
        }

        FeatureFlags flags;
        readonly List<GameObject> created = new();

        [SetUp]
        public void Build() => flags = new FeatureFlags();

        [TearDown]
        public void DestroyCreated()
        {
            foreach (var section in created) Object.DestroyImmediate(section);
            created.Clear();
        }

        void Turn(string key, bool enabled) =>
            flags.Apply(new FeatureFlagFile { flags = new[] { new FeatureFlagEntry { key = key, enabled = enabled } } });

        GameObject Section()
        {
            var section = new GameObject("Section");
            created.Add(section);
            return section;
        }

        static Session AcceptedSession(FakeTransport transport)
        {
            var session = new Session();
            session.Hello(transport, new ClientHello());
            transport.Deliver(Envelope.PayloadOneofCase.ServerHello, new ServerHello { Status = HelloStatus.Accepted, SessionNonce = Nonce });
            session.Poll();
            Assert.IsTrue(session.Accepted);
            transport.Sent.Clear();
            return session;
        }

        [Test]
        public void TheSevenKillSwitchKeysAreTheServerSchemaKeys()
        {
            CollectionAssert.AreEqual(
                new[] { "shop.enabled", "ranked.enabled", "friend_rooms.enabled", "promo_codes.enabled", "pass.enabled", "tutorial.enabled", "training.enabled" },
                new[] { FeatureFlagKeys.Shop, FeatureFlagKeys.Ranked, FeatureFlagKeys.FriendRooms, FeatureFlagKeys.PromoCodes, FeatureFlagKeys.Pass, FeatureFlagKeys.Tutorial, FeatureFlagKeys.Training });
        }

        [Test]
        public void AKeyTheServerDidNotSendIsOn()
        {
            Assert.IsTrue(flags.IsOn(FeatureFlagKeys.Shop));
            Assert.IsTrue(((FeatureFlags)null).IsOn(FeatureFlagKeys.Shop));

            Turn(FeatureFlagKeys.Shop, false);

            Assert.IsFalse(flags.IsOn(FeatureFlagKeys.Shop));
            Assert.IsTrue(flags.IsOn(FeatureFlagKeys.Pass));
        }

        [Test]
        public void ApplyingASetTellsTheListeners()
        {
            var changes = 0;
            flags.Changed += () => changes++;

            Turn(FeatureFlagKeys.Shop, false);
            flags.Apply(new FeatureFlagFile());
            flags.Apply(null);

            Assert.AreEqual(2, changes);
            Assert.IsTrue(flags.IsOn(FeatureFlagKeys.Shop));
        }

        [Test]
        public void AFlaggedSectionFollowsItsFlag()
        {
            var sections = new FlaggedSections(flags);
            var shop = Section();
            var pass = Section();
            Turn(FeatureFlagKeys.Pass, false);

            sections.Show(shop, FeatureFlagKeys.Shop);
            sections.Show(pass, FeatureFlagKeys.Pass);

            Assert.AreEqual(2, sections.Count);
            Assert.IsTrue(shop.activeSelf);
            Assert.IsFalse(pass.activeSelf);

            Turn(FeatureFlagKeys.Shop, false);

            Assert.IsFalse(shop.activeSelf);
            Assert.IsTrue(pass.activeSelf);
        }

        [Test]
        public void RankedCardsAreNotOfferedWhileRankedIsOff()
        {
            var play = new LobbyPlay(new MatchQueue(), (_, _) => { }, flags);
            var changes = 0;
            play.Changed += () => changes++;

            for (var card = 0; card < PlayModes.Count; card++) Assert.IsTrue(play.Offered(card), $"card {card}");

            Turn(FeatureFlagKeys.Ranked, false);

            Assert.AreEqual(1, changes);
            Assert.IsFalse(play.Offered(Ranked1V1));
            Assert.IsFalse(play.Offered(Ranked2V2));
            Assert.IsTrue(play.Offered(Casual1V1));
            Assert.IsTrue(play.Offered(Casual2V2));
            Assert.IsFalse(play.Offered(-1));
        }

        [Test]
        public void ARankedCardIsNotPlayedWhileRankedIsOff()
        {
            var transport = new FakeTransport();
            var session = AcceptedSession(transport);
            var purposes = new List<IntegrityPurpose>();
            var play = new LobbyPlay(new MatchQueue(), (purpose, _) => purposes.Add(purpose), flags);
            Turn(FeatureFlagKeys.Ranked, false);

            Assert.IsFalse(play.Play(session, Ranked1V1));
            Assert.IsTrue(play.Play(session, Casual1V1));
            Assert.AreEqual(new[] { IntegrityPurpose.CasualMatch }, purposes);
        }

        [Test]
        public void ARankedProofInFlightIsDroppedWhenRankedTurnsOff()
        {
            var transport = new FakeTransport();
            var session = AcceptedSession(transport);
            var answers = new List<Action<IntegrityProof>>();
            var play = new LobbyPlay(new MatchQueue(), (_, done) => answers.Add(done), flags);
            Assert.IsTrue(play.Play(session, Ranked2V2));

            Turn(FeatureFlagKeys.Ranked, false);
            answers[0](new IntegrityProof { PlayIntegrityToken = "token" });

            Assert.IsFalse(play.ProvingDevice);
            Assert.IsEmpty(transport.Sent);
            Assert.AreEqual(PlayCardState.Ready, play.StateOf(Casual1V1));
        }

        [Test]
        public void RoomsAreNotCreatedOrJoinedWhileFriendRoomsAreOff()
        {
            var transport = new FakeTransport();
            var session = AcceptedSession(transport);
            var commands = new LobbyCommands(flags);
            Turn(FeatureFlagKeys.FriendRooms, false);

            Assert.IsFalse(commands.RoomsOpen);
            Assert.IsFalse(commands.TryCreate(session));
            Assert.IsFalse(commands.TryJoin(session, "K7QM3X"));
            Assert.IsEmpty(transport.Sent);
            Assert.IsTrue(commands.TryLeave(session));

            Turn(FeatureFlagKeys.FriendRooms, true);

            Assert.IsTrue(commands.TryCreate(session));
        }

        [Test]
        public void ARoomLinkIsDroppedWhileFriendRoomsAreOff()
        {
            var flow = new AppFlow();
            var joins = new List<string>();
            var commands = new LobbyCommands(flags);
            var link = new RoomLinkJoin(flow, new FriendRoom(), code =>
            {
                joins.Add(code);
                return true;
            }, () => commands.RoomsOpen);
            Turn(FeatureFlagKeys.FriendRooms, false);

            Assert.AreEqual(RoomLinkOutcome.Closed, link.Open(RoomUrl));
            Assert.IsNull(link.Held);
            Assert.AreEqual(RoomLinkOutcome.Ignored, link.Open("hypedomino://room/"));

            flow.Hello(new ServerHello { Status = HelloStatus.Accepted });

            Assert.IsEmpty(joins);
        }

        [Test]
        public void AHeldRoomLinkIsDroppedWhenFriendRoomsTurnOffBeforeTheLobby()
        {
            var flow = new AppFlow();
            var joins = new List<string>();
            var commands = new LobbyCommands(flags);
            var link = new RoomLinkJoin(flow, new FriendRoom(), code =>
            {
                joins.Add(code);
                return true;
            }, () => commands.RoomsOpen);

            Assert.AreEqual(RoomLinkOutcome.Held, link.Open(RoomUrl));
            Turn(FeatureFlagKeys.FriendRooms, false);
            flow.Hello(new ServerHello { Status = HelloStatus.Accepted });

            Assert.IsNull(link.Held);
            Assert.IsEmpty(joins);
        }

        [Test]
        public void TheTutorialIsNotOfferedOrReplayedWhileItIsOff()
        {
            var kept = PlayerPrefs.GetInt(TutorialProgressStore.FinishedKey, Unset);
            PlayerPrefs.DeleteKey(TutorialProgressStore.FinishedKey);
            try
            {
                var offer = new TutorialOffer(new TutorialRun(), flags);
                Turn(FeatureFlagKeys.Tutorial, false);

                Assert.IsFalse(offer.Enabled);
                Assert.IsFalse(offer.Read(AppState.Lobby));
                Assert.IsFalse(offer.Asking);
                Assert.IsFalse(offer.Offered);
                offer.Replay();
                Assert.AreEqual(TutorialState.NotStarted, offer.Run.State);

                Turn(FeatureFlagKeys.Tutorial, true);

                Assert.IsTrue(offer.Read(AppState.Lobby));
                Assert.IsTrue(offer.Asking);
            }
            finally
            {
                if (kept == Unset) PlayerPrefs.DeleteKey(TutorialProgressStore.FinishedKey);
                else PlayerPrefs.SetInt(TutorialProgressStore.FinishedKey, kept);
                PlayerPrefs.Save();
            }
        }

        [Test]
        public void AnOpenTutorialPromptIsWithdrawnWhenTheTutorialTurnsOff()
        {
            var kept = PlayerPrefs.GetInt(TutorialProgressStore.FinishedKey, Unset);
            PlayerPrefs.DeleteKey(TutorialProgressStore.FinishedKey);
            try
            {
                var offer = new TutorialOffer(new TutorialRun(), flags);
                Assert.IsTrue(offer.Read(AppState.Lobby));

                Turn(FeatureFlagKeys.Tutorial, false);

                Assert.IsFalse(offer.Asking);
            }
            finally
            {
                if (kept == Unset) PlayerPrefs.DeleteKey(TutorialProgressStore.FinishedKey);
                else PlayerPrefs.SetInt(TutorialProgressStore.FinishedKey, kept);
                PlayerPrefs.Save();
            }
        }

        [Test]
        public void TrainingIsNotStartedWhileItIsOff()
        {
            var transport = new FakeTransport();
            var session = AcceptedSession(transport);
            var purposes = new List<IntegrityPurpose>();
            var start = new TrainingStart((purpose, done) =>
            {
                purposes.Add(purpose);
                done(null);
            }, flags);
            Turn(FeatureFlagKeys.Training, false);

            Assert.IsFalse(start.Offered);
            Assert.IsFalse(start.TryStart(session, Mode._1V1, BotLevel.Easy));
            Assert.IsEmpty(purposes);
            Assert.IsEmpty(transport.Sent);

            Turn(FeatureFlagKeys.Training, true);

            Assert.IsTrue(start.TryStart(session, Mode._1V1, BotLevel.Easy));
            Assert.AreEqual(new[] { IntegrityPurpose.CasualMatch }, purposes);
            Assert.AreEqual(1, transport.Sent.Count);
        }

        [Test]
        public void ATrainingProofInFlightIsDroppedWhenTrainingTurnsOff()
        {
            var transport = new FakeTransport();
            var session = AcceptedSession(transport);
            var answers = new List<Action<IntegrityProof>>();
            var start = new TrainingStart((_, done) => answers.Add(done), flags);
            Assert.IsTrue(start.TryStart(session, Mode._2V2, BotLevel.Hard));

            Turn(FeatureFlagKeys.Training, false);
            answers[0](new IntegrityProof { PlayIntegrityToken = "token" });

            Assert.IsFalse(start.ProvingDevice);
            Assert.IsEmpty(transport.Sent);
        }

        [Test]
        public void TheTrainingCardIsNotOfferedWhileTrainingIsOff()
        {
            var queue = new MatchQueue();
            var game = new BotGame();
            var training = new LobbyTraining(queue, new LobbyPlay(queue, (_, _) => { }, flags), game, flags);
            Turn(FeatureFlagKeys.Training, false);

            Assert.IsFalse(training.Offered);
            Assert.IsFalse(training.Start());
            Assert.AreEqual(0, game.Starts);

            Turn(FeatureFlagKeys.Training, true);

            Assert.IsTrue(training.Offered);
            Assert.IsTrue(training.Start());
            Assert.AreEqual(1, game.Starts);
        }

        [Test]
        public void PassOffersLeaveTheShopWhileThePassIsOff()
        {
            Assert.IsTrue(ShopShowcase.TryRead(ShopJson, false, out var withoutPass));
            Assert.IsTrue(ShopShowcase.TryRead(ShopJson, out var withPass));

            Assert.AreEqual(1, withoutPass.Sections.Length);
            Assert.AreEqual("featured", withoutPass.Sections[0].Id);
            Assert.AreEqual(1, withoutPass.Sections[0].Offers.Length);
            Assert.AreEqual("offer.starter", withoutPass.Sections[0].Offers[0].OfferId);
            Assert.AreEqual(2, withPass.Sections.Length);
            Assert.AreEqual(2, withPass.Sections[0].Offers.Length);
            Assert.IsTrue(OfferKinds.IsPass("pass"));
            Assert.IsTrue(OfferKinds.IsPass("pass_levels"));
            Assert.IsFalse(OfferKinds.IsPass("bundle"));
        }

        [TestCase(RuntimePlatform.Android, "android")]
        [TestCase(RuntimePlatform.IPhonePlayer, "ios")]
        public void AMobileBuildNamesItsPlatformAndVersionOnEveryRequest(RuntimePlatform platform, string name)
        {
            var headers = ClientBuildHeaders.For(platform, "1.4.2");

            var plan = HttpExchange.Plan("https://api.example", "GET", "/shop", null, "Bearer abc", null, null, headers);

            var lines = new List<string>();
            foreach (var header in plan.Headers) lines.Add(header.Name + ": " + header.Value);
            CollectionAssert.AreEqual(new[] { "Authorization: Bearer abc", "X-HD-Platform: " + name, "X-HD-App-Version: 1.4.2" }, lines);
        }

        [TestCase(RuntimePlatform.WindowsEditor)]
        [TestCase(RuntimePlatform.OSXEditor)]
        [TestCase(RuntimePlatform.LinuxPlayer)]
        public void OtherPlatformsSendNoBuildHeaders(RuntimePlatform platform)
        {
            Assert.IsEmpty(ClientBuildHeaders.For(platform, "1.4.2"));
        }

        [Test]
        public void TheHeaderPlatformMatchesTheHelloPlatform()
        {
            Assert.AreEqual(Hypedomino.V1.Platform.Android, NetBoot.PlatformOf(RuntimePlatform.Android));
            Assert.AreEqual(ClientBuildHeaders.Android, ClientBuildHeaders.PlatformName(RuntimePlatform.Android));
            Assert.AreEqual(Hypedomino.V1.Platform.Ios, NetBoot.PlatformOf(RuntimePlatform.IPhonePlayer));
            Assert.AreEqual(ClientBuildHeaders.Ios, ClientBuildHeaders.PlatformName(RuntimePlatform.IPhonePlayer));
            Assert.AreEqual(Hypedomino.V1.Platform.Unspecified, NetBoot.PlatformOf(RuntimePlatform.WindowsEditor));
            Assert.IsNull(ClientBuildHeaders.PlatformName(RuntimePlatform.WindowsEditor));
        }
    }
}
