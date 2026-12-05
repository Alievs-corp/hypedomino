using System;

namespace HypeDomino.Editor
{
    public static class InviteLinkEntitlements
    {
        public const string AppLinksService = "applinks:";
        public const string DefaultEntitlementsFile = "Unity-iPhone/hypedomino.entitlements";

        public static string[] AssociatedDomains(string inviteDomain) =>
            string.IsNullOrEmpty(inviteDomain) ? Array.Empty<string>() : new[] { AppLinksService + inviteDomain };
    }

#if UNITY_IOS
    public sealed class InviteLinkXcodeStep : UnityEditor.Build.IPostprocessBuildWithReport
    {
        public int callbackOrder => 0;

        public void OnPostprocessBuild(UnityEditor.Build.Reporting.BuildReport report)
        {
            if (report.summary.platform != UnityEditor.BuildTarget.iOS) return;
            var domains = InviteLinkEntitlements.AssociatedDomains(RoomLinkManifest.BuiltInviteDomain());
            if (domains.Length == 0) return;
            var projectPath = UnityEditor.iOS.Xcode.PBXProject.GetPBXProjectPath(report.summary.outputPath);
            var project = new UnityEditor.iOS.Xcode.PBXProject();
            project.ReadFromFile(projectPath);
            var target = project.GetUnityMainTargetGuid();
            var entitlements = project.GetBuildPropertyForAnyConfig(target, "CODE_SIGN_ENTITLEMENTS");
            if (string.IsNullOrEmpty(entitlements)) entitlements = InviteLinkEntitlements.DefaultEntitlementsFile;
            var capabilities = new UnityEditor.iOS.Xcode.ProjectCapabilityManager(projectPath, entitlements, null, target);
            capabilities.AddAssociatedDomains(domains);
            capabilities.WriteToFile();
        }
    }
#endif
}
