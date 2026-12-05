using System;
using System.Collections.Generic;
using HypeDomino.Game.Privacy;
using HypeDomino.Net.Api;
using HypeDomino.Net.Auth;
using NUnit.Framework;

namespace HypeDomino.Tests.EditMode
{
    public sealed class FirstLaunchConsentsTests
    {
        const string PolicyVersion = "2026-11-01";
        const string AppVersion = "0.4.2";

        sealed class Sent
        {
            public string Method;
            public string PathAndQuery;
            public string Body;
            public Action<HttpReply> Done;
        }

        sealed class Api : IApiTransport
        {
            public readonly List<Sent> Requests = new();

            public void Send(string method, string pathAndQuery, string body, string authorization, string mac, Action<HttpReply> done) =>
                Requests.Add(new Sent { Method = method, PathAndQuery = pathAndQuery, Body = body, Done = done });
        }

        sealed class Auth : IAuthTransport
        {
            public readonly List<Action<HttpReply>> Refreshes = new();

            public void Post(string path, string json, Action<HttpReply> done) => Refreshes.Add(done);
        }

        sealed class Identity : IIdentityProvider
        {
            public bool Supports(AuthProvider provider) => false;

            public void RequestIdToken(AuthProvider provider, string nonce, Action<IdTokenResult> done) => throw new NotSupportedException();
        }

        sealed class Store : ISecureStore
        {
            readonly Dictionary<string, string> values = new();

            public string Read(string key) => values.TryGetValue(key, out var value) ? value : null;

            public void Write(string key, string value) => values[key] = value;

            public void Delete(string key) => values.Remove(key);
        }

        Api api;
        ApiClient client;
        FirstLaunchConsents consents;
        List<FirstLaunchConsentsResult> results;
        string policyVersion;

        [SetUp]
        public void SignIn()
        {
            api = new Api();
            var auth = new Auth();
            var store = new Store();
            var session = new AuthSession(auth, new Identity(), store);
            store.Write(AuthSession.RefreshTokenKey, "refresh-0");
            session.Resume(_ => { });
            auth.Refreshes[0](new HttpReply(200, "{\"access_token\":\"access-1\",\"refresh_token\":\"refresh-1\",\"expires_in\":900,\"request_key\":\"" + Convert.ToBase64String(new byte[32]) + "\",\"account_id\":\"acc-1\"}"));
            client = new ApiClient(api, session);
            policyVersion = PolicyVersion;
            consents = new FirstLaunchConsents(() => policyVersion, AppVersion);
            results = new List<FirstLaunchConsentsResult>();
        }

        const string AnalyticsOnThenDiagnosticsOnThenAnalyticsOff =
            "{\"choices\":[{\"purpose\":\"analytics\",\"granted\":true},{\"purpose\":\"diagnostics\",\"granted\":true},{\"purpose\":\"analytics\",\"granted\":false}],\"policyVersion\":\"2026-11-01\",\"appVersion\":\"0.4.2\",\"source\":\"first_launch\"}";

        void ChooseThree()
        {
            consents.Choose(ConsentPurpose.Analytics, true);
            consents.Choose(ConsentPurpose.Diagnostics, true);
            consents.Choose(ConsentPurpose.Analytics, false);
        }

        [TestCase(null)]
        [TestCase("")]
        public void AnAppVersionIsRequiredToHoldChoices(string appVersion)
        {
            Assert.Throws<ArgumentException>(() => new FirstLaunchConsents(() => PolicyVersion, appVersion));
            Assert.Throws<ArgumentNullException>(() => new FirstLaunchConsents(null, AppVersion));
        }

        [TestCase(null)]
        [TestCase("")]
        public void ChoicesAreHeldUntilTheServerAnnouncesAPolicyVersion(string announced)
        {
            policyVersion = announced;
            ChooseThree();
            Assert.IsFalse(consents.Write(client, results.Add));
            Assert.AreEqual(0, api.Requests.Count);
            Assert.AreEqual(3, consents.Held);
            Assert.IsFalse(consents.Busy);

            policyVersion = "2026-12-01";
            Assert.IsTrue(consents.Write(client, results.Add));
            Assert.AreEqual(AnalyticsOnThenDiagnosticsOnThenAnalyticsOff.Replace(PolicyVersion, "2026-12-01"), api.Requests[0].Body);
        }

