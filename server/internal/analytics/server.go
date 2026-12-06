package analytics

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

	pb "github.com/Alievs-corp/hypedomino/server/internal/pb/hypedomino/v1"
)

const (
	MissionComplete  = "mission_complete"
	PassLevel        = "pass_level"
	RewardGrant      = "reward_grant"
	PurchaseComplete = "purchase_complete"
)

const consentedAnalyticsID = `select i.analytics_id from analytics_ids i
	where i.account_id = $2
		and (select c.granted from consent_records c where c.account_id = $2 and c.purpose = 'analytics' order by c.recorded_at desc, c.id desc limit 1)
		and i.first_seen_at > coalesce((select max(c.recorded_at) from consent_records c where c.account_id = $2 and c.purpose = 'analytics' and not c.granted), '-infinity')
	order by i.first_seen_at desc, i.analytics_id
	limit 1`

type SessionBuild func(account string) (pb.Platform, string)

var sessionBuilds atomic.Pointer[SessionBuild]

func FollowSessions(build SessionBuild) {
	sessionBuilds.Store(&build)
}

var platformNames = map[pb.Platform]string{pb.Platform_PLATFORM_ANDROID: "android", pb.Platform_PLATFORM_IOS: "ios"}

func sessionBuildOf(account string) (platform, appVersion string) {
	build := sessionBuilds.Load()
	if build == nil || *build == nil {
		return "", ""
	}
	announced, version := (*build)(account)
	return platformNames[announced], wellFormedAppVersion(version)
}

func RecordServerIn(ctx context.Context, tx pgx.Tx, name, account, label string, value int64, at time.Time) error {
	platform, appVersion := sessionBuildOf(account)
	_, err := tx.Exec(ctx, `insert into analytics_events (analytics_id, name, label, value, received_at, platform, app_version)
		select (`+consentedAnalyticsID+`), $1, $3, $4, $5, $6, $7`, name, account, label, value, at, platform, appVersion)
	return err
}
