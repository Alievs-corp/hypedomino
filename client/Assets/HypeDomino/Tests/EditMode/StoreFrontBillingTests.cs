using System.Collections.Generic;
using HypeDomino.Game.Shop;
using NUnit.Framework;

namespace HypeDomino.Tests.EditMode
{
    public sealed class StoreFrontBillingTests
    {
        const string Product = "crystals_tier2";
        const string Token = "0000000a-0000-4000-8000-00000000000b";

        FakeStoreFront front;
        StoreFrontBilling billing;
        List<StoreBillingResult> results;
        List<StoreReceipt> unfinished;

        [SetUp]
        public void Build()
        {
            front = new FakeStoreFront();
            billing = new StoreFrontBilling(front);
            results = new List<StoreBillingResult>();
            unfinished = new List<StoreReceipt>();
            billing.Unfinished += unfinished.Add;
        }

        void Connect()
        {
            billing.Connect();
            front.Connected(true);
        }

        [Test]
        public void BeforeTheStoreConnectsNothingCanBeBought()
        {
            Assert.IsFalse(billing.CanPurchase);
            billing.Purchase(Product, Token, results.Add);
            Assert.AreEqual(StoreBillingOutcome.Unavailable, results[0].Outcome);
            Assert.IsEmpty(front.Fetches);
            Assert.IsEmpty(front.Purchases);
        }

        [Test]
        public void AProductIsFetchedThenBoughtWithTheAccountToken()
        {
            Connect();
            Assert.AreEqual(1, front.Connects);
            Assert.IsTrue(billing.CanPurchase);
            billing.Purchase(Product, Token, results.Add);
            CollectionAssert.AreEqual(new[] { Product }, front.Fetches[0]);
            Assert.IsEmpty(front.Purchases);

            front.Answer(Product, true);
            CollectionAssert.AreEqual(new[] { Product }, front.Purchases);
            CollectionAssert.AreEqual(new[] { Token }, front.AccountTokens);
            Assert.IsEmpty(results);

            front.Pay(new StoreReceipt(StorePlatform.Google, "purchase-token", Product));
            Assert.AreEqual(1, results.Count);
            Assert.AreEqual(StoreBillingOutcome.Purchased, results[0].Outcome);
            Assert.AreEqual("purchase-token", results[0].Receipt.Token);
            Assert.AreEqual(StorePlatform.Google, results[0].Receipt.Platform);
            Assert.IsEmpty(unfinished);
        }

        [Test]
        public void AFetchedProductIsBoughtWithoutAnotherFetch()
        {
            Connect();
            billing.Purchase(Product, Token, results.Add);
            front.Answer(Product, true);
            front.Pay(new StoreReceipt(StorePlatform.Google, "first", Product));

            billing.Purchase(Product, Token, results.Add);
            Assert.AreEqual(1, front.Fetches.Count);
            Assert.AreEqual(2, front.Purchases.Count);
        }

        [Test]
        public void AProductTheStoreDoesNotSellIsUnavailable()
        {
            Connect();
            billing.Purchase(Product, Token, results.Add);
            front.Answer(Product, false);
            Assert.AreEqual(StoreBillingOutcome.Unavailable, results[0].Outcome);
            Assert.IsEmpty(front.Purchases);
        }

        [Test]
        public void WithoutAnAccountTokenNothingIsBought()
        {
            Connect();
            billing.Purchase(Product, "", results.Add);
            Assert.AreEqual(StoreBillingOutcome.Unavailable, results[0].Outcome);
            Assert.IsEmpty(front.Fetches);
        }

        [Test]
        public void ASecondPurchaseWhileOneIsOpenIsUnavailable()
        {
            Connect();
            billing.Purchase(Product, Token, results.Add);
            billing.Purchase("crystals_tier3", Token, results.Add);
            Assert.AreEqual(1, results.Count);
            Assert.AreEqual(StoreBillingOutcome.Unavailable, results[0].Outcome);
            Assert.AreEqual(1, front.Fetches.Count);
        }

        [TestCase(StoreFailure.Cancelled, StoreBillingOutcome.Cancelled)]
        [TestCase(StoreFailure.Unavailable, StoreBillingOutcome.Unavailable)]
        [TestCase(StoreFailure.Failed, StoreBillingOutcome.Failed)]
        public void AStoreFailureEndsThePurchase(StoreFailure failure, StoreBillingOutcome outcome)
        {
            Connect();
            billing.Purchase(Product, Token, results.Add);
            front.Answer(Product, true);
            front.Fail(Product, failure);
            Assert.AreEqual(outcome, results[0].Outcome);
            Assert.IsNull(results[0].Receipt);
        }

        [Test]
        public void AFailureOfAnotherProductDoesNotEndThePurchase()
        {
            Connect();
            billing.Purchase(Product, Token, results.Add);
            front.Answer(Product, true);
            front.Fail("crystals_tier3", StoreFailure.Failed);
            Assert.IsEmpty(results);
        }

        [Test]
        public void ADeferredPaymentEndsThePurchaseAsDeferred()
        {
            Connect();
            billing.Purchase(Product, Token, results.Add);
            front.Answer(Product, true);
            front.Defer(Product);
            Assert.AreEqual(StoreBillingOutcome.Deferred, results[0].Outcome);
        }

