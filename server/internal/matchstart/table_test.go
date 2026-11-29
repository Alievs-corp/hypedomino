package matchstart_test

import (
	"context"
	"slices"
	"testing"

	"github.com/Alievs-corp/hypedomino/server/internal/cosmetics"
	"github.com/Alievs-corp/hypedomino/server/internal/custom"
	"github.com/Alievs-corp/hypedomino/server/internal/matchmaking"
	"github.com/Alievs-corp/hypedomino/server/internal/matchstart"
	"github.com/Alievs-corp/hypedomino/server/internal/room"
	"github.com/Alievs-corp/hypedomino/server/internal/rules"
)

type pickedTables struct {
	equipped []string
	draw     cosmetics.Draw
}

func (p *pickedTables) pick(equipped []string, draw cosmetics.Draw) string {
	p.equipped, p.draw = equipped, draw
	return "table.chosen"
}

func TestAPlacementPicksTheTableFromTheSeatsInSeatOrder(t *testing.T) {
	f := &fakes{seated: map[string]rules.Seat{}}
	roster := func(ctx context.Context, match matchmaking.Match) ([]room.Player, error) {
		return []room.Player{
			{Seat: rules.SeatSouth, Table: "table.south"},
			{Seat: rules.SeatNorth, Table: "table.north"},
			{Seat: rules.SeatWest, Bot: true},
			{Seat: rules.SeatEast, Bot: true},
		}, nil
	}
	picked := &pickedTables{}
	hostPicking(f, roster, picked.pick).Open(context.Background(), placement())
	if want := []string{"table.north", "", "table.south", ""}; !slices.Equal(picked.equipped, want) {
		t.Fatalf("equipped %v, want %v", picked.equipped, want)
	}
	if f.options.Table != "table.chosen" || f.options.TableDraw != [32]byte(picked.draw) || f.options.TableDraw == [32]byte{} {
		t.Fatalf("table %q draw %x", f.options.Table, f.options.TableDraw)
	}
}

func TestTheLobbyOpenerPicksTheTableFromTheSeats(t *testing.T) {
	f := &fakes{}
	roster := func(ctx context.Context, match matchmaking.Match) ([]room.Player, error) {
		return []room.Player{{Seat: rules.SeatY, Table: "table.ben"}, {Seat: rules.SeatX, Table: "table.ana"}}, nil
	}
	picked := &pickedTables{}
	open := matchstart.LobbyOpener(f, roster, picked.pick, matchmaking.DefaultConfig, clock{}, seed(42))
	seats := []custom.SeatState{{Seat: rules.SeatX, Account: "ana"}, {Seat: rules.SeatY, Account: "ben"}}
	if _, err := open(room.Options{Kind: room.KindCustom, Mode: rules.Mode1v1}, seats); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(picked.equipped, []string{"table.ana", "table.ben"}) || f.options.Table != "table.chosen" || f.options.TableDraw != [32]byte(picked.draw) {
		t.Fatalf("equipped %v table %q", picked.equipped, f.options.Table)
	}
}

func TestTheCatalogTableReadsTheCurrentOrdinalsAtEveryPick(t *testing.T) {
	catalog, err := cosmetics.Load("../../../docs/cosmetics/examples/catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	ordinals := cosmetics.DefaultRarities()
	pick := matchstart.CatalogTable(func() *cosmetics.Catalog { return catalog }, func() cosmetics.Rarities { return ordinals })
	equipped := []string{"table.starter", "table.night_market"}
	if got := pick(equipped, cosmetics.Draw{}); got != "table.night_market" {
		t.Fatalf("mythic over common: %s", got)
	}
	ordinals = cosmetics.Rarities{"common": 5, "rare": 4, "epic": 3, "legendary": 2, "mythic": 1}
	if got := pick(equipped, cosmetics.Draw{}); got != "table.starter" {
		t.Fatalf("after the ordinals changed: %s", got)
	}
}
