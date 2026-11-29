package anticheat_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/anticheat"
)

func TestTheShippedDefaultsAreTheOwnerLaunchValues(t *testing.T) {
	launch := anticheat.IllegalIntents{Threshold: 5, Window: time.Hour, Weight: 5}
	for _, key := range anticheat.Keys() {
		if key.Min != 0 {
			t.Fatalf("%s has minimum %d, want 0 so a threshold of 0 can turn the signal off", key.Name, key.Min)
		}
	}
	values, err := anticheat.Parse([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if rule := values.IllegalIntents(); rule != launch || !rule.Enabled() {
		t.Fatalf("an empty snapshot gives %+v, want %+v", rule, launch)
	}
	var unpublished anticheat.Values
	if rule := unpublished.IllegalIntents(); rule != launch {
		t.Fatalf("a node without a published snapshot gives %+v, want %+v", rule, launch)
	}
}

func TestAThresholdOfZeroTurnsTheIllegalIntentSignalOff(t *testing.T) {
	values, err := anticheat.Parse([]byte(`{"IllegalIntentThreshold": 0}`))
	if err != nil {
		t.Fatal(err)
	}
	if values.IllegalIntents().Enabled() {
		t.Fatal("a threshold of 0 still counts illegal intents")
	}
}

func TestAnAntiCheatSnapshotIsChecked(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want error
		rule anticheat.IllegalIntents
	}{
		{"enabled", `{"IllegalIntentThreshold": 3, "IllegalIntentWindowMinutes": 15, "IllegalIntentWeight": 4}`, nil, anticheat.IllegalIntents{Threshold: 3, Window: 15 * time.Minute, Weight: 4}},
		{"weight zero keeps evidence only", `{"IllegalIntentThreshold": 2, "IllegalIntentWindowMinutes": 1, "IllegalIntentWeight": 0}`, nil, anticheat.IllegalIntents{Threshold: 2, Window: time.Minute}},
		{"disabled with a window", `{"IllegalIntentThreshold": 0, "IllegalIntentWindowMinutes": 10}`, nil, anticheat.IllegalIntents{Window: 10 * time.Minute, Weight: 5}},
		{"threshold with the default window", `{"IllegalIntentThreshold": 3}`, nil, anticheat.IllegalIntents{Threshold: 3, Window: time.Hour, Weight: 5}},
		{"longest window", `{"IllegalIntentThreshold": 1, "IllegalIntentWindowMinutes": 43200}`, nil, anticheat.IllegalIntents{Threshold: 1, Window: 30 * 24 * time.Hour, Weight: 5}},
		{"threshold without a window", `{"IllegalIntentThreshold": 3, "IllegalIntentWindowMinutes": 0}`, anticheat.ErrInvalid, anticheat.IllegalIntents{}},
		{"default threshold without a window", `{"IllegalIntentWindowMinutes": 0}`, anticheat.ErrInvalid, anticheat.IllegalIntents{}},
		{"window above thirty days", `{"IllegalIntentThreshold": 1, "IllegalIntentWindowMinutes": 43201}`, anticheat.ErrInvalid, anticheat.IllegalIntents{}},
		{"negative threshold", `{"IllegalIntentThreshold": -1}`, anticheat.ErrInvalid, anticheat.IllegalIntents{}},
		{"negative weight", `{"IllegalIntentWeight": -1}`, anticheat.ErrInvalid, anticheat.IllegalIntents{}},
		{"fraction", `{"IllegalIntentWeight": 1.5}`, anticheat.ErrInvalid, anticheat.IllegalIntents{}},
		{"string", `{"IllegalIntentWeight": "5"}`, anticheat.ErrInvalid, anticheat.IllegalIntents{}},
		{"unknown key", `{"MacFailureThreshold": 5}`, anticheat.ErrInvalid, anticheat.IllegalIntents{}},
		{"not an object", `[]`, anticheat.ErrInvalid, anticheat.IllegalIntents{}},
		{"null", `null`, anticheat.ErrInvalid, anticheat.IllegalIntents{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			values, err := anticheat.Parse([]byte(test.raw))
			if !errors.Is(err, test.want) {
				t.Fatalf("error %v, want %v", err, test.want)
			}
			if err == nil && values.IllegalIntents() != test.rule {
				t.Fatalf("rule %+v, want %+v", values.IllegalIntents(), test.rule)
			}
		})
	}
}
