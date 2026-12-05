using System;
using System.Collections.Generic;

namespace HypeDomino.Game.Privacy
{
    public enum PolicyPrompt
    {
        None,
        Consent,
        Notice,
    }

    public sealed class PolicyPrompts
    {
        readonly ConsentStartup consents;
        readonly PolicyVersions versions;
        string promptedVersion;
        string promptedAccount;

        public PolicyPrompts(ConsentStartup consents, PolicyVersions versions)
        {
            this.consents = consents ?? throw new ArgumentNullException(nameof(consents));
            this.versions = versions ?? throw new ArgumentNullException(nameof(versions));
            consents.Applied += Check;
        }

        public event Action<PolicyPrompt> Prompted;

        public PolicyPrompt Pending => consents.AppliedAccount == null
            ? PolicyPrompt.None
            : For(consents.AcceptedPolicy, versions.PrivacyPolicy, versions.PrivacyPolicyEditorialOf);

        public void Check()
        {
            var prompt = Pending;
            if (prompt == PolicyPrompt.None || consents.Busy || AlreadyPrompted()) return;
            promptedVersion = versions.PrivacyPolicy;
            promptedAccount = consents.AppliedAccount;
            Prompted?.Invoke(prompt);
        }

        public static PolicyPrompt For(string accepted, string announced, IReadOnlyList<string> editorialOf)
        {
            if (string.IsNullOrEmpty(announced) || accepted == announced) return PolicyPrompt.None;
            return Edits(editorialOf, accepted) ? PolicyPrompt.Notice : PolicyPrompt.Consent;
        }

        static bool Edits(IReadOnlyList<string> editorialOf, string accepted)
        {
            if (string.IsNullOrEmpty(accepted)) return false;
            for (var i = 0; i < editorialOf.Count; i++)
            {
                if (editorialOf[i] == accepted) return true;
            }
            return false;
        }

        bool AlreadyPrompted() => promptedVersion == versions.PrivacyPolicy && promptedAccount == consents.AppliedAccount;
    }
}
