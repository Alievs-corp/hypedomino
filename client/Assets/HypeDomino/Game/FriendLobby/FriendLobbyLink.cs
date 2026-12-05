using System;
using HypeDomino.Game.Friends;
using HypeDomino.Game.Inventory;
using HypeDomino.Net;
using HypeDomino.Net.Api;
using HypeDomino.UI.Cosmetics;
using HypeDomino.UI.Emoji;
using Hypedomino.V1;

namespace HypeDomino.Game.FriendLobby
{
    public sealed class FriendLobbyLink
    {
        readonly FriendRoom room;
        readonly InventoryRetry inventory;
        readonly Func<long> clockMs;
        readonly Action<ServerHello> onHello;
        readonly Action<LobbyState> onState;
        readonly Action<MemberEmoji> onShown;
        readonly Action<FriendListLoadOutcome> onFriends;
        readonly Action<LobbyInvite> onInvite;
        readonly RoomInvites invites = new();
        Session session;
        LobbyState lastState;
        string signedInAccount;
        bool inRoom;
        int wheelSlots;

        public FriendLobbyLink(FriendRoom room, LobbyCommands commands, ApiClient api, Func<long> clockMs, string inviteDomain = "")
        {
            this.room = room ?? throw new ArgumentNullException(nameof(room));
            if (commands == null) throw new ArgumentNullException(nameof(commands));
            if (api == null) throw new ArgumentNullException(nameof(api));
            this.clockMs = clockMs ?? throw new ArgumentNullException(nameof(clockMs));
            Members = new RoomMembers(api);
            Invites = new InvitePanel(room, commands, api, inviteDomain);
            Incoming = new InvitePrompt(invites, api);
            inventory = new InventoryRetry(new InventoryLoader(api), this.clockMs, Loaded);
            onHello = Hello;
            onState = Read;
            onShown = Show;
            onFriends = FriendsAnswered;
            onInvite = invites.Read;
        }

        public RoomMembers Members { get; }
        public InvitePanel Invites { get; }
        public InvitePrompt Incoming { get; }
        public EmojiWheel Wheel { get; private set; }
        public LobbyEmoji Emoji { get; private set; }
        public InventoryReply Worn { get; private set; }
        public long NowMs => clockMs();

        public event Action<MemberEmoji> EmojiShown;
        public event Action<InventoryLoadResult> InventoryLoaded;
        public event Action<FriendListLoadOutcome> FriendsLoaded;

        public void Follow(Session source)
        {
            Unfollow();
            session = source ?? throw new ArgumentNullException(nameof(source));
            session.HelloReceived += onHello;
            session.LobbyStateReceived += onState;
            session.LobbyInviteReceived += onInvite;
            Emoji?.Bind(session);
        }

        public void Unfollow()
        {
            if (session == null) return;
            session.HelloReceived -= onHello;
            session.LobbyStateReceived -= onState;
            session.LobbyInviteReceived -= onInvite;
            Emoji?.Unbind();
            session = null;
        }

        public void Tick() => inventory.Tick();

        public void SignedIn(string accountId)
        {
            if (signedInAccount != null && signedInAccount != accountId) inventory.Cancel();
            signedInAccount = accountId;
        }

        public void SignedOut()
        {
            signedInAccount = null;
            inventory.Cancel();
        }

        public bool TryInvite(Friend friend) => session != null && Invites.TryInvite(session, friend);

        public bool TrySend(int slot) => session != null && Emoji != null && Emoji.TrySend(session, slot, clockMs());

        public void Wear(InventoryReply worn)
        {
            if (worn == null) return;
            Worn = worn;
            if (Wheel == null || worn.emoji_slots > wheelSlots) Build(worn.emoji_slots);
            Emoji.Wear(worn);
            if (lastState != null) Emoji.Enter(lastState);
        }

        public void Wear(EquipReply equipped) => Emoji?.Wear(equipped);

        void Build(int slots)
        {
            if (Emoji != null)
            {
                Emoji.Unbind();
                Emoji.Shown -= onShown;
            }
            wheelSlots = Math.Max(0, slots);
            Wheel = new EmojiWheel(wheelSlots);
            Emoji = new LobbyEmoji(room, Wheel, clockMs);
            Emoji.Shown += onShown;
            if (session != null) Emoji.Bind(session);
        }

        void Hello(ServerHello hello)
        {
            if (hello.Status == HelloStatus.Accepted) inventory.Load();
        }

        void Read(LobbyState state)
        {
            lastState = state;
            Emoji?.Enter(state);
            invites.Read(state);
            Members.Read(room);
            Invites.RoomChanged();
            if (room.InRoom && !inRoom) Invites.Load(onFriends);
            inRoom = room.InRoom;
        }

        void Loaded(InventoryLoadResult result)
        {
            Wear(result.Inventory);
            InventoryLoaded?.Invoke(result);
        }

        void Show(MemberEmoji shown) => EmojiShown?.Invoke(shown);

        void FriendsAnswered(FriendListLoadOutcome outcome) => FriendsLoaded?.Invoke(outcome);
    }
}
