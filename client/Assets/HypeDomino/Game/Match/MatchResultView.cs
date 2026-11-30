using System;
using HypeDomino.UI.Localization;
using TMPro;
using UnityEngine;
using UnityEngine.UI;

namespace HypeDomino.Game.Match
{
    public sealed class MatchResultView : MonoBehaviour
    {
        const string Gain = "+";

        [SerializeField] TMP_Text title;
        [SerializeField] TMP_Text myScore;
        [SerializeField] TMP_Text theirScore;
        [SerializeField] TMP_Text hands;
        [SerializeField] TMP_Text coins;
        [SerializeField] TMP_Text passXp;
        [SerializeField] TMP_Text xp;
        [SerializeField] TMP_Text lp;
        [SerializeField] Button playAgain;
        [SerializeField] Button backToLobby;

        MatchResultScreen screen;
        GameStrings strings;
        Action show;

        public static string LpDeltaText(long delta, string language) =>
            delta > 0 ? Gain + MessageFormat.Number(delta, language) : MessageFormat.Number(delta, language);

        public void Configure(TMP_Text titleText, TMP_Text myScoreText, TMP_Text theirScoreText, TMP_Text handsText, TMP_Text coinsText, TMP_Text passXpText,
            TMP_Text xpText, TMP_Text lpText, Button playAgainButton, Button backToLobbyButton, Action showScreen)
        {
            Unbind();
            title = titleText;
            myScore = myScoreText;
            theirScore = theirScoreText;
            hands = handsText;
            coins = coinsText;
            passXp = passXpText;
            xp = xpText;
            lp = lpText;
            playAgain = playAgainButton;
            backToLobby = backToLobbyButton;
            show = showScreen;
            ShowRewards(null);
        }

        public void Bind(MatchResultScreen result, GameStrings texts)
        {
            Unbind();
            screen = result;
            strings = texts;
            screen.Opened += Opened;
            screen.Changed += Refresh;
            strings.Changed += Refresh;
            playAgain.onClick.AddListener(PlayAgain);
            backToLobby.onClick.AddListener(BackToLobby);
            Refresh();
            if (screen.Open) Opened();
        }

        void Start()
        {
            if (screen == null && NetBoot.Result != null) Bind(NetBoot.Result, LanguageBoot.Strings);
        }

        void OnDestroy() => Unbind();

        void Unbind()
        {
            if (screen == null) return;
            screen.Opened -= Opened;
            screen.Changed -= Refresh;
            strings.Changed -= Refresh;
            playAgain.onClick.RemoveListener(PlayAgain);
            backToLobby.onClick.RemoveListener(BackToLobby);
            screen = null;
            strings = null;
        }

        void Opened() => show?.Invoke();

        void PlayAgain() => screen.PlayAgain();

        void BackToLobby() => screen.BackToLobby();

        void Refresh()
        {
            if (!screen.Open) return;
            var result = screen.Result;
            var language = strings.Language;
            title.text = strings.Text(MatchResultKeys.Title(result.Outcome));
            myScore.text = MessageFormat.Number(result.MyScore, language);
            theirScore.text = MessageFormat.Number(result.TheirScore, language);
            hands.text = MessageFormat.Number(result.HandsPlayed, language);
            playAgain.gameObject.SetActive(screen.PlayAgainOffered);
            ShowRewards(result.Rewards);
        }

        void ShowRewards(MatchRewards rewards)
        {
            var language = strings?.Language;
            var coinsShown = rewards != null && !rewards.IsPending(MatchRewardParts.Coins);
            Show(coins, coinsShown, coinsShown ? MessageFormat.Number(rewards.MatchCoins + rewards.FirstWinCoins, language) : null);
            var passXpShown = rewards != null && !rewards.IsPending(MatchRewardParts.PassXp);
            Show(passXp, passXpShown, passXpShown ? MessageFormat.Number(rewards.PassXp, language) : null);
            var xpShown = rewards != null && rewards.HasXp && !rewards.IsPending(MatchRewardParts.Xp);
            Show(xp, xpShown, xpShown ? MessageFormat.Number(rewards.Xp, language) : null);
            var lpShown = rewards != null && !rewards.IsPending(MatchRewardParts.Rating) && rewards.HasRating && !rewards.Rating.Placement;
            Show(lp, lpShown, lpShown ? LpDeltaText(rewards.Rating.LpDelta, language) : null);
        }

        static void Show(TMP_Text value, bool shown, string text)
        {
            value.transform.parent.gameObject.SetActive(shown);
            if (shown) value.text = text;
        }
    }
}
