package rarity

import (
	"encoding/json"
	"errors"
	"maps"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/Alievs-corp/hypedomino/server/internal/cosmetics"
	pb "github.com/Alievs-corp/hypedomino/server/internal/pb/hypedomino/v1"
)

func defaultsWith(t *testing.T, change func(table map[string]any)) []byte {
	t.Helper()
	var table map[string]any
	if err := json.Unmarshal(DefaultJSON(), &table); err != nil {
		t.Fatal(err)
	}
	change(table)
	raw, err := json.Marshal(table)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func tier(table map[string]any, id string) map[string]any {
	return table["tiers"].(map[string]any)[id].(map[string]any)
}

func TestTheBuiltinDefaultsAreAValidTable(t *testing.T) {
	table := Default()
	if table.DiamondMinSize != 72 || table.FlowPeriodMs != 2400 || len(table.Tiers) != 5 {
		t.Fatalf("defaults %+v", table)
	}
	if mythic := table.Tiers["mythic"]; mythic.Ordinal != 5 || mythic.Pips != 5 || mythic.Glow != "intense" || !mythic.Flow || mythic.Fill != "#FF4530" {
		t.Fatalf("mythic %+v", mythic)
	}
}

func TestParseRefusesATableThatBreaksASectionSevenRule(t *testing.T) {
	cases := []struct {
		name   string
		change func(table map[string]any)
	}{
		{"not positive diamond size", func(table map[string]any) { table["diamondMinSize"] = 0 }},
		{"not positive flow period", func(table map[string]any) { table["flowPeriodMs"] = -1 }},
		{"unknown field", func(table map[string]any) { table["colour"] = "red" }},
		{"unknown tier field", func(table map[string]any) { tier(table, "rare")["shine"] = true }},
		{"active not a boolean", func(table map[string]any) { tier(table, "rare")["active"] = "yes" }},
		{"no tiers", func(table map[string]any) { table["tiers"] = map[string]any{} }},
		{"sixth tier added", func(table map[string]any) {
			tiers := table["tiers"].(map[string]any)
			tiers["cosmic"] = map[string]any{"ordinal": 6, "nameKey": "rarity.cosmic.name", "fill": "#FF4530", "on": "#0B0605", "text": "#FF9C8F", "pips": 6, "glow": "intense", "flow": true}
		}},
		{"tier removed", func(table map[string]any) { delete(table["tiers"].(map[string]any), "mythic") }},
		{"tier renamed", func(table map[string]any) {
			tiers := table["tiers"].(map[string]any)
			tiers["ultra"] = tiers["mythic"]
			delete(tiers, "mythic")
		}},
		{"ordinal changed", func(table map[string]any) { tier(table, "mythic")["ordinal"] = 4 }},
		{"name key of another tier", func(table map[string]any) { tier(table, "epic")["nameKey"] = "rarity.rare.name" }},
		{"pips changed", func(table map[string]any) { tier(table, "mythic")["pips"] = 6 }},
		{"glow changed", func(table map[string]any) { tier(table, "legendary")["glow"] = "strong" }},
		{"flow changed", func(table map[string]any) { tier(table, "common")["flow"] = true }},
		{"fill not a hex colour", func(table map[string]any) { tier(table, "epic")["fill"] = "purple" }},
		{"short hex", func(table map[string]any) { tier(table, "epic")["text"] = "#FFF" }},
		{"fill too dark on the ground", func(table map[string]any) { tier(table, "rare")["fill"] = "#202040" }},
		{"text too dark on the ground", func(table map[string]any) { tier(table, "rare")["text"] = "#5C78FF" }},
		{"pips too close to the fill", func(table map[string]any) { tier(table, "legendary")["on"] = "#FFD98A" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := Parse(defaultsWith(t, c.change)); !errors.Is(err, ErrInvalid) {
				t.Fatalf("parse error %v, want ErrInvalid", err)
			}
		})
	}
}

func TestParseRefusesSomethingThatIsNotATable(t *testing.T) {
	for _, raw := range []string{``, `[]`, `{"tiers": 3}`, `null x`} {
		if _, err := Parse([]byte(raw)); !errors.Is(err, ErrInvalid) {
			t.Fatalf("%q parsed with error %v", raw, err)
		}
	}
}

func TestParseAcceptsNewColoursAndActiveFlags(t *testing.T) {
	cases := []struct {
		name   string
		change func(table map[string]any)
		check  func(t *testing.T, table Table)
	}{
		{"larger diamond", func(table map[string]any) { table["diamondMinSize"] = 96 }, func(t *testing.T, table Table) {
			if table.DiamondMinSize != 96 {
				t.Fatalf("diamond %d", table.DiamondMinSize)
			}
		}},
		{"lowercase hex", func(table map[string]any) { tier(table, "rare")["fill"] = "#5c78ff" }, func(t *testing.T, table Table) {
			if table.Tiers["rare"].Fill != "#5c78ff" {
				t.Fatalf("rare %+v", table.Tiers["rare"])
			}
		}},
		{"lighter label", func(table map[string]any) { tier(table, "epic")["text"] = "#E0C0FF" }, func(t *testing.T, table Table) {
			if table.Tiers["epic"].Text != "#E0C0FF" {
				t.Fatalf("epic %+v", table.Tiers["epic"])
			}
		}},
		{"inactive tier", func(table map[string]any) { tier(table, "mythic")["active"] = false }, func(t *testing.T, table Table) {
			if table.Tiers["mythic"].IsActive() || !table.Tiers["rare"].IsActive() {
				t.Fatalf("tiers %+v", table.Tiers)
			}
		}},
		{"explicitly active tier", func(table map[string]any) { tier(table, "rare")["active"] = true }, func(t *testing.T, table Table) {
			if !table.Tiers["rare"].IsActive() {
				t.Fatalf("rare %+v", table.Tiers["rare"])
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			table, err := Parse(defaultsWith(t, c.change))
			if err != nil {
				t.Fatal(err)
			}
			c.check(t, table)
		})
	}
}

func withInactiveMythic(t *testing.T) Table {
	t.Helper()
	table, err := Parse(defaultsWith(t, func(table map[string]any) { tier(table, "mythic")["active"] = false }))
	if err != nil {
		t.Fatal(err)
	}
	return table
}

func TestAnInactiveTierKeepsItsOrdinalButIsNotUsable(t *testing.T) {
	table := withInactiveMythic(t)
	if ordinals := table.Ordinals(); len(ordinals) != 5 || ordinals["mythic"] != 5 || ordinals["common"] != 1 {
		t.Fatalf("ordinals %v", ordinals)
	}
	if active := table.ActiveTiers(); len(active) != 4 || active["legendary"] != 4 {
		t.Fatalf("active %v", active)
	} else if _, ok := active["mythic"]; ok {
		t.Fatalf("active %v", active)
	}
	if err := table.CheckInUse(map[string]string{"frame.gold": "legendary", "medal.wins_50": "rare"}); err != nil {
		t.Fatal(err)
	}
	for _, use := range []map[string]string{{"frame.flame": "mythic"}, {"medal.ghost": "cosmic"}} {
		if err := table.CheckInUse(use); !errors.Is(err, ErrInvalid) {
			t.Fatalf("%v: %v, want ErrInvalid", use, err)
		}
	}
}

func TestTableSelectionFollowsThePublishedTableAndFallsBackBeforeIt(t *testing.T) {
	fallback := cosmetics.Rarities{"common": 1, "rare": 2, "epic": 3, "legendary": 4, "mythic": 5, "cosmic": 6}
	published := withInactiveMythic(t)
	cases := []struct {
		name    string
		current func() (Table, int64, bool)
		want    cosmetics.Rarities
	}{
		{"nothing published", func() (Table, int64, bool) { return Table{}, 0, false }, fallback},
		{"published", func() (Table, int64, bool) { return published, 3, true }, published.Ordinals()},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Following(c.current, fallback)(); !maps.Equal(got, c.want) {
				t.Fatalf("ordinals %v, want %v", got, c.want)
			}
		})
	}
}

