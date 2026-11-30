using System;
using System.Collections.Generic;
using HypeDomino.Net.Api;

namespace HypeDomino.Game.Shop
{
    public sealed class StoreRecovery
    {
        readonly ApiClient api;
        readonly IStoreRestore billing;
        readonly ShopPurchase purchase;
        readonly List<StoreReceipt> waiting = new();
        readonly Dictionary<string, string> offers = new(StringComparer.Ordinal);
        readonly Action<ApiReply> loaded;
        readonly Action<ShopPurchaseResult> answered;
        StoreReceipt sending;
        string accountToken;
        bool loading;
        bool restored;

        public StoreRecovery(ApiClient api, IStoreRestore billing, ShopPurchase purchase)
        {
            this.api = api;
            this.billing = billing;
            this.purchase = purchase;
            loaded = Loaded;
            answered = Answered;
            billing.Unfinished += Found;
            purchase.Settled += PurchaseSettled;
        }

        public int Waiting => waiting.Count;

        public bool Resume()
        {
            if (loading) return false;
            accountToken = null;
            if (restored && waiting.Count == 0) return false;
            loading = true;
            api.Get(ShopShowcase.Path, loaded);
            return true;
        }

        void Loaded(ApiReply reply)
        {
            loading = false;
            if (reply.Outcome != ApiOutcome.Ok || !ShopShowcase.TryRead(reply.Body, out var showcase)) return;
            Learn(showcase);
            if (!restored)
            {
                restored = true;
                billing.Restore(new List<string>(offers.Keys));
            }
            Next();
        }

        void Learn(ShopShowcase showcase)
        {
            accountToken = showcase.AccountToken;
            offers.Clear();
            foreach (var section in showcase.Sections)
                foreach (var card in section.Offers)
                {
                    if (!card.Price.InStore) continue;
                    var product = card.Price.ProductId;
                    offers[product] = offers.TryGetValue(product, out var known) && known != card.OfferId ? null : card.OfferId;
                }
        }

        void Found(StoreReceipt receipt)
        {
            var index = waiting.FindIndex(held => held.Token == receipt.Token);
            if (index >= 0) waiting[index] = receipt;
            else waiting.Add(receipt);
            if (!restored || offers.Count == 0 || accountToken == null) Resume();
            Next();
        }

        void PurchaseSettled()
        {
            if (!purchase.CanRetry) Next();
        }

        void Next()
        {
            if (sending != null || loading || accountToken == null || purchase.Busy) return;
            if (purchase.CanRetry)
            {
                var held = purchase.UnsettledReceipt;
                if (held.BelongsTo(accountToken)) Send(held, () => purchase.Retry(answered));
                return;
            }
            foreach (var receipt in waiting)
            {
                if (!receipt.BelongsTo(accountToken) || receipt.ProductId == null || !offers.TryGetValue(receipt.ProductId, out var offer) || offer == null) continue;
                Send(receipt, () => purchase.Recover(offer, receipt, answered));
                return;
            }
        }

        void Send(StoreReceipt receipt, Func<bool> start)
        {
            sending = receipt;
            if (!start() && sending == receipt) sending = null;
        }

        void Answered(ShopPurchaseResult result)
        {
            var settled = sending;
            sending = null;
            if (settled == null || result.KeepsReceipt) return;
            waiting.RemoveAll(held => held.Token == settled.Token);
            Next();
        }
    }
}
