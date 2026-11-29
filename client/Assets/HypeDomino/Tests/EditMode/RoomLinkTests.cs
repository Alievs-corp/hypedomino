using System.Collections.Generic;
using System.Linq;
using System.Xml.Linq;
using HypeDomino.Editor;
using HypeDomino.Game;
using HypeDomino.Game.FriendLobby;
using Hypedomino.V1;
using NUnit.Framework;
using UnityEditor;

namespace HypeDomino.Tests.EditMode
{
    public sealed class RoomLinkTests
    {
        const string Code = "K7QM3X";
        const string Other = "P2W9ZA";
        const string Local = "acc-local";
        const string AndroidNs = "http://schemas.android.com/apk/res/android";

        const string GeneratedManifest =
            "<?xml version=\"1.0\" encoding=\"utf-8\"?>"
            + "<manifest xmlns:android=\"" + AndroidNs + "\" xmlns:tools=\"http://schemas.android.com/tools\">"
            + "<application>"
            + "<activity android:name=\"com.unity3d.player.UnityPlayerGameActivity\" android:exported=\"true\">"
            + "<intent-filter><category android:name=\"android.intent.category.LAUNCHER\" /><action android:name=\"android.intent.action.MAIN\" /></intent-filter>"
            + "<meta-data android:name=\"unityplayer.UnityActivity\" android:value=\"true\" />"
            + "</activity>"
            + "<activity android:name=\"com.example.Other\" />"
            + "</application></manifest>";

        AppFlow flow;
        FriendRoom room;
        List<string> joins;
        bool accepted;
        RoomLinkJoin join;

        [SetUp]
        public void Build()
        {
            flow = new AppFlow();
            room = new FriendRoom();
            joins = new List<string>();
            accepted = true;
            join = new RoomLinkJoin(flow, room, Join);
        }

        bool Join(string code)
        {
            if (!accepted) return false;
            joins.Add(code);
            return true;
        }

        static ServerHello Accepted(bool inMatch = false) => new() { Status = HelloStatus.Accepted, InMatch = inMatch };

        void EnterLobby() => flow.Hello(Accepted());

        void EnterRoom(string code)
        {
            var state = new LobbyState { Code = code, LeaderAccountId = Local, Phase = LobbyPhase.Lobby, Mode = Mode._1V1 };
            state.MemberAccountIds.Add(Local);
            room.Read(state, Local);
            flow.Room(state);
        }

        void LeaveRoom()
        {
            var state = new LobbyState();
            room.Read(state, Local);
            flow.Room(state);
        }

        [TestCase("hypedomino://room/K7QM3X", "K7QM3X")]
        [TestCase("hypedomino://room/k7qm3x", "K7QM3X")]
        [TestCase("HYPEDOMINO://ROOM/K7QM3X", "K7QM3X")]
        [TestCase("HypeDomino://Room/k7Qm3X/", "K7QM3X")]
        [TestCase("hypedomino://room/K7QM3X?from=share", "K7QM3X")]
        [TestCase("hypedomino://room/K7QM3X#top", "K7QM3X")]
        [TestCase("hypedomino://room/K7Q M3X", "K7QM3X")]
        public void AValidLinkReadsItsCodeLikeATypedCode(string url, string expected)
        {
            Assert.IsTrue(RoomLink.TryParse(url, out var code));
            Assert.AreEqual(expected, code);
            Assert.IsTrue(RoomCode.TryNormalize(url.Substring(RoomLink.Prefix.Length).Split('?', '#')[0].TrimEnd('/'), out var typed));
            Assert.AreEqual(typed, code);
        }

        [TestCase(null)]
        [TestCase("")]
        [TestCase("hypedomino://room/")]
        [TestCase("hypedomino://room")]
        [TestCase("hypedomino://room/K7QM3")]
        [TestCase("hypedomino://room/K7QM3XA")]
        [TestCase("hypedomino://room/K7QM3O")]
        [TestCase("hypedomino://room/K7QM1X")]
        [TestCase("hypedomino://room/K7%51M3X")]
        [TestCase("hypedomino://room/K7QM3X//")]
        [TestCase("hypedomino://room/K7QM3X/extra")]
        [TestCase("hypedomino://room//K7QM3X")]
        [TestCase("hypedomino://match/K7QM3X")]
        [TestCase("hypedomino://rooms/K7QM3X")]
        [TestCase("hypedomino:room/K7QM3X")]
        [TestCase("https://room/K7QM3X")]
        [TestCase("otherscheme://room/K7QM3X")]
        [TestCase(" hypedomino://room/K7QM3X")]
        public void AnythingElseIsNotARoomLink(string url)
        {
            Assert.IsFalse(RoomLink.TryParse(url, out var code));
            Assert.IsNull(code);
        }

        [Test]
        public void TheLinkOfACodeReadsBackToTheCode()
        {
            Assert.AreEqual("hypedomino://room/K7QM3X", RoomLink.Of(Code));
            Assert.IsTrue(RoomLink.TryParse(RoomLink.Of(Code), out var code));
            Assert.AreEqual(Code, code);
        }

        [Test]
        public void ALinkInTheLobbyJoinsAtOnce()
        {
            EnterLobby();

            Assert.AreEqual(RoomLinkOutcome.Sent, join.Open("hypedomino://room/k7qm3x"));

            CollectionAssert.AreEqual(new[] { Code }, joins);
            Assert.IsNull(join.Held);
        }

