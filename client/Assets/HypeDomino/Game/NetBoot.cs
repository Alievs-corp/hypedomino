using System;
using HypeDomino.Content;
using HypeDomino.Core.Config;
using HypeDomino.Core.Diagnostics;
using HypeDomino.Game.FriendLobby;
using HypeDomino.Game.Inventory;
using HypeDomino.Game.Lobby;
using HypeDomino.Game.Login;
using HypeDomino.Game.Match;
using HypeDomino.Game.Medals;
using HypeDomino.Game.Missions;
using HypeDomino.Game.Pass;
using HypeDomino.Game.Privacy;
using HypeDomino.Game.Profile;
using HypeDomino.Game.Shop;
using HypeDomino.Game.Training;
using HypeDomino.Net;
using HypeDomino.Net.Api;
using HypeDomino.Net.Auth;
using HypeDomino.Net.Integrity;
using Hypedomino.V1;
using UnityEngine;
using Object = UnityEngine.Object;
using Random = System.Random;

namespace HypeDomino.Game
{
    public static class NetBoot
    {
        public static AuthSession Auth { get; private set; }
        public static ApiClient Api { get; private set; }
        public static IntegrityProofs Integrity { get; private set; }
        public static Connection Connection { get; private set; }
        public static MatchQueue Queue { get; private set; }
        public static TrainingStart Training { get; private set; }
        public static MaintenanceScreen Maintenance { get; private set; }
        public static LoginScreen Login { get; private set; }
        public static AppealForm Appeal { get; private set; }
        public static AccountDeletion Deletion { get; private set; }
        public static LobbyCommands Lobby { get; private set; }
        public static FriendRoom Room { get; private set; }
        public static ShopLoader Shop { get; private set; }
        public static ShopCheckout Checkout { get; private set; }
        public static StoreRecovery Recovery { get; private set; }
        public static PassLoader Pass { get; private set; }
        public static PassLevelBuyer PassLevels { get; private set; }
        public static MissionLoader Missions { get; private set; }
        public static MatchRewardsLoader Rewards { get; private set; }
        public static InventoryLoader Inventory { get; private set; }
        public static MedalLoader Medals { get; private set; }
        public static ProfileLoader Profile { get; private set; }
        public static LanguageSync Language { get; private set; }
        public static LobbyScreen LobbyScreen { get; private set; }
        public static LobbyHeaderLoader LobbyHeaderLoader { get; private set; }
        public static QueueAgain QueueAgain { get; private set; }
        public static MatchResultScreen Result { get; private set; }

        static readonly Action<LobbyHeaderLoadOutcome> headerLoaded = HeaderLoaded;

        static NetStart start;
        static SessionStartProof startProof;
        static Uri socket;
        static TlsPins pins;
        static NetStartPhases phases;

