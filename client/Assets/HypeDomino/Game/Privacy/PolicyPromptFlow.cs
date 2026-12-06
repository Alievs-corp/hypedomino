using System;
using HypeDomino.UI.Screens;
using UnityEngine;

namespace HypeDomino.Game.Privacy
{
    public sealed class PolicyPromptFlow : MonoBehaviour
    {
        ScreenHost host;
        PolicyPrompts prompts;
        ConsentStartup consents;
        PolicyVersions versions;
        Func<FirstLaunchConsents> newChoices;
        Action<string> openLink;
        FirstLaunchConsents choices;

        public void Configure(ScreenHost screens) => host = screens;

        public void Bind(PolicyPrompts policyPrompts, ConsentStartup startup, PolicyVersions announced, Func<FirstLaunchConsents> signInChoices, Action<string> open)
        {
            Unbind();
            prompts = policyPrompts;
            consents = startup;
            versions = announced;
            newChoices = signInChoices;
            openLink = open;
            prompts.Prompted += Show;
            prompts.Check();
        }

        void Start()
        {
            if (prompts == null && PrivacyBoot.Prompts != null) Bind(PrivacyBoot.Prompts, PrivacyBoot.Consents, PrivacyBoot.Versions, PrivacyBoot.SignInConsents, Application.OpenURL);
        }

        void OnDestroy() => Unbind();

        void Unbind()
        {
            if (prompts == null) return;
            prompts.Prompted -= Show;
            prompts = null;
        }

        void Show(PolicyPrompt prompt)
        {
            choices = newChoices();
            if (prompt == PolicyPrompt.Notice) Open(host.PolicyUpdate, null, Acknowledged);
            else Open(host.PrivacyNotice, versions.TermsOfUseUrl, ShowConsent);
        }

        void Open(ScreenView screen, string termsUrl, Action done)
        {
            screen.GetComponent<PrivacyNoticeView>().Bind(versions.PrivacyPolicyUrl, termsUrl, openLink, done);
            host.Open(screen);
        }

        void ShowConsent()
        {
            choices.AcceptNotice();
            host.Back();
            host.PolicyConsent.GetComponent<FirstLaunchConsentView>().Bind(choices, consents, Chosen);
            host.Open(host.PolicyConsent);
        }

        void Chosen()
        {
            choices.RefuseUnchosen();
            Finish();
        }

        void Acknowledged()
        {
            choices.AcceptNotice();
            consents.Hold(choices);
            Finish();
        }

        void Finish()
        {
            host.Back();
            consents.WriteHeld();
        }
    }
}
