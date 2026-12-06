using System.IO;
using System.Linq;
using System.Text;
using System.Xml;
using System.Xml.Linq;
using HypeDomino.Net;
using UnityEditor.Build;

namespace HypeDomino.Editor
{
    public static class RoomLinkManifest
    {
        public const string Scheme = "hypedomino";
        public const string Host = "room";
        public const string Https = "https";

        static readonly XNamespace Android = "http://schemas.android.com/apk/res/android";
        static readonly string[] ManifestPaths = { "src/main/AndroidManifest.xml", "../launcher/src/main/AndroidManifest.xml" };

        public static bool TryAdd(XDocument manifest, string inviteDomain)
        {
            var launchers = manifest.Descendants("activity").Concat(manifest.Descendants("activity-alias")).Where(IsLauncher).ToList();
            foreach (var activity in launchers)
            {
                if (!HasData(activity, Scheme, Host)) activity.Add(SchemeLinkFilter());
                if (!string.IsNullOrEmpty(inviteDomain) && !HasData(activity, Https, inviteDomain)) activity.Add(InviteLinkFilter(inviteDomain));
            }
            return launchers.Count > 0;
        }

        public static void Apply(string unityLibraryPath, string inviteDomain)
        {
            var added = false;
            foreach (var relative in ManifestPaths)
            {
                var path = Path.GetFullPath(Path.Combine(unityLibraryPath, relative));
                if (!File.Exists(path)) continue;
                var manifest = XDocument.Load(path);
                if (!TryAdd(manifest, inviteDomain)) continue;
                using (var writer = XmlWriter.Create(path, new XmlWriterSettings { Encoding = new UTF8Encoding(false), Indent = true }))
                    manifest.Save(writer);
                added = true;
            }
            if (!added) throw new BuildFailedException($"no launcher activity in the Android manifests of {unityLibraryPath} for the {Scheme}://{Host} intent filter");
        }

        public static string BuiltInviteDomain()
        {
            var path = ReleaseBuild.InviteDomainPath;
            return File.Exists(path) ? InviteDomain.FromJson(File.ReadAllText(path)) : string.Empty;
        }

        static bool IsLauncher(XElement activity) => activity.Elements("intent-filter").Any(filter =>
            filter.Elements("action").Any(action => Named(action, "android.intent.action.MAIN"))
            && filter.Elements("category").Any(category => Named(category, "android.intent.category.LAUNCHER")));

        static bool HasData(XElement activity, string scheme, string host) => activity.Elements("intent-filter").Elements("data").Any(data =>
            (string)data.Attribute(Android + "scheme") == scheme && (string)data.Attribute(Android + "host") == host);

        static bool Named(XElement element, string name) => (string)element.Attribute(Android + "name") == name;

        static XElement SchemeLinkFilter() => ViewFilter(new XElement("data", new XAttribute(Android + "scheme", Scheme), new XAttribute(Android + "host", Host)));

        static XElement InviteLinkFilter(string inviteDomain)
        {
            var filter = ViewFilter(new XElement("data",
                new XAttribute(Android + "scheme", Https),
                new XAttribute(Android + "host", inviteDomain),
                new XAttribute(Android + "pathPrefix", InviteDomain.LinkPath)));
            filter.Add(new XAttribute(Android + "autoVerify", "true"));
            return filter;
        }

        static XElement ViewFilter(XElement data) => new XElement("intent-filter",
            new XElement("action", new XAttribute(Android + "name", "android.intent.action.VIEW")),
            new XElement("category", new XAttribute(Android + "name", "android.intent.category.DEFAULT")),
            new XElement("category", new XAttribute(Android + "name", "android.intent.category.BROWSABLE")),
            data);
    }

#if UNITY_ANDROID
    public sealed class RoomLinkGradleStep : UnityEditor.Android.IPostGenerateGradleAndroidProject
    {
        public int callbackOrder => 0;

        public void OnPostGenerateGradleAndroidProject(string path) => RoomLinkManifest.Apply(path, RoomLinkManifest.BuiltInviteDomain());
    }
#endif
}
