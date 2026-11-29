package token_test

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/db/dbtest"
	"github.com/Alievs-corp/hypedomino/server/internal/token"
)

type activityLog []string

func (l *activityLog) Active(account string) {
	*l = append(*l, account)
}

func TestTheServiceReportsActivityForValidAccessTokensAndRefreshes(t *testing.T) {
	_, pool := dbtest.Fresh(t)
	config := token.DefaultConfig()
	config.Keys = "k1:" + base64.StdEncoding.EncodeToString([]byte(strings.Repeat("a", token.MinKeyBytes)))
	now := start
	service, err := token.NewService(config, token.NewStore(pool), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	var active activityLog
	service.TrackActivity(&active)
	ctx := context.Background()
	acc := account(t, pool)
	pair, err := service.Issue(ctx, acc, "install-1")
	if err != nil || len(active) != 0 {
		t.Fatalf("issue: %v, activity %v", err, active)
	}
	if _, err := service.Verify(pair.AccessToken); err != nil || len(active) != 1 || active[0] != acc {
		t.Fatalf("verify: %v, activity %v", err, active)
	}
	if _, err := service.Verify(pair.AccessToken + "x"); err == nil || len(active) != 1 {
		t.Fatalf("tampered token: %v, activity %v", err, active)
	}
	now = now.Add(20 * time.Minute)
	if _, _, err := service.Authenticate(pair.AccessToken); !errors.Is(err, token.ErrExpired) || len(active) != 1 {
		t.Fatalf("expired token: %v, activity %v", err, active)
	}
	if _, err := service.Refresh(ctx, pair.RefreshToken, "install-1"); err != nil || len(active) != 2 || active[1] != acc {
		t.Fatalf("refresh: %v, activity %v", err, active)
	}
	if _, err := service.Refresh(ctx, "unknown", "install-1"); err == nil || len(active) != 2 {
		t.Fatalf("unknown refresh token: %v, activity %v", err, active)
	}
}
