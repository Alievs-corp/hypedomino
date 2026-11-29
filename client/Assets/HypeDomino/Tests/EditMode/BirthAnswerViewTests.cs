using System;
using HypeDomino.Game.Login;
using HypeDomino.Game.Privacy;
using HypeDomino.Net.Auth;
using HypeDomino.UI.Localization;
using NUnit.Framework;
using TMPro;
using UnityEngine;
using Object = UnityEngine.Object;

namespace HypeDomino.Tests.EditMode
{
    public sealed class BirthAnswerViewTests
    {
        const int NewestYear = 2026;

        sealed class Transport : IAuthTransport
        {
            public void Post(string path, string json, Action<HttpReply> done) { }
        }

        sealed class Identity : IIdentityProvider
        {
            public bool Supports(AuthProvider provider) => true;

            public void RequestIdToken(AuthProvider provider, string nonce, Action<IdTokenResult> done) { }
        }

        sealed class Store : ISecureStore
        {
            public string Read(string key) => null;

            public void Write(string key, string value) { }

            public void Delete(string key) { }
        }

        GameObject root;
        TMP_Dropdown year;
        TMP_Dropdown month;
        BirthAnswerView view;
        LoginScreen screen;
        GameStrings strings;

        [SetUp]
        public void Build()
        {
            root = new GameObject("Login", typeof(RectTransform));
            year = NewDropdown();
            month = NewDropdown();
            view = root.AddComponent<BirthAnswerView>();
            view.Configure(year, month, NewestYear);
            var transport = new Transport();
            var identity = new Identity();
            screen = new LoginScreen(new AuthSession(transport, identity, new Store()), new AccountDeletion(transport, identity), new[] { AuthProvider.Google }, () => { });
            strings = new GameStrings(BuiltinStrings.Load(), LanguageChoice.Load(GameLanguage.English, () => Array.Empty<string>()), false);
        }

        [TearDown]
        public void Destroy() => Object.DestroyImmediate(root);

        TMP_Dropdown NewDropdown()
        {
            var dropdown = TMP_DefaultControls.CreateDropdown(new TMP_DefaultControls.Resources()).GetComponent<TMP_Dropdown>();
            dropdown.transform.SetParent(root.transform, false);
            return dropdown;
        }

        [Test]
        public void TheListsStartWithoutAnAnswerAndOfferEveryYearAndMonth()
        {
            Assert.AreEqual(1 + NewestYear - BirthAnswer.EarliestYear + 1, year.options.Count);
            Assert.AreEqual("2026", year.options[1].text);
            Assert.AreEqual("1900", year.options[year.options.Count - 1].text);
            Assert.AreEqual(13, month.options.Count);
            Assert.AreEqual("01", month.options[1].text);
            Assert.AreEqual("12", month.options[12].text);
            Assert.AreEqual(0, year.value);
            Assert.AreEqual(0, month.value);
        }

        [Test]
        public void TheFirstEntriesAskForTheYearAndTheMonth()
        {
            view.Bind(screen, strings);

            Assert.AreEqual(strings.Text(BirthAnswerView.YearKey), year.options[0].text);
            Assert.AreEqual(strings.Text(BirthAnswerView.MonthKey), month.options[0].text);
            Assert.AreEqual("Birth year", year.options[0].text);
            Assert.AreEqual("Birth month", month.options[0].text);
        }

        [Test]
        public void TheAnswerReachesTheScreenOnlyWhenBothArePicked()
        {
            view.Bind(screen, strings);

            year.value = 17;
            Assert.IsFalse(screen.Birth.Given);

            month.value = 4;
            Assert.AreEqual(2010, screen.Birth.Year);
            Assert.AreEqual(4, screen.Birth.Month);

            year.value = 0;
            Assert.IsFalse(screen.Birth.Given);
        }

        [Test]
        public void EveryPromptIsInTheShippedBundleInAzerbaijaniAndEnglish()
        {
            var bundle = BuiltinStrings.Load();
            foreach (var key in new[] { BirthAnswerView.YearKey, BirthAnswerView.MonthKey })
            {
                Assert.IsNotNull(bundle.Value(key, GameLanguage.English), key);
                Assert.IsNotNull(bundle.Value(key, "az"), key);
            }
        }
    }
}
