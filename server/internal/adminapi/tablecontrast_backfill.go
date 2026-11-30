package adminapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Alievs-corp/hypedomino/server/internal/cosmetics"
	"github.com/Alievs-corp/hypedomino/server/internal/tablecontrast"
)

var ErrTableStaticsUnmeasured = errors.New("adminapi: some table statics could not be measured")

type TableContrastBackfill struct {
	Measured int
	Below    int
	Failed   int
}

type unmeasuredStatic struct {
	ID        string
	ItemID    string
	ObjectKey string
}

func BackfillTableContrast(ctx context.Context, pool *pgxpool.Pool, store AssetStore, now time.Time, out io.Writer) (TableContrastBackfill, error) {
	minimum, err := tableContrastMinimum(ctx, pool)
	if err != nil {
		return TableContrastBackfill{}, err
	}
	rows, err := pool.Query(ctx, `select id::text, item_id, object_key from cosmetic_assets
		where slot = $1 and status = $2 and starts_with(item_id, $3) and contrast is null
		order by created_at, id`, assetSlotStatic, assetPassed, cosmetics.TypeTable+".")
	if err != nil {
		return TableContrastBackfill{}, err
	}
	statics, err := pgx.CollectRows(rows, pgx.RowToStructByPos[unmeasuredStatic])
	if err != nil {
		return TableContrastBackfill{}, err
	}
	var result TableContrastBackfill
	for _, static := range statics {
		record, err := measureStoredTable(ctx, store, static, minimum, now)
		if err == nil {
			err = saveTableContrast(ctx, pool, static, record)
		}
		if err != nil {
			result.Failed++
			fmt.Fprintf(out, "%s %s: not measured: %v\n", static.ID, static.ItemID, err)
			continue
		}
		result.Measured++
		verdict := "meets the minimum"
		if !record.Meets(minimum) {
			result.Below++
			verdict = "below the minimum"
		}
		fmt.Fprintf(out, "%s %s: %.2f:1 against the median, %.2f:1 against the 90th percentile, minimum %.1f:1 and %.1f:1: %s\n",
			static.ID, static.ItemID, record.Median, record.P90, minimum.Median, minimum.P90, verdict)
	}
	fmt.Fprintf(out, "%d table statics measured, %d below the minimum, %d not measured\n", result.Measured, result.Below, result.Failed)
	if result.Failed > 0 {
		return result, ErrTableStaticsUnmeasured
	}
	return result, nil
}

func measureStoredTable(ctx context.Context, store AssetStore, static unmeasuredStatic, minimum tablecontrast.Thresholds, now time.Time) (tableContrastRecord, error) {
	body, err := store.Open(ctx, static.ObjectKey, now)
	if err != nil {
		return tableContrastRecord{}, err
	}
	defer body.Close()
	picture, err := png.Decode(body)
	if err != nil {
		return tableContrastRecord{}, fmt.Errorf("decode %s: %w", static.ObjectKey, err)
	}
	return tableContrastRecord{Ratios: tablecontrast.Measure(picture), Minimum: minimum}, nil
}

func saveTableContrast(ctx context.Context, pool *pgxpool.Pool, static unmeasuredStatic, record tableContrastRecord) error {
	encoded, err := json.Marshal(record)
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `update cosmetic_assets
		set contrast = $2, checks = coalesce(checks, '{}'::jsonb) || jsonb_build_object('contrast', $3::boolean)
		where id = $1 and contrast is null`, static.ID, encoded, record.Meets(record.Minimum))
	return err
}
