using System;
using System.Text.RegularExpressions;
using UnityEngine;

namespace HypeDomino.Net
{
    [Serializable]
    public sealed class InviteDomain
    {
        public const string ResourceName = "InviteDomain";
        public const string LinkPath = "/r/";

        static readonly Regex HostPattern = new Regex(@"^(?=.{1,253}\z)([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}\z", RegexOptions.CultureInvariant);

        public string domain;

        public static string Load()
        {
            var asset = Resources.Load<TextAsset>(ResourceName);
            return asset == null ? string.Empty : FromJson(asset.text);
        }

        public static string FromJson(string json) => Parse(JsonUtility.FromJson<InviteDomain>(json)?.domain);

        public static string Parse(string text)
        {
            if (string.IsNullOrEmpty(text)) return string.Empty;
            var host = text.ToLowerInvariant();
            if (!HostPattern.IsMatch(host)) throw new ArgumentException($"the invite domain must be a host name such as play.example.com, without scheme, port or path, got '{text}'");
            return host;
        }

        public static string ToJson(string host) => JsonUtility.ToJson(new InviteDomain { domain = host });
    }
}
