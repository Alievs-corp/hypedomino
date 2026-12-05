package liveops

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/Alievs-corp/hypedomino/server/internal/gateway"
	pb "github.com/Alievs-corp/hypedomino/server/internal/pb/hypedomino/v1"
)

type Flag struct {
	Name     string
	Variants []string
	Default  FlagValue
}

func (f Flag) Boolean() bool {
	return len(f.Variants) == 0
}

type FlagValue struct {
	Enabled bool
	Variant string
}

type FlagRule struct {
	Value         FlagValue
	Platforms     []pb.Platform
	MinAppVersion string
	MaxAppVersion string
}

const (
	FlagShop         = "shop.enabled"
	FlagRanked       = "ranked.enabled"
	FlagFriendRooms  = "friend_rooms.enabled"
	FlagPromoCodes   = "promo_codes.enabled"
	FlagPass         = "pass.enabled"
	FlagTutorial     = "tutorial.enabled"
	FlagTraining     = "training.enabled"
	PlatformHeader   = "X-HD-Platform"
	AppVersionHeader = "X-HD-App-Version"
)

var on = FlagValue{Enabled: true}

var flags = []Flag{
	{Name: FlagShop, Default: on},
	{Name: FlagRanked, Default: on},
	{Name: FlagFriendRooms, Default: on},
	{Name: FlagPromoCodes, Default: on},
	{Name: FlagPass, Default: on},
	{Name: FlagTutorial, Default: on},
	{Name: FlagTraining, Default: on},
}

func Flags() []Flag {
	return flags
}

var platforms = map[string]pb.Platform{"android": pb.Platform_PLATFORM_ANDROID, "ios": pb.Platform_PLATFORM_IOS}

type Config struct {
	Values
	Flags map[string]FlagRule
}

func (c Config) FeatureFlags(platform pb.Platform, appVersion string) *pb.FeatureFlagSet {
	set := &pb.FeatureFlagSet{Flags: make([]*pb.FeatureFlag, 0, len(flags))}
	for _, flag := range flags {
		value := c.resolve(flag, platform, appVersion)
		set.Flags = append(set.Flags, &pb.FeatureFlag{Key: flag.Name, Enabled: value.Enabled, Variant: value.Variant})
	}
	return set
}

func (c Config) resolve(flag Flag, platform pb.Platform, appVersion string) FlagValue {
	if rule, published := c.Flags[flag.Name]; published && rule.reaches(platform, appVersion) {
		return rule.Value
	}
	return flag.Default
}

func (c Config) Enabled(name string, platform pb.Platform, appVersion string) bool {
	flag, known := lookupFlag(name)
	return known && c.resolve(flag, platform, appVersion).Enabled
}

func (c Config) EnabledFor(r *http.Request, name string) bool {
	platform, known := platforms[r.Header.Get(PlatformHeader)]
	if known {
		return c.Enabled(name, platform, r.Header.Get(AppVersionHeader))
	}
	flag, known := lookupFlag(name)
	if rule, published := c.Flags[name]; published && !rule.Value.Enabled {
		return false
	}
	return known && flag.Default.Enabled
}

func DisabledCode(name string) string {
	return strings.TrimSuffix(name, ".enabled") + ".disabled"
}

func RefuseDisabled(w http.ResponseWriter, name string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusServiceUnavailable)
	json.NewEncoder(w).Encode(struct {
		Error string `json:"error"`
	}{DisabledCode(name)})
}

func Require(name string, current func() Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !current().EnabledFor(r, name) {
			RefuseDisabled(w, name)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (r FlagRule) PlatformNames() []string {
	names := make([]string, 0, len(r.Platforms))
	for _, platform := range r.Platforms {
		for name, known := range platforms {
			if known == platform {
				names = append(names, name)
			}
		}
	}
	return names
}

func (r FlagRule) reaches(platform pb.Platform, appVersion string) bool {
	if len(r.Platforms) > 0 && !slices.Contains(r.Platforms, platform) {
		return false
	}
	if r.MinAppVersion == "" && r.MaxAppVersion == "" {
		return true
	}
	if !validVersion(appVersion) {
		return false
	}
	if r.MinAppVersion != "" && !gateway.VersionAtLeast(appVersion, r.MinAppVersion) {
		return false
	}
	return r.MaxAppVersion == "" || gateway.VersionAtLeast(r.MaxAppVersion, appVersion)
}

type flagEntry struct {
	Value         json.RawMessage `json:"value"`
	Platforms     []string        `json:"platforms"`
	MinAppVersion string          `json:"minAppVersion"`
	MaxAppVersion string          `json:"maxAppVersion"`
}

func lookupFlag(name string) (Flag, bool) {
	for _, flag := range flags {
		if flag.Name == name {
			return flag, true
		}
	}
	return Flag{}, false
}

func parseFlagRule(flag Flag, raw json.RawMessage) (FlagRule, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var entry flagEntry
	if err := decoder.Decode(&entry); err != nil || entry.Value == nil || string(entry.Value) == "null" {
		return FlagRule{}, fmt.Errorf("%w: flag %s is not an object with a value: %s", ErrInvalid, flag.Name, raw)
	}
	value, err := parseFlagValue(flag, entry.Value)
	if err != nil {
		return FlagRule{}, err
	}
	rule := FlagRule{Value: value, MinAppVersion: entry.MinAppVersion, MaxAppVersion: entry.MaxAppVersion}
	for _, name := range entry.Platforms {
		platform, known := platforms[name]
		if !known || slices.Contains(rule.Platforms, platform) {
			return FlagRule{}, fmt.Errorf("%w: flag %s platform %q unknown or repeated", ErrInvalid, flag.Name, name)
		}
		rule.Platforms = append(rule.Platforms, platform)
	}
	for _, version := range []string{rule.MinAppVersion, rule.MaxAppVersion} {
		if version != "" && !validVersion(version) {
			return FlagRule{}, fmt.Errorf("%w: flag %s app version %q is not major.minor.patch", ErrInvalid, flag.Name, version)
		}
	}
	if rule.MinAppVersion != "" && rule.MaxAppVersion != "" && !gateway.VersionAtLeast(rule.MaxAppVersion, rule.MinAppVersion) {
		return FlagRule{}, fmt.Errorf("%w: flag %s maxAppVersion %s below minAppVersion %s", ErrInvalid, flag.Name, rule.MaxAppVersion, rule.MinAppVersion)
	}
	return rule, nil
}

func parseFlagValue(flag Flag, raw json.RawMessage) (FlagValue, error) {
	if flag.Boolean() {
		var enabled bool
		if err := json.Unmarshal(raw, &enabled); err != nil {
			return FlagValue{}, fmt.Errorf("%w: flag %s is boolean, got %s", ErrInvalid, flag.Name, raw)
		}
		return FlagValue{Enabled: enabled}, nil
	}
	var variant string
	if err := json.Unmarshal(raw, &variant); err != nil || !slices.Contains(flag.Variants, variant) {
		return FlagValue{}, fmt.Errorf("%w: flag %s takes one of %v, got %s", ErrInvalid, flag.Name, flag.Variants, raw)
	}
	return FlagValue{Variant: variant}, nil
}

func validVersion(version string) bool {
	return gateway.VersionAtLeast(version, "0.0.0")
}
