package pass

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/cosmetics"
	"github.com/Alievs-corp/hypedomino/server/internal/reward"
)

func example(t *testing.T) *Snapshot {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/pass/examples/pass.json")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func TestTheExampleSeasonFollowsTheSampleOfTheSpec(t *testing.T) {
	season, ok := example(t).Season("season_1")
	if !ok {
		t.Fatal("season_1 missing")
	}
	if season.Curve != defaultCurve {
		t.Fatalf("curve = %+v", season.Curve)
	}
	if len(season.Premium) != 100 || len(season.Free) != 60 {
		t.Fatalf("premium %d, free %d levels", len(season.Premium), len(season.Free))
	}
	if got := season.Premium[100].Cosmetics; len(got) != 1 || got[0] != "avatar.s1_sea_queen" {
		t.Fatalf("premium 100 = %v", got)
	}
}

func TestPublishRulesRefuseBrokenSeasons(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Snapshot)
	}{
		{"free track over budget", func(s *Snapshot) { s.FreeTrackCoins = 1499 }},
		{"premium track over budget", func(s *Snapshot) { s.PremiumTrackCrystals = 599 }},
		{"premium level without bundle", func(s *Snapshot) { delete(s.Seasons[0].Premium, 42) }},
		{"level outside the table", func(s *Snapshot) { s.Seasons[0].Free[101] = coinBundle("bundle.extra", 1) }},
		{"track bundle with a medal", func(s *Snapshot) {
			b := s.Seasons[0].Free[1]
			b.Medals = []string{"medal.wins_50"}
			s.Seasons[0].Free[1] = b
		}},
		{"free track bundle with crystals", func(s *Snapshot) {
			b := s.Seasons[0].Free[1]
			b.Crystals = 10
			s.Seasons[0].Free[1] = b
		}},
		{"track bundle with pass xp", func(s *Snapshot) {
			b := s.Seasons[0].Premium[2]
			b.PassXP = 100
			s.Seasons[0].Premium[2] = b
		}},
		{"levels not above premium plus levels", func(s *Snapshot) { s.PremiumPlusLevels = 100 }},
		{"curve value below one", func(s *Snapshot) { s.Seasons[0].Curve.XpStep = 0 }},
		{"xp max below xp base", func(s *Snapshot) { s.Seasons[0].Curve.XpMax = 299 }},
		{"bad season id", func(s *Snapshot) { s.Seasons[0].ID = "spring" }},
		{"end before start", func(s *Snapshot) { s.Seasons[0].End = s.Seasons[0].Start }},
		{"overlapping seasons", func(s *Snapshot) {
			next := s.Seasons[0]
			next.ID = "season_2"
			next.Start = s.Seasons[0].End.Add(-time.Hour)
			next.End = next.Start.Add(90 * 24 * time.Hour)
			s.Seasons = append(s.Seasons, next)
		}},
		{"season listed twice", func(s *Snapshot) {
			again := s.Seasons[0]
			again.Start, again.End = again.End, again.End.Add(time.Hour)
			s.Seasons = append(s.Seasons, again)
		}},
		{"unknown schema", func(s *Snapshot) { s.Schema = 2 }},
		{"bad product id", func(s *Snapshot) { s.Seasons[0].Products.Premium = "Pass Premium" }},
		{"only one product", func(s *Snapshot) { s.Seasons[0].Products.PremiumPlus = "" }},
		{"one product for both", func(s *Snapshot) { s.Seasons[0].Products.PremiumPlus = "pass_premium" }},
		{"product bound to two seasons", func(s *Snapshot) {
			next := laterSeason(s.Seasons[0])
			next.Products.PremiumPlus = "pass_premium_plus"
			s.Seasons = append(s.Seasons, next)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			snapshot := example(t)
			c.change(snapshot)
			if err := snapshot.Validate(); !errors.Is(err, ErrInvalidConfig) {
				t.Fatalf("Validate() = %v", err)
			}
		})
	}
}

func TestASeasonWithoutANameKeyIsListedAsUnnamed(t *testing.T) {
	cases := []struct {
		name    string
		nameKey string
		unnamed bool
	}{
		{"named", "pass.season_1.name", false},
		{"empty", "", true},
		{"blank", "  ", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			config := example(t)
			config.Seasons[0].NameKey = c.nameKey
			if got := len(config.Unnamed()) == 1; got != c.unnamed {
				t.Fatalf("Unnamed() = %v", config.Unnamed())
			}
			if got := len(config.NameKeys()) == 1; got != (c.nameKey != "") {
				t.Fatalf("NameKeys() = %v", config.NameKeys())
			}
		})
	}
}

