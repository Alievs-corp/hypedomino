using System;
using HypeDomino.Net;

namespace HypeDomino.Game.FriendLobby
{
    public static class RoomLink
    {
        public const string Scheme = "hypedomino";
        public const string Host = "room";
        public const string Prefix = Scheme + "://" + Host + "/";
        public const string Https = "https://";

        static readonly char[] QueryOrFragment = { '?', '#' };

        public static string Of(string domain, string code) =>
            string.IsNullOrEmpty(domain) ? string.Empty : Https + domain + InviteDomain.LinkPath + code;

        public static bool TryParse(string url, string domain, out string code)
        {
            code = null;
            if (url == null) return false;
            var end = url.IndexOfAny(QueryOrFragment);
            var link = end < 0 ? url : url.Substring(0, end);
            return TrySchemeLink(link, out code) || TryInviteLink(link, domain, out code);
        }

        static bool TrySchemeLink(string link, out string code)
        {
            code = null;
            return link.StartsWith(Prefix, StringComparison.OrdinalIgnoreCase) && TrySegment(link.Substring(Prefix.Length), out code);
        }

        static bool TryInviteLink(string link, string domain, out string code)
        {
            code = null;
            if (string.IsNullOrEmpty(domain)) return false;
            var origin = Https + domain;
            if (!link.StartsWith(origin, StringComparison.OrdinalIgnoreCase)) return false;
            if (string.CompareOrdinal(link, origin.Length, InviteDomain.LinkPath, 0, InviteDomain.LinkPath.Length) != 0) return false;
            return TrySegment(link.Substring(origin.Length + InviteDomain.LinkPath.Length), out code);
        }

        static bool TrySegment(string segment, out string code)
        {
            code = null;
            if (segment.EndsWith("/", StringComparison.Ordinal)) segment = segment.Substring(0, segment.Length - 1);
            return segment.IndexOf('/') < 0 && RoomCode.TryNormalize(segment, out code);
        }
    }
}
