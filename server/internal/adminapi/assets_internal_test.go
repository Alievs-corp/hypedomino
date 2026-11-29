package adminapi

import (
	"encoding/json"
	"maps"
	"os"
	"testing"

	"github.com/Alievs-corp/hypedomino/server/internal/liveops"
	"github.com/Alievs-corp/hypedomino/server/internal/tablecontrast"
)

func TestTheTableContrastRuleMatchesTheExportBudgets(t *testing.T) {
	raw, err := os.ReadFile("../../../tools/asset-export/budgets.json")
	if err != nil {
		t.Fatal(err)
	}
	var budgets struct {
		TableContrast struct {
			IvoryLuminance float64                  `json:"ivoryLuminance"`
			Board          [2]int                   `json:"board"`
			BoardUnits     int                      `json:"boardUnits"`
			Minimum        tablecontrast.Thresholds `json:"minimum"`
		} `json:"tableContrast"`
	}
	if err := json.Unmarshal(raw, &budgets); err != nil {
		t.Fatal(err)
	}
	rule := budgets.TableContrast
	if rule.IvoryLuminance != tablecontrast.IvoryLuminance || rule.Board != [2]int{tablecontrast.BoardWidth, tablecontrast.BoardHeight} || rule.BoardUnits != tablecontrast.BoardUnits {
		t.Fatalf("budgets %+v, server ivory %v board %dx%d of %d", rule, tablecontrast.IvoryLuminance, tablecontrast.BoardWidth, tablecontrast.BoardHeight, tablecontrast.BoardUnits)
	}
	if defaults := (liveops.Values{}).TableContrast(); rule.Minimum != defaults {
		t.Fatalf("budgets minimum %+v, liveops defaults %+v", rule.Minimum, defaults)
	}
}

func TestStaticTextureLimitsMatchTheExportBudgets(t *testing.T) {
	raw, err := os.ReadFile("../../../tools/asset-export/budgets.json")
	if err != nil {
		t.Fatal(err)
	}
	var budgets struct {
		AstcBlock string `json:"astcBlock"`
		Types     map[string]struct {
			Static *struct {
				MaxBytes int64 `json:"maxBytes"`
			} `json:"static"`
		} `json:"types"`
	}
	if err := json.Unmarshal(raw, &budgets); err != nil {
		t.Fatal(err)
	}
	limits := map[string]int64{}
	for kind, rule := range budgets.Types {
		if rule.Static != nil {
			limits[kind] = rule.Static.MaxBytes
		}
	}
	if budgets.AstcBlock != "6x6" || !maps.Equal(limits, staticTextureLimits) {
		t.Fatalf("budgets %s %v, server %v", budgets.AstcBlock, limits, staticTextureLimits)
	}
}
