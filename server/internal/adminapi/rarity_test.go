package adminapi_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/Alievs-corp/hypedomino/server/internal/rarity"
)

func rarityTableWith(t *testing.T, change func(table map[string]any)) map[string]any {
	t.Helper()
	var table map[string]any
	if err := json.Unmarshal(rarity.DefaultJSON(), &table); err != nil {
		t.Fatal(err)
	}
	change(table)
	return table
}

func rarityTier(table map[string]any, id string) map[string]any {
	return table["tiers"].(map[string]any)[id].(map[string]any)
}

func TestTheRarityTableIsCheckedBeforeItIsPublished(t *testing.T) {
	a := newAPI(t)
	root := a.signIn("root")
	path := "/admin/config/rarity"

	status, body := a.call("GET", path, root, nil)
	if status != http.StatusOK || body["catalog"] != nil || body["config_version"] != float64(0) || body["defaults"].(map[string]any)["diamondMinSize"] != float64(72) {
		t.Fatalf("unpublished read %d %v", status, body)
	}

	refused := map[string]func(table map[string]any){
		"sixth tier": func(table map[string]any) {
			table["tiers"].(map[string]any)["cosmic"] = map[string]any{"ordinal": 6, "nameKey": "rarity.cosmic.name", "fill": "#FF4530", "on": "#0B0605", "text": "#FF9C8F", "pips": 6, "glow": "intense", "flow": true}
		},
		"removed tier":    func(table map[string]any) { delete(table["tiers"].(map[string]any), "common") },
		"ordinal changed": func(table map[string]any) { rarityTier(table, "mythic")["ordinal"] = 7 },
		"pips changed":    func(table map[string]any) { rarityTier(table, "rare")["pips"] = 6 },
		"glow changed":    func(table map[string]any) { rarityTier(table, "mythic")["glow"] = "none" },
		"flow changed":    func(table map[string]any) { rarityTier(table, "mythic")["flow"] = false },
		"low contrast":    func(table map[string]any) { rarityTier(table, "rare")["text"] = "#202040" },
		"no diamond size": func(table map[string]any) { delete(table, "diamondMinSize") },
	}
	for name, change := range refused {
		status, body = a.call("PUT", path, root, map[string]any{"catalog": rarityTableWith(t, change), "reason": name})
		expect(t, status, body, http.StatusBadRequest, "invalid")
	}

	tuned := rarityTableWith(t, func(table map[string]any) { table["diamondMinSize"] = 96 })
	status, body = a.call("PUT", path, root, map[string]any{"catalog": tuned, "reason": "larger diamond"})
	if status != http.StatusOK || body["config_version"] != float64(1) {
		t.Fatalf("publish %d %v", status, body)
	}
	status, body = a.call("GET", path, root, nil)
	if catalog := body["catalog"].(map[string]any); status != http.StatusOK || catalog["diamondMinSize"] != float64(96) {
		t.Fatalf("published read %d %v", status, body)
	}
	status, body = a.call("GET", path+"/history", root, nil)
	if versions := body["versions"].([]any); status != http.StatusOK || len(versions) != 1 {
		t.Fatalf("history %d %v", status, body)
	}
}

func ruledRarities(t *testing.T, a *api, token, path string) []string {
	t.Helper()
	status, body := a.call("GET", path, token, nil)
	if status != http.StatusOK {
		t.Fatalf("%s %d %v", path, status, body)
	}
	var ids []string
	for _, id := range body["rules"].(map[string]any)["rarities"].([]any) {
		ids = append(ids, id.(string))
	}
	return ids
}

func TestItemsAndMedalsUseOnlyTheActiveTiersOfThePublishedTable(t *testing.T) {
	a := newAPI(t)
	root := a.signIn("root")
	noMythic := func(table map[string]any) { rarityTier(table, "mythic")["active"] = false }

	status, body := a.call("PUT", "/admin/config/rarity", root, map[string]any{"catalog": rarityTableWith(t, noMythic), "reason": "no mythic yet"})
	expect(t, status, body, http.StatusOK, "")
	want := []string{"common", "rare", "epic", "legendary"}
	for _, path := range []string{"/admin/config/cosmetics", "/admin/config/medals"} {
		if got := ruledRarities(t, a, root, path); !slices.Equal(got, want) {
			t.Fatalf("%s rarities %v, want %v", path, got, want)
		}
	}

	medals := exampleCatalog(t, "medals")
	a.passMedalArt(medals)
	a.nameExamples()
	mythicMedal := exampleCatalog(t, "medals")
	mythicMedal["medals"].([]any)[0].(map[string]any)["rarityId"] = "mythic"
	status, body = a.call("PUT", "/admin/config/medals", root, map[string]any{"catalog": mythicMedal, "reason": "mythic medal"})
	expect(t, status, body, http.StatusBadRequest, "invalid")
	if detail, _ := body["detail"].(string); !strings.Contains(detail, "not an active tier") {
		t.Fatalf("detail %v", body)
	}
	status, body = a.call("PUT", "/admin/config/medals", root, map[string]any{"catalog": medals, "reason": "launch medals"})
	expect(t, status, body, http.StatusOK, "")

	noRare := func(table map[string]any) {
		noMythic(table)
		rarityTier(table, "rare")["active"] = false
	}
	status, body = a.call("PUT", "/admin/config/rarity", root, map[string]any{"catalog": rarityTableWith(t, noRare), "reason": "no rare"})
	expect(t, status, body, http.StatusBadRequest, "invalid")

	a.publishExampleCatalog()
	recoloured := func(table map[string]any) {
		noMythic(table)
		rarityTier(table, "epic")["text"] = "#E0C0FF"
	}
	status, body = a.call("PUT", "/admin/config/rarity", root, map[string]any{"catalog": rarityTableWith(t, recoloured), "reason": "lighter epic label"})
	expect(t, status, body, http.StatusBadRequest, "invalid")
	if detail, _ := body["detail"].(string); !strings.Contains(detail, "table.night_market") {
		t.Fatalf("detail %v", body)
	}
	status, body = a.call("PUT", "/admin/config/rarity", root, map[string]any{"catalog": rarityTableWith(t, func(map[string]any) {}), "reason": "mythic is live"})
	expect(t, status, body, http.StatusOK, "")
}
