package matchstart

import (
	"slices"

	"github.com/Alievs-corp/hypedomino/server/internal/cosmetics"
	"github.com/Alievs-corp/hypedomino/server/internal/room"
)

type TableFunc func(equipped []string, draw cosmetics.Draw) string

func CatalogTable(catalog func() *cosmetics.Catalog, rarities func() cosmetics.Rarities) TableFunc {
	return func(equipped []string, draw cosmetics.Draw) string {
		return catalog().Table(equipped, rarities(), draw)
	}
}

func chooseTable(options *room.Options, pick TableFunc) {
	seated := slices.SortedFunc(slices.Values(options.Roster), func(a, b room.Player) int { return int(a.Seat) - int(b.Seat) })
	equipped := make([]string, len(seated))
	for at, player := range seated {
		equipped[at] = player.Table
	}
	draw := cosmetics.NewDraw()
	options.Table, options.TableDraw = pick(equipped, draw), draw
}
