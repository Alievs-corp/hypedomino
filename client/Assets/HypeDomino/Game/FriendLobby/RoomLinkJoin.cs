using System;
using Hypedomino.V1;

namespace HypeDomino.Game.FriendLobby
{
    public enum RoomLinkOutcome
    {
        Ignored,
        AlreadyInRoom,
        Held,
        Sent,
        Closed,
    }

    public sealed class RoomLinkJoin
    {
        static readonly Func<bool> AlwaysOpen = () => true;

        readonly AppFlow flow;
        readonly FriendRoom room;
        readonly Func<string, bool> join;
        readonly Func<bool> roomsOpen;
        readonly string inviteDomain;

        public RoomLinkJoin(AppFlow flow, FriendRoom room, Func<string, bool> join, Func<bool> roomsOpen = null, string inviteDomain = "")
        {
            this.flow = flow ?? throw new ArgumentNullException(nameof(flow));
            this.room = room ?? throw new ArgumentNullException(nameof(room));
            this.join = join ?? throw new ArgumentNullException(nameof(join));
            this.roomsOpen = roomsOpen ?? AlwaysOpen;
            this.inviteDomain = inviteDomain ?? string.Empty;
            flow.Changed += FlowChanged;
        }

        public string Held { get; private set; }

        public RoomLinkOutcome Open(string url)
        {
            if (!RoomLink.TryParse(url, inviteDomain, out var code)) return RoomLinkOutcome.Ignored;
            if (!roomsOpen())
            {
                Held = null;
                return RoomLinkOutcome.Closed;
            }
            if (room.InRoom && room.Code == code)
            {
                Held = null;
                return RoomLinkOutcome.AlreadyInRoom;
            }
            Held = code;
            return TrySendHeld() ? RoomLinkOutcome.Sent : RoomLinkOutcome.Held;
        }

        public void Hello(ServerHello hello)
        {
            if (hello.Status == HelloStatus.Accepted) TrySendHeld();
        }

        public void Drop() => Held = null;

        bool TrySendHeld()
        {
            if (Held != null && !roomsOpen()) Held = null;
            if (Held == null || flow.State != AppState.Lobby || !join(Held)) return false;
            Held = null;
            return true;
        }

        void FlowChanged(AppState state) => TrySendHeld();
    }
}