func TestAGapBetweenSeasonsIsAllowed(t *testing.T) {
	snapshot := example(t)
	next := laterSeason(snapshot.Seasons[0])
	snapshot.Seasons = append(snapshot.Seasons, next)
	if err := snapshot.Validate(); err != nil {
		t.Fatal(err)
	}
	if _, ok := snapshot.Active(snapshot.Seasons[0].End.Add(time.Hour)); ok {
		t.Fatal("a season is active inside the gap")
	}
	if active, ok := snapshot.Active(next.Start); !ok || active.ID != "season_2" {
		t.Fatalf("Active(start of season_2) = %s, %v", active.ID, ok)
	}
}

func TestARunningSeasonKeepsItsLevelsCurveAndBundles(t *testing.T) {
	running := example(t).Seasons[0].Start.Add(time.Hour)
	cases := []struct {
		name   string
		change func(*Snapshot)
		frozen bool
	}{
		{"curve changed", func(s *Snapshot) { s.Seasons[0].Curve.XpMax = 900 }, true},
		{"bundle moved", func(s *Snapshot) { s.Seasons[0].Free[2] = coinBundle("bundle.moved", 30) }, true},
		{"season removed", func(s *Snapshot) { s.Seasons = nil }, true},
		{"window extended", func(s *Snapshot) { s.Seasons[0].End = s.Seasons[0].End.Add(24 * time.Hour) }, false},
		{"next season added", func(s *Snapshot) {
			next := s.Seasons[0]
			next.ID = "season_2"
			next.Start = s.Seasons[0].End
			next.End = next.Start.Add(90 * 24 * time.Hour)
			s.Seasons = append(s.Seasons, next)
		}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			next := example(t)
			c.change(next)
			_, err := CheckFrozen(example(t), next, running, nil)
			if errors.Is(err, ErrFrozen) != c.frozen {
				t.Fatalf("CheckFrozen() = %v", err)
			}
		})
	}
}

func TestARunningSeasonOnlyReplacesAnItemTheRuleAllows(t *testing.T) {
	running := example(t).Seasons[0].Start.Add(time.Hour)
	replaces := func(disabled, replacement string) bool {
		return disabled == "emoji.s1_wave" && replacement == "emoji.s1_cheer"
	}
	swap := func(revision int, coins int64, item string) func(*Snapshot) {
		return func(s *Snapshot) {
			bundle := s.Seasons[0].Free[10]
			bundle.Revision, bundle.Coins, bundle.Cosmetics = bundle.Revision+revision, coins, []string{item}
			s.Seasons[0].Free[10] = bundle
		}
	}
	cases := []struct {
		name     string
		change   func(*Snapshot)
		replaces Replaces
		replaced bool
		frozen   bool
	}{
		{"allowed replacement", swap(1, 0, "emoji.s1_cheer"), replaces, true, false},
		{"no rule", swap(1, 0, "emoji.s1_cheer"), nil, false, true},
		{"item the rule refuses", swap(1, 0, "emoji.other"), replaces, false, true},
		{"revision kept", swap(0, 0, "emoji.s1_cheer"), replaces, false, true},
		{"coins added with the swap", swap(1, 10, "emoji.s1_cheer"), replaces, false, true},
		{"unchanged", func(*Snapshot) {}, replaces, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			next := example(t)
			c.change(next)
			replaced, err := CheckFrozen(example(t), next, running, c.replaces)
			if replaced != c.replaced || errors.Is(err, ErrFrozen) != c.frozen {
				t.Fatalf("CheckFrozen() = %v, %v", replaced, err)
			}
		})
	}
}

func TestASeasonThatHasNotStartedMayChange(t *testing.T) {
	published := example(t)
	next := example(t)
	next.Seasons[0].Curve.XpMax = 900
	if _, err := CheckFrozen(published, next, published.Seasons[0].Start.Add(-time.Hour), nil); err != nil {
		t.Fatal(err)
	}
}

func coinBundle(id string, coins int64) reward.Bundle {
	return reward.Bundle{ID: id, Revision: 1, Coins: coins}
}