        [Test]
        public void APromotionalPushChoiceIsSentWithItsPurpose()
        {
            consents.Choose(ConsentPurpose.PromotionalPush, true);
            consents.Choose(ConsentPurpose.Analytics, false);
            Assert.IsTrue(consents.Write(client, results.Add));
            Assert.AreEqual("{\"choices\":[{\"purpose\":\"promotional_push\",\"granted\":true},{\"purpose\":\"analytics\",\"granted\":false}],\"policyVersion\":\"2026-11-01\",\"appVersion\":\"0.4.2\",\"source\":\"first_launch\"}", api.Requests[0].Body);
        }

        [TestCase(ConsentPurpose.Analytics, "analytics")]
        [TestCase(ConsentPurpose.Diagnostics, "diagnostics")]
        [TestCase(ConsentPurpose.PromotionalPush, "promotional_push")]
        public void EveryPurposeHasTheServerName(ConsentPurpose purpose, string wire)
        {
            Assert.AreEqual(wire, FirstLaunchConsents.WireName(purpose));
        }

        [Test]
        public void NothingIsSentWithoutAChoice()
        {
            Assert.IsFalse(consents.Write(client, results.Add));
            Assert.AreEqual(0, api.Requests.Count);
            Assert.IsEmpty(results);
        }

        [Test]
        public void TheChoicesAreSentInTheOrderTheyWereMadeWithTheConsentContext()
        {
            ChooseThree();
            Assert.AreEqual(3, consents.Held);
            Assert.IsTrue(consents.Write(client, results.Add));
            Assert.AreEqual("POST", api.Requests[0].Method);
            Assert.AreEqual("/consents/first-launch", api.Requests[0].PathAndQuery);
            Assert.AreEqual(AnalyticsOnThenDiagnosticsOnThenAnalyticsOff, api.Requests[0].Body);
            Assert.IsTrue(consents.Busy);
        }

        [Test]
        public void AWrittenAnswerDropsTheHeldChoicesAndCarriesTheServerState()
        {
            ChooseThree();
            consents.Write(client, results.Add);
            api.Requests[0].Done(new HttpReply(200, "{\"analytics\":false,\"diagnostics\":true}"));
            Assert.IsFalse(consents.Busy);
            Assert.AreEqual(0, consents.Held);
            Assert.AreEqual(FirstLaunchConsentsOutcome.Written, results[0].Outcome);
            Assert.IsFalse(results[0].Choices.analytics);
            Assert.IsTrue(results[0].Choices.diagnostics);
            Assert.IsFalse(consents.Write(client, results.Add));
        }

        [Test]
        public void AChoiceMadeWhileWritingIsKeptForTheNextWrite()
        {
            consents.Choose(ConsentPurpose.Analytics, true);
            consents.Write(client, results.Add);
            consents.Choose(ConsentPurpose.Diagnostics, true);
            Assert.IsFalse(consents.Write(client, results.Add));
            Assert.AreEqual(1, api.Requests.Count);

            api.Requests[0].Done(new HttpReply(200, "{\"analytics\":true,\"diagnostics\":false}"));
            Assert.AreEqual(1, consents.Held);
            Assert.IsTrue(consents.Write(client, results.Add));
            Assert.AreEqual("{\"choices\":[{\"purpose\":\"diagnostics\",\"granted\":true}],\"policyVersion\":\"2026-11-01\",\"appVersion\":\"0.4.2\",\"source\":\"first_launch\"}", api.Requests[1].Body);
        }

