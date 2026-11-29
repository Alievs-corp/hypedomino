using System;
using HypeDomino.Core.Config;
using HypeDomino.UI.Rarity;
using UnityEngine;

namespace HypeDomino.Content
{
    public sealed class DeliveredConfig
    {
        public const string RarityName = "rarity";
        public const string FlagsName = "flags";

        readonly IConfigStore store;

        public DeliveredConfig(IConfigStore store, ActiveRarityTable rarities, FeatureFlags flags)
        {
            this.store = store;
            Rarities = rarities;
            Flags = flags;
        }

        public ActiveRarityTable Rarities { get; }

        public FeatureFlags Flags { get; }

        public void LoadStored()
        {
            if (TryLoad<RarityTableFile>(RarityName, out var rarity))
            {
                var table = RarityTable.From(rarity);
                if (table.Count > 0) Rarities.Apply(table);
            }
            if (TryLoad<FeatureFlagFile>(FlagsName, out var flags)) Flags.Apply(flags);
        }

        public void ApplyRarity(RarityTableFile delivered)
        {
            Rarities.Apply(RarityTable.From(delivered));
            store.Store(RarityName, JsonUtility.ToJson(delivered));
        }

        public void ApplyFlags(FeatureFlagFile delivered)
        {
            Flags.Apply(delivered);
            store.Store(FlagsName, JsonUtility.ToJson(delivered));
        }

        bool TryLoad<T>(string name, out T file) where T : class
        {
            file = null;
            if (!store.TryLoad(name, out var json) || string.IsNullOrEmpty(json)) return false;
            try
            {
                file = JsonUtility.FromJson<T>(json);
            }
            catch (ArgumentException)
            {
                Debug.LogWarning($"Config stored refused name={name}");
            }
            return file != null;
        }
    }
}
