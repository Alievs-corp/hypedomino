using HypeDomino.Game.Match;
using HypeDomino.UI.Screens;
using HypeDomino.UI.Tokens;
using TMPro;
using UnityEngine;

namespace HypeDomino.Game.Screens
{
    public static class MatchResultScreens
    {
        public const string MyScoreKey = "ui.plain.result.my_score";
        public const string TheirScoreKey = "ui.plain.result.their_score";
        public const string HandsKey = "ui.plain.result.hands";
        public const string CoinsKey = "ui.plain.result.coins";
        public const string PassXpKey = "ui.plain.result.pass_xp";
        public const string XpKey = "ui.plain.result.xp";
        public const string LpKey = "ui.plain.result.lp";

        public static ScreenView Result(ScreenHost host)
        {
            var screen = host.Screen("MatchResult", out var column);
            var title = PlainUi.Text(column, TokenTextStyle.Title);
            var myScore = Value(column, host, MyScoreKey);
            var theirScore = Value(column, host, TheirScoreKey);
            var hands = Value(column, host, HandsKey);
            var coins = Value(column, host, CoinsKey);
            var passXp = Value(column, host, PassXpKey);
            var xp = Value(column, host, XpKey);
            var lp = Value(column, host, LpKey);
            var playAgain = PlainUi.Button(column, MatchResultKeys.PlayAgain, host.Strings);
            var backToLobby = PlainUi.Button(column, MatchResultKeys.BackToLobby, host.Strings);
            screen.gameObject.AddComponent<MatchResultView>().Configure(title, myScore, theirScore, hands, coins, passXp, xp, lp, playAgain, backToLobby, () => host.Open(screen));
            return screen;
        }

        static TMP_Text Value(Transform column, ScreenHost host, string labelKey)
        {
            var row = PlainUi.Row(column).transform;
            PlainUi.Text(row, TokenTextStyle.Label, labelKey, host.Strings);
            return PlainUi.Text(row, TokenTextStyle.Counter);
        }
    }
}
