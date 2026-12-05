using HypeDomino.Game.Privacy;
using HypeDomino.UI.Screens;
using HypeDomino.UI.Tokens;

namespace HypeDomino.Game.Screens
{
    public static class FirstLaunchScreens
    {
        public const string NoticeKey = "ui.plain.privacy.notice";
        public const string PolicyKey = "ui.plain.privacy.policy";
        public const string TermsKey = "ui.plain.privacy.terms";
        public const string ContinueKey = "ui.plain.privacy.continue";
        public const string ChoicesKey = "ui.plain.privacy.choices";
        public const string UpdatedKey = "ui.plain.privacy.updated";

        public static ScreenView PrivacyNotice(ScreenHost host) => Notice(host, nameof(PrivacyNotice), NoticeKey);

        public static ScreenView PolicyUpdate(ScreenHost host) => Notice(host, nameof(PolicyUpdate), UpdatedKey);

        public static ScreenView PolicyConsent(ScreenHost host)
        {
            var screen = host.Screen(nameof(PolicyConsent), out var column);
            PlainUi.Text(column, TokenTextStyle.Body, ChoicesKey, host.Strings);
            var analytics = SettingsScreens.Toggle(column, host, SettingsScreens.AnalyticsKey);
            var diagnostics = SettingsScreens.Toggle(column, host, SettingsScreens.DiagnosticsKey);
            var promotionalPush = SettingsScreens.Toggle(column, host, SettingsScreens.PromotionalPushKey);
            var proceed = PlainUi.Button(column, ContinueKey, host.Strings);
            screen.gameObject.AddComponent<FirstLaunchConsentView>().Configure(analytics, diagnostics, promotionalPush, proceed);
            return screen;
        }

        static ScreenView Notice(ScreenHost host, string name, string messageKey)
        {
            var screen = host.Screen(name, out var column);
            PlainUi.Text(column, TokenTextStyle.Body, messageKey, host.Strings);
            var policy = PlainUi.Button(column, PolicyKey, host.Strings);
            var terms = PlainUi.Button(column, TermsKey, host.Strings);
            var proceed = PlainUi.Button(column, ContinueKey, host.Strings);
            screen.gameObject.AddComponent<PrivacyNoticeView>().Configure(policy, terms, proceed);
            return screen;
        }
    }
}
