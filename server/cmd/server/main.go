package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/Alievs-corp/hypedomino/server/internal/account"
	"github.com/Alievs-corp/hypedomino/server/internal/activity"
	"github.com/Alievs-corp/hypedomino/server/internal/analytics"
	"github.com/Alievs-corp/hypedomino/server/internal/anticheat"
	"github.com/Alievs-corp/hypedomino/server/internal/app"
	"github.com/Alievs-corp/hypedomino/server/internal/attestkey"
	"github.com/Alievs-corp/hypedomino/server/internal/auth"
	"github.com/Alievs-corp/hypedomino/server/internal/botaccount"
	"github.com/Alievs-corp/hypedomino/server/internal/cluster"
	"github.com/Alievs-corp/hypedomino/server/internal/consent"
	"github.com/Alievs-corp/hypedomino/server/internal/cosmetics"
	"github.com/Alievs-corp/hypedomino/server/internal/dailylogin"
	"github.com/Alievs-corp/hypedomino/server/internal/dataexport"
	"github.com/Alievs-corp/hypedomino/server/internal/db"
	"github.com/Alievs-corp/hypedomino/server/internal/economy"
	"github.com/Alievs-corp/hypedomino/server/internal/friends"
	"github.com/Alievs-corp/hypedomino/server/internal/gamestrings"
	"github.com/Alievs-corp/hypedomino/server/internal/gateway"
	"github.com/Alievs-corp/hypedomino/server/internal/idtoken"
	"github.com/Alievs-corp/hypedomino/server/internal/integrity"
	"github.com/Alievs-corp/hypedomino/server/internal/inventory"
	"github.com/Alievs-corp/hypedomino/server/internal/leaderboard"
	"github.com/Alievs-corp/hypedomino/server/internal/livecontrol"
	"github.com/Alievs-corp/hypedomino/server/internal/liveops"
	"github.com/Alievs-corp/hypedomino/server/internal/matchqueue"
	"github.com/Alievs-corp/hypedomino/server/internal/matchresult"
	"github.com/Alievs-corp/hypedomino/server/internal/matchreward"
	"github.com/Alievs-corp/hypedomino/server/internal/matchstart"
	"github.com/Alievs-corp/hypedomino/server/internal/matchstore"
	"github.com/Alievs-corp/hypedomino/server/internal/medal"
	"github.com/Alievs-corp/hypedomino/server/internal/mission"
	"github.com/Alievs-corp/hypedomino/server/internal/objectstore"
	"github.com/Alievs-corp/hypedomino/server/internal/panics"
	"github.com/Alievs-corp/hypedomino/server/internal/pass"
	pb "github.com/Alievs-corp/hypedomino/server/internal/pb/hypedomino/v1"
	"github.com/Alievs-corp/hypedomino/server/internal/penalties"
	"github.com/Alievs-corp/hypedomino/server/internal/privacy"
	"github.com/Alievs-corp/hypedomino/server/internal/profile"
	"github.com/Alievs-corp/hypedomino/server/internal/promo"
	"github.com/Alievs-corp/hypedomino/server/internal/purchase"
	"github.com/Alievs-corp/hypedomino/server/internal/push"
	"github.com/Alievs-corp/hypedomino/server/internal/quickmessage"
	"github.com/Alievs-corp/hypedomino/server/internal/rarity"
	"github.com/Alievs-corp/hypedomino/server/internal/ratelimit"
	"github.com/Alievs-corp/hypedomino/server/internal/rating"
	"github.com/Alievs-corp/hypedomino/server/internal/report"
	"github.com/Alievs-corp/hypedomino/server/internal/reward"
	"github.com/Alievs-corp/hypedomino/server/internal/risk"
	"github.com/Alievs-corp/hypedomino/server/internal/rules"
	"github.com/Alievs-corp/hypedomino/server/internal/rulesconfig"
	"github.com/Alievs-corp/hypedomino/server/internal/secrand"
	"github.com/Alievs-corp/hypedomino/server/internal/session"
	"github.com/Alievs-corp/hypedomino/server/internal/shop"
	"github.com/Alievs-corp/hypedomino/server/internal/snapshot"
	"github.com/Alievs-corp/hypedomino/server/internal/token"
	"github.com/Alievs-corp/hypedomino/server/internal/wallet"
)