func TestTrackCosmeticsMustListTheirLevelAndNeverBeMythic(t *testing.T) {
	snapshot := example(t)
	listed := map[cosmetics.Source]bool{}
	for _, season := range snapshot.Seasons {
		for _, track := range []string{Free, Premium} {
			for level := range season.Track(track) {
				listed[TrackSource(season.ID, track, level)] = true
			}
		}
	}
	grantable := func(_ string, source cosmetics.Source) bool { return listed[source] }
	never := func(string) bool { return false }
	if err := snapshot.CheckSources(grantable, never); err != nil {
		t.Fatalf("listed: %v", err)
	}
	if got := TrackSource("season_1", Premium, 30).Ref; got != "pass.season_1.premium.level_30" {
		t.Fatalf("ref = %s", got)
	}
	delete(listed, TrackSource("season_1", Premium, 100))
	err := snapshot.CheckSources(grantable, never)
	if !errors.Is(err, ErrInvalidConfig) || !strings.Contains(err.Error(), "pass.season_1.premium.level_100 grants avatar.s1_sea_queen") {
		t.Fatalf("unlisted: %v", err)
	}
	err = snapshot.CheckSources(func(string, cosmetics.Source) bool { return true }, func(id string) bool { return id == "avatar.s1_sea_queen" })
	if !errors.Is(err, ErrInvalidConfig) || !strings.Contains(err.Error(), "mythic item avatar.s1_sea_queen") {
		t.Fatalf("mythic: %v", err)
	}
}

func laterSeason(season Season) Season {
	season.ID = "season_2"
	season.Start = season.End.Add(24 * time.Hour)
	season.End = season.Start.Add(90 * 24 * time.Hour)
	season.Products = Products{Premium: "pass_premium_s2", PremiumPlus: "pass_premium_plus_s2"}
	return season
}

func TestAProductFindsTheSeasonThatSellsIt(t *testing.T) {
	snapshot := example(t)
	snapshot.Seasons = append(snapshot.Seasons, laterSeason(snapshot.Seasons[0]))
	if err := snapshot.Validate(); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		product string
		season  string
		plus    bool
	}{
		{"pass_premium", "season_1", false},
		{"pass_premium_plus", "season_1", true},
		{"pass_premium_s2", "season_2", false},
		{"pass_premium_plus_s2", "season_2", true},
		{"crystals_tier1", "", false},
		{"", "", false},
	}
	for _, c := range cases {
		t.Run(c.product, func(t *testing.T) {
			season, ok := snapshot.Selling(c.product)
			if ok != (c.season != "") || season.ID != c.season || season.Products.Plus(c.product) != c.plus {
				t.Fatalf("Selling(%q) = %s, %v, plus %v", c.product, season.ID, ok, season.Products.Plus(c.product))
			}
		})
	}
}

func TestASeasonWithoutBothProductsIsListedAsUnbound(t *testing.T) {
	cases := []struct {
		name     string
		products Products
		unbound  bool
	}{
		{"both", Products{Premium: "pass_premium", PremiumPlus: "pass_premium_plus"}, false},
		{"none", Products{}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			config := example(t)
			config.Seasons[0].Products = c.products
			if err := config.Validate(); err != nil {
				t.Fatal(err)
			}
			if got := len(config.Unbound()) == 1; got != c.unbound {
				t.Fatalf("Unbound() = %v", config.Unbound())
			}
		})
	}
}

func TestAStartedSeasonKeepsItsProducts(t *testing.T) {
	start := example(t).Seasons[0].Start
	cases := []struct {
		name      string
		published Products
		next      Products
		at        time.Time
		frozen    bool
	}{
		{"running and changed", Products{Premium: "pass_premium", PremiumPlus: "pass_premium_plus"}, Products{Premium: "pass_premium_x", PremiumPlus: "pass_premium_plus"}, start.Add(time.Hour), true},
		{"ended and changed", Products{Premium: "pass_premium", PremiumPlus: "pass_premium_plus"}, Products{}, start.Add(400 * 24 * time.Hour), true},
		{"running and set for the first time", Products{}, Products{Premium: "pass_premium", PremiumPlus: "pass_premium_plus"}, start.Add(time.Hour), false},
		{"planned and changed", Products{Premium: "pass_premium", PremiumPlus: "pass_premium_plus"}, Products{Premium: "pass_premium_x", PremiumPlus: "pass_premium_plus"}, start.Add(-time.Hour), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			published, next := example(t), example(t)
			published.Seasons[0].Products, next.Seasons[0].Products = c.published, c.next
			_, err := CheckFrozen(published, next, c.at, nil)
			if errors.Is(err, ErrFrozen) != c.frozen {
				t.Fatalf("CheckFrozen() = %v", err)
			}
		})
	}
}
