package adminapi_test

import (
	"image"
	"image/color"
	"net/http"
	"strings"
	"testing"

	"github.com/Alievs-corp/hypedomino/server/internal/gamestrings"
	"github.com/Alievs-corp/hypedomino/server/internal/rbac"
)

var (
	darkCloth  = color.NRGBA{R: 20, G: 20, B: 30, A: 255}
	paleCloth  = color.NRGBA{R: 120, G: 110, B: 100, A: 255}
	blackCloth = color.NRGBA{A: 255}
)

func oakTable() map[string]any {
	return map[string]any{
		"id": "table.oak", "type": "table", "rarityId": "rare", "animated": false, "availability": "live",
		"sources": []any{map[string]any{"type": "shop", "ref": "offer.oak"}}, "artSource": "handmade", "culturalReview": "approved",
	}
}

func cloth(shade color.NRGBA) image.Image {
	picture := image.NewNRGBA(image.Rect(0, 0, 192, 108))
	for at := 0; at < len(picture.Pix); at += 4 {
		picture.Pix[at], picture.Pix[at+1], picture.Pix[at+2], picture.Pix[at+3] = shade.R, shade.G, shade.B, shade.A
	}
	picture.Pix[3] = 254
	return picture
}

func checkTableStatic(t *testing.T, a *api, store *memoryStore, token, itemID string, picture image.Image) map[string]any {
	t.Helper()
	status, body := a.call("POST", "/admin/assets/uploads", token, map[string]any{"item_id": itemID, "slot": "static"})
	expect(t, status, body, http.StatusOK, "")
	store.upload(body["upload_url"].(string), encodedPNG(t, picture))
	status, body = a.call("POST", "/admin/assets/"+body["asset"].(map[string]any)["id"].(string)+"/check", token, nil)
	expect(t, status, body, http.StatusOK, "")
	return body["asset"].(map[string]any)
}

func contrastOf(t *testing.T, asset map[string]any) (median, p90, minimumMedian, minimumP90 float64) {
	t.Helper()
	record, ok := asset["contrast"].(map[string]any)
	if !ok {
		t.Fatalf("no contrast on %v", asset)
	}
	minimum := record["minimum"].(map[string]any)
	return record["median"].(float64), record["p90"].(float64), minimum["median"].(float64), minimum["p90"].(float64)
}

func TestATableStaticIsCheckedForContrastAgainstTheLiveopsMinimum(t *testing.T) {
	a, store := newAssetAPI(t)
	a.create("leyla@example.com", rbac.LiveOps)
	content, liveOps := a.signIn("ayla"), a.signIn("leyla")

	dark := checkTableStatic(t, a, store, content, "table.oak", cloth(darkCloth))
	median, p90, minimumMedian, minimumP90 := contrastOf(t, dark)
	if dark["status"] != "passed" || dark["checks"].(map[string]any)["contrast"] != true || median < 7 || median != p90 || minimumMedian != 7 || minimumP90 != 4.5 {
		t.Fatalf("dark table %v", dark)
	}

	pale := checkTableStatic(t, a, store, content, "table.oak", cloth(paleCloth))
	if median, _, _, _ := contrastOf(t, pale); pale["status"] != "rejected" || pale["checks"].(map[string]any)["contrast"] != false || median >= 7 || pale["view_url"] != nil {
		t.Fatalf("pale table %v", pale)
	}

	publishLiveops(a, liveOps, map[string]int{"TableContrastMedianTenths": 160, "TableContrastP90Tenths": 45})
	black := checkTableStatic(t, a, store, content, "table.oak", cloth(blackCloth))
	if median, _, minimumMedian, _ := contrastOf(t, black); black["status"] != "rejected" || median < 15 || minimumMedian != 16 {
		t.Fatalf("black table under a 16:1 minimum %v", black)
	}

	id, uploadURL := startUpload(t, a, content)
	store.upload(uploadURL, encodedPNG(t, cloth(paleCloth)))
	status, body := a.call("POST", "/admin/assets/"+id+"/check", content, nil)
	expect(t, status, body, http.StatusOK, "")
	avatar := body["asset"].(map[string]any)
	if _, measured := avatar["checks"].(map[string]any)["contrast"]; measured || avatar["contrast"] != nil || avatar["status"] != "passed" {
		t.Fatalf("an avatar got a contrast check %v", avatar)
	}
}

