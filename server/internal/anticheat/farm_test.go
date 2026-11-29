package anticheat_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/anticheat"
)

func TestTheFarmLinksShipAtTheOwnerLaunchValues(t *testing.T) {
	launch := anticheat.Farm{
		Device:  anticheat.FarmLink{Accounts: 4, Window: 30 * 24 * time.Hour},
		Network: anticheat.FarmLink{Accounts: 10, Window: 24 * time.Hour},
	}
	var unpublished anticheat.Values
	if farm := unpublished.Farm(); farm != launch || !farm.Device.Enabled() || !farm.Network.Enabled() {
		t.Fatalf("a node without a published snapshot gives %+v, want %+v", farm, launch)
	}
}

func TestAFarmSnapshotIsChecked(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want error
		farm anticheat.Farm
	}{
		{"tuned", `{"FarmDeviceAccounts": 3, "FarmDeviceWindowMinutes": 1440, "FarmNetworkAccounts": 20, "FarmNetworkWindowMinutes": 60}`, nil,
			anticheat.Farm{Device: anticheat.FarmLink{Accounts: 3, Window: 24 * time.Hour}, Network: anticheat.FarmLink{Accounts: 20, Window: time.Hour}}},
		{"both off", `{"FarmDeviceAccounts": 0, "FarmNetworkAccounts": 0}`, nil,
			anticheat.Farm{Device: anticheat.FarmLink{Window: 30 * 24 * time.Hour}, Network: anticheat.FarmLink{Window: 24 * time.Hour}}},
		{"two accounts", `{"FarmDeviceAccounts": 2}`, nil,
			anticheat.Farm{Device: anticheat.FarmLink{Accounts: 2, Window: 30 * 24 * time.Hour}, Network: anticheat.FarmLink{Accounts: 10, Window: 24 * time.Hour}}},
		{"one account is no link", `{"FarmNetworkAccounts": 1}`, anticheat.ErrInvalid, anticheat.Farm{}},
		{"device without a window", `{"FarmDeviceWindowMinutes": 0}`, anticheat.ErrInvalid, anticheat.Farm{}},
		{"network without a window", `{"FarmNetworkAccounts": 5, "FarmNetworkWindowMinutes": 0}`, anticheat.ErrInvalid, anticheat.Farm{}},
		{"window above thirty days", `{"FarmNetworkWindowMinutes": 43201}`, anticheat.ErrInvalid, anticheat.Farm{}},
		{"negative accounts", `{"FarmDeviceAccounts": -4}`, anticheat.ErrInvalid, anticheat.Farm{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			values, err := anticheat.Parse([]byte(test.raw))
			if !errors.Is(err, test.want) {
				t.Fatalf("error %v, want %v", err, test.want)
			}
			if err == nil && values.Farm() != test.farm {
				t.Fatalf("farm %+v, want %+v", values.Farm(), test.farm)
			}
		})
	}
}
