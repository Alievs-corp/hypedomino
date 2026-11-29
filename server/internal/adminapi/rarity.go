package adminapi

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/Alievs-corp/hypedomino/server/internal/rarity"
	"github.com/Alievs-corp/hypedomino/server/internal/rbac"
)

type rarityCatalogView struct {
	catalogView
	Defaults json.RawMessage `json:"defaults"`
}

func rarityDomain() configDomain {
	return configDomain{name: rarity.Domain, object: rbac.RarityTable,
		prepare: func(ctx context.Context, tx pgx.Tx, _, after []byte) ([]byte, error) {
			table, err := rarity.Parse(after)
			if err != nil {
				return nil, err
			}
			return after, table.CheckPublishedUse(ctx, tx)
		},
		accept: func(_, after []byte) error {
			_, err := rarity.Parse(after)
			return err
		},
	}
}

func (h *Handler) rarityCatalog(w http.ResponseWriter, r *http.Request, p principal) {
	version, raw, err := latestSnapshot(r.Context(), h.pool, rarity.Domain)
	if err != nil {
		h.refuse(w, err)
		return
	}
	reply(w, http.StatusOK, rarityCatalogView{catalogView: viewCatalog(version, raw), Defaults: rarity.DefaultJSON()})
}
