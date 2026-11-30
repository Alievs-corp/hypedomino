using System;
using System.Collections.Generic;

namespace HypeDomino.Game.Shop
{
    public sealed class StoreFrontBilling : IStoreBilling, IStoreRestore
    {
        readonly IStoreFront front;
        readonly HashSet<string> available = new(StringComparer.Ordinal);
        readonly HashSet<string> restoreFetching = new(StringComparer.Ordinal);
        readonly Dictionary<string, StoreReceipt> handedOut = new(StringComparer.Ordinal);
        string[] restoreQueued;
        string product;
        string accountToken;
        bool fetching;
        Action<StoreBillingResult> done;

        public StoreFrontBilling(IStoreFront front)
        {
            this.front = front;
            front.ConnectionChanged += ConnectionChanged;
            front.ProductFetched += ProductFetched;
            front.Paid += Paid;
            front.Deferred += Deferred;
            front.Failed += Failed;
        }

        public event Action<StoreReceipt> Unfinished;

        public bool Connected { get; private set; }
        public bool CanPurchase => Connected;

        public void Connect() => front.Connect();

        public void Purchase(string productId, string accountToken, Action<StoreBillingResult> done)
        {
            if (!Connected || this.done != null || string.IsNullOrEmpty(productId) || string.IsNullOrEmpty(accountToken))
            {
                done(new StoreBillingResult(StoreBillingOutcome.Unavailable));
                return;
            }
            product = productId;
            this.accountToken = accountToken;
            this.done = done;
            if (available.Contains(productId))
            {
                Pay();
                return;
            }
            fetching = true;
            front.Fetch(new[] { productId });
        }

        public void Finish(StoreReceipt receipt, bool finishedByServer)
        {
            if (receipt == null || string.IsNullOrEmpty(receipt.Token)) return;
            handedOut.Remove(receipt.Token);
            if (receipt.Platform == StorePlatform.Apple || !finishedByServer) front.Confirm(receipt);
        }

        public void Restore(IReadOnlyList<string> productIds)
        {
            var ids = new List<string>();
            if (productIds != null)
                foreach (var id in productIds)
                    if (!string.IsNullOrEmpty(id) && !ids.Contains(id)) ids.Add(id);
            if (!Connected)
            {
                restoreQueued = ids.ToArray();
                return;
            }
            StartRestore(ids);
        }

        void StartRestore(IReadOnlyList<string> ids)
        {
            restoreQueued = null;
            restoreFetching.Clear();
            foreach (var id in ids)
                if (!available.Contains(id)) restoreFetching.Add(id);
            if (restoreFetching.Count == 0)
            {
                front.FetchPurchases();
                return;
            }
            front.Fetch(new List<string>(restoreFetching));
        }

        void Pay()
        {
            fetching = false;
            front.Purchase(product, accountToken);
        }

        void ConnectionChanged(bool connected)
        {
            Connected = connected;
            if (connected)
            {
                if (restoreQueued != null) StartRestore(restoreQueued);
                return;
            }
            if (restoreFetching.Count > 0)
            {
                restoreQueued = new List<string>(restoreFetching).ToArray();
                restoreFetching.Clear();
            }
            if (fetching) Settle(new StoreBillingResult(StoreBillingOutcome.Unavailable));
        }

        void ProductFetched(string productId, bool purchasable)
        {
            if (string.IsNullOrEmpty(productId)) return;
            if (purchasable) available.Add(productId);
            else available.Remove(productId);
            if (restoreFetching.Remove(productId) && restoreFetching.Count == 0) front.FetchPurchases();
            if (!fetching || productId != product) return;
            if (purchasable) Pay();
            else Settle(new StoreBillingResult(StoreBillingOutcome.Unavailable));
        }

        void Paid(StoreReceipt receipt)
        {
            if (receipt == null || string.IsNullOrEmpty(receipt.Token)) return;
            if (handedOut.TryGetValue(receipt.Token, out var earlier) && (earlier.ProductId != null || receipt.ProductId == null)) return;
            handedOut[receipt.Token] = receipt;
            if (done != null && !fetching && receipt.ProductId == product)
            {
                Settle(new StoreBillingResult(StoreBillingOutcome.Purchased, receipt));
                return;
            }
            Unfinished?.Invoke(receipt);
        }

        void Deferred(string productId)
        {
            if (done != null && !fetching && productId == product) Settle(new StoreBillingResult(StoreBillingOutcome.Deferred));
        }

        void Failed(string productId, StoreFailure failure)
        {
            if (done == null || fetching || (productId != null && productId != product)) return;
            Settle(new StoreBillingResult(failure switch
            {
                StoreFailure.Cancelled => StoreBillingOutcome.Cancelled,
                StoreFailure.Unavailable => StoreBillingOutcome.Unavailable,
                _ => StoreBillingOutcome.Failed,
            }));
        }

        void Settle(StoreBillingResult result)
        {
            fetching = false;
            product = null;
            accountToken = null;
            var notify = done;
            done = null;
            notify?.Invoke(result);
        }
    }
}