type systemClock struct{}

func (systemClock) Now() time.Time                         { return time.Now() }
func (systemClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

func main() {
	config, err := app.ConfigFromEnv(os.LookupEnv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	logger := app.NewLogger(os.Stdout, config.LogLevel)
	slog.SetDefault(logger)
	flushPanics, err := panics.Ship(config.SentryDSN, config.SentryEnv, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, "HD_SENTRY_DSN:", err)
		os.Exit(2)
	}
	defer flushPanics()
	sessions := session.New(config.Session, systemClock{}, secrand.Source{})
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	a, release, err := build(ctx, config, logger, sessions)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	defer release()
	if err := a.Run(ctx); err != nil {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func build(ctx context.Context, config app.Config, logger *slog.Logger, sessions *session.Manager) (*app.App, func(), error) {
	var client *redis.Client
	if config.Redis != "" {
		options, err := redis.ParseURL(config.Redis)
		if err != nil {
			return nil, nil, fmt.Errorf("HD_REDIS_URL: %w", err)
		}
		client = redis.NewClient(options)
	}
	a, members, err := node(config, logger, sessions, client)
	if err != nil {
		return nil, nil, err
	}
	limiter := ratelimit.New(config.RateLimit, buckets(client, config.Cluster.KeyPrefix), logger, time.Now)
	a.Limit(limiter)
	if config.Database == "" {
		return a, func() {}, nil
	}
	pool, err := db.Open(ctx, config.Database)
	if err != nil {
		return nil, nil, fmt.Errorf("HD_DATABASE_URL: %w", err)
	}
	a.Expose(db.Gauges(pool))
	var nonces idtoken.NonceStore
	if client != nil {
		nonces = auth.NewRedisNonces(client, config.Cluster.KeyPrefix)
	}
	verifier := idtoken.New(idtoken.Options{Config: config.IDToken, Nonces: nonces})
	tokens, err := token.NewService(config.Token, token.NewStore(pool), time.Now)
	if err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("HD_TOKEN_KEYS: %w", err)
	}
	activeAccounts := activity.NewTracker(activity.NewStore(pool), time.Now)
	tokens.TrackActivity(activeAccounts)
	go panics.Supervise(ctx, "account activity", config.OutboxPoll, func(ctx context.Context, every time.Duration) {
		activeAccounts.Run(ctx, every, func(err error) { logger.Error("account activity flush failed", "error", err) })
	})
	sessions.Authenticate(tokens)
	signals := risk.NewStore(pool)
	sessions.ObserveClocks(risk.NewClockSkew(signals, config.Risk, systemClock{}, logger))
	sessions.ObserveReplays(risk.NewReplays(signals, config.Risk, systemClock{}, logger))
	antiCheat := snapshot.New(pool, anticheat.Domain, anticheat.Parse, logger)
	watchConfig(ctx, a.AwaitBeforeReady, "anti-cheat", config.ConfigPoll, antiCheat)
	illegalIntents := risk.NewIllegalIntents(signals, func() anticheat.IllegalIntents {
		current, _, _ := antiCheat.Current()
		return current.IllegalIntents()
	}, systemClock{}, logger)
	go panics.Supervise(ctx, "illegal intents", config.ConfigPoll, illegalIntents.Run)
	a.Expose(illegalIntents)
	sessions.ObserveIllegalIntents(illegalIntents)
	sessions.ObserveDevices(integrity.NewDeviceReports(config.IntegrityPolicy, risk.NewIntegrity(signals, systemClock{}, logger)))
	macFailures := risk.NewMacFailures(signals, config.Risk, systemClock{}, logger)
	critical := func(next http.Handler) http.Handler { return token.RequireMac(tokens, macFailures, next) }
	limiter.Authenticate(tokens)
	accounts := account.New(pool)
	signIn := auth.New(verifier, accounts, tokens, sessions, logger)
	signIn.SetCountryHeader(config.CountryHeader)
	signIn.EnableFarmLinks(risk.NewFarmLinks(signals, func() anticheat.Farm {
		current, _, _ := antiCheat.Current()
		return current.Farm()
	}, config.Risk.CollusionWeight, config.NetworkHashKey, systemClock{}, logger), config.RateLimit.IPHeader)
	if len(config.BotTokenSecret) > 0 {
		signIn.EnableBotSignIn(config.BotTokenSecret, accounts, time.Now)
		logger.Warn("bot sign-in enabled", "environment", config.Environment)
	}
	casualOnly := func(next http.Handler) http.Handler {
		return botaccount.CasualOnly(tokens, botaccount.Check(pool), logger, next)
	}
	a.Handle("POST /auth/", signIn)
	a.Expose(signIn.SignIns())
	profileStore := profile.NewStore(pool, config.Profile)
	moderation := snapshot.New(pool, profile.ModerationDomain, profile.ParseModeration, logger)
	watchConfig(ctx, a.AwaitBeforeReady, "moderation", config.ConfigPoll, moderation)
	profileStore.Moderate(func() profile.Moderation {
		current, _, _ := moderation.Current()
		return current
	})
	profiles := profile.NewHandler(tokens, profileStore, logger, time.Now)
	profiles.SetCountries(accounts, config.CountryCooldown)
	profiles.SetLanguages(accounts)
	a.Handle("/profile/", profiles)
	catalog, err := loadCatalog(config.Cosmetics)
	if err != nil {
		pool.Close()
		return nil, nil, err
	}
	inventoryStore := inventory.NewStore(pool, catalog, config.Inventory)
	manifests := snapshot.New(pool, cosmetics.Domain, cosmetics.Parse, logger)
	watchConfig(ctx, a.AwaitBeforeReady, "cosmetics", config.ConfigPoll, manifests)
	inventoryStore.Follow(manifests.Current)
	a.AnnounceCosmetics(func() *pb.CosmeticsManifest {
		published, _, ok := manifests.Current()
		if !ok {
			return nil
		}
		return &pb.CosmeticsManifest{Version: uint32(published.Version), Hash: published.Hash}
	})
	rarityTable := snapshot.New(pool, rarity.Domain, rarity.Parse, logger)
	watchConfig(ctx, a.AwaitBeforeReady, "rarity", config.ConfigPoll, rarityTable)
	a.AnnounceRarity(func() *pb.RarityTableConfig {
		published, _, ok := rarityTable.Current()
		if !ok {
			return nil
		}
		return published.Hello()
	})
	liveopsConfig := snapshot.New(pool, liveops.Domain, liveops.ParseConfig, logger)
	watchConfig(ctx, a.AwaitBeforeReady, "liveops", config.ConfigPoll, liveopsConfig)
	a.AnnounceAnalytics(func() *pb.AnalyticsConfig {
		current, _, _ := liveopsConfig.Current()
		return current.AnalyticsConfig()
	})
	a.AnnounceFlags(func(platform pb.Platform, appVersion string) *pb.FeatureFlagSet {
		current, _, _ := liveopsConfig.Current()
		return current.FeatureFlags(platform, appVersion)
	})
	flags := func() liveops.Config {
		current, _, _ := liveopsConfig.Current()
		return current
	}
	sessions.FollowFlags(func(name string, platform pb.Platform, appVersion string) bool {
		return flags().Enabled(name, platform, appVersion)
	})
	appealGrants := enableAppeals(a, pool, tokens, liveopsConfig, signIn, profiles, logger)
	sessions.GrantAppeals(appealGrants)
	unowned := risk.NewUnownedEquips(signals, config.Risk, systemClock{}, logger)
	inventoryHandler := inventory.NewHandler(tokens, inventoryStore, logger, time.Now)
	inventoryHandler.FlagUnowned(unowned)
	items := critical(inventoryHandler)
	a.Handle("/inventory", items)
	a.Handle("/inventory/", items)
	friendStore := friends.NewStore(pool, config.Friends)
	if client != nil {
		presence := friends.NewPresence(client, config.Cluster.KeyPrefix, 3*config.Gateway.PingInterval)
		go panics.Supervise(ctx, "friend presence", config.Gateway.PingInterval, func(ctx context.Context, interval time.Duration) {
			presence.Run(ctx, interval, sessions.Presence, logger)
		})
		friendStore.ShowPresence(presence)
	}
	friendsHandler := friends.NewHandler(tokens, friendStore, logger, time.Now)
	a.Handle("/friends", friendsHandler)
	a.Handle("/friends/", friendsHandler)
	a.Handle("/push/", push.NewHandler(tokens, push.NewStore(pool), logger, time.Now))
	consents := consent.NewStore(pool)
	consentHandler := consent.NewHandler(tokens, consents, logger, time.Now)
	a.Handle("/consents", consentHandler)
	a.Handle(consent.FirstLaunchPath, consentHandler)
	enablePrivacy(ctx, a, pool, consents, signIn, config, logger)
	analytics.FollowSessions(sessions.ClientBuild)
	analyticsStore := analytics.NewStore(pool)
	a.Handle("POST /analytics/events", analytics.NewHandler(tokens, analyticsStore, consents, logger, time.Now))
	matchEnds := matchstore.NewRelay(matchstore.New(pool), analyticsStore, matchstore.TopicAnalytics, 0, time.Now)
	go panics.Supervise(ctx, "outbox analytics", config.OutboxPoll, func(ctx context.Context, every time.Duration) {
		matchEnds.Run(ctx, every, func(err error) { logger.Error("analytics relay failed", "error", err) })
	})
	a.Handle("/reports", report.NewHandler(tokens, report.NewStore(pool, config.Reports), logger, time.Now))
	walletStore := wallet.NewStore(pool)
	a.Handle("/wallet", casualOnly(wallet.NewHandler(tokens, walletStore, logger)))
	passConfigs := pass.NewWatcher(pool, logger)
	watchConfig(ctx, a.AwaitBeforeReady, "pass", config.ConfigPoll, passConfigs)
	passes := pass.NewStore(pool, passConfigs)
	profiles.SetStanding(passes.Standing)
	medalCatalog := medal.NewWatcher(pool, logger)
	watchConfig(ctx, a.AwaitBeforeReady, "medals", config.ConfigPoll, medalCatalog)
	medals := medal.NewStore(pool, medalCatalog)
	profiles.SetMedals(func(ctx context.Context, account string) (any, error) { return medals.Public(ctx, account) })
	engine := reward.NewEngine(pool, walletStore, inventoryStore, medals, passes, config.Reward)
	passes.SetRewards(engine)
	passes.SetWallet(walletStore)
	missionCatalog := mission.NewWatcher(pool, logger)
	watchConfig(ctx, a.AwaitBeforeReady, "missions", config.ConfigPoll, missionCatalog)
	missions := mission.NewStore(pool, missionCatalog, engine)
	medals.SetMissionTypes(func(id string) string {
		catalog, _, ok := missionCatalog.Current()
		if !ok {
			return ""
		}
		found, _ := catalog.Mission(id)
		return found.Type
	})
	calendar := dailylogin.NewWatcher(pool, logger)
	watchConfig(ctx, a.AwaitBeforeReady, "daily login", config.ConfigPoll, calendar)
	matchRewardConfigs := matchreward.NewWatcher(pool, logger)
	watchConfig(ctx, a.AwaitBeforeReady, "match rewards", config.ConfigPoll, matchRewardConfigs)
	matchRewards := matchstore.NewRelay(matchstore.New(pool), matchreward.NewStore(pool, matchRewardConfigs, walletStore), matchstore.TopicEconomy, 0, time.Now)
	go panics.Supervise(ctx, "outbox economy", config.OutboxPoll, func(ctx context.Context, every time.Duration) {
		matchRewards.Run(ctx, every, func(err error) { logger.Error("match reward relay failed", "error", err) })
	})
	passXp := matchstore.NewRelay(matchstore.New(pool), passes, matchstore.TopicXp, 0, time.Now)
	go panics.Supervise(ctx, "outbox xp", config.OutboxPoll, func(ctx context.Context, every time.Duration) {
		passXp.Run(ctx, every, func(err error) { logger.Error("pass xp relay failed", "error", err) })
	})
	missionProgress := matchstore.NewRelay(matchstore.New(pool), missions, matchstore.TopicMissions, 0, time.Now)
	go panics.Supervise(ctx, "outbox missions", config.OutboxPoll, func(ctx context.Context, every time.Duration) {
		missionProgress.Run(ctx, every, func(err error) { logger.Error("mission progress relay failed", "error", err) })
	})
	logins := casualOnly(critical(dailylogin.NewHandler(tokens, dailylogin.NewStore(pool, calendar, engine), logger, time.Now)))
	a.Handle("/daily-login", logins)
	a.Handle("/daily-login/", logins)
	offers := snapshot.New(pool, shop.Domain, shop.Parser(config.Shop), logger)
	if config.ShopCatalog != "" {
		if err := offers.SeedFile(config.ShopCatalog); err != nil {
			pool.Close()
			return nil, nil, fmt.Errorf("HD_SHOP_CATALOG: %w", err)
		}
	}
	watchConfig(ctx, a.AwaitBeforeReady, "shop", config.ConfigPoll, offers)
	controls := snapshot.New(pool, livecontrol.Domain, livecontrol.Parse, logger)
	controls.Seed(livecontrol.Controls{MinimumAppVersion: config.Gateway.MinimumAppVersion}, 0)
	if _, err := controls.Load(ctx); err != nil && !errors.Is(err, snapshot.ErrNone) {
		pool.Close()
		return nil, nil, fmt.Errorf("live controls: %w", err)
	}
	controls.OnApplied(a.EnforceAdmission)
	watchConfig(ctx, a.AwaitBeforeReady, "live controls", config.ConfigPoll, controls)
	a.Admit(func() gateway.Admission {
		current, _, _ := controls.Current()
		return current.Admission()
	})
	activeStrings := snapshot.New(pool, gamestrings.Domain, gamestrings.NewStore(pool).ActiveParser(ctx), logger)
	watchConfig(ctx, a.AwaitBeforeReady, "game strings", config.ConfigPoll, activeStrings)
	a.Localize(func() gateway.Strings {
		active, _, _ := activeStrings.Current()
		bundles, chains := active.Hello()
		return gateway.Strings{Bundles: bundles, Chains: chains}
	})
	quickMessages := snapshot.New(pool, quickmessage.Domain, quickmessage.Parse, logger)
	watchConfig(ctx, a.AwaitBeforeReady, "quick messages", config.ConfigPoll, quickMessages)
	a.Rooms().AllowQuickMessages(func(key string) bool {
		catalog, _, _ := quickMessages.Current()
		return catalog.Contains(key)
	})
	tuning := snapshot.New(pool, rulesconfig.Domain, rulesconfig.Parse, logger)
	watchConfig(ctx, a.AwaitBeforeReady, "rules", config.ConfigPoll, tuning)
	a.Rooms().Tune(func(base rules.Config) rules.Config {
		current, _, _ := tuning.Current()
		return current.Apply(base)
	})
	ratingConfigs := rating.NewWatcher(pool, logger)
	watchConfig(ctx, a.AwaitBeforeReady, "rating", config.ConfigPoll, ratingConfigs)
	ratings := rating.NewStore(pool, ratingConfigs)
	profiles.SetRanked(func(ctx context.Context, account string) (any, error) { return ratings.Public(ctx, account) })
	penaltyRecords := penaltyStore(ctx, config, pool, logger, a.AwaitBeforeReady)
	ratings.UseOffensePenalties(func() (int, int) {
		current, _ := penaltyRecords.Config()
		return current.OffenseRatingPenalty, current.PartnerLossReductionPercent
	})
	wave := risk.NewWave(pool, config.Risk, logger)
	wave.OnShadowban(ratings.HideFromBoards)
	go panics.Supervise(ctx, "ban wave", config.SeasonPoll, func(ctx context.Context, every time.Duration) { wave.Run(ctx, every, time.Now) })
	monitor := economy.NewMonitor(pool, config.Economy, logger)
	go panics.Supervise(ctx, "economy monitor", config.SeasonPoll, func(ctx context.Context, every time.Duration) { monitor.Run(ctx, every, time.Now) })
	ratings.SetRewards(engine)
	ratings.SetCollusionWeight(config.Risk.CollusionWeight)
	go panics.Supervise(ctx, "apex recalc", config.SeasonPoll, func(ctx context.Context, _ time.Duration) { ratings.RunApexRecalc(ctx, logger, time.Now) })
	go panics.Supervise(ctx, "rating season end", config.SeasonPoll, func(ctx context.Context, every time.Duration) {
		ratings.RunSeasonEnd(ctx, logger, every, time.Now)
	})
	matches := matchstore.New(pool)
	inMatch := func(ctx context.Context, account string) (bool, error) {
		if sessions.InMatch(account) {
			return true, nil
		}
		return matches.Running(ctx, account, time.Now().Add(-config.StaleMatchAfter))
	}
	signIn.EnableDeletion(auth.Deletion{Accounts: accounts, Grace: config.DeletionGrace, InMatch: inMatch, Hide: ratings.HideFromBoards, Now: time.Now})
	if config.ExportStore.BaseURL != "" {
		exportFiles, err := objectstore.New(config.ExportStore)
		if err != nil {
			pool.Close()
			return nil, nil, fmt.Errorf("HD_EXPORT_STORE_*: %w", err)
		}
		exports := dataexport.NewStore(pool)
		a.Handle("POST /account/export", dataexport.NewHandler(tokens, exports, accounts, exportFiles, config.Export, logger, time.Now))
		go panics.Supervise(ctx, "data export purge", config.SeasonPoll, func(ctx context.Context, every time.Duration) {
			exports.RunPurge(ctx, exportFiles, logger, every, time.Now)
		})
	}
	ratingResults := matchstore.NewRelay(matchstore.New(pool), ratings, matchstore.TopicRating, 0, time.Now)
	go panics.Supervise(ctx, "outbox rating", config.OutboxPoll, func(ctx context.Context, every time.Duration) {
		ratingResults.Run(ctx, every, func(err error) { logger.Error("rating relay failed", "error", err) })
	})
	a.Handle("/penalties", critical(penalties.NewHandler(tokens, penaltyRecords, logger, time.Now)))
	if members != nil {
		queueMetrics := matchqueue.NewMetrics()
		a.Expose(queueMetrics)
		startMatchmaking(ctx, config, logger, matchmakingDeps{metrics: queueMetrics, await: a.AwaitBeforeReady, pool: pool, client: client, members: members, sessions: sessions, rooms: a.Rooms(), ratings: ratings, profiles: profileStore, inventory: inventoryStore, penalties: penaltyRecords, friends: friendStore, emoji: config.Emoji, appeal: appealGrants, tables: matchstart.CatalogTable(inventoryStore.Catalog, rarity.Following(rarityTable.Current, config.Rarities)), rankedOpen: func() bool {
			current, _, _ := controls.Current()
			return !current.RankedDisabled
		}})
	}
	var reader leaderboard.Reader
	if client != nil {
		boards := leaderboard.New(client, ratings, ratings, leaderboard.DefaultConfig())
		ratings.SetBoards(boards, logger)
		reader = boards
	}
	a.Handle("GET /leaderboard/", leaderboard.NewHandler(tokens, reader, ratings, friendStore, profileStore, logger, time.Now))
	a.Handle("/ranked/", rating.NewHandler(tokens, ratings, logger, time.Now))
	a.Handle(matchresult.Route, matchresult.NewHandler(tokens, matchresult.NewStore(pool, config.OutboxPoll), logger))
	go panics.Supervise(ctx, "pass season end", config.SeasonPoll, func(ctx context.Context, every time.Duration) {
		passes.RunSeasonEnd(ctx, logger, every, time.Now)
	})
	passHandler := casualOnly(critical(pass.NewHandler(tokens, passes, logger, time.Now)))
	a.Handle("/pass", passHandler)
	a.Handle("/pass/", passHandler)
	a.Handle("POST /pass/levels", liveops.Require(liveops.FlagPass, flags, passHandler))
	medalRequests := medal.NewHandler(tokens, medals, logger, time.Now)
	medalRequests.FlagUnowned(unowned)
	medalHandler := critical(medalRequests)
	a.Handle("/medals", medalHandler)
	a.Handle("/medals/", medalHandler)
	missionHandler := casualOnly(critical(mission.NewHandler(tokens, missions, logger, time.Now)))
	a.Handle("/missions", missionHandler)
	a.Handle("/missions/", missionHandler)
	shopStore := shop.NewStore(pool, walletStore, inventoryStore, engine, offers, config.Shop)
	shopHandler := shop.NewHandler(tokens, shopStore, logger, time.Now)
	shopHandler.CloseCheckoutWhen(func() bool {
		current, _, _ := controls.Current()
		return current.PurchasesDisabled
	})
	shopHandler.RefuseDisabled(func(r *http.Request, offer string) (string, bool) {
		current := flags()
		switch {
		case !current.EnabledFor(r, liveops.FlagShop):
			return liveops.DisabledCode(liveops.FlagShop), true
		case passOffer(offers, offer) && !current.EnabledFor(r, liveops.FlagPass):
			return liveops.DisabledCode(liveops.FlagPass), true
		}
		return "", false
	})
	store := casualOnly(critical(shopHandler))
	a.Handle("/shop", store)
	a.Handle("/shop/", store)
	validators, google, apple, err := stores(config)
	if err != nil {
		pool.Close()
		return nil, nil, err
	}
	receiptMetrics := purchase.NewReceiptMetrics(time.Now)
	for platform, validator := range validators {
		validators[platform] = receiptMetrics.Measure(platform, validator)
	}
	a.Expose(receiptMetrics.Results())
	a.Expose(receiptMetrics.Durations())
	purchases := purchase.NewStore(pool, walletStore, engine, offers, validators, config.Purchase, logger)
	shopStore.Guard(purchases)
	shopStore.WithPass(passes)
	purchases.WithPass(passes)
	purchases.Flag(signals, config.Risk)
	var integrityStore integrity.NonceStore = integrity.NewMemoryNonceStore(systemClock{})
	if client != nil {
		integrityStore = integrity.NewRedisNonceStore(client, config.Cluster.KeyPrefix, systemClock{})
	}
	integrityNonces, err := integrity.NewNonces(config.Integrity, integrityStore, systemClock{}, rand.Reader)
	if err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("HD_INTEGRITY_NONCE_TTL: %w", err)
	}
	attestation := integrity.NewHandler(tokens, integrityNonces, logger)
	gate, err := integrityGate(config, attestation, integrityNonces, pool, risk.NewIntegrity(signals, systemClock{}, logger), logger)
	if err != nil {
		pool.Close()
		return nil, nil, err
	}
	a.Handle("POST /integrity/", attestation)
	if gate.Enabled() {
		sessions.CheckIntegrity(gate)
	}
	receipts := purchase.NewHandler(tokens, purchases, google, apple, config.PushSecret, logger, time.Now)
	a.Handle("POST /shop/complete", casualOnly(critical(guarded(gate, tokens, integrity.PurposePurchase, receipts))))
	a.Handle("GET /purchases", casualOnly(receipts))
	a.Handle("POST /store/", receipts)
	promos, err := promos(pool, engine, catalog, passes, config)
	if err != nil {
		pool.Close()
		return nil, nil, err
	}
	promoHandler := promo.NewHandler(tokens, promos, logger, time.Now)
	promoHandler.PassOpenWhen(func(r *http.Request) bool { return flags().EnabledFor(r, liveops.FlagPass) })
	a.Handle("POST /promo/redeem", liveops.Require(liveops.FlagPromoCodes, flags, casualOnly(critical(promoHandler))))
	return a, pool.Close, nil
}

func enablePrivacy(ctx context.Context, a *app.App, pool *pgxpool.Pool, consents *consent.Store, signIn *auth.Handler, config app.Config, logger *slog.Logger) {
	privacyConfig := snapshot.New(pool, privacy.Domain, privacy.Parse, logger)
	watchConfig(ctx, a.AwaitBeforeReady, "privacy", config.ConfigPoll, privacyConfig)
	signIn.EnableAgeGate(auth.AgeGate{Config: func() privacy.Config {
		current, _, _ := privacyConfig.Current()
		return current
	}, Records: consents, Now: time.Now})
	a.AnnouncePrivacy(func() *pb.PrivacyVersions {
		current, _, _ := privacyConfig.Current()
		return current.Versions()
	})
	purge := consent.NewPurge(consents, func() (int, bool) {
		current, _, _ := privacyConfig.Current()
		return current.RetentionYears(), privacyConfig.Synced()
	}, logger)
	a.Expose(purge.Runs())
	a.Expose(purge.Purged())
	go panics.Supervise(ctx, "consent record purge", config.SeasonPoll, func(ctx context.Context, every time.Duration) {
		purge.Run(ctx, every, time.Now)
	})
}

func integrityGate(config app.Config, handler *integrity.Handler, nonces *integrity.Nonces, pool *pgxpool.Pool, signals integrity.SignalSink, logger *slog.Logger) (*integrity.Gate, error) {
	gate := integrity.NewGate(config.IntegrityPolicy, signals, logger)
	if len(config.PlayIntegrity.CertificateDigests) > 0 {
		decoder, err := integrity.NewPlayDecoder(integrity.PlayDecoderConfig{PackageName: config.Play.PackageName, ServiceAccountFile: config.Play.ServiceAccountFile})
		if err != nil {
			return nil, fmt.Errorf("HD_PLAY_SERVICE_ACCOUNT: %w", err)
		}
		play, err := integrity.NewPlayIntegrity(config.PlayIntegrity, decoder, nonces, systemClock{})
		if err != nil {
			return nil, fmt.Errorf("HD_PLAY_CERT_DIGESTS: %w", err)
		}
		gate.WithPlay(play)
	}
	if config.AppAttest.TeamID == "" {
		return gate, nil
	}
	root, err := os.ReadFile(config.AppAttestRoot)
	if err != nil {
		return nil, fmt.Errorf("HD_APP_ATTEST_ROOT_CA: %w", err)
	}
	attestConfig := config.AppAttest
	attestConfig.RootCertificatePEM = root
	verifier, err := integrity.NewAppAttest(attestConfig, nonces, systemClock{})
	if err != nil {
		return nil, fmt.Errorf("HD_APP_ATTEST_*: %w", err)
	}
	keys := attestkey.NewStore(pool)
	handler.EnableAppAttest(verifier, keys, systemClock{})
	gate.WithAppAttest(verifier, keys)
	return gate, nil
}

func passOffer(offers *snapshot.Watcher[*shop.Catalog], id string) bool {
	catalog, _, ok := offers.Current()
	if !ok {
		return false
	}
	offer, found := catalog.Offer(id)
	return found && offer.ForPass()
}

func guarded(gate *integrity.Gate, verifier token.Verifier, purpose integrity.Purpose, next http.Handler) http.Handler {
	if !gate.Enabled() {
		return next
	}
	return gate.Require(verifier, purpose, next)
}

func stores(config app.Config) (map[purchase.Platform]purchase.Validator, purchase.Notifier, purchase.Notifier, error) {
	validators := map[purchase.Platform]purchase.Validator{}
	var google, apple purchase.Notifier
	if config.Play.PackageName != "" {
		play, err := purchase.NewGoogle(config.Play)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("HD_PLAY_SERVICE_ACCOUNT: %w", err)
		}
		validators[purchase.PlatformGoogle], google = play, play
	}
	if config.Apple.BundleID != "" {
		ios, err := purchase.NewApple(config.Apple)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("HD_APPLE_BUNDLE_ID: %w", err)
		}
		validators[purchase.PlatformApple], apple = ios, ios
	}
	return validators, google, apple, nil
}

