using System;
using System.Collections.Generic;
using HypeDomino.Game.Lobby;
using HypeDomino.Net;
using HypeDomino.Net.Api;
using HypeDomino.Net.Auth;
using HypeDomino.UI.Localization;
using NUnit.Framework;
using UnityEngine;

namespace HypeDomino.Tests.EditMode
{
    public sealed class AppealFormTests
    {
        sealed class Api : IApiTransport
        {
            public readonly List<string> Bodies = new();
            public readonly List<string> Authorizations = new();
            readonly List<Action<HttpReply>> pending = new();

            public void Send(string method, string pathAndQuery, string body, string authorization, string mac, Action<HttpReply> done)
            {
                Bodies.Add(body);
                Authorizations.Add(authorization);
                pending.Add(done);
            }

            public void Answer(int status, string body) => pending[pending.Count - 1](new HttpReply(status, body));
        }

        static readonly SanctionAppeal Banned = new(42, "token-1", 1_800_000_000_000);
        static readonly SanctionAppeal BannedAgain = new(42, "token-2", 1_800_000_060_000);
        static readonly SanctionAppeal Renewed = new(43, "token-3", 1_800_000_120_000);

        Api api;
        AppealForm form;
        int changes;

        [SetUp]
        public void Build()
        {
            api = new Api();
            form = new AppealForm(new AppealSender(api));
            changes = 0;
            form.Changed += () => changes++;
        }

        [Test]
        public void TheFormNeedsASender()
        {
            Assert.Throws<ArgumentNullException>(() => new AppealForm(null));
        }

        [Test]
        public void TheFormIsShownOnlyWithAnOfferedGrant()
        {
            Assert.IsFalse(form.Shown);
            Assert.IsFalse(form.CanSubmit);

            form.Offer(default);
            Assert.AreEqual(0, changes);

            form.Offer(Banned);
            Assert.IsTrue(form.Shown);
            Assert.IsTrue(form.CanSubmit);
            Assert.AreEqual(1, changes);

            form.Offer(Banned);
            Assert.AreEqual(1, changes);

            form.Offer(default);
            Assert.IsFalse(form.Shown);
            Assert.IsFalse(form.CanSubmit);
            Assert.AreEqual(2, changes);
        }

        [Test]
        public void SendingPostsTheTypedTextWithTheLatestGrant()
        {
            form.Offer(Banned);
            form.Edit("It was my brother");
            form.Offer(BannedAgain);

            Assert.IsTrue(form.Submit());

            Assert.IsTrue(form.Busy);
            Assert.IsFalse(form.CanSubmit);
            Assert.IsFalse(form.Submit());
            Assert.AreEqual(1, api.Bodies.Count);
            Assert.AreEqual("Bearer token-2", api.Authorizations[0]);
            var body = JsonUtility.FromJson<AppealRequest>(api.Bodies[0]);
            Assert.AreEqual(42, body.sanction_id);
            Assert.AreEqual("It was my brother", body.text);
        }

        [Test]
        public void ASentAppealSettlesTheFormWithTheSentText()
        {
            form.Offer(Banned);
            form.Edit("Please look again");
            form.Submit();

            api.Answer(201, "{\"id\":7,\"sanction_id\":42,\"state\":\"open\",\"created_at\":\"2026-12-05T10:00:00Z\"}");

            Assert.IsTrue(form.Settled);
            Assert.AreEqual(AppealKeys.Sent, form.MessageKey);
            Assert.IsFalse(form.CanSubmit);
            Assert.IsFalse(form.Submit());
            form.Edit("more");
            Assert.AreEqual("Please look again", form.Text);
            Assert.AreEqual(AppealKeys.Sent, form.MessageKey);
        }

        [TestCase("appeal_open", "appeal.refused.open")]
        [TestCase("appeal_rejected", "appeal.refused.rejected")]
        [TestCase("sanction_ended", "appeal.refused.ended")]
        [TestCase("not_appealable", "appeal.refused.not_appealable")]
        public void AnAppealAlreadySentOrNoLongerPossibleSettlesTheForm(string error, string key)
        {
            form.Offer(Banned);
            form.Edit("again");
            form.Submit();

            api.Answer(409, "{\"error\":\"" + error + "\"}");

            Assert.IsTrue(form.Settled);
            Assert.AreEqual(key, form.MessageKey);
            Assert.IsFalse(form.CanSubmit);
        }

        [TestCase(400, "{\"error\":\"text_required\"}", "appeal.refused.text_required")]
        [TestCase(400, "{\"error\":\"text_too_long\"}", "appeal.refused.text_too_long")]
        [TestCase(401, "{\"error\":\"appeal_token_expired\"}", "appeal.refused.expired")]
        [TestCase(HttpReply.NoResponse, "", "appeal.offline")]
        [TestCase(503, "", "appeal.unavailable")]
        public void ARefusalThatCanBeFixedKeepsTheFormOpen(int status, string body, string key)
        {
            form.Offer(Banned);
            form.Edit("text");
            form.Submit();

            api.Answer(status, body);

            Assert.IsFalse(form.Settled);
            Assert.AreEqual(key, form.MessageKey);
            Assert.IsTrue(form.CanSubmit);
            form.Edit("better text");
            Assert.IsNull(form.MessageKey);
        }

        [Test]
        public void TheSameBanKeepsItsStateAcrossSignInAttempts()
        {
            form.Offer(Banned);
            form.Edit("Please");
            form.Submit();
            api.Answer(201, "{}");

            form.Offer(default);
            form.Offer(BannedAgain);

            Assert.IsTrue(form.Shown);
            Assert.IsTrue(form.Settled);
            Assert.AreEqual(AppealKeys.Sent, form.MessageKey);
            Assert.AreEqual("Please", form.Text);
        }

        [Test]
        public void ANewBanStartsAnEmptyForm()
        {
            form.Offer(Banned);
            form.Edit("Please");
            form.Submit();
            api.Answer(409, "{\"error\":\"appeal_rejected\"}");

            form.Offer(Renewed);

            Assert.IsFalse(form.Settled);
            Assert.IsNull(form.MessageKey);
            Assert.AreEqual(string.Empty, form.Text);
            Assert.IsTrue(form.CanSubmit);
        }

        [Test]
        public void AnAnswerForAnEarlierBanDoesNotSettleANewOne()
        {
            form.Offer(Banned);
            form.Edit("Please");
            form.Submit();
            form.Offer(Renewed);

            api.Answer(201, "{}");

            Assert.IsFalse(form.Settled);
            Assert.IsNull(form.MessageKey);
            Assert.IsTrue(form.CanSubmit);
        }

        [Test]
        public void TheFormTextsAreInTheShippedBundleInAzerbaijaniAndEnglish()
        {
            var strings = BuiltinStrings.Load();
            foreach (var key in new[] { "ui.plain.login.appeal_prompt", "ui.plain.login.appeal_send" })
            {
                Assert.IsNotNull(strings.Value(key, GameLanguage.English), key);
                Assert.IsNotNull(strings.Value(key, "az"), key);
            }
        }
    }
}
