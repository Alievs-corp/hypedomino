package rarity

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"

	"github.com/Alievs-corp/hypedomino/server/internal/cosmetics"
	"github.com/Alievs-corp/hypedomino/server/internal/medal"
	pb "github.com/Alievs-corp/hypedomino/server/internal/pb/hypedomino/v1"
	"github.com/Alievs-corp/hypedomino/server/internal/snapshot"
)

const Domain = "rarity"

var ErrInvalid = errors.New("rarity: invalid rarity table")

var hex = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

type Tier struct {
	Ordinal int    `json:"ordinal"`
	NameKey string `json:"nameKey"`
	Fill    string `json:"fill"`
	On      string `json:"on"`
	Text    string `json:"text"`
	Pips    int    `json:"pips"`
	Glow    string `json:"glow"`
	Flow    bool   `json:"flow"`
	Active  *bool  `json:"active,omitempty"`
}

func (tier Tier) IsActive() bool {
	return tier.Active == nil || *tier.Active
}

type Table struct {
	DiamondMinSize int             `json:"diamondMinSize"`
	FlowPeriodMs   int             `json:"flowPeriodMs"`
	Tiers          map[string]Tier `json:"tiers"`
}

type Glow struct {
	Alpha float64 `json:"alpha"`
	Scale float64 `json:"scale"`
}

type tokens struct {
	Glow                   map[string]Glow `json:"glow"`
	Grounds                []string        `json:"grounds"`
	TextMinimumContrast    float64         `json:"textMinimumContrast"`
	NonTextMinimumContrast float64         `json:"nonTextMinimumContrast"`
	Table                  json.RawMessage `json:"table"`
}

//go:embed defaults.json
var defaultsJSON []byte

var builtin, fixedTiers = loadTokens()

func loadTokens() (tokens, map[string]Tier) {
	var loaded tokens
	if err := json.Unmarshal(defaultsJSON, &loaded); err != nil {
		panic(fmt.Errorf("rarity: built-in defaults: %w", err))
	}
	var table Table
	if err := json.Unmarshal(loaded.Table, &table); err != nil {
		panic(fmt.Errorf("rarity: built-in table: %w", err))
	}
	return loaded, table.Tiers
}

func Default() Table {
	table, err := Parse(builtin.Table)
	if err != nil {
		panic(err)
	}
	return table
}

func DefaultJSON() json.RawMessage {
	return builtin.Table
}

func Published(ctx context.Context, db snapshot.Querier) (Table, error) {
	_, raw, err := snapshot.Latest(ctx, db, Domain)
	if errors.Is(err, snapshot.ErrNone) {
		return Default(), nil
	}
	if err != nil {
		return Table{}, err
	}
	return Parse(raw)
}

func Following(current func() (Table, int64, bool), fallback cosmetics.Rarities) func() cosmetics.Rarities {
	return func() cosmetics.Rarities {
		if table, _, ok := current(); ok {
			return table.Ordinals()
		}
		return fallback
	}
}

