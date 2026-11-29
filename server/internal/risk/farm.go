package risk

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"log/slog"
	"net/netip"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/anticheat"
)

const (
	FarmLinkDevice  = "device"
	FarmLinkNetwork = "network"
)

type FarmLinks struct {
	store      *Store
	rule       func() anticheat.Farm
	weight     int
	networkKey []byte
	clock      Clock
	logger     *slog.Logger
}

func NewFarmLinks(store *Store, rule func() anticheat.Farm, weight int, networkKey []byte, clock Clock, logger *slog.Logger) *FarmLinks {
	return &FarmLinks{store: store, rule: rule, weight: weight, networkKey: networkKey, clock: clock, logger: logger}
}

func (f *FarmLinks) ObserveSignIn(ctx context.Context, account, device, address string) {
	now := f.clock.Now().UTC()
	rule := f.rule()
	err := errors.Join(f.observeDevice(ctx, device, rule.Device, now), f.observeNetwork(ctx, account, address, rule.Network, now))
	if err != nil {
		f.logger.Error("farm link signal not recorded", "account", account, "error", err)
	}
}

func (f *FarmLinks) observeDevice(ctx context.Context, device string, link anticheat.FarmLink, now time.Time) error {
	if !link.Enabled() || device == "" {
		return nil
	}
	return f.flag(ctx, FarmLinkDevice, link, now, `select distinct s.account_id from auth_sessions s join accounts a on a.id = s.account_id
		where s.device_id = $1 and s.last_seen_at >= $2 and not a.is_bot`, device)
}

func (f *FarmLinks) observeNetwork(ctx context.Context, account, address string, link anticheat.FarmLink, now time.Time) error {
	hash, ok := f.networkHash(address)
	if !link.Enabled() || !ok {
		return nil
	}
	if _, err := f.store.pool.Exec(ctx, `insert into sign_in_networks (network_hash, account_id, seen_at) values ($1, $2, $3)
		on conflict (network_hash, account_id) do update set seen_at = greatest(sign_in_networks.seen_at, excluded.seen_at)`, hash, account, now); err != nil {
		return err
	}
	return f.flag(ctx, FarmLinkNetwork, link, now, `select n.account_id from sign_in_networks n join accounts a on a.id = n.account_id
		where n.network_hash = $1 and n.seen_at >= $2 and not a.is_bot`, hash)
}

func (f *FarmLinks) networkHash(address string) ([]byte, bool) {
	addr, err := netip.ParseAddr(address)
	if len(f.networkKey) == 0 || err != nil {
		return nil, false
	}
	mac := hmac.New(sha256.New, f.networkKey)
	mac.Write(addr.Unmap().AsSlice())
	return mac.Sum(nil), true
}

func (f *FarmLinks) flag(ctx context.Context, kind string, link anticheat.FarmLink, now time.Time, linked string, key any) error {
	_, err := f.store.pool.Exec(ctx, `with linked as (`+linked+`), total as (select count(*) as accounts from linked)
		insert into risk_signals (account_id, kind, weight, dedupe_key, evidence, created_at)
		select linked.account_id, $3, $4, $5, jsonb_build_object('link', $6::text, 'accounts', total.accounts, 'window_minutes', $7::bigint), $8
		from linked, total where total.accounts >= $9
		on conflict (account_id, kind, dedupe_key) do nothing`,
		key, now.Add(-link.Window), KindFarm, f.weight, kind+":"+now.Truncate(link.Window).Format(time.RFC3339), kind, int64(link.Window/time.Minute), now, link.Accounts)
	return err
}

func (s *Store) PurgeNetworks(ctx context.Context, before time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, `delete from sign_in_networks where seen_at < $1`, before)
	return tag.RowsAffected(), err
}