func promos(pool *pgxpool.Pool, engine *reward.Engine, catalog *cosmetics.Catalog, passes promo.Pass, config app.Config) (promo.Promos, error) {
	if config.PromoKey == "" {
		return nil, nil
	}
	hasher, err := promo.NewHasher(config.PromoKey)
	if err != nil {
		return nil, fmt.Errorf("HD_PROMO_KEY: %w", err)
	}
	store := promo.NewStore(pool, engine, catalog, hasher, config.Promo)
	store.WithPass(passes)
	return store, nil
}

func loadCatalog(path string) (*cosmetics.Catalog, error) {
	if path == "" {
		return cosmetics.Builtin(), nil
	}
	return cosmetics.Load(path)
}

func buckets(client *redis.Client, prefix string) ratelimit.Buckets {
	if client == nil {
		return ratelimit.NewMemory()
	}
	return ratelimit.NewRedis(client, prefix)
}

func node(config app.Config, logger *slog.Logger, sessions *session.Manager, client *redis.Client) (*app.App, *cluster.Cluster, error) {
	if client == nil {
		return app.New(config, logger, sessions), nil, nil
	}
	members, err := cluster.New(config.Cluster, client, logger)
	if err != nil {
		return nil, nil, err
	}
	sessions.Route(members)
	var handler gateway.Handler = cluster.NewRelay(members, sessions, config.Relay)
	a := app.New(config, logger, handler)
	a.Join(members)
	return a, members, nil
}