func Parse(raw []byte) (Table, error) {
	var table Table
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&table); err != nil {
		return Table{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if err := table.validate(); err != nil {
		return Table{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	return table, nil
}

func (t Table) validate() error {
	if t.DiamondMinSize < 1 {
		return errors.New("diamondMinSize must be a positive integer")
	}
	if t.FlowPeriodMs < 1 {
		return errors.New("flowPeriodMs must be a positive integer")
	}
	if err := t.keepsTheFixedTiers(); err != nil {
		return err
	}
	for _, id := range t.ids() {
		if err := checkColours(id, t.Tiers[id]); err != nil {
			return err
		}
	}
	return nil
}

func (t Table) keepsTheFixedTiers() error {
	for _, id := range t.ids() {
		if _, fixed := fixedTiers[id]; !fixed {
			return fmt.Errorf("tier %s cannot be added: the tier set is fixed", id)
		}
	}
	fixed := Table{Tiers: fixedTiers}
	for _, id := range fixed.ids() {
		got, kept := t.Tiers[id]
		if !kept {
			return fmt.Errorf("tier %s cannot be removed: the tier set is fixed", id)
		}
		if want := fixedTiers[id]; got.Ordinal != want.Ordinal || got.NameKey != want.NameKey || got.Pips != want.Pips || got.Glow != want.Glow || got.Flow != want.Flow {
			return fmt.Errorf("%s may change only fill, on, text and active", id)
		}
	}
	return nil
}

func checkColours(id string, tier Tier) error {
	if !hex.MatchString(tier.Fill) || !hex.MatchString(tier.On) || !hex.MatchString(tier.Text) {
		return fmt.Errorf("%s fill, on and text must be #RRGGBB", id)
	}
	for _, ground := range builtin.Grounds {
		if ratio := contrast(tier.Fill, ground); ratio < builtin.NonTextMinimumContrast {
			return fmt.Errorf("%s fill on %s is %.2f, needs %v", id, ground, ratio, builtin.NonTextMinimumContrast)
		}
		if ratio := contrast(tier.Text, ground); ratio < builtin.TextMinimumContrast {
			return fmt.Errorf("%s text on %s is %.2f, needs %v", id, ground, ratio, builtin.TextMinimumContrast)
		}
	}
	if ratio := contrast(tier.On, tier.Fill); ratio < builtin.TextMinimumContrast {
		return fmt.Errorf("%s on on fill is %.2f, needs %v", id, ratio, builtin.TextMinimumContrast)
	}
	return nil
}

func (t Table) Ordinals() cosmetics.Rarities {
	ordinals := make(cosmetics.Rarities, len(t.Tiers))
	for id, tier := range t.Tiers {
		ordinals[id] = tier.Ordinal
	}
	return ordinals
}

func (t Table) ActiveTiers() cosmetics.Rarities {
	active := cosmetics.Rarities{}
	for id, tier := range t.Tiers {
		if tier.IsActive() {
			active[id] = tier.Ordinal
		}
	}
	return active
}

func (t Table) CheckInUse(rarityOf map[string]string) error {
	objects := make([]string, 0, len(rarityOf))
	for object := range rarityOf {
		objects = append(objects, object)
	}
	sort.Strings(objects)
	active := t.ActiveTiers()
	for _, object := range objects {
		if _, ok := active[rarityOf[object]]; !ok {
			return fmt.Errorf("%w: %s uses %q, which is not an active tier", ErrInvalid, object, rarityOf[object])
		}
	}
	return nil
}

func (t Table) CheckPublishedUse(ctx context.Context, db snapshot.Querier) error {
	items, err := cosmetics.Published(ctx, db)
	if err != nil {
		return err
	}
	if err := t.CheckInUse(items.RarityUse()); err != nil {
		return err
	}
	medals, err := medal.Published(ctx, db)
	if err != nil {
		return err
	}
	return t.CheckInUse(medals.RarityUse())
}

func (t Table) ids() []string {
	ids := make([]string, 0, len(t.Tiers))
	for id := range t.Tiers {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(a, b int) bool {
		return t.Tiers[ids[a]].Ordinal < t.Tiers[ids[b]].Ordinal || t.Tiers[ids[a]].Ordinal == t.Tiers[ids[b]].Ordinal && ids[a] < ids[b]
	})
	return ids
}

func (t Table) Hello() *pb.RarityTableConfig {
	ids := t.ids()
	tiers := make([]*pb.RarityTierConfig, 0, len(ids))
	for _, id := range ids {
		tier := t.Tiers[id]
		glow := builtin.Glow[tier.Glow]
		tiers = append(tiers, &pb.RarityTierConfig{
			Id: id, Ordinal: uint32(tier.Ordinal), NameKey: tier.NameKey,
			Fill: tier.Fill, On: tier.On, Text: tier.Text, Pips: uint32(tier.Pips),
			GlowAlpha: float32(glow.Alpha), GlowScale: float32(glow.Scale), Flow: tier.Flow,
		})
	}
	return &pb.RarityTableConfig{DiamondMinSize: uint32(t.DiamondMinSize), FlowPeriodMs: uint32(t.FlowPeriodMs), Tiers: tiers}
}

func contrast(first, second string) float64 {
	light, dark := luminance(first), luminance(second)
	if dark > light {
		light, dark = dark, light
	}
	return math.Floor((light+0.05)/(dark+0.05)*100) / 100
}

func luminance(color string) float64 {
	return 0.2126*channel(color[1:3]) + 0.7152*channel(color[3:5]) + 0.0722*channel(color[5:7])
}

func channel(pair string) float64 {
	value, _ := strconv.ParseUint(pair, 16, 8)
	linear := float64(value) / 255
	if linear <= 0.04045 {
		return linear / 12.92
	}
	return math.Pow((linear+0.055)/1.055, 2.4)
}
