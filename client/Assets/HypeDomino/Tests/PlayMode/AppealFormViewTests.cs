using System;
using System.Collections.Generic;
using HypeDomino.Game.Lobby;
using HypeDomino.Game.Login;
using HypeDomino.Net;
using HypeDomino.Net.Api;
using HypeDomino.Net.Auth;
using HypeDomino.UI.Localization;
using NUnit.Framework;
using TMPro;
using UnityEngine;
using UnityEngine.UI;

namespace HypeDomino.Tests.PlayMode
{
    public sealed class AppealFormViewTests
    {
        sealed class Api : IApiTransport
        {
            public readonly List<string> Bodies = new();
            readonly List<Action<HttpReply>> pending = new();

            public void Send(string method, string pathAndQuery, string body, string authorization, string mac, Action<HttpReply> done)
            {
                Bodies.Add(body);
                pending.Add(done);
            }

            public void Answer(int status, string body) => pending[pending.Count - 1](new HttpReply(status, body));
        }

        static readonly string[] NoLocales = { };
        static readonly SanctionAppeal Banned = new(42, "token-1", 1_800_000_000_000);

        GameObject root;
        GameObject panel;
        TMP_InputField field;
        Button send;
        TMP_Text message;
        Api api;
        AppealForm form;
        GameStrings strings;

        [SetUp]
        public void BuildView()
        {
            root = new GameObject("Login screen", typeof(RectTransform), typeof(Canvas));
            panel = new GameObject("Appeal", typeof(RectTransform));
            panel.transform.SetParent(root.transform, false);
            field = new GameObject("Text", typeof(RectTransform)).AddComponent<TMP_InputField>();
            field.transform.SetParent(panel.transform, false);
            send = new GameObject("Send", typeof(RectTransform), typeof(Image)).AddComponent<Button>();
            send.transform.SetParent(panel.transform, false);
            message = new GameObject("Message", typeof(RectTransform)).AddComponent<TextMeshProUGUI>();
            message.transform.SetParent(panel.transform, false);
            var view = root.AddComponent<AppealFormView>();
            view.Configure(panel, field, send, message);
            api = new Api();
            form = new AppealForm(new AppealSender(api));
            strings = new GameStrings(BuiltinStrings.Load(), LanguageChoice.Load("az", () => NoLocales), false);
            view.Bind(form, strings);
        }

        [TearDown]
        public void DestroyView() => UnityEngine.Object.Destroy(root);

        [Test]
        public void TheFormStaysHiddenWithoutABanThatCanBeAppealed()
        {
            Assert.IsFalse(panel.activeSelf);

            form.Offer(Banned);

            Assert.IsTrue(panel.activeSelf);
            Assert.IsTrue(send.interactable);
            Assert.IsFalse(message.enabled);
        }

        [Test]
        public void TypingAndSendingPostsTheTextAndLocksTheFormWhileItGoes()
        {
            form.Offer(Banned);
            field.text = "Not me";

            send.onClick.Invoke();

            Assert.AreEqual(1, api.Bodies.Count);
            Assert.AreEqual("Not me", JsonUtility.FromJson<AppealRequest>(api.Bodies[0]).text);
            Assert.IsFalse(send.interactable);
            Assert.IsTrue(field.readOnly);
        }

        [Test]
        public void ASentAppealShowsItsTextAndHidesSend()
        {
            form.Offer(Banned);
            field.text = "Not me";
            send.onClick.Invoke();

            api.Answer(201, "{}");

            Assert.IsTrue(message.enabled);
            Assert.AreEqual(strings.Text(AppealKeys.Sent), message.text);
            Assert.IsFalse(send.gameObject.activeSelf);
            Assert.IsTrue(field.readOnly);
        }

        [Test]
        public void AnAppealAlreadySentShowsItsText()
        {
            form.Offer(Banned);
            field.text = "Again";
            send.onClick.Invoke();

            api.Answer(409, "{\"error\":\"appeal_open\"}");

            Assert.AreEqual(strings.Text(AppealKeys.Open), message.text);
            Assert.IsFalse(send.gameObject.activeSelf);
        }

        [Test]
        public void AFixableRefusalKeepsSendOpen()
        {
            form.Offer(Banned);
            send.onClick.Invoke();

            api.Answer(400, "{\"error\":\"text_required\"}");

            Assert.AreEqual(strings.Text(AppealKeys.TextRequired), message.text);
            Assert.IsTrue(send.gameObject.activeSelf);
            Assert.IsTrue(send.interactable);
            Assert.IsFalse(field.readOnly);
        }
    }
}
