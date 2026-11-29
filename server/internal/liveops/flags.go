package liveops

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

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

var flags = []Flag{}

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
		value := flag.Default
		if rule, published := c.Flags[flag.Name]; published && rule.reaches(platform, appVersion) {
			value = rule.Value
		}
		set.Flags = append(set.Flags, &pb.FeatureFlag{Key: flag.Name, Enabled: value.Enabled, Variant: value.Variant})
	}
	return set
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