        [RuntimeInitializeOnLoadMethod(RuntimeInitializeLoadType.AfterSceneLoad)]
        static void Start()
        {
            var endpoint = ServerEndpoint.Load(Application.isEditor);
            if (endpoint == null)
            {
                Debug.LogWarning("Net no server endpoint");
                return;
            }
            if (!endpoint.MayConnect(Debug.isDebugBuild))
            {
                Debug.LogWarning("Net no TLS pins");
                return;
            }
            pins = endpoint.Pins;
            socket = endpoint.SocketUri;
            phases = new NetStartPhases(StartupPhases.App);
            var http = new UnityHttpTransport(endpoint.serverUrl, endpoint.httpTimeoutSeconds, pins, ClientBuildHeaders.For(Application.platform, Application.version));
            var identity = new NoIdentityProvider();
            Auth = new AuthSession(http, identity, new MemorySecureStore());
            Api = new ApiClient(http, Auth);
            AnalyticsBoot.Start(Api);
            Integrity = new IntegrityProofs(Api, new NoDeviceAttestor());
            startProof = new SessionStartProof(Integrity.Request, StartConnection);
            Connection = new Connection(OpenSocket, NextHello, () => Time.realtimeSinceStartupAsDouble, new Random());
            var session = Connection.Session;
            session.HelloReceived += startProof.Read;
            session.HelloReceived += new RarityDelivery(ContentBoot.Delivered).Read;
            session.HelloReceived += new FeatureFlagDelivery(ContentBoot.Delivered).Read;
            DeviceRiskProbe.Collect(session.DeviceRiskSignals);
            session.CollectHookSignals = DeviceRiskProbe.CollectHooks;
            AppBoot.Listen(session, AppBoot.Flow, ContentBoot.Catalog, LanguageBoot.Strings, LanguageBoot.Bundles, ContentBoot.CosmeticsUpdater, Haptics.Play, AudioBoot.PlayMatch);
            MatchBoot.Start(AppBoot.Flow, Connection);
            Queue = new MatchQueue();
            Queue.Follow(session, AppBoot.Flow);
            Training = new TrainingStart(Integrity.Request, ContentBoot.Flags);
            Lobby = new LobbyCommands(ContentBoot.Flags);
            Room = new FriendRoom();
            session.LobbyStateReceived += state => Room.Read(state, Auth.AccountId);
            var inviteDomain = InviteDomain.Load();
            FriendLobbyBoot.Start(session, Room, Lobby, Api, Auth, inviteDomain);
            RoomLinkBoot.Start(AppBoot.Flow, session, Room, Lobby, inviteDomain);
            BuildLoaders(Api);
            BuildCheckout(Api, Integrity, session, AppBoot.Flow);
            Language = new LanguageSync(Api, LanguageBoot.Choice);
            session.HelloReceived += SyncLanguage;
            PrivacyBoot.Start(Api, Auth, session);
            BuildLobby(Api, Integrity, Queue, AppBoot.Flow);
            BuildResult(session, AppBoot.Flow);
            start = new NetStart(Auth, AppBoot.Flow, Dial, outcome => Debug.LogWarning($"Net resume outcome={outcome}"));
            Deletion = new AccountDeletion(http, identity);
            Login = new LoginScreen(Auth, Deletion, SignInOptions.Current, Dial);
            Appeal = new AppealForm(new AppealSender(http));
            Login.Changed += OfferAppeal;
            session.ErrorReceived += OnError;
            Maintenance = new MaintenanceScreen(Dial, () => Time.realtimeSinceStartupAsDouble);
            session.HelloReceived += Maintenance.Read;
            var driver = new GameObject(nameof(NetBoot)) { hideFlags = HideFlags.HideInHierarchy };
            Object.DontDestroyOnLoad(driver);
            driver.AddComponent<Driver>();
            Debug.Log($"Net server={endpoint.serverUrl} socket={socket} pinned={!pins.IsOff}");
            StartupPhases.App.Mark(nameof(NetBoot));
            AnalyticsBoot.Follow(Auth, Queue, session);
            start.Begin();
        }

        public static ClientHello Hello(string accessToken, RuntimePlatform platform, ulong clientTimeUnixMs, string buildHash) => new()
        {
            AppVersion = Application.version,
            BuildHash = buildHash ?? string.Empty,
            Platform = PlatformOf(platform),
            OsVersion = SystemInfo.operatingSystem,
            DeviceModel = SystemInfo.deviceModel,
            SessionToken = accessToken ?? string.Empty,
            ClientTimeUnixMs = clientTimeUnixMs,
        };

        public static Platform PlatformOf(RuntimePlatform platform) => platform switch
        {
            RuntimePlatform.Android => Platform.Android,
            RuntimePlatform.IPhonePlayer => Platform.Ios,
            _ => Platform.Unspecified,
        };

        static ClientHello NextHello()
        {
            var hello = Hello(Auth.AccessToken, Application.platform, (ulong)DateTimeOffset.UtcNow.ToUnixTimeMilliseconds(), BuildHash.Current);
            startProof.Attach(hello);
            return hello;
        }

        static void BuildLoaders(ApiClient api)
        {
            Shop = new ShopLoader(api, ContentBoot.Flags);
            Pass = new PassLoader(api);
            PassLevels = new PassLevelBuyer(api);
            Missions = new MissionLoader(api);
            Rewards = new MatchRewardsLoader(api, Missions);
            Inventory = new InventoryLoader(api);
            Medals = new MedalLoader(api);
            Profile = new ProfileLoader(api);
        }

