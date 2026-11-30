package push_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/push"
)

type fakeRecipients struct {
	settings  push.Settings
	devices   []push.Device
	forgotten []string
}

func (f *fakeRecipients) Settings(context.Context, string) (push.Settings, error) {
	return f.settings, nil
}

func (f *fakeRecipients) Devices(context.Context, string) ([]push.Device, error) {
	return f.devices, nil
}

func (f *fakeRecipients) Forget(_ context.Context, token string) error {
	f.forgotten = append(f.forgotten, token)
	return nil
}

type fakeSender struct {
	sent     []string
	rejected map[string]error
}

func (f *fakeSender) Send(_ context.Context, device push.Device, message push.Message) error {
	if err := f.rejected[device.Token]; err != nil {
		return err
	}
	f.sent = append(f.sent, device.Token+":"+message.TitleKey)
	return nil
}

var (
	phone  = push.Device{Token: "fcm-1", Platform: push.Android}
	tablet = push.Device{Token: "apns-1", Platform: push.IOS}
	noon   = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
)

func launchHours() push.Hours {
	return push.Hours{QuietStart: 22, QuietEnd: 9, Scheduled: 18}
}

func TestNotifyHoldsEachDeviceInItsQuietHoursUntilTheyEnd(t *testing.T) {
	baku := push.Device{Token: "fcm-baku", Platform: push.Android, TimeZone: "Asia/Baku"}
	london := push.Device{Token: "apns-london", Platform: push.IOS, TimeZone: "Europe/London"}
	unknown := push.Device{Token: "fcm-unknown", Platform: push.Android}
	recipients := &fakeRecipients{settings: push.DefaultSettings, devices: []push.Device{baku, london, unknown}}
	sender := &fakeSender{}
	evening := time.Date(2026, 11, 29, 19, 30, 0, 0, time.UTC)

	delivery, err := push.NewNotifier(recipients, sender, launchHours).Notify(context.Background(), "ayla", push.Message{Category: push.Gameplay, TitleKey: "reward"}, evening)
	wantHeld := []push.Held{{Device: baku, SendAt: time.Date(2026, 11, 30, 5, 0, 0, 0, time.UTC)}}
	if err != nil || delivery.Sent != 2 || delivery.Dropped != 0 || len(delivery.Held) != 1 || delivery.Held[0].Device != wantHeld[0].Device || !delivery.Held[0].SendAt.Equal(wantHeld[0].SendAt) {
		t.Fatalf("delivery %+v %v", delivery, err)
	}
	if !slices.Equal(sender.sent, []string{"apns-london:reward", "fcm-unknown:reward"}) {
		t.Fatalf("sent %v", sender.sent)
	}
}

func TestNotifySendsASev1NoticeInTheQuietHours(t *testing.T) {
	baku := push.Device{Token: "fcm-baku", Platform: push.Android, TimeZone: "Asia/Baku"}
	recipients := &fakeRecipients{settings: push.DefaultSettings, devices: []push.Device{baku}}
	sender := &fakeSender{}
	night := time.Date(2026, 11, 29, 22, 0, 0, 0, time.UTC)
	delivery, err := push.NewNotifier(recipients, sender, launchHours).Notify(context.Background(), "ayla", push.Message{Category: push.Gameplay, TitleKey: "incident", IgnoresQuietHours: true}, night)
	if err != nil || delivery.Sent != 1 || delivery.Held != nil {
		t.Fatalf("delivery %+v %v", delivery, err)
	}
}

func TestNotifyDropsAPushThatExpiresBeforeTheQuietHoursEnd(t *testing.T) {
	baku := push.Device{Token: "fcm-baku", Platform: push.Android, TimeZone: "Asia/Baku"}
	recipients := &fakeRecipients{settings: push.DefaultSettings, devices: []push.Device{baku, phone}}
	sender := &fakeSender{}
	evening := time.Date(2026, 11, 29, 19, 30, 0, 0, time.UTC)
	eventEnds := time.Date(2026, 11, 29, 23, 59, 0, 0, time.UTC)
	delivery, err := push.NewNotifier(recipients, sender, launchHours).Notify(context.Background(), "ayla", push.Message{Category: push.Gameplay, TitleKey: "event", ExpiresAt: eventEnds}, evening)
	if err != nil || delivery.Sent != 1 || delivery.Dropped != 1 || delivery.Held != nil || !slices.Equal(sender.sent, []string{"fcm-1:event"}) {
		t.Fatalf("delivery %+v %v %v", delivery, sender.sent, err)
	}
}

func TestNotifyRespectsTheCategorySetting(t *testing.T) {
	for _, tc := range []struct {
		name     string
		settings push.Settings
		category push.Category
		want     []string
	}{
		{"gameplay on by default", push.DefaultSettings, push.Gameplay, []string{"fcm-1:push.reward.title", "apns-1:push.reward.title"}},
		{"promotional off by default", push.DefaultSettings, push.Promotional, nil},
		{"gameplay turned off", push.Settings{Promotional: true}, push.Gameplay, nil},
		{"promotional turned on", push.Settings{Promotional: true}, push.Promotional, []string{"fcm-1:push.reward.title", "apns-1:push.reward.title"}},
		{"unknown category", push.Settings{Gameplay: true, Promotional: true}, "marketing", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recipients := &fakeRecipients{settings: tc.settings, devices: []push.Device{phone, tablet}}
			sender := &fakeSender{}
			delivery, err := push.NewNotifier(recipients, sender, launchHours).Notify(context.Background(), "ayla", push.Message{Category: tc.category, TitleKey: "push.reward.title", BodyKey: "push.reward.body"}, noon)
			if err != nil || delivery.Sent != len(tc.want) || !slices.Equal(sender.sent, tc.want) {
				t.Fatalf("sent %d %v %v, want %v", delivery.Sent, sender.sent, err, tc.want)
			}
		})
	}
}

func TestNotifyForgetsTokensTheProviderRejects(t *testing.T) {
	recipients := &fakeRecipients{settings: push.DefaultSettings, devices: []push.Device{phone, tablet}}
	sender := &fakeSender{rejected: map[string]error{"fcm-1": push.ErrInvalidToken}}
	delivery, err := push.NewNotifier(recipients, sender, launchHours).Notify(context.Background(), "ayla", push.Message{Category: push.Gameplay, TitleKey: "t"}, noon)
	if err != nil || delivery.Sent != 1 || !slices.Equal(recipients.forgotten, []string{"fcm-1"}) {
		t.Fatalf("sent %d forgotten %v %v", delivery.Sent, recipients.forgotten, err)
	}
}

func TestNotifyKeepsSendingAfterAProviderFailure(t *testing.T) {
	down := errors.New("provider down")
	recipients := &fakeRecipients{settings: push.DefaultSettings, devices: []push.Device{phone, tablet}}
	sender := &fakeSender{rejected: map[string]error{"fcm-1": down}}
	delivery, err := push.NewNotifier(recipients, sender, launchHours).Notify(context.Background(), "ayla", push.Message{Category: push.Gameplay, TitleKey: "t"}, noon)
	if !errors.Is(err, down) || delivery.Sent != 1 || recipients.forgotten != nil {
		t.Fatalf("sent %d forgotten %v %v", delivery.Sent, recipients.forgotten, err)
	}
}
