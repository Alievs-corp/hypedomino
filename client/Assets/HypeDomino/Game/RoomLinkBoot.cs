using HypeDomino.Game.FriendLobby;
using HypeDomino.Net;
using UnityEngine;

namespace HypeDomino.Game
{
    public static class RoomLinkBoot
    {
        public static RoomLinkJoin Join { get; private set; }

        public static void Start(AppFlow flow, Session session, FriendRoom room, LobbyCommands commands, string inviteDomain)
        {
            Join = new RoomLinkJoin(flow, room, code => commands.TryJoin(session, code), () => commands.RoomsOpen, inviteDomain);
            session.HelloReceived += Join.Hello;
            Application.deepLinkActivated += Open;
            if (!string.IsNullOrEmpty(Application.absoluteURL)) Open(Application.absoluteURL);
        }

        public static void SignedOut() => Join?.Drop();

        static void Open(string url) => Debug.Log($"Room link outcome={Join.Open(url)}");
    }
}
