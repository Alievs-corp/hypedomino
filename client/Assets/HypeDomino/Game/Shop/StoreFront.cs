using System;
using System.Collections.Generic;

namespace HypeDomino.Game.Shop
{
    public enum StoreFailure
    {
        Cancelled,
        Unavailable,
        Failed,
    }

    public interface IStoreFront
    {
        event Action<bool> ConnectionChanged;
        event Action<string, bool> ProductFetched;
        event Action<StoreReceipt> Paid;
        event Action<string> Deferred;
        event Action<string, StoreFailure> Failed;

        void Connect();

        void Fetch(IReadOnlyList<string> productIds);

        void FetchPurchases();

        void Purchase(string productId, string accountToken);

        void Confirm(StoreReceipt receipt);
    }
}
