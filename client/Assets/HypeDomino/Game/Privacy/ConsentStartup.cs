using System;
using HypeDomino.Net.Api;

namespace HypeDomino.Game.Privacy
{
    public sealed class ConsentStartup
    {
        readonly ApiClient api;
        readonly ConsentGates gates;
        readonly Action<ApiReply> loaded;
        readonly Action<FirstLaunchConsentsResult> written;
        FirstLaunchConsents firstLaunch;
        string signingIn;

        public ConsentStartup(ApiClient api, ConsentGates gates)
        {
            this.api = api ?? throw new ArgumentNullException(nameof(api));
            this.gates = gates ?? throw new ArgumentNullException(nameof(gates));
            loaded = Loaded;
            written = Written;
        }

        public bool Busy { get; private set; }

        public string AppliedAccount { get; private set; }

        public string AcceptedPolicy { get; private set; } = string.Empty;

        public event Action Applied;

        public void Hold(FirstLaunchConsents choices) => firstLaunch = choices ?? throw new ArgumentNullException(nameof(choices));

        public bool SignedIn(string accountId)
        {
            if (Busy || string.IsNullOrEmpty(accountId)) return false;
            if (firstLaunch != null && firstLaunch.Pending && Write(accountId)) return true;
            if (accountId == AppliedAccount) return false;
            Busy = true;
            signingIn = accountId;
            api.Get(PrivacySettings.Path, loaded);
            return true;
        }

        public bool WriteHeld() => SignedIn(AppliedAccount);

        bool Write(string accountId)
        {
            Busy = true;
            signingIn = accountId;
            if (firstLaunch.Write(api, written)) return true;
            Busy = false;
            return false;
        }

        void Written(FirstLaunchConsentsResult result)
        {
            Busy = false;
            if (result.Outcome != FirstLaunchConsentsOutcome.Written) return;
            if (!string.IsNullOrEmpty(firstLaunch.WrittenPolicy)) AcceptedPolicy = firstLaunch.WrittenPolicy;
            if (!firstLaunch.Pending) firstLaunch = null;
            Apply(result.Choices);
        }

        void Loaded(ApiReply reply)
        {
            Busy = false;
            var result = PrivacySettingsResult.From(reply);
            if (result.Outcome != PrivacySettingsOutcome.Done) return;
            AcceptedPolicy = result.Choices.policyVersion ?? string.Empty;
            Apply(result.Choices);
        }

        void Apply(ConsentChoicesReply choices)
        {
            gates.Apply(choices);
            AppliedAccount = signingIn;
            Applied?.Invoke();
        }
    }
}
