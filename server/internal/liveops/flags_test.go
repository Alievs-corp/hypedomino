package liveops

import (
	"errors"
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"

	pb "github.com/Alievs-corp/hypedomino/server/internal/pb/hypedomino/v1"
)

func withFlags(t *testing.T, catalog []Flag) {
	t.Helper()
	shipped := flags
	flags = catalog
	t.Cleanup(func() { flags = shipped })
}

func testFlags() []Flag {
	return []Flag{
		{Name: "NewShop", Default: FlagValue{Enabled: false}},
		{Name: "ResultScreen", Variants: []string{"classic", "compact"}, Default: FlagValue{Variant: "classic"}},
	}
}

func TestTheShippedFlagCatalogIsEmptyAndConsistent(t *testing.T) {
	if len(Flags()) != 0 {
		t.Fatalf("flags %v, the mechanism ships with no flag keys (owner decision 2026-11-29)", Flags())
	}
	for _, catalog := range [][]Flag{Flags(), testFlags()} {
		for index, flag := range catalog {
			if _, clash := lookup(flag.Name); clash || slices.ContainsFunc(catalog[:index], func(earlier Flag) bool { return earlier.Name == flag.Name }) {
				t.Errorf("flag %s repeats a key", flag.Name)
			}
			if flag.Boolean() && flag.Default.Variant != "" || !flag.Boolean() && (flag.Default.Enabled || !slices.Contains(flag.Variants, flag.Default.Variant)) {
				t.Errorf("flag %s default %+v does not fit its kind", flag.Name, flag.Default)
			}
		}
	}
}

func TestFlagEntriesAreCheckedAgainstTheCatalog(t *testing.T) {
	withFlags(t, testFlags())
	config, err := ParseConfig([]byte(`{"AnalyticsFlushSeconds": 30, "NewShop": {"value": true, "platforms": ["ios", "android"], "minAppVersion": "1.2.0", "maxAppVersion": "1.4.0"}, "ResultScreen": {"value": "compact"}}`))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]FlagRule{
		"NewShop":      {Value: FlagValue{Enabled: true}, Platforms: []pb.Platform{pb.Platform_PLATFORM_IOS, pb.Platform_PLATFORM_ANDROID}, MinAppVersion: "1.2.0", MaxAppVersion: "1.4.0"},
		"ResultScreen": {Value: FlagValue{Variant: "compact"}},
	}
	if config.Values[AnalyticsFlushSeconds] != 30 || len(config.Flags) != len(want) {
		t.Fatalf("config %+v", config)
	}
	for name, rule := range want {
		got := config.Flags[name]
		if got.Value != rule.Value || !slices.Equal(got.Platforms, rule.Platforms) || got.MinAppVersion != rule.MinAppVersion || got.MaxAppVersion != rule.MaxAppVersion {
			t.Errorf("%s: %+v, want %+v", name, got, rule)
		}
	}
	if values, err := Parse([]byte(`{"NewShop": {"value": false}, "ReviewSlaHours": 12}`)); err != nil || len(values) != 1 || values[ReviewSlaHours] != 12 {
		t.Errorf("Parse keeps the integer keys only: %v %v", values, err)
	}
	for name, raw := range map[string]string{
		"boolean as a bare value":     `{"NewShop": true}`,
		"no value":                    `{"NewShop": {"platforms": ["ios"]}}`,
		"null value":                  `{"NewShop": {"value": null}}`,
		"variant for a boolean":       `{"NewShop": {"value": "on"}}`,
		"boolean for an enum":         `{"ResultScreen": {"value": true}}`,
		"unknown variant":             `{"ResultScreen": {"value": "wide"}}`,
		"unknown platform":            `{"NewShop": {"value": true, "platforms": ["web"]}}`,
		"repeated platform":           `{"NewShop": {"value": true, "platforms": ["ios", "ios"]}}`,
		"unspecified platform":        `{"NewShop": {"value": true, "platforms": [""]}}`,
		"version not numeric":         `{"NewShop": {"value": true, "minAppVersion": "1.2.beta"}}`,
		"version with four parts":     `{"NewShop": {"value": true, "maxAppVersion": "1.2.3.4"}}`,
		"max below min":               `{"NewShop": {"value": true, "minAppVersion": "1.4.0", "maxAppVersion": "1.3.9"}}`,
		"unknown audience field":      `{"NewShop": {"value": true, "countries": ["AZ"]}}`,
		"unknown flag":                `{"OldShop": {"value": true}}`,
		"flag next to a broken key":   `{"NewShop": {"value": true}, "AnalyticsBatchSize": 0}`,
		"integer key given an object": `{"AnalyticsBatchSize": {"value": 10}}`,
	} {
		if _, err := ParseConfig([]byte(raw)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s accepted: %v", name, err)
		}
	}
}

