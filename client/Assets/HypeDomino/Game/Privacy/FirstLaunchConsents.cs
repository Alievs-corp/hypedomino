using System;
using System.Collections.Generic;
using HypeDomino.Net.Api;

namespace HypeDomino.Game.Privacy
{
    public enum ConsentPurpose
    {
        Analytics,
        Diagnostics,
        PromotionalPush,
    }

    public sealed class FirstLaunchConsents
    {
        public const string Path = "/consents/first-launch";
        public const string FirstLaunchSource = "first_launch";
        public const string SignInSource = "sign_in";

        static readonly ConsentPurpose[] Purposes = { ConsentPurpose.Analytics, ConsentPurpose.Diagnostics, ConsentPurpose.PromotionalPush };

        readonly List<FirstLaunchChoice> choices = new List<FirstLaunchChoice>();
        readonly Func<string> policyVersion;
        readonly string appVersion;
        readonly string source;
        bool noticeAccepted;

        public FirstLaunchConsents(Func<string> policyVersion, string appVersion, string source = FirstLaunchSource)
        {
            if (string.IsNullOrEmpty(appVersion)) throw new ArgumentException("app version required", nameof(appVersion));
            if (source != FirstLaunchSource && source != SignInSource) throw new ArgumentException("unknown source", nameof(source));
            this.policyVersion = policyVersion ?? throw new ArgumentNullException(nameof(policyVersion));
            this.appVersion = appVersion;
            this.source = source;
        }

        public bool Busy { get; private set; }

        public int Held => choices.Count;

        public bool Pending => choices.Count > 0 || noticeAccepted;

        public string WrittenPolicy { get; private set; } = string.Empty;

        public void Choose(ConsentPurpose purpose, bool granted) =>
            choices.Add(new FirstLaunchChoice { purpose = WireName(purpose), granted = granted });

        public void AcceptNotice() => noticeAccepted = true;

        public void RefuseUnchosen()
        {
            foreach (var purpose in Purposes)
            {
                if (!Chosen(WireName(purpose))) Choose(purpose, false);
            }
        }

        public bool Write(ApiClient api, Action<FirstLaunchConsentsResult> done)
        {
            var version = policyVersion();
            if (Busy || !Pending || string.IsNullOrEmpty(version)) return false;
            Busy = true;
            var sent = choices.Count;
            var request = new FirstLaunchConsentsRequest { choices = new List<FirstLaunchChoice>(choices), policyVersion = version, appVersion = appVersion, source = source };
            api.Post(Path, request.ToJson(), reply => Answer(reply, sent, version, done));
            return true;
        }

        public static string WireName(ConsentPurpose purpose) => purpose switch
        {
            ConsentPurpose.Analytics => "analytics",
            ConsentPurpose.Diagnostics => "diagnostics",
            ConsentPurpose.PromotionalPush => "promotional_push",
            _ => throw new ArgumentOutOfRangeException(nameof(purpose)),
        };

        bool Chosen(string wireName)
        {
            foreach (var choice in choices)
            {
                if (choice.purpose == wireName) return true;
            }
            return false;
        }

        void Answer(ApiReply reply, int sent, string version, Action<FirstLaunchConsentsResult> done)
        {
            Busy = false;
            var result = FirstLaunchConsentsResult.From(reply);
            if (result.Outcome == FirstLaunchConsentsOutcome.Written) Written(sent, version);
            done(result);
        }

        void Written(int sent, string version)
        {
            choices.RemoveRange(0, sent);
            noticeAccepted = false;
            WrittenPolicy = version;
        }
    }
}
