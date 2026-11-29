using HypeDomino.Net.Auth;
using HypeDomino.UI.Localization;
using TMPro;
using UnityEngine;

namespace HypeDomino.Game.Login
{
    public sealed class BirthAnswerView : MonoBehaviour
    {
        public const string YearKey = "ui.plain.login.birth_year";
        public const string MonthKey = "ui.plain.login.birth_month";

        [SerializeField] TMP_Dropdown year;
        [SerializeField] TMP_Dropdown month;
        [SerializeField] int newestYear;

        LoginScreen screen;
        GameStrings strings;

        public void Configure(TMP_Dropdown yearDropdown, TMP_Dropdown monthDropdown, int latestYear)
        {
            Unbind();
            year = yearDropdown;
            month = monthDropdown;
            newestYear = latestYear;
            year.ClearOptions();
            year.options.Add(new TMP_Dropdown.OptionData(string.Empty));
            for (var y = newestYear; y >= BirthAnswer.EarliestYear; y--) year.options.Add(new TMP_Dropdown.OptionData(y.ToString()));
            month.ClearOptions();
            month.options.Add(new TMP_Dropdown.OptionData(string.Empty));
            for (var m = 1; m <= 12; m++) month.options.Add(new TMP_Dropdown.OptionData(m.ToString("00")));
            year.SetValueWithoutNotify(0);
            month.SetValueWithoutNotify(0);
        }

        public void Bind(LoginScreen login, GameStrings texts)
        {
            Unbind();
            screen = login;
            strings = texts;
            strings.Changed += ShowPrompts;
            year.onValueChanged.AddListener(Picked);
            month.onValueChanged.AddListener(Picked);
            ShowPrompts();
        }

        public int PickedYear => year.value == 0 ? 0 : newestYear - year.value + 1;

        public int PickedMonth => month.value;

        void Start()
        {
            if (screen == null && NetBoot.Login != null) Bind(NetBoot.Login, LanguageBoot.Strings);
        }

        void OnDestroy() => Unbind();

        void Unbind()
        {
            if (screen == null) return;
            strings.Changed -= ShowPrompts;
            year.onValueChanged.RemoveListener(Picked);
            month.onValueChanged.RemoveListener(Picked);
            screen = null;
            strings = null;
        }

        void Picked(int _) => screen.AnswerBirth(PickedYear, PickedMonth);

        void ShowPrompts()
        {
            year.options[0].text = strings.Text(YearKey);
            month.options[0].text = strings.Text(MonthKey);
            year.RefreshShownValue();
            month.RefreshShownValue();
        }
    }
}
