using System.Collections.Generic;
using System.Linq;
using System.Xml.Linq;
using HypeDomino.Editor;
using HypeDomino.Game;
using HypeDomino.Game.FriendLobby;
using HypeDomino.Net;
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
        const string Domain = "play.example.com";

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

        static string SchemeLink(string code) => RoomLink.Prefix + code;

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
            Assert.IsTrue(RoomLink.TryParse(url, Domain, out var code));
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
            Assert.IsFalse(RoomLink.TryParse(url, Domain, out var code));
            Assert.IsNull(code);
        }

        [TestCase("https://play.example.com/r/K7QM3X", "K7QM3X")]
        [TestCase("https://play.example.com/r/k7qm3x", "K7QM3X")]
        [TestCase("HTTPS://PLAY.EXAMPLE.COM/r/K7QM3X", "K7QM3X")]
        [TestCase("https://play.example.com/r/K7QM3X/", "K7QM3X")]
        [TestCase("https://play.example.com/r/K7QM3X?from=share", "K7QM3X")]
        [TestCase("https://play.example.com/r/K7QM3X#top", "K7QM3X")]
        [TestCase("https://play.example.com/r/K7Q M3X", "K7QM3X")]
        public void AnInviteLinkOfTheConfiguredDomainReadsItsCodeLikeATypedCode(string url, string expected)
        {
            Assert.IsTrue(RoomLink.TryParse(url, Domain, out var code));
            Assert.AreEqual(expected, code);
        }

        [TestCase("https://play.example.com/r/")]
        [TestCase("https://play.example.com/r")]
        [TestCase("https://play.example.com/R/K7QM3X")]
        [TestCase("https://play.example.com/room/K7QM3X")]
        [TestCase("https://play.example.com//r/K7QM3X")]
        [TestCase("https://play.example.com/r/K7QM3")]
        [TestCase("https://play.example.com/r/K7QM3O")]
        [TestCase("https://play.example.com/r/K7QM3X/extra")]
        [TestCase("https://play.example.com/r/K7QM3X//")]
        [TestCase("https://play.example.com:443/r/K7QM3X")]
        [TestCase("https://play.example.com.evil.example/r/K7QM3X")]
        [TestCase("https://evil.example/r/K7QM3X")]
        [TestCase("https://user@play.example.com/r/K7QM3X")]
        [TestCase("http://play.example.com/r/K7QM3X")]
        [TestCase("https://example.com/r/K7QM3X")]
        public void AnyOtherHttpsLinkIsNotARoomLink(string url)
        {
            Assert.IsFalse(RoomLink.TryParse(url, Domain, out var code));
            Assert.IsNull(code);
        }

        [Test]
        public void WithoutADomainNoHttpsLinkIsReadAndNoLinkIsMade()
        {
            Assert.IsFalse(RoomLink.TryParse("https://play.example.com/r/K7QM3X", string.Empty, out _));
            Assert.IsFalse(RoomLink.TryParse("https://play.example.com/r/K7QM3X", null, out _));
            Assert.IsTrue(RoomLink.TryParse(SchemeLink(Code), string.Empty, out var code));
            Assert.AreEqual(Code, code);
            Assert.AreEqual(string.Empty, RoomLink.Of(string.Empty, Code));
            Assert.AreEqual(string.Empty, RoomLink.Of(null, Code));
        }

        [Test]
        public void TheLinkOfACodeReadsBackToTheCode()
        {
            Assert.AreEqual("https://play.example.com/r/K7QM3X", RoomLink.Of(Domain, Code));
            Assert.IsTrue(RoomLink.TryParse(RoomLink.Of(Domain, Code), Domain, out var code));
            Assert.AreEqual(Code, code);
        }

        [Test]
        public void AnInviteLinkJoinsThroughTheSamePathAsATypedCode()
        {
            var invite = new RoomLinkJoin(flow, room, Join, null, Domain);
            EnterLobby();

            Assert.AreEqual(RoomLinkOutcome.Sent, invite.Open("https://play.example.com/r/k7qm3x"));
            Assert.AreEqual(RoomLinkOutcome.Ignored, invite.Open("https://other.example.com/r/K7QM3X"));

            CollectionAssert.AreEqual(new[] { Code }, joins);
        }

        [Test]
        public void AJoinWithoutADomainIgnoresHttpsLinks()
        {
            EnterLobby();

            Assert.AreEqual(RoomLinkOutcome.Ignored, join.Open("https://play.example.com/r/K7QM3X"));

            Assert.IsEmpty(joins);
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
            Assert.AreEqual(RoomLinkOutcome.Held, join.Open(SchemeLink(Code)));

            Assert.AreEqual(RoomLinkOutcome.Ignored, join.Open("hypedomino://room/BAD"));

            Assert.AreEqual(Code, join.Held);
            EnterLobby();
            CollectionAssert.AreEqual(new[] { Code }, joins);
        }

        [Test]
        public void ALinkBeforeSignInIsHeldUntilTheLobby()
        {
            flow.SignInNeeded();

            Assert.AreEqual(RoomLinkOutcome.Held, join.Open(SchemeLink(Code)));
            Assert.IsEmpty(joins);

            EnterLobby();

            CollectionAssert.AreEqual(new[] { Code }, joins);
            Assert.IsNull(join.Held);
        }

        [Test]
        public void ALinkDuringAMatchIsHeldUntilTheMatchEndsInTheLobby()
        {
            flow.Hello(Accepted(inMatch: true));

            Assert.AreEqual(RoomLinkOutcome.Held, join.Open(SchemeLink(Code)));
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

            Assert.AreEqual(RoomLinkOutcome.Held, join.Open(SchemeLink(Code)));
            Assert.IsEmpty(joins);

            LeaveRoom();

            CollectionAssert.AreEqual(new[] { Code }, joins);
        }

        [Test]
        public void ALinkToTheOwnRoomIsDropped()
        {
            EnterLobby();
            EnterRoom(Code);

            Assert.AreEqual(RoomLinkOutcome.AlreadyInRoom, join.Open(SchemeLink(Code)));

            Assert.IsNull(join.Held);
            LeaveRoom();
            Assert.IsEmpty(joins);
        }

        [Test]
        public void OnlyTheNewestLinkIsHeld()
        {
            join.Open(SchemeLink(Other));
            join.Open(SchemeLink(Code));

            EnterLobby();

            CollectionAssert.AreEqual(new[] { Code }, joins);
        }

        [Test]
        public void AHeldCodeWaitsForAnAcceptedHelloWhenTheJoinCannotBeSent()
        {
            EnterLobby();
            accepted = false;

            Assert.AreEqual(RoomLinkOutcome.Held, join.Open(SchemeLink(Code)));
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
            join.Open(SchemeLink(Code));

            flow.Hello(Accepted(inMatch: true));
            join.Hello(Accepted(inMatch: true));

            Assert.IsEmpty(joins);
            Assert.AreEqual(Code, join.Held);
        }

        [Test]
        public void DropForgetsTheHeldCode()
        {
            join.Open(SchemeLink(Code));

            join.Drop();
            EnterLobby();

            Assert.IsNull(join.Held);
            Assert.IsEmpty(joins);
        }

        [Test]
        public void TheManifestStepAddsTheRoomLinkFilterToTheLauncherActivityOnce()
        {
            var manifest = XDocument.Parse(GeneratedManifest);

            Assert.IsTrue(RoomLinkManifest.TryAdd(manifest, string.Empty));
            Assert.IsTrue(RoomLinkManifest.TryAdd(manifest, string.Empty));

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
        public void WithADomainTheManifestStepAlsoAddsAVerifiedInviteLinkFilterOnce()
        {
            var manifest = XDocument.Parse(GeneratedManifest);

            Assert.IsTrue(RoomLinkManifest.TryAdd(manifest, Domain));
            Assert.IsTrue(RoomLinkManifest.TryAdd(manifest, Domain));

            XNamespace android = AndroidNs;
            var filters = manifest.Descendants("activity").First().Elements("intent-filter").ToList();
            Assert.AreEqual(3, filters.Count);
            var invite = filters[2];
            Assert.AreEqual("true", (string)invite.Attribute(android + "autoVerify"));
            Assert.AreEqual("android.intent.action.VIEW", (string)invite.Element("action").Attribute(android + "name"));
            CollectionAssert.AreEquivalent(new[] { "android.intent.category.DEFAULT", "android.intent.category.BROWSABLE" }, invite.Elements("category").Select(category => (string)category.Attribute(android + "name")));
            var data = invite.Elements("data").Single();
            Assert.AreEqual("https", (string)data.Attribute(android + "scheme"));
            Assert.AreEqual(Domain, (string)data.Attribute(android + "host"));
            Assert.AreEqual(InviteDomain.LinkPath, (string)data.Attribute(android + "pathPrefix"));
            Assert.IsNull(filters[1].Attribute(android + "autoVerify"));
        }

        [Test]
        public void WithoutADomainNoAssociatedDomainIsAdded()
        {
            CollectionAssert.IsEmpty(InviteLinkEntitlements.AssociatedDomains(string.Empty));
            CollectionAssert.IsEmpty(InviteLinkEntitlements.AssociatedDomains(null));
            CollectionAssert.AreEqual(new[] { "applinks:play.example.com" }, InviteLinkEntitlements.AssociatedDomains(Domain));
        }

        [TestCase("play.example.com", "play.example.com")]
        [TestCase("Play.Example.COM", "play.example.com")]
        [TestCase("", "")]
        [TestCase(null, "")]
        public void TheInviteDomainIsALowercaseHostName(string text, string expected)
        {
            Assert.AreEqual(expected, InviteDomain.Parse(text));
            Assert.AreEqual(expected, ReleaseBuild.ParseInviteDomain(text));
            Assert.AreEqual(expected, InviteDomain.FromJson(InviteDomain.ToJson(InviteDomain.Parse(text))));
        }

        [TestCase("https://play.example.com")]
        [TestCase("play.example.com/r")]
        [TestCase("play.example.com:443")]
        [TestCase("localhost")]
        [TestCase("play_example.com")]
        [TestCase("-play.example.com")]
        [TestCase("play.example.com.")]
        [TestCase(" play.example.com")]
        public void AnythingElseIsNotAnInviteDomain(string text)
        {
            Assert.Throws<System.ArgumentException>(() => InviteDomain.Parse(text));
            var error = Assert.Throws<System.ArgumentException>(() => ReleaseBuild.ParseInviteDomain(text));
            StringAssert.StartsWith(ReleaseBuild.InviteDomainArgument, error.Message);
        }

        [Test]
        public void AManifestWithoutALauncherActivityIsNotChanged()
        {
            var manifest = XDocument.Parse("<manifest xmlns:android=\"" + AndroidNs + "\"><application><activity android:name=\"com.example.Other\" /></application></manifest>");

            Assert.IsFalse(RoomLinkManifest.TryAdd(manifest, string.Empty));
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
