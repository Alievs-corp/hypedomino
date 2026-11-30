using System;
using System.Collections.Generic;
using UnityEngine;
using UnityEngine.Purchasing;

namespace HypeDomino.Game.Shop
{
    public sealed class UnityStoreFront : IStoreFront
    {
        readonly StorePlatform platform;
        readonly StoreController store;
        readonly Dictionary<string, PendingOrder> orders = new(StringComparer.Ordinal);

        public UnityStoreFront(StorePlatform platform)
        {
            this.platform = platform;
            store = UnityIAPServices.StoreController();
            store.OnStoreConnected += StoreConnected;
            store.OnStoreDisconnected += StoreDisconnected;
            store.OnProductsFetched += ProductsFetched;
            store.OnProductsFetchFailed += ProductsFetchFailed;
            store.OnPurchasePending += PurchasePending;
            store.OnPurchaseDeferred += PurchaseDeferred;
            store.OnPurchaseFailed += PurchaseFailed;
            store.OnPurchaseConfirmed += PurchaseConfirmed;
            store.OnPurchasesFetched += PurchasesFetched;
            store.OnPurchasesFetchFailed += PurchasesFetchFailed;
            store.ProcessPendingOrdersOnPurchasesFetched(true);
        }

        public event Action<bool> ConnectionChanged;
        public event Action<string, bool> ProductFetched;
        public event Action<StoreReceipt> Paid;
        public event Action<string> Deferred;
        public event Action<string, StoreFailure> Failed;

        public async void Connect()
        {
            try
            {
                await store.Connect();
            }
            catch (Exception e)
            {
                Debug.LogWarning($"Store connect failed {e.GetType().Name}");
                ConnectionChanged?.Invoke(false);
            }
        }

        public void Fetch(IReadOnlyList<string> productIds)
        {
            var definitions = new List<ProductDefinition>(productIds.Count);
            foreach (var id in productIds) definitions.Add(new ProductDefinition(id, ProductType.Consumable));
            store.FetchProducts(definitions);
        }

        public void FetchPurchases() => store.FetchPurchases();

        public void Purchase(string productId, string accountToken)
        {
            if (!BindAccount(accountToken))
            {
                Failed?.Invoke(productId, StoreFailure.Failed);
                return;
            }
            var product = store.GetProductById(productId);
            if (product == null || !product.availableToPurchase)
            {
                Failed?.Invoke(productId, StoreFailure.Unavailable);
                return;
            }
            store.PurchaseProduct(product);
        }

        public void Confirm(StoreReceipt receipt)
        {
            if (!orders.Remove(receipt.Token, out var order)) return;
            store.ConfirmPurchase(order);
        }

        bool BindAccount(string accountToken)
        {
            if (platform == StorePlatform.Google)
            {
                store.GooglePlayStoreExtendedService?.SetObfuscatedAccountId(accountToken);
                return true;
            }
            if (!Guid.TryParse(accountToken, out var token)) return false;
            store.AppleStoreExtendedService?.SetAppAccountToken(token);
            return true;
        }

        void StoreConnected() => ConnectionChanged?.Invoke(true);

        void StoreDisconnected(StoreConnectionFailureDescription failure)
        {
            Debug.LogWarning($"Store disconnected retryable={failure?.isRetryable}");
            ConnectionChanged?.Invoke(false);
        }

        void ProductsFetched(List<Product> products)
        {
            foreach (var product in products)
                if (product?.definition != null) ProductFetched?.Invoke(product.definition.storeSpecificId, product.availableToPurchase);
        }

        void ProductsFetchFailed(ProductFetchFailed failure)
        {
            Debug.LogWarning($"Store products not fetched reason={failure.FailureReason}");
            foreach (var definition in failure.FailedFetchProducts)
                if (definition != null) ProductFetched?.Invoke(definition.storeSpecificId, false);
        }

        void PurchasePending(PendingOrder order)
        {
            var token = platform == StorePlatform.Apple ? order.Info?.Apple?.jwsRepresentation : order.Info?.TransactionID;
            if (string.IsNullOrEmpty(token)) return;
            orders[token] = order;
            Paid?.Invoke(new StoreReceipt(platform, token, ProductOf(order), AccountOf(order)));
        }

        string AccountOf(Order order) => platform == StorePlatform.Apple ? order.Info?.Apple?.AppAccountToken?.ToString() : order.Info?.Google?.ObfuscatedAccountId;

        void PurchaseDeferred(DeferredOrder order) => Deferred?.Invoke(ProductOf(order));

        void PurchaseFailed(FailedOrder order) => Failed?.Invoke(ProductOf(order), FailureOf(order.FailureReason));

        void PurchaseConfirmed(Order order)
        {
            if (order is FailedOrder failed) Debug.LogWarning($"Store confirm failed reason={failed.FailureReason}");
        }

        void PurchasesFetched(Orders fetched)
        {
        }

        void PurchasesFetchFailed(PurchasesFetchFailureDescription failure) => Debug.LogWarning($"Store purchases not fetched reason={failure?.failureReason}");

        static string ProductOf(Order order)
        {
            var items = order?.CartOrdered?.Items();
            if (items != null && items.Count > 0 && items[0]?.Product?.definition != null) return items[0].Product.definition.storeSpecificId;
            var purchased = order?.Info?.PurchasedProductInfo;
            return purchased != null && purchased.Count > 0 && !string.IsNullOrEmpty(purchased[0]?.productId) ? purchased[0].productId : null;
        }

        static StoreFailure FailureOf(PurchaseFailureReason reason) => reason switch
        {
            PurchaseFailureReason.UserCancelled => StoreFailure.Cancelled,
            PurchaseFailureReason.PurchasingUnavailable or PurchaseFailureReason.ProductUnavailable or PurchaseFailureReason.StoreNotConnected => StoreFailure.Unavailable,
            _ => StoreFailure.Failed,
        };
    }
}