func TestTheShippedCatalogRefusesEveryFlagEntry(t *testing.T) {
	if _, err := Parse([]byte(`{"NewShop": {"value": true}}`)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("a flag entry outside the catalog was accepted: %v", err)
	}
	set := Config{}.FeatureFlags(pb.Platform_PLATFORM_ANDROID, "1.0.0")
	if set == nil || len(set.GetFlags()) != 0 {
		t.Fatalf("the hello carries an empty flag set until a flag key exists: %v", set)
	}
}

func TestFlagsResolveForThePlatformAndVersionOfTheClient(t *testing.T) {
	withFlags(t, testFlags())
	config, err := ParseConfig([]byte(`{"NewShop": {"value": true, "platforms": ["android"], "minAppVersion": "1.2.0", "maxAppVersion": "1.4.0"}, "ResultScreen": {"value": "compact", "minAppVersion": "1.3"}}`))
	if err != nil {
		t.Fatal(err)
	}
	flagSet := func(newShop bool, resultScreen string) *pb.FeatureFlagSet {
		return &pb.FeatureFlagSet{Flags: []*pb.FeatureFlag{{Key: "NewShop", Enabled: newShop}, {Key: "ResultScreen", Variant: resultScreen}}}
	}
	tests := []struct {
		name     string
		config   Config
		platform pb.Platform
		version  string
		want     *pb.FeatureFlagSet
	}{
		{"nothing published", Config{}, pb.Platform_PLATFORM_ANDROID, "1.3.0", flagSet(false, "classic")},
		{"inside both audiences", config, pb.Platform_PLATFORM_ANDROID, "1.3.0", flagSet(true, "compact")},
		{"at the lower bound", config, pb.Platform_PLATFORM_ANDROID, "1.2.0", flagSet(true, "classic")},
		{"at the upper bound", config, pb.Platform_PLATFORM_ANDROID, "1.4.0", flagSet(true, "compact")},
		{"above the upper bound", config, pb.Platform_PLATFORM_ANDROID, "1.4.1", flagSet(false, "compact")},
		{"below the lower bound", config, pb.Platform_PLATFORM_ANDROID, "1.1.9", flagSet(false, "classic")},
		{"other platform", config, pb.Platform_PLATFORM_IOS, "1.3.0", flagSet(false, "compact")},
		{"no platform sent", config, pb.Platform_PLATFORM_UNSPECIFIED, "1.3.0", flagSet(false, "compact")},
		{"version not numeric", config, pb.Platform_PLATFORM_ANDROID, "dev", flagSet(false, "classic")},
	}
	for _, test := range tests {
		if got := test.config.FeatureFlags(test.platform, test.version); !proto.Equal(got, test.want) {
			t.Errorf("%s: %v, want %v", test.name, got, test.want)
		}
	}
	unfiltered, err := ParseConfig([]byte(`{"NewShop": {"value": true}}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := unfiltered.FeatureFlags(pb.Platform_PLATFORM_UNSPECIFIED, "dev"); !proto.Equal(got, flagSet(true, "classic")) {
		t.Errorf("a flag without an audience reaches every client: %v", got)
	}
}
