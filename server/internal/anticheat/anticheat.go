package anticheat

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"
)

const Domain = "anticheat"

var ErrInvalid = errors.New("anticheat: invalid anti-cheat snapshot")

const (
	IllegalIntentThreshold     = "IllegalIntentThreshold"
	IllegalIntentWindowMinutes = "IllegalIntentWindowMinutes"
	IllegalIntentWeight        = "IllegalIntentWeight"
	FarmDeviceAccounts         = "FarmDeviceAccounts"
	FarmDeviceWindowMinutes    = "FarmDeviceWindowMinutes"
	FarmNetworkAccounts        = "FarmNetworkAccounts"
	FarmNetworkWindowMinutes   = "FarmNetworkWindowMinutes"
	MaxWindowMinutes           = 30 * 24 * 60
)

type Key struct {
	Name    string
	Unit    string
	Min     int
	Max     *int
	Default int
}

var keys = []Key{
	{Name: IllegalIntentThreshold, Unit: "intents", Default: 5},
	{Name: IllegalIntentWindowMinutes, Unit: "minutes", Max: bound(MaxWindowMinutes), Default: 60},
	{Name: IllegalIntentWeight, Unit: "points", Default: 5},
	{Name: FarmDeviceAccounts, Unit: "accounts", Default: 4},
	{Name: FarmDeviceWindowMinutes, Unit: "minutes", Max: bound(MaxWindowMinutes), Default: MaxWindowMinutes},
	{Name: FarmNetworkAccounts, Unit: "accounts", Default: 10},
	{Name: FarmNetworkWindowMinutes, Unit: "minutes", Max: bound(MaxWindowMinutes), Default: 24 * 60},
}

type windowedThreshold struct {
	threshold string
	window    string
	least     int
}

var windowedThresholds = []windowedThreshold{
	{threshold: IllegalIntentThreshold, window: IllegalIntentWindowMinutes, least: 1},
	{threshold: FarmDeviceAccounts, window: FarmDeviceWindowMinutes, least: 2},
	{threshold: FarmNetworkAccounts, window: FarmNetworkWindowMinutes, least: 2},
}

func bound(limit int) *int {
	return &limit
}

func Keys() []Key {
	return keys
}

type Values map[string]int

type IllegalIntents struct {
	Threshold int
	Window    time.Duration
	Weight    int
}

func (r IllegalIntents) Enabled() bool {
	return r.Threshold > 0 && r.Window > 0
}

func (v Values) IllegalIntents() IllegalIntents {
	return IllegalIntents{
		Threshold: v.value(IllegalIntentThreshold),
		Window:    v.minutes(IllegalIntentWindowMinutes),
		Weight:    v.value(IllegalIntentWeight),
	}
}

type FarmLink struct {
	Accounts int
	Window   time.Duration
}

func (l FarmLink) Enabled() bool {
	return l.Accounts > 0 && l.Window > 0
}

type Farm struct {
	Device  FarmLink
	Network FarmLink
}

func (v Values) Farm() Farm {
	return Farm{
		Device:  FarmLink{Accounts: v.value(FarmDeviceAccounts), Window: v.minutes(FarmDeviceWindowMinutes)},
		Network: FarmLink{Accounts: v.value(FarmNetworkAccounts), Window: v.minutes(FarmNetworkWindowMinutes)},
	}
}

func (v Values) minutes(name string) time.Duration {
	return time.Duration(v.value(name)) * time.Minute
}

func (v Values) value(name string) int {
	if value, set := v[name]; set {
		return value
	}
	key, _ := lookup(name)
	return key.Default
}

func Parse(raw []byte) (Values, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return nil, fmt.Errorf("%w: not a JSON object: %v", ErrInvalid, err)
	}
	values := Values{}
	for name, field := range fields {
		key, known := lookup(name)
		if !known {
			return nil, fmt.Errorf("%w: unknown key %s", ErrInvalid, name)
		}
		number, err := strconv.Atoi(string(field))
		if err != nil {
			return nil, fmt.Errorf("%w: %s is not an integer: %s", ErrInvalid, name, field)
		}
		if number < key.Min {
			return nil, fmt.Errorf("%w: %s %d below %d", ErrInvalid, name, number, key.Min)
		}
		if key.Max != nil && number > *key.Max {
			return nil, fmt.Errorf("%w: %s %d above %d", ErrInvalid, name, number, *key.Max)
		}
		values[name] = number
	}
	for _, pair := range windowedThresholds {
		if err := pair.check(values); err != nil {
			return nil, err
		}
	}
	return values, nil
}

func (p windowedThreshold) check(values Values) error {
	threshold := values.value(p.threshold)
	if threshold == 0 {
		return nil
	}
	if threshold < p.least {
		return fmt.Errorf("%w: %s %d is neither 0 nor at least %d", ErrInvalid, p.threshold, threshold, p.least)
	}
	if values.value(p.window) < 1 {
		return fmt.Errorf("%w: %s needs %s of at least 1", ErrInvalid, p.threshold, p.window)
	}
	return nil
}

func lookup(name string) (Key, bool) {
	for _, key := range keys {
		if key.Name == name {
			return key, true
		}
	}
	return Key{}, false
}