        [Test]
        public void AnInvalidLinkIsIgnoredAndKeepsTheHeldCode()
        {
            Assert.AreEqual(RoomLinkOutcome.Held, join.Open(RoomLink.Of(Code)));

            Assert.AreEqual(RoomLinkOutcome.Ignored, join.Open("hypedomino://room/BAD"));

            Assert.AreEqual(Code, join.Held);
            EnterLobby();
            CollectionAssert.AreEqual(new[] { Code }, joins);
        }

        [Test]
        public void ALinkBeforeSignInIsHeldUntilTheLobby()
        {
            flow.SignInNeeded();

            Assert.AreEqual(RoomLinkOutcome.Held, join.Open(RoomLink.Of(Code)));
            Assert.IsEmpty(joins);

            EnterLobby();

            CollectionAssert.AreEqual(new[] { Code }, joins);
            Assert.IsNull(join.Held);
        }

        [Test]
        public void ALinkDuringAMatchIsHeldUntilTheMatchEndsInTheLobby()
        {
            flow.Hello(Accepted(inMatch: true));

            Assert.AreEqual(RoomLinkOutcome.Held, join.Open(RoomLink.Of(Code)));
            flow.View(MatchState.Playing);
            Assert.IsEmpty(joins);
            flow.View(MatchState.Finished);
            Assert.IsEmpty(joins);

            Assert.IsTrue(flow.LeaveMatch());

            Assert.AreEqual(AppState.Lobby, flow.State);
            CollectionAssert.AreEqual(new[] { Code }, joins);
        }

        [Test]
        public void ALinkToAnotherRoomIsHeldUntilThePlayerLeavesTheRoom()
        {
            EnterLobby();
            EnterRoom(Other);

            Assert.AreEqual(RoomLinkOutcome.Held, join.Open(RoomLink.Of(Code)));
            Assert.IsEmpty(joins);

            LeaveRoom();

            CollectionAssert.AreEqual(new[] { Code }, joins);
        }

        [Test]
        public void ALinkToTheOwnRoomIsDropped()
        {
            EnterLobby();
            EnterRoom(Code);

            Assert.AreEqual(RoomLinkOutcome.AlreadyInRoom, join.Open(RoomLink.Of(Code)));

            Assert.IsNull(join.Held);
            LeaveRoom();
            Assert.IsEmpty(joins);
        }

        [Test]
        public void OnlyTheNewestLinkIsHeld()
        {
            join.Open(RoomLink.Of(Other));
            join.Open(RoomLink.Of(Code));

            EnterLobby();

            CollectionAssert.AreEqual(new[] { Code }, joins);
        }

        [Test]
        public void AHeldCodeWaitsForAnAcceptedHelloWhenTheJoinCannotBeSent()
        {
            EnterLobby();
            accepted = false;

            Assert.AreEqual(RoomLinkOutcome.Held, join.Open(RoomLink.Of(Code)));
            join.Hello(new ServerHello { Status = HelloStatus.Maintenance });
            Assert.IsEmpty(joins);

            accepted = true;
            join.Hello(Accepted());

            CollectionAssert.AreEqual(new[] { Code }, joins);
            Assert.IsNull(join.Held);
            join.Hello(Accepted());
            Assert.AreEqual(1, joins.Count);
        }

        [Test]
        public void AnAcceptedHelloInAMatchKeepsTheCodeHeld()
        {
            join.Open(RoomLink.Of(Code));

            flow.Hello(Accepted(inMatch: true));
            join.Hello(Accepted(inMatch: true));

            Assert.IsEmpty(joins);
            Assert.AreEqual(Code, join.Held);
        }

        [Test]
        public void DropForgetsTheHeldCode()
        {
            join.Open(RoomLink.Of(Code));

            join.Drop();
            EnterLobby();

            Assert.IsNull(join.Held);
            Assert.IsEmpty(joins);
        }

        [Test]
        public void TheManifestStepAddsTheRoomLinkFilterToTheLauncherActivityOnce()
        {
            var manifest = XDocument.Parse(GeneratedManifest);

            Assert.IsTrue(RoomLinkManifest.TryAdd(manifest));
            Assert.IsTrue(RoomLinkManifest.TryAdd(manifest));

            XNamespace android = AndroidNs;
            var activities = manifest.Descendants("activity").ToList();
            var filters = activities[0].Elements("intent-filter").ToList();
            Assert.AreEqual(2, filters.Count);
            var link = filters[1];
            Assert.AreEqual("android.intent.action.VIEW", (string)link.Element("action").Attribute(android + "name"));
            CollectionAssert.AreEquivalent(new[] { "android.intent.category.DEFAULT", "android.intent.category.BROWSABLE" }, link.Elements("category").Select(category => (string)category.Attribute(android + "name")));
            var data = link.Element("data");
            Assert.AreEqual(RoomLink.Scheme, (string)data.Attribute(android + "scheme"));
            Assert.AreEqual(RoomLink.Host, (string)data.Attribute(android + "host"));
            Assert.IsEmpty(activities[1].Elements("intent-filter"));
        }

        [Test]
        public void AManifestWithoutALauncherActivityIsNotChanged()
        {
            var manifest = XDocument.Parse("<manifest xmlns:android=\"" + AndroidNs + "\"><application><activity android:name=\"com.example.Other\" /></application></manifest>");

            Assert.IsFalse(RoomLinkManifest.TryAdd(manifest));
            Assert.IsEmpty(manifest.Descendants("intent-filter"));
        }

        [Test]
        public void ThePlatformsRegisterTheSchemeOfTheLink()
        {
            Assert.AreEqual(RoomLink.Scheme, RoomLinkManifest.Scheme);
            Assert.AreEqual(RoomLink.Host, RoomLinkManifest.Host);
            CollectionAssert.Contains(PlayerSettings.iOS.iOSUrlSchemes, RoomLink.Scheme);
        }
    }
}
