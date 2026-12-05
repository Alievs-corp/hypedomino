using HypeDomino.Game.Lobby;
using HypeDomino.UI.Localization;
using TMPro;
using UnityEngine;
using UnityEngine.UI;

namespace HypeDomino.Game.Login
{
    public sealed class AppealFormView : MonoBehaviour
    {
        [SerializeField] GameObject panel;
        [SerializeField] TMP_InputField field;
        [SerializeField] Button send;
        [SerializeField] TMP_Text message;

        AppealForm form;
        GameStrings strings;

        public void Configure(GameObject formPanel, TMP_InputField textField, Button sendButton, TMP_Text messageLine)
        {
            Unbind();
            panel = formPanel;
            field = textField;
            send = sendButton;
            message = messageLine;
        }

        public void Bind(AppealForm appealForm, GameStrings gameStrings)
        {
            Unbind();
            form = appealForm;
            strings = gameStrings;
            form.Changed += Show;
            strings.Changed += Show;
            field.onValueChanged.AddListener(OnEdited);
            send.onClick.AddListener(OnSend);
            Show();
        }

        void Start()
        {
            if (form == null && NetBoot.Appeal != null) Bind(NetBoot.Appeal, LanguageBoot.Strings);
        }

        void OnDestroy() => Unbind();

        void Unbind()
        {
            if (form == null) return;
            form.Changed -= Show;
            strings.Changed -= Show;
            field.onValueChanged.RemoveListener(OnEdited);
            send.onClick.RemoveListener(OnSend);
            form = null;
            strings = null;
        }

        void OnEdited(string typed) => form.Edit(typed);

        void OnSend() => form.Submit();

        void Show()
        {
            panel.SetActive(form.Shown);
            if (field.text != form.Text) field.SetTextWithoutNotify(form.Text);
            field.readOnly = form.Busy || form.Settled;
            send.gameObject.SetActive(!form.Settled);
            send.interactable = form.CanSubmit;
            var key = form.MessageKey;
            message.enabled = key != null;
            message.text = key == null ? string.Empty : strings.Text(key);
        }
    }
}
