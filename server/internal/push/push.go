package push

import (
	"context"
	"errors"
	"sync"
	"time"
	_ "time/tzdata"
)

type Category string

const (
	Gameplay    Category = "gameplay"
	Promotional Category = "promotional"
)

const (
	Android = "android"
	IOS     = "ios"
)

const MaxTimeZoneLength = 64

var (
	ErrNoToken         = errors.New("push.token_required")
	ErrUnknownPlatform = errors.New("push.unknown_platform")
	ErrMalformed       = errors.New("push.malformed")
	ErrConsentContext  = errors.New("push.consent_context_required")
	ErrInvalidToken    = errors.New("push: token rejected by the provider")
)

type Settings struct {
	Gameplay    bool `json:"gameplay"`
	Promotional bool `json:"promotional"`
}

var DefaultSettings = Settings{Gameplay: true}

type SettingsChange struct {
	Settings
	PolicyVersion string `json:"policyVersion"`
	AppVersion    string `json:"appVersion"`
}

func (s Settings) Allows(category Category) bool {
	switch category {
	case Gameplay:
		return s.Gameplay
	case Promotional:
		return s.Promotional
	}
	return false
}

type Device struct {
	Token    string `json:"token"`
	Platform string `json:"platform"`
	TimeZone string `json:"timeZone"`
}

func (d Device) Validate() error {
	if d.Token == "" {
		return ErrNoToken
	}
	if d.Platform != Android && d.Platform != IOS {
		return ErrUnknownPlatform
	}
	return nil
}

func (d Device) WithKnownTimeZone() (device Device, known bool) {
	if d.TimeZone == "" {
		return d, true
	}
	if _, ok := loadLocation(d.TimeZone); ok {
		return d, true
	}
	d.TimeZone = ""
	return d, false
}

func (d Device) Location() *time.Location {
	if location, ok := loadLocation(d.TimeZone); ok {
		return location
	}
	return time.UTC
}

var locations sync.Map

func loadLocation(name string) (*time.Location, bool) {
	if name == "" {
		return time.UTC, true
	}
	if cached, ok := locations.Load(name); ok {
		return cached.(*time.Location), true
	}
	if len(name) > MaxTimeZoneLength || name == "Local" {
		return nil, false
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, false
	}
	locations.Store(name, location)
	return location, true
}

type Message struct {
	Category          Category
	TitleKey          string
	BodyKey           string
	IgnoresQuietHours bool
	ExpiresAt         time.Time
}

type Sender interface {
	Send(ctx context.Context, device Device, message Message) error
}

type Recipients interface {
	Settings(ctx context.Context, account string) (Settings, error)
	Devices(ctx context.Context, account string) ([]Device, error)
	Forget(ctx context.Context, token string) error
}

type Held struct {
	Device Device
	SendAt time.Time
}

type Delivery struct {
	Sent    int
	Held    []Held
	Dropped int
}

type Notifier struct {
	recipients Recipients
	sender     Sender
	hours      func() Hours
}

func NewNotifier(recipients Recipients, sender Sender, hours func() Hours) *Notifier {
	return &Notifier{recipients: recipients, sender: sender, hours: hours}
}

func (n *Notifier) Notify(ctx context.Context, account string, message Message, now time.Time) (Delivery, error) {
	var delivery Delivery
	settings, err := n.recipients.Settings(ctx, account)
	if err != nil || !settings.Allows(message.Category) {
		return delivery, err
	}
	devices, err := n.recipients.Devices(ctx, account)
	if err != nil {
		return delivery, err
	}
	hours := n.hours()
	var failures []error
	for _, device := range devices {
		at, live := hours.SendAt(message, now.In(device.Location()))
		switch {
		case !live:
			delivery.Dropped++
		case at.After(now):
			delivery.Held = append(delivery.Held, Held{Device: device, SendAt: at})
		default:
			failures = append(failures, n.send(ctx, device, message, &delivery))
		}
	}
	return delivery, errors.Join(failures...)
}

func (n *Notifier) send(ctx context.Context, device Device, message Message, delivery *Delivery) error {
	err := n.sender.Send(ctx, device, message)
	switch {
	case errors.Is(err, ErrInvalidToken):
		return n.recipients.Forget(ctx, device.Token)
	case err != nil:
		return err
	}
	delivery.Sent++
	return nil
}
