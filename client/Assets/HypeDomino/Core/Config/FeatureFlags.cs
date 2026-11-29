using System;
using System.Collections.Generic;

namespace HypeDomino.Core.Config
{
    [Serializable]
    public sealed class FeatureFlagEntry
    {
        public string key;
        public bool enabled;
        public string variant;
    }

    [Serializable]
    public sealed class FeatureFlagFile
    {
        public FeatureFlagEntry[] flags;
    }

    public sealed class FeatureFlags
    {
        readonly Dictionary<string, FeatureFlagEntry> flags = new(StringComparer.Ordinal);

        public int Count => flags.Count;

        public event Action Changed;

        public bool IsEnabled(string key, bool fallback) => flags.TryGetValue(key, out var flag) ? flag.enabled : fallback;

        public string Variant(string key, string fallback) =>
            flags.TryGetValue(key, out var flag) && !string.IsNullOrEmpty(flag.variant) ? flag.variant : fallback;

        public void Apply(FeatureFlagFile file)
        {
            if (file == null) return;
            flags.Clear();
            if (file.flags != null)
                foreach (var flag in file.flags)
                    if (flag != null && !string.IsNullOrEmpty(flag.key)) flags[flag.key] = flag;
            Changed?.Invoke();
        }
    }
}
