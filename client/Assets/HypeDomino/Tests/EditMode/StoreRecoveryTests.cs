using System;
using System.Collections.Generic;
using HypeDomino.Game.Shop;
using HypeDomino.Net.Api;
using HypeDomino.Net.Auth;
using HypeDomino.Net.Integrity;
using Hypedomino.V1;
using NUnit.Framework;

namespace HypeDomino.Tests.EditMode
{
    public sealed class StoreRecoveryTests
    {
        const string Product = "crystals_tier2";
        const string ShowcaseJson = @"{""version"":3,""account_token"":""account-token-mine"",""sections"":[{""section"":""featured"",""offers"":[
{""id"":""offer.crystals_tier2"",""kind"":""crystals"",""name_key"":""shop.offer.crystals_tier2"",""product_id"":""crystals_tier2"",""crystals"":650,""bought"":0,""owned"":[],""compensation"":{},""purchasable"":true},
{""id"":""offer.starter"",""kind"":""bundle"",""name_key"":""shop.offer.starter"",""product_id"":""offer_starter"",""crystals"":300,""limit"":1,""bought"":0,""owned"":[],""compensation"":{},""purchasable"":true},
{""id"":""offer.starter_again"",""kind"":""bundle"",""name_key"":""shop.offer.starter"",""product_id"":""offer_starter"",""crystals"":300,""limit"":1,""bought"":0,""owned"":[],""compensation"":{},""purchasable"":true},
{""id"":""offer.frame"",""kind"":""cosmetic"",""name_key"":""shop.offer.frame"",""price_coins"":500,""cosmetics"":[""frame.neon""],""bought"":0,""owned"":[],""compensation"":{},""purchasable"":true}]}]}";
        const string MyAccountToken = "account-token-mine";
        const string OtherAccountToken = "account-token-other";
        const string GrantedJson = "{\"platform\":\"google\",\"transaction_id\":\"GPA.1234\",\"offer\":\"offer.crystals_tier2\",\"state\":\"granted\",\"repeated\":false,\"crystals\":650,\"finished\":true}";
        const string UnfinishedGrantJson = "{\"platform\":\"google\",\"transaction_id\":\"GPA.1234\",\"offer\":\"offer.crystals_tier2\",\"state\":\"granted\",\"repeated\":false,\"crystals\":650,\"finished\":false}";

        sealed class Sent
        {
            public string Method;
            public string PathAndQuery;
            public string Body;
            public Action<HttpReply> Done;
        }

        sealed class Api : IApiHeaderTransport
        {
            public readonly List<Sent> Requests = new();

            public void Send(string method, string pathAndQuery, string body, string authorization, string mac, Action<HttpReply> done) =>
                Requests.Add(new Sent { Method = method, PathAndQuery = pathAndQuery, Body = body, Done = done });

            public void Send(string method, string pathAndQuery, string body, string authorization, string mac, IReadOnlyList<ApiHeader> headers, Action<HttpReply> done) =>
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
        FakeStoreFront front;
        StoreFrontBilling billing;
        ShopPurchase purchase;
        StoreRecovery recovery;
        bool shopOpen;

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
            front = new FakeStoreFront();
            billing = new StoreFrontBilling(front);
            shopOpen = true;
            purchase = new ShopPurchase(new ApiClient(api, session), billing, (_, done) => done(new IntegrityProof { PlayIntegrityToken = "play-token" }), null, () => shopOpen);
            recovery = new StoreRecovery(new ApiClient(api, session), billing, purchase);
            billing.Connect();
            front.Connected(true);
        }

        Sent Last => api.Requests[api.Requests.Count - 1];

        static StoreReceipt Mine(StorePlatform platform, string token, string product) => new(platform, token, product, MyAccountToken.ToUpperInvariant());

        static StoreReceipt Theirs(StorePlatform platform, string token, string product) => new(platform, token, product, OtherAccountToken);

        void LoadShowcase() => LoadShowcase(ShowcaseJson);

        void LoadShowcase(string json)
        {
            Assert.AreEqual("GET", Last.Method);
            Assert.AreEqual("/shop", Last.PathAndQuery);
            Last.Done(new HttpReply(200, json));
        }

        void BuyStarterAndPay()
        {
            Assert.IsTrue(purchase.Buy("offer.starter", _ => { }));
            Assert.AreEqual("/shop/begin", Last.PathAndQuery);
            Last.Done(new HttpReply(200, "{\"offer\":\"offer.starter\",\"product_id\":\"offer_starter\",\"account_token\":\"" + MyAccountToken + "\"}"));
            front.Answer("offer_starter", true);
            front.Pay(Mine(StorePlatform.Google, "starter-token", "offer_starter"));
            Assert.AreEqual("/shop/complete", Last.PathAndQuery);
            Last.Done(new HttpReply(HttpReply.NoResponse, null));
            Assert.IsTrue(purchase.CanRetry);
            Assert.AreEqual(0, recovery.Waiting);
        }

        [Test]
        public void AnUnfinishedPaymentIsSentForItsOfferAndGrantedByTheServer()
        {
            front.Pay(Mine(StorePlatform.Google, "restored-token", Product));
            Assert.AreEqual(1, recovery.Waiting);
            Assert.AreEqual(1, api.Requests.Count);
            LoadShowcase();

            Assert.AreEqual(2, api.Requests.Count);
            Assert.AreEqual("POST", Last.Method);
            Assert.AreEqual("/shop/complete", Last.PathAndQuery);
            Assert.AreEqual("{\"offer\":\"offer.crystals_tier2\",\"product\":\"crystals_tier2\",\"platform\":\"google\",\"token\":\"restored-token\"}", Last.Body);

            Last.Done(new HttpReply(200, GrantedJson));
            Assert.AreEqual(0, recovery.Waiting);
            Assert.IsEmpty(front.Confirmed);
            Assert.IsFalse(purchase.Busy);
            Assert.IsFalse(purchase.CanRetry);
        }

        [Test]
        public void AGrantTheServerDidNotConsumeIsConfirmedOnTheDevice()
        {
            front.Pay(Mine(StorePlatform.Google, "restored-token", Product));
            LoadShowcase();
            Last.Done(new HttpReply(200, UnfinishedGrantJson));
            CollectionAssert.AreEqual(new[] { "restored-token" }, front.Confirmed);
        }

        [Test]
        public void TheFirstResumeRestoresTheStoreProductsOfTheShowcase()
        {
            Assert.IsTrue(recovery.Resume());
            LoadShowcase();
            CollectionAssert.AreEquivalent(new[] { Product, "offer_starter" }, front.Fetches[0]);
            Assert.AreEqual(0, front.PurchaseFetches);
            front.Answer(Product, true);
            front.Answer("offer_starter", true);
            Assert.AreEqual(1, front.PurchaseFetches);
            Assert.AreEqual(1, api.Requests.Count);

            Assert.IsFalse(recovery.Resume());
            Assert.AreEqual(1, api.Requests.Count);
        }

        [Test]
        public void AReceiptFoundWhileTheShowcaseLoadsLoadsNothingMore()
        {
            Assert.IsTrue(recovery.Resume());
            front.Pay(Mine(StorePlatform.Google, "restored-token", Product));
            front.Pay(Mine(StorePlatform.Google, "second-token", Product));
            Assert.AreEqual(1, api.Requests.Count);
        }

        [Test]
        public void AResumeWhileTheShowcaseLoadsIgnoresTheOlderAnswer()
        {
            front.Pay(Theirs(StorePlatform.Google, "their-token", Product));
            var older = Last;
            Assert.IsTrue(recovery.Resume());
            Assert.AreEqual(2, api.Requests.Count);

            older.Done(new HttpReply(200, ShowcaseJson.Replace(MyAccountToken, OtherAccountToken)));
            Assert.AreEqual(2, api.Requests.Count);
            LoadShowcase();
            Assert.AreEqual(2, api.Requests.Count);
            Assert.AreEqual(1, recovery.Waiting);
        }

        [Test]
        public void APaymentFoundByTheRestoreIsSent()
        {
            recovery.Resume();
            LoadShowcase();
            front.Answer(Product, true);
            front.Answer("offer_starter", true);
            front.Pay(Mine(StorePlatform.Apple, "signed-transaction", Product));
            Assert.AreEqual("{\"offer\":\"offer.crystals_tier2\",\"product\":\"crystals_tier2\",\"platform\":\"apple\",\"token\":\"signed-transaction\"}", Last.Body);
        }

        [Test]
        public void AProductSoldByTwoOffersIsSentByItsProductAlone()
        {
            recovery.Resume();
            LoadShowcase();
            front.Pay(Mine(StorePlatform.Google, "starter-token", "offer_starter"));
            Assert.AreEqual(2, api.Requests.Count);
            Assert.AreEqual("{\"offer\":\"\",\"product\":\"offer_starter\",\"platform\":\"google\",\"token\":\"starter-token\"}", Last.Body);
        }

        [Test]
        public void AProductThatLeftTheShowcaseIsSentByItsProductAlone()
        {
            recovery.Resume();
            LoadShowcase();
            front.Pay(Mine(StorePlatform.Google, "old-token", "crystals_tier9"));
            Assert.AreEqual(2, api.Requests.Count);
            Assert.AreEqual("{\"offer\":\"\",\"product\":\"crystals_tier9\",\"platform\":\"google\",\"token\":\"old-token\"}", Last.Body);
            Last.Done(new HttpReply(200, GrantedJson));
            Assert.AreEqual(0, recovery.Waiting);
        }

        [Test]
        public void AReceiptWithoutAProductWaits()
        {
            recovery.Resume();
            LoadShowcase();
            front.Pay(new StoreReceipt(StorePlatform.Apple, "unknown-product", null, MyAccountToken));
            Assert.AreEqual(1, api.Requests.Count);
            Assert.AreEqual(1, recovery.Waiting);
        }

        [Test]
        public void AnUnreadableShowcaseSendsNoReceipt()
        {
            front.Pay(Mine(StorePlatform.Google, "restored-token", Product));
            Last.Done(new HttpReply(200, "{"));
            Assert.AreEqual(1, api.Requests.Count);
            Assert.IsEmpty(front.Fetches);
            Assert.IsTrue(recovery.Resume());
        }

        [Test]
        public void AReceiptKeptAfterNoAnswerIsSentAgainOnTheNextResume()
        {
            front.Pay(Mine(StorePlatform.Google, "restored-token", Product));
            LoadShowcase();
            Last.Done(new HttpReply(HttpReply.NoResponse, null));
            Assert.AreEqual(1, recovery.Waiting);
            Assert.IsTrue(purchase.CanRetry);
            Assert.AreEqual("offer.crystals_tier2", purchase.UnsettledOffer);

            Assert.IsTrue(recovery.Resume());
            LoadShowcase();
            Assert.AreEqual("/shop/complete", Last.PathAndQuery);
            Assert.AreEqual("{\"offer\":\"offer.crystals_tier2\",\"product\":\"crystals_tier2\",\"platform\":\"google\",\"token\":\"restored-token\"}", Last.Body);
            Last.Done(new HttpReply(200, GrantedJson));
            Assert.AreEqual(0, recovery.Waiting);
        }

        [Test]
        public void AReceiptTheServerRefusesIsDropped()
        {
            front.Pay(Mine(StorePlatform.Google, "forged-token", Product));
            LoadShowcase();
            Last.Done(new HttpReply(403, "{\"error\":\"receipt.account\"}"));
            Assert.AreEqual(0, recovery.Waiting);
            Assert.IsFalse(purchase.CanRetry);
            Assert.IsEmpty(front.Confirmed);

            front.Pay(Mine(StorePlatform.Google, "forged-token", Product));
            Assert.AreEqual(0, recovery.Waiting);
        }

        [Test]
        public void AReceiptWaitsWhileAPurchaseIsInFlight()
        {
            recovery.Resume();
            LoadShowcase();
            Assert.IsTrue(purchase.Buy("offer.starter", _ => { }));
            front.Pay(Mine(StorePlatform.Google, "restored-token", Product));
            Assert.AreEqual("/shop/begin", Last.PathAndQuery);
            Assert.AreEqual(1, recovery.Waiting);

            Last.Done(new HttpReply(409, "{\"error\":\"offer.unavailable\"}"));
            Assert.AreEqual("/shop/complete", Last.PathAndQuery);
            Assert.AreEqual("{\"offer\":\"offer.crystals_tier2\",\"product\":\"crystals_tier2\",\"platform\":\"google\",\"token\":\"restored-token\"}", Last.Body);
            Last.Done(new HttpReply(200, GrantedJson));
            Assert.AreEqual(0, recovery.Waiting);
        }

        [Test]
        public void AnotherAccountsReceiptIsNotSent()
        {
            front.Pay(Theirs(StorePlatform.Apple, "their-transaction", Product));
            LoadShowcase();
            Assert.AreEqual(1, api.Requests.Count);
            Assert.AreEqual(1, recovery.Waiting);
            Assert.IsFalse(purchase.CanRetry);
        }

        [Test]
        public void AReceiptWithoutAnAccountTokenIsNotSent()
        {
            front.Pay(new StoreReceipt(StorePlatform.Google, "unbound-token", Product));
            LoadShowcase();
            Assert.AreEqual(1, api.Requests.Count);
            Assert.AreEqual(1, recovery.Waiting);
        }

        [Test]
        public void AnotherAccountsReceiptIsSentOnceThatAccountSignsIn()
        {
            front.Pay(Theirs(StorePlatform.Google, "their-token", Product));
            LoadShowcase();
            Assert.AreEqual(1, api.Requests.Count);

            Assert.IsTrue(recovery.Resume());
            LoadShowcase(ShowcaseJson.Replace(MyAccountToken, OtherAccountToken));
            Assert.AreEqual("/shop/complete", Last.PathAndQuery);
            Assert.AreEqual("{\"offer\":\"offer.crystals_tier2\",\"product\":\"crystals_tier2\",\"platform\":\"google\",\"token\":\"their-token\"}", Last.Body);
        }

        [Test]
        public void AReceiptFoundBeforeTheShowcaseReloadsWaitsForIt()
        {
            recovery.Resume();
            LoadShowcase();
            front.Answer(Product, true);
            front.Answer("offer_starter", true);
            Assert.IsFalse(recovery.Resume());

            front.Pay(Theirs(StorePlatform.Google, "their-token", Product));
            Assert.AreEqual("GET", Last.Method);
            LoadShowcase(ShowcaseJson.Replace(MyAccountToken, OtherAccountToken));
            Assert.AreEqual("/shop/complete", Last.PathAndQuery);
        }

        [Test]
        public void AHeldCheckoutReceiptIsRetriedOnResume()
        {
            BuyStarterAndPay();
            var sent = api.Requests.Count;

            Assert.IsTrue(recovery.Resume());
            LoadShowcase();
            Assert.AreEqual(sent + 2, api.Requests.Count);
            Assert.AreEqual("/shop/complete", Last.PathAndQuery);
            Assert.AreEqual("{\"offer\":\"offer.starter\",\"product\":\"offer_starter\",\"platform\":\"google\",\"token\":\"starter-token\"}", Last.Body);
            Last.Done(new HttpReply(200, GrantedJson));
            Assert.IsFalse(purchase.CanRetry);
        }

        [Test]
        public void AHeldReceiptOfAnotherAccountIsNotRetried()
        {
            BuyStarterAndPay();
            var sent = api.Requests.Count;

            Assert.IsTrue(recovery.Resume());
            LoadShowcase(ShowcaseJson.Replace(MyAccountToken, OtherAccountToken));
            Assert.AreEqual(sent + 1, api.Requests.Count);
            Assert.IsTrue(purchase.CanRetry);
        }

        [Test]
        public void ASignOutTakesAHeldCheckoutReceiptAwayFromTheCheckout()
        {
            BuyStarterAndPay();
            recovery.SignedOut();
            Assert.IsFalse(purchase.CanRetry);
            Assert.IsNull(purchase.UnsettledOffer);
            Assert.AreEqual(1, recovery.Waiting);
            Assert.IsFalse(purchase.Retry(_ => { }));
        }

        [Test]
        public void AReceiptHeldAtSignOutIsNotSentForTheNextAccount()
        {
            BuyStarterAndPay();
            recovery.SignedOut();
            var sent = api.Requests.Count;

            Assert.IsTrue(recovery.Resume());
            LoadShowcase(ShowcaseJson.Replace(MyAccountToken, OtherAccountToken));
            Assert.AreEqual(sent + 1, api.Requests.Count);
            Assert.AreEqual(1, recovery.Waiting);
        }

        [Test]
        public void AReceiptHeldAtSignOutIsSentWhenItsAccountSignsInAgain()
        {
            BuyStarterAndPay();
            recovery.SignedOut();

            Assert.IsTrue(recovery.Resume());
            LoadShowcase();
            Assert.AreEqual("/shop/complete", Last.PathAndQuery);
            Assert.AreEqual("{\"offer\":\"\",\"product\":\"offer_starter\",\"platform\":\"google\",\"token\":\"starter-token\"}", Last.Body);
            Last.Done(new HttpReply(200, GrantedJson));
            Assert.AreEqual(0, recovery.Waiting);
        }

        [Test]
        public void ACompletionUnansweredAtSignOutIsHeldForItsAccount()
        {
            BuyStarterAndPay();
            Assert.IsTrue(recovery.Resume());
            LoadShowcase();
            var inFlight = Last;
            Assert.IsTrue(purchase.Busy);

            recovery.SignedOut();
            Assert.IsTrue(purchase.Busy);
            inFlight.Done(new HttpReply(HttpReply.NoResponse, null));
            Assert.IsFalse(purchase.CanRetry);
            Assert.AreEqual(1, recovery.Waiting);

            var sent = api.Requests.Count;
            Assert.IsTrue(recovery.Resume());
            LoadShowcase(ShowcaseJson.Replace(MyAccountToken, OtherAccountToken));
            Assert.AreEqual(sent + 1, api.Requests.Count);
        }

        [Test]
        public void AShowcaseAnsweredAfterSignOutIsIgnored()
        {
            front.Pay(Mine(StorePlatform.Google, "restored-token", Product));
            var older = Last;
            recovery.SignedOut();
            older.Done(new HttpReply(200, ShowcaseJson));
            Assert.AreEqual(1, api.Requests.Count);
            Assert.AreEqual(1, recovery.Waiting);
        }

        [Test]
        public void TheShopKillSwitchStillLetsAPaidReceiptBeGranted()
        {
            shopOpen = false;
            front.Pay(Mine(StorePlatform.Google, "restored-token", Product));
            LoadShowcase();
            Assert.AreEqual("/shop/complete", Last.PathAndQuery);
            Last.Done(new HttpReply(200, GrantedJson));
            Assert.AreEqual(0, recovery.Waiting);
        }
    }
}
