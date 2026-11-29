using UnityEngine;

namespace HypeDomino.Net
{
    public static class BuildHash
    {
        public static string Current => Of(Application.isEditor, Application.buildGUID);

        public static string Of(bool isEditor, string buildGuid) =>
            isEditor || string.IsNullOrWhiteSpace(buildGuid) ? string.Empty : buildGuid.Trim().ToLowerInvariant();
    }
}
