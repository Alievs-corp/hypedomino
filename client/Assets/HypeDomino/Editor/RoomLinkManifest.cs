using System.IO;
using System.Linq;
using System.Text;
using System.Xml;
using System.Xml.Linq;
using UnityEditor.Build;

namespace HypeDomino.Editor
{
    public static class RoomLinkManifest
    {
        public const string Scheme = "hypedomino";
        public const string Host = "room";

        static readonly XNamespace Android = "http://schemas.android.com/apk/res/android";
        static readonly string[] ManifestPaths = { "src/main/AndroidManifest.xml", "../launcher/src/main/AndroidManifest.xml" };

        public static bool TryAdd(XDocument manifest)
        {
            var launchers = manifest.Descendants("activity").Concat(manifest.Descendants("activity-alias")).Where(IsLauncher).ToList();
            foreach (var activity in launchers)
            {
                if (!HasRoomLink(activity)) activity.Add(RoomLinkFilter());
            }
            return launchers.Count > 0;
        }

        public static void Apply(string unityLibraryPath)
        {
            var added = false;
            foreach (var relative in ManifestPaths)
            {
                var path = Path.GetFullPath(Path.Combine(unityLibraryPath, relative));
                if (!File.Exists(path)) continue;
                var manifest = XDocument.Load(path);
                if (!TryAdd(manifest)) continue;
                using (var writer = XmlWriter.Create(path, new XmlWriterSettings { Encoding = new UTF8Encoding(false), Indent = true }))
                    manifest.Save(writer);
                added = true;
            }
            if (!added) throw new BuildFailedException($"no launcher activity in the Android manifests of {unityLibraryPath} for the {Scheme}://{Host} intent filter");
        }

        static bool IsLauncher(XElement activity) => activity.Elements("intent-filter").Any(filter =>
            filter.Elements("action").Any(action => Named(action, "android.intent.action.MAIN"))
            && filter.Elements("category").Any(category => Named(category, "android.intent.category.LAUNCHER")));

        static bool HasRoomLink(XElement activity) => activity.Elements("intent-filter").Elements("data").Any(data =>
            (string)data.Attribute(Android + "scheme") == Scheme && (string)data.Attribute(Android + "host") == Host);

        static bool Named(XElement element, string name) => (string)element.Attribute(Android + "name") == name;

        static XElement RoomLinkFilter() => new XElement("intent-filter",
            new XElement("action", new XAttribute(Android + "name", "android.intent.action.VIEW")),
            new XElement("category", new XAttribute(Android + "name", "android.intent.category.DEFAULT")),
            new XElement("category", new XAttribute(Android + "name", "android.intent.category.BROWSABLE")),
            new XElement("data", new XAttribute(Android + "scheme", Scheme), new XAttribute(Android + "host", Host)));
    }

#if UNITY_ANDROID
    public sealed class RoomLinkGradleStep : UnityEditor.Android.IPostGenerateGradleAndroidProject
    {
        public int callbackOrder => 0;

        public void OnPostGenerateGradleAndroidProject(string path) => RoomLinkManifest.Apply(path);
    }
#endif
}