        [Test]
        public void AnAcceptedNoticeIsSentWithoutChoicesAndRecordsThePolicyVersion()
        {
            var signIn = new FirstLaunchConsents(() => policyVersion, AppVersion, FirstLaunchConsents.SignInSource);
            Assert.IsFalse(signIn.Pending);
            signIn.AcceptNotice();
            Assert.IsTrue(signIn.Pending);
            Assert.AreEqual(0, signIn.Held);
            Assert.IsTrue(signIn.Write(client, results.Add));
            Assert.AreEqual("{\"choices\":[],\"policyVersion\":\"2026-11-01\",\"appVersion\":\"0.4.2\",\"source\":\"sign_in\"}", api.Requests[0].Body);
            Assert.AreEqual(string.Empty, signIn.WrittenPolicy);

            api.Requests[0].Done(new HttpReply(200, "{\"analytics\":true,\"diagnostics\":false}"));
            Assert.IsFalse(signIn.Pending);
            Assert.AreEqual(PolicyVersion, signIn.WrittenPolicy);
            Assert.IsFalse(signIn.Write(client, results.Add));
        }

        [Test]
        public void AFailedNoticeWriteKeepsTheAcceptance()
        {
            consents.AcceptNotice();
            consents.Write(client, results.Add);
            api.Requests[0].Done(new HttpReply(HttpReply.NoResponse, null));
            Assert.IsTrue(consents.Pending);
            Assert.AreEqual(string.Empty, consents.WrittenPolicy);
        }

        [Test]
        public void RefusingTheUnchosenPurposesSendsEveryPurpose()
        {
            consents.Choose(ConsentPurpose.Diagnostics, true);
            consents.RefuseUnchosen();
            Assert.AreEqual(3, consents.Held);
            consents.RefuseUnchosen();
            Assert.AreEqual(3, consents.Held);
            Assert.IsTrue(consents.Write(client, results.Add));
            Assert.AreEqual("{\"choices\":[{\"purpose\":\"diagnostics\",\"granted\":true},{\"purpose\":\"analytics\",\"granted\":false},{\"purpose\":\"promotional_push\",\"granted\":false}],\"policyVersion\":\"2026-11-01\",\"appVersion\":\"0.4.2\",\"source\":\"first_launch\"}", api.Requests[0].Body);
        }

        [Test]
        public void TheSourceIsTheFirstLaunchOrASignIn()
        {
            Assert.Throws<ArgumentException>(() => new FirstLaunchConsents(() => PolicyVersion, AppVersion, "settings"));
        }

        [TestCase(400, "{\"error\":\"consent.malformed\"}", FirstLaunchConsentsOutcome.Failed)]
        [TestCase(400, "{\"error\":\"consent.context_required\"}", FirstLaunchConsentsOutcome.Failed)]
        [TestCase(500, "{\"error\":\"internal\"}", FirstLaunchConsentsOutcome.Failed)]
        [TestCase(429, "{\"error\":\"rate_limited\"}", FirstLaunchConsentsOutcome.RateLimited)]
        [TestCase(HttpReply.NoResponse, null, FirstLaunchConsentsOutcome.Offline)]
        [TestCase(401, "{\"error\":\"access_rejected\"}", FirstLaunchConsentsOutcome.SignInRequired)]
        [TestCase(200, "not json", FirstLaunchConsentsOutcome.Failed)]
        [TestCase(200, "", FirstLaunchConsentsOutcome.Failed)]
        public void AFailedWriteKeepsEveryChoiceForTheNextWrite(int status, string body, FirstLaunchConsentsOutcome outcome)
        {
            ChooseThree();
            consents.Write(client, results.Add);
            api.Requests[0].Done(new HttpReply(status, body));
            Assert.AreEqual(outcome, results[0].Outcome);
            Assert.IsNull(results[0].Choices);
            Assert.IsFalse(consents.Busy);
            Assert.AreEqual(3, consents.Held);

            Assert.IsTrue(consents.Write(client, results.Add));
            Assert.AreEqual(AnalyticsOnThenDiagnosticsOnThenAnalyticsOff, api.Requests[api.Requests.Count - 1].Body);
        }
    }
}