func TestHelloListsTiersByOrdinalWithTheirGlowValues(t *testing.T) {
	got := Default().Hello()
	want := &pb.RarityTableConfig{DiamondMinSize: 72, FlowPeriodMs: 2400, Tiers: []*pb.RarityTierConfig{
		{Id: "common", Ordinal: 1, NameKey: "rarity.common.name", Fill: "#A3A6BF", On: "#0B0605", Text: "#C9CBDB", Pips: 1, GlowAlpha: 0, GlowScale: 1},
		{Id: "rare", Ordinal: 2, NameKey: "rarity.rare.name", Fill: "#5C78FF", On: "#0B0605", Text: "#A3B3FF", Pips: 2, GlowAlpha: 0.35, GlowScale: 1.15},
		{Id: "epic", Ordinal: 3, NameKey: "rarity.epic.name", Fill: "#B45CFF", On: "#0B0605", Text: "#D3A3FF", Pips: 3, GlowAlpha: 0.55, GlowScale: 1.3},
		{Id: "legendary", Ordinal: 4, NameKey: "rarity.legendary.name", Fill: "#FFC23D", On: "#0B0605", Text: "#FFD98A", Pips: 4, GlowAlpha: 0.8, GlowScale: 1.5},
		{Id: "mythic", Ordinal: 5, NameKey: "rarity.mythic.name", Fill: "#FF4530", On: "#0B0605", Text: "#FF9C8F", Pips: 5, GlowAlpha: 0.8, GlowScale: 1.5, Flow: true},
	}}
	if !proto.Equal(got, want) {
		t.Fatalf("hello table %v", got)
	}
}

func TestContrastTruncatesLikeTheTokenChecker(t *testing.T) {
	cases := []struct {
		first, second string
		want          float64
	}{
		{"#A3A6BF", "#0B0605", 8.40},
		{"#5C78FF", "#4B1D0F", 3.76},
		{"#0B0605", "#FFC23D", 12.50},
		{"#FFFFFF", "#000000", 21},
	}
	for _, c := range cases {
		if got := contrast(c.first, c.second); got != c.want {
			t.Fatalf("contrast %s on %s = %v, want %v", c.first, c.second, got, c.want)
		}
	}
}
