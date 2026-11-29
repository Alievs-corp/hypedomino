using HypeDomino.Content;
using HypeDomino.Core.Config;
using Hypedomino.V1;

namespace HypeDomino.Game
{
    public sealed class FeatureFlagDelivery
    {
        readonly DeliveredConfig config;

        public FeatureFlagDelivery(DeliveredConfig config) => this.config = config;

        public void Read(ServerHello hello)
        {
            var delivered = hello.FeatureFlags;
            if (hello.Status != HelloStatus.Accepted || delivered == null) return;
            config.ApplyFlags(FileOf(delivered));
        }

        static FeatureFlagFile FileOf(FeatureFlagSet delivered)
        {
            var flags = new FeatureFlagEntry[delivered.Flags.Count];
            for (var at = 0; at < flags.Length; at++)
            {
                var flag = delivered.Flags[at];
                flags[at] = new FeatureFlagEntry { key = flag.Key, enabled = flag.Enabled, variant = flag.Variant };
            }
            return new FeatureFlagFile { flags = flags };
        }
    }
}
