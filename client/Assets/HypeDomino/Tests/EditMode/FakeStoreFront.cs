using System;
using System.Collections.Generic;
using HypeDomino.Game.Shop;

namespace HypeDomino.Tests.EditMode
{
    public sealed class FakeStoreFront : IStoreFront
    {
        public readonly List<string[]> Fetches = new();
        public readonly List<string> Purchases = new();
        public readonly List<string> AccountTokens = new();
        public readonly List<string> Confirmed = new();
        public int Connects;
        public int PurchaseFetches;

        public event Action<bool> ConnectionChanged;
        public event Action<string, bool> ProductFetched;
        public event Action<StoreReceipt> Paid;
        public event Action<string> Deferred;
        public event Action<string, StoreFailure> Failed;

        public void Connect() => Connects++;

        public void Fetch(IReadOnlyList<string> productIds) => Fetches.Add(new List<string>(productIds).ToArray());

        public void FetchPurchases() => PurchaseFetches++;

        public void Purchase(string productId, string accountToken)
        {
            Purchases.Add(productId);
            AccountTokens.Add(accountToken);
        }

        public void Confirm(StoreReceipt receipt) => Confirmed.Add(receipt.Token);

        public void Connected(bool connected) => ConnectionChanged?.Invoke(connected);

        public void Answer(string productId, bool purchasable) => ProductFetched?.Invoke(productId, purchasable);

        public void Pay(StoreReceipt receipt) => Paid?.Invoke(receipt);

        public void Defer(string productId) => Deferred?.Invoke(productId);

        public void Fail(string productId, StoreFailure failure) => Failed?.Invoke(productId, failure);
    }
}
