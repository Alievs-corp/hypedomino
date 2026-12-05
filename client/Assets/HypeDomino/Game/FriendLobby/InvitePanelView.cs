using System;
using System.Collections.Generic;
using HypeDomino.Game.Friends;
using HypeDomino.UI.Lists;
using HypeDomino.UI.Localization;
using HypeDomino.UI.Tokens;
using TMPro;
using UnityEngine;
using UnityEngine.UI;

namespace HypeDomino.Game.FriendLobby
{
    public sealed class InvitePanelView : MonoBehaviour, IRowBinder
    {
        public const string ShareKey = "lobby.invite.share";
        public const string ShareCodeKey = "lobby.invite.share_code";
        public const string LinkArgument = "link";
        public const string CodeArgument = "code";

        [SerializeField] GameObject panel;
        [SerializeField] RecyclingList friends;
        [SerializeField] FriendInviteRow friendRow;
        [SerializeField] TMP_Text code;
        [SerializeField] TMP_Text roomLink;
        [SerializeField] Button copy;
        [SerializeField] Button close;

        readonly Dictionary<string, object> shareArgs = new(2);
        Action<Friend> invite;
        FriendLobbyLink link;
        GameStrings strings;
        bool built;

        public void Configure(GameObject panelRoot, RecyclingList friendList, FriendInviteRow friendRowTemplate, TMP_Text codeText, TMP_Text linkText, Button copyButton, Button closeButton)
        {
            Unbind();
            panel = panelRoot;
            friends = friendList;
            friendRow = friendRowTemplate;
            code = codeText;
            roomLink = linkText;
            copy = copyButton;
            close = closeButton;
        }

        public void Bind(FriendLobbyLink lobby, GameStrings texts)
        {
            Unbind();
            link = lobby;
            strings = texts;
            invite ??= OnInvite;
            close.onClick.AddListener(Hide);
            copy.onClick.AddListener(CopyShareText);
            link.Invites.Changed += Redraw;
            BuildList();
            panel.SetActive(false);
        }

        public void Show()
        {
            panel.SetActive(true);
            Redraw();
        }

        public void Hide() => panel.SetActive(false);

        public string ShareText()
        {
            var roomLinkText = link.Invites.Link;
            shareArgs[LinkArgument] = roomLinkText;
            shareArgs[CodeArgument] = link.Invites.Code;
            return strings.Text(ShareKeyFor(roomLinkText), shareArgs);
        }

        public static string ShareKeyFor(string roomLink) => string.IsNullOrEmpty(roomLink) ? ShareCodeKey : ShareKey;

        void IRowBinder.Bind(RectTransform row, int index)
        {
            var friend = link.Invites.Friends[index];
            row.GetComponent<FriendInviteRow>().Show(friend, link.Invites.StateOf(friend), invite);
        }

        void OnDestroy() => Unbind();

        void Unbind()
        {
            if (link == null) return;
            close.onClick.RemoveListener(Hide);
            copy.onClick.RemoveListener(CopyShareText);
            link.Invites.Changed -= Redraw;
            link = null;
            strings = null;
        }

        void BuildList()
        {
            if (built) return;
            var template = (RectTransform)friendRow.transform;
            friends.Build(template, template.rect.height, TokenSpacing.Sm);
            built = true;
        }

        void OnInvite(Friend friend) => link.TryInvite(friend);

        void CopyShareText()
        {
            if (link.Invites.Code.Length > 0) GUIUtility.systemCopyBuffer = ShareText();
        }

        void Redraw()
        {
            if (!panel.activeSelf) return;
            code.text = link.Invites.Code;
            roomLink.text = link.Invites.Link;
            roomLink.gameObject.SetActive(roomLink.text.Length > 0);
            friends.Show(link.Invites.Friends.Count, this);
        }
    }
}