        [Test]
        public void LosingTheStoreWhileFetchingEndsThePurchase()
        {
            Connect();
            billing.Purchase(Product, Token, results.Add);
            front.Connected(false);
            Assert.AreEqual(StoreBillingOutcome.Unavailable, results[0].Outcome);
            Assert.IsFalse(billing.CanPurchase);
        }

        [Test]
        public void APaymentOfAnotherProductIsUnfinishedAndThePurchaseGoesOn()
        {
            Connect();
            billing.Purchase(Product, Token, results.Add);
            front.Answer(Product, true);
            front.Pay(new StoreReceipt(StorePlatform.Google, "earlier", "crystals_tier3"));
            Assert.IsEmpty(results);
            Assert.AreEqual("earlier", unfinished[0].Token);

            front.Pay(new StoreReceipt(StorePlatform.Google, "now", Product));
            Assert.AreEqual("now", results[0].Receipt.Token);
        }

        [Test]
        public void APaymentWithoutAPurchaseIsUnfinishedOnce()
        {
            Connect();
            var receipt = new StoreReceipt(StorePlatform.Apple, "signed-transaction", Product);
            front.Pay(receipt);
            front.Pay(new StoreReceipt(StorePlatform.Apple, "signed-transaction", Product));
            Assert.AreEqual(1, unfinished.Count);
            Assert.AreSame(receipt, unfinished[0]);
        }

        [Test]
        public void APaymentOfAnUnknownProductIsHandedOutAgainOnceTheProductIsKnown()
        {
            Connect();
            front.Pay(new StoreReceipt(StorePlatform.Apple, "signed-transaction"));
            front.Pay(new StoreReceipt(StorePlatform.Apple, "signed-transaction"));
            front.Pay(new StoreReceipt(StorePlatform.Apple, "signed-transaction", Product));
            Assert.AreEqual(2, unfinished.Count);
            Assert.IsNull(unfinished[0].ProductId);
            Assert.AreEqual(Product, unfinished[1].ProductId);
        }

        [Test]
        public void EmptyPaymentsAreIgnored()
        {
            Connect();
            front.Pay(new StoreReceipt(StorePlatform.Google, ""));
            front.Pay(null);
            Assert.IsEmpty(unfinished);
        }

        [Test]
        public void RestoreWaitsForTheStoreThenFetchesTheProductsBeforeThePurchases()
        {
            billing.Restore(new[] { Product, "pass_premium", Product, "" });
            Assert.IsEmpty(front.Fetches);
            Assert.AreEqual(0, front.PurchaseFetches);

            Connect();
            CollectionAssert.AreEquivalent(new[] { Product, "pass_premium" }, front.Fetches[0]);
            front.Answer(Product, true);
            Assert.AreEqual(0, front.PurchaseFetches);
            front.Answer("pass_premium", false);
            Assert.AreEqual(1, front.PurchaseFetches);
        }

        [Test]
        public void RestoreOfKnownProductsFetchesThePurchasesAtOnce()
        {
            Connect();
            billing.Purchase(Product, Token, results.Add);
            front.Answer(Product, true);
            front.Pay(new StoreReceipt(StorePlatform.Google, "token", Product));

            billing.Restore(new[] { Product });
            Assert.AreEqual(1, front.Fetches.Count);
            Assert.AreEqual(1, front.PurchaseFetches);
        }

        [Test]
        public void RestoreCutByALostStoreStartsAgainOnReconnect()
        {
            Connect();
            billing.Restore(new[] { Product });
            front.Connected(false);
            front.Connected(true);
            Assert.AreEqual(2, front.Fetches.Count);
            front.Answer(Product, true);
            Assert.AreEqual(1, front.PurchaseFetches);
        }

        [Test]
        public void AGooglePurchaseTheServerConsumedIsNotConfirmedAgain()
        {
            billing.Finish(new StoreReceipt(StorePlatform.Google, "consumed", Product), true);
            Assert.IsEmpty(front.Confirmed);
        }

        [Test]
        public void AGooglePurchaseTheServerDidNotConsumeIsConfirmedOnTheDevice()
        {
            billing.Finish(new StoreReceipt(StorePlatform.Google, "open", Product), false);
            CollectionAssert.AreEqual(new[] { "open" }, front.Confirmed);
        }

        [TestCase(true)]
        [TestCase(false)]
        public void AnAppleTransactionIsAlwaysFinishedOnTheDevice(bool finishedByServer)
        {
            billing.Finish(new StoreReceipt(StorePlatform.Apple, "signed-transaction", Product), finishedByServer);
            CollectionAssert.AreEqual(new[] { "signed-transaction" }, front.Confirmed);
        }

        [Test]
        public void AFinishedPaymentDeliveredAgainIsUnfinishedAgain()
        {
            Connect();
            var receipt = new StoreReceipt(StorePlatform.Apple, "signed-transaction", Product);
            front.Pay(receipt);
            billing.Finish(receipt, true);
            front.Pay(new StoreReceipt(StorePlatform.Apple, "signed-transaction", Product));
            Assert.AreEqual(2, unfinished.Count);
        }
    }
}
