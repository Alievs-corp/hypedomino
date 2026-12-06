package liveops

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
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

func TestTheShippedFlagsAreTheSevenKillSwitchesAndConsistent(t *testing.T) {
	var names []string
	for _, flag := range Flags() {
		names = append(names, flag.Name)
		if !flag.Boolean() || !flag.Default.Enabled {
			t.Errorf("flag %s is %+v, every kill switch is boolean with default true (owner decision 2026-11-29)", flag.Name, flag)
		}
	}
	if want := []string{"shop.enabled", "ranked.enabled", "friend_rooms.enabled", "promo_codes.enabled", "pass.enabled", "tutorial.enabled", "training.enabled"}; !slices.Equal(names, want) {
		t.Fatalf("flags %v, want %v", names, want)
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

func TestTheShippedCatalogTakesTheKillSwitchesOnly(t *testing.T) {
	if _, err := Parse([]byte(`{"NewShop": {"value": true}}`)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("a flag entry outside the catalog was accepted: %v", err)
	}
	if _, err := Parse([]byte(`{"shop.enabled": {"value": "off"}}`)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("a kill switch took a variant: %v", err)
	}
	config, err := ParseConfig([]byte(`{"shop.enabled": {"value": false, "platforms": ["ios"]}, "tutorial.enabled": {"value": false}}`))
	if err != nil {
		t.Fatal(err)
	}
	want := &pb.FeatureFlagSet{Flags: []*pb.FeatureFlag{{Key: FlagShop, Enabled: false}, {Key: FlagRanked, Enabled: true}, {Key: FlagFriendRooms, Enabled: true}, {Key: FlagPromoCodes, Enabled: true}, {Key: FlagPass, Enabled: true}, {Key: FlagTutorial, Enabled: false}, {Key: FlagTraining, Enabled: true}}}
	if got := config.FeatureFlags(pb.Platform_PLATFORM_IOS, "1.0.0"); !proto.Equal(got, want) {
		t.Errorf("ios hello flags %v, want %v", got, want)
	}
	want.Flags[0].Enabled = true
	if got := config.FeatureFlags(pb.Platform_PLATFORM_ANDROID, "1.0.0"); !proto.Equal(got, want) {
		t.Errorf("android hello flags %v, want %v", got, want)
	}
	for _, flag := range (Config{}).FeatureFlags(pb.Platform_PLATFORM_ANDROID, "1.0.0").GetFlags() {
		if !flag.GetEnabled() {
			t.Errorf("%s is off before any publish", flag.GetKey())
		}
	}
}

func TestEnabledResolvesAKillSwitchForTheClient(t *testing.T) {
	config, err := ParseConfig([]byte(`{"ranked.enabled": {"value": false, "platforms": ["android"], "maxAppVersion": "1.4.0"}}`))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		flag     string
		platform pb.Platform
		version  string
		want     bool
	}{
		{"inside the audience", FlagRanked, pb.Platform_PLATFORM_ANDROID, "1.3.0", false},
		{"newer version", FlagRanked, pb.Platform_PLATFORM_ANDROID, "1.5.0", true},
		{"other platform", FlagRanked, pb.Platform_PLATFORM_IOS, "1.3.0", true},
		{"flag not published", FlagShop, pb.Platform_PLATFORM_ANDROID, "1.3.0", true},
		{"unknown flag", "chat.enabled", pb.Platform_PLATFORM_ANDROID, "1.3.0", false},
	}
	for _, test := range tests {
		if got := config.Enabled(test.flag, test.platform, test.version); got != test.want {
			t.Errorf("%s: %v, want %v", test.name, got, test.want)
		}
	}
}

func TestEnabledForReadsTheAudienceFromTheRequestHeaders(t *testing.T) {
	config, err := ParseConfig([]byte(`{"shop.enabled": {"value": false, "platforms": ["ios"]}, "pass.enabled": {"value": true, "platforms": ["ios"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	request := func(platform, version string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/shop/buy", nil)
		if platform != "" {
			r.Header.Set(PlatformHeader, platform)
		}
		if version != "" {
			r.Header.Set(AppVersionHeader, version)
		}
		return r
	}
	tests := []struct {
		name    string
		config  Config
		request *http.Request
		flag    string
		want    bool
	}{
		{"published off for this platform", config, request("ios", "1.0.0"), FlagShop, false},
		{"published off for another platform", config, request("android", "1.0.0"), FlagShop, true},
		{"no platform header fails closed", config, request("", ""), FlagShop, false},
		{"unknown platform fails closed", config, request("web", "1.0.0"), FlagShop, false},
		{"no platform header and a published on", config, request("", ""), FlagPass, true},
		{"no platform header and nothing published", config, request("", ""), FlagRanked, true},
		{"nothing published at all", Config{}, request("", ""), FlagShop, true},
		{"unknown flag", Config{}, request("ios", "1.0.0"), "chat.enabled", false},
	}
	for _, test := range tests {
		if got := test.config.EnabledFor(test.request, test.flag); got != test.want {
			t.Errorf("%s: %v, want %v", test.name, got, test.want)
		}
	}
}

func TestRequireRefusesARequestWhileItsFlagIsOff(t *testing.T) {
	config, err := ParseConfig([]byte(`{"promo_codes.enabled": {"value": false}}`))
	if err != nil {
		t.Fatal(err)
	}
	reached := 0
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached++ })
	for flag, want := range map[string]string{FlagPromoCodes: "promo_codes.disabled", FlagShop: ""} {
		recorder := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/promo/redeem", nil)
		r.Header.Set(PlatformHeader, "android")
		Require(flag, func() Config { return config }, next).ServeHTTP(recorder, r)
		if want == "" {
			if recorder.Code != http.StatusOK {
				t.Errorf("%s open: status %d", flag, recorder.Code)
			}
			continue
		}
		var body struct {
			Error string `json:"error"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || recorder.Code != http.StatusServiceUnavailable || body.Error != want {
			t.Errorf("%s off: status %d body %s", flag, recorder.Code, recorder.Body)
		}
	}
	if reached != 1 {
		t.Errorf("next reached %d times, want once", reached)
	}
	for flag, want := range map[string]string{FlagShop: "shop.disabled", FlagFriendRooms: "friend_rooms.disabled", FlagPass: "pass.disabled"} {
		if got := DisabledCode(flag); got != want {
			t.Errorf("DisabledCode(%s) = %s, want %s", flag, got, want)
		}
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
