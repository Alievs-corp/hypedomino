package main

import (
	"errors"
	"testing"
)

func TestTheDatabaseAndTheAssetStoreAreRequired(t *testing.T) {
	complete := map[string]string{
		"HD_DATABASE_URL":           "postgres://db/hypedomino",
		"HD_ASSET_STORE_URL":        "https://assets.example/bucket",
		"HD_ASSET_STORE_REGION":     "eu-central-1",
		"HD_ASSET_STORE_ACCESS_KEY": "key",
		"HD_ASSET_STORE_SECRET_KEY": "secret",
	}
	config, err := settingsFrom(func(name string) string { return complete[name] })
	if err != nil || config.databaseURL != complete["HD_DATABASE_URL"] || config.store.BaseURL != complete["HD_ASSET_STORE_URL"] || config.store.Region != "eu-central-1" || config.store.URLTTL != urlLifetime {
		t.Fatalf("complete settings %+v, %v", config, err)
	}
	for _, missing := range []string{"HD_DATABASE_URL", "HD_ASSET_STORE_URL"} {
		_, err := settingsFrom(func(name string) string {
			if name == missing {
				return ""
			}
			return complete[name]
		})
		if !errors.Is(err, errConfig) {
			t.Errorf("without %s: %v", missing, err)
		}
	}
}