func TestATableIsPublishedOnlyWhileItsNewestStaticMeetsTheMinimum(t *testing.T) {
	a, store := newAssetAPI(t)
	a.create("leyla@example.com", rbac.LiveOps)
	content, root, liveOps := a.signIn("ayla"), a.signIn("root"), a.signIn("leyla")
	_, body := a.call("GET", "/admin/config/cosmetics", content, nil)
	builtin := body["rules"].(map[string]any)["builtin"].(map[string]any)
	catalog := map[string]any{"items": append(append([]any{}, builtin["items"].([]any)...), oakTable())}
	a.nameItems(gamestrings.Approved, catalog["items"].([]any)...)
	publish := func() (int, map[string]any) {
		return a.call("PUT", "/admin/config/cosmetics", content, map[string]any{"catalog": catalog, "reason": "oak table"})
	}

	checkTableStatic(t, a, store, root, "table.oak", cloth(darkCloth))
	publishLiveops(a, liveOps, map[string]int{"TableContrastMedianTenths": 200, "TableContrastP90Tenths": 45})
	status, body := publish()
	expect(t, status, body, http.StatusConflict, "table_contrast_low")
	if detail, _ := body["detail"].(string); !strings.Contains(detail, "table.oak (") || !strings.HasSuffix(detail, "needs 20.0:1 and 4.5:1") {
		t.Fatalf("detail %v", body)
	}

	publishLiveops(a, liveOps, map[string]int{"TableContrastMedianTenths": 70, "TableContrastP90Tenths": 45})
	status, body = publish()
	expect(t, status, body, http.StatusOK, "")
}

func TestATableStaticCheckedBeforeTheContrastRuleIsNotPublished(t *testing.T) {
	a := newAPI(t)
	content := a.signIn("ayla")
	_, body := a.call("GET", "/admin/config/cosmetics", content, nil)
	builtin := body["rules"].(map[string]any)["builtin"].(map[string]any)
	catalog := map[string]any{"items": append(append([]any{}, builtin["items"].([]any)...), oakTable())}
	a.nameItems(gamestrings.Approved, catalog["items"].([]any)...)
	a.passUnmeasuredArt(oakTable())
	status, body := a.call("PUT", "/admin/config/cosmetics", content, map[string]any{"catalog": catalog, "reason": "oak table"})
	expect(t, status, body, http.StatusConflict, "table_contrast_low")
	if detail, _ := body["detail"].(string); !strings.Contains(detail, "table.oak (no contrast measured") {
		t.Fatalf("detail %v", body)
	}
}

func TestTheContentGateFailsALiveTableBelowTheContrastMinimum(t *testing.T) {
	a, store := newAssetAPI(t)
	content := a.signIn("ayla")
	checkTableStatic(t, a, store, content, "table.starter", cloth(paleCloth))
	if _, err := a.pool.Exec(t.Context(), `update cosmetic_assets set status = 'passed' where item_id = 'table.starter' and status = 'rejected'`); err != nil {
		t.Fatal(err)
	}
	status, body := a.call("POST", gatePath, content, launchAt)
	expect(t, status, body, http.StatusCreated, "")
	report := body["report"].(map[string]any)
	minimum := report["table_contrast_minimum"].(map[string]any)
	if minimum["median"] != 7.0 || minimum["p90"] != 4.5 {
		t.Fatalf("minimum %v", report["table_contrast_minimum"])
	}
	for _, failure := range gateCheck(t, report, "CG-8")["failures"].([]any) {
		fields := failure.(map[string]any)
		if fields["object"] == "table.starter" && fields["rule"] == "CR-5" && strings.Contains(fields["detail"].(string), "against the median") {
			return
		}
	}
	t.Fatalf("no contrast failure for table.starter in %v", gateCheck(t, report, "CG-8"))
}
