using System;
using System.Collections.Generic;
using UnityEngine;

namespace HypeDomino.Net.Api
{
    public static class ClientBuildHeaders
    {
        public const string Platform = "X-HD-Platform";
        public const string AppVersion = "X-HD-App-Version";
        public const string Android = "android";
        public const string Ios = "ios";

        public static IReadOnlyList<ApiHeader> For(RuntimePlatform platform, string appVersion)
        {
            var name = PlatformName(platform);
            if (name == null) return Array.Empty<ApiHeader>();
            return new[] { new ApiHeader(Platform, name), new ApiHeader(AppVersion, appVersion ?? string.Empty) };
        }

        public static string PlatformName(RuntimePlatform platform) => platform switch
        {
            RuntimePlatform.Android => Android,
            RuntimePlatform.IPhonePlayer => Ios,
            _ => null,
        };
    }
}
