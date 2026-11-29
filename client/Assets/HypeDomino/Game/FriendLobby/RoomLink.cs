using System;

namespace HypeDomino.Game.FriendLobby
{
    public static class RoomLink
    {
        public const string Scheme = "hypedomino";
        public const string Host = "room";
        public const string Prefix = Scheme + "://" + Host + "/";

        static readonly char[] QueryOrFragment = { '?', '#' };

        public static string Of(string code) => Prefix + code;

        public static bool TryParse(string url, out string code)
        {
            code = null;
            if (url == null) return false;
            var end = url.IndexOfAny(QueryOrFragment);
            var link = end < 0 ? url : url.Substring(0, end);
            if (!link.StartsWith(Prefix, StringComparison.OrdinalIgnoreCase)) return false;
            var segment = link.Substring(Prefix.Length);
            if (segment.EndsWith("/", StringComparison.Ordinal)) segment = segment.Substring(0, segment.Length - 1);
            return segment.IndexOf('/') < 0 && RoomCode.TryNormalize(segment, out code);
        }
    }
}
