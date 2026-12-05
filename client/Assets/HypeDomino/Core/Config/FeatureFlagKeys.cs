namespace HypeDomino.Core.Config
{
    public static class FeatureFlagKeys
    {
        public const string Shop = "shop.enabled";
        public const string Ranked = "ranked.enabled";
        public const string FriendRooms = "friend_rooms.enabled";
        public const string PromoCodes = "promo_codes.enabled";
        public const string Pass = "pass.enabled";
        public const string Tutorial = "tutorial.enabled";
        public const string Training = "training.enabled";

        public static bool IsOn(this FeatureFlags flags, string key) => flags == null || flags.IsEnabled(key, true);
    }
}