        static StorePlatform? StoreOf(RuntimePlatform platform) => platform switch
        {
            RuntimePlatform.Android => StorePlatform.Google,
            RuntimePlatform.IPhonePlayer => StorePlatform.Apple,
            _ => null,
        };

        static bool ShopOpen() => ContentBoot.Flags.IsOn(FeatureFlagKeys.Shop);

        static void BuildCheckout(ApiClient api, IntegrityProofs integrity, Session session, AppFlow flow)
        {
            var store = StoreOf(Application.platform);
            if (store == null)
            {
                Checkout = new ShopCheckout(new ShopBuyer(api), new ShopPurchase(api, new NoStoreBilling(), integrity.Request, AnalyticsBoot.Queue, ShopOpen));
                return;
            }
            var billing = new StoreFrontBilling(new UnityStoreFront(store.Value));
            var purchase = new ShopPurchase(api, billing, integrity.Request, AnalyticsBoot.Queue, ShopOpen);
            Checkout = new ShopCheckout(new ShopBuyer(api), purchase);
            Recovery = new StoreRecovery(api, billing, purchase);
            session.HelloReceived += ResumeStoreRecovery;
            flow.Changed += SignOutStoreRecovery;
            billing.Connect();
        }

        static void ResumeStoreRecovery(ServerHello hello)
        {
            if (hello.Status == HelloStatus.Accepted) Recovery.Resume();
        }

        static void SignOutStoreRecovery(AppState state)
        {
            if (state == AppState.Login) Recovery.SignedOut();
        }

        static void OfferAppeal() => Appeal.Offer(Login.Appeal);

        static void SyncLanguage(ServerHello hello)
        {
            if (hello.Status == HelloStatus.Accepted) Language.SignedIn(Auth.AccountId);
        }

        public static LobbyScreen NewLobbyScreen(MatchQueue queue, IntegrityProofs integrity, LobbyHeader header, FeatureFlags flags = null) =>
            new(header, new LobbyPlay(queue, integrity.Request, flags), queue);

        public static bool ReloadHeader(AppState state, LobbyHeaderLoader loader, Action<LobbyHeaderLoadOutcome> loaded) => state == AppState.Lobby && loader.Load(loaded);

        static void BuildLobby(ApiClient api, IntegrityProofs integrity, MatchQueue queue, AppFlow flow)
        {
            var header = new LobbyHeader();
            LobbyHeaderLoader = new LobbyHeaderLoader(api, header);
            LobbyScreen = NewLobbyScreen(queue, integrity, header, ContentBoot.Flags);
            QueueAgain = new QueueAgain(queue, LobbyScreen.Play, flow);
            flow.Changed += OnFlowChanged;
        }

        static void BuildResult(Session session, AppFlow flow)
        {
            Result = new MatchResultScreen(flow, Rewards.Load, () => QueueAgain.Offered, () => QueueAgain.Tap(session));
            session.ViewReceived += Result.Read;
        }

        static void OnFlowChanged(AppState state) => ReloadHeader(state, LobbyHeaderLoader, headerLoaded);

        static void HeaderLoaded(LobbyHeaderLoadOutcome outcome)
        {
            if (outcome != LobbyHeaderLoadOutcome.Loaded) Debug.LogWarning($"Lobby header outcome={outcome}");
        }

        static void Dial()
        {
            phases.Resumed();
            if (!Connection.Rejoin()) startProof.Start();
        }

        static void StartConnection()
        {
            phases.Proved();
            Connection.Start(socket);
        }

        static ISocketTransport OpenSocket() => phases.Dialing(new WebSocketTransport(pins));

        public static void SignedOut()
        {
            Connection.Stop();
            FriendLobbyBoot.SignedOut();
            RoomLinkBoot.SignedOut();
            AppBoot.Flow.SignInNeeded();
        }

        static void OnError(Error error)
        {
            if (error.Code == ErrorCode.Unauthenticated) start.Unauthenticated();
            else startProof.Read(error);
        }

        sealed class Driver : MonoBehaviour
        {
            void Update()
            {
                phases.Tick();
                Connection.Tick();
                Maintenance.Tick();
                FriendLobbyBoot.Tick();
                Rewards.Tick(Time.realtimeSinceStartupAsDouble);
            }
        }
    }
}
