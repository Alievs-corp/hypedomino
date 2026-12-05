package consent

import (
	"errors"

	"github.com/Alievs-corp/hypedomino/server/internal/privacy"
)

type Purpose string

const (
	Analytics       Purpose = "analytics"
	Diagnostics     Purpose = "diagnostics"
	PromotionalPush Purpose = "promotional_push"
	Terms           Purpose = "terms"
	PrivacyPolicy   Purpose = "privacy_policy"
)

var (
	ErrMalformed = errors.New("consent.malformed")
	ErrContext   = errors.New("consent.context_required")
)

type Choices struct {
	Analytics   bool `json:"analytics"`
	Diagnostics bool `json:"diagnostics"`
}

type Change struct {
	Analytics     *bool  `json:"analytics"`
	Diagnostics   *bool  `json:"diagnostics"`
	PolicyVersion string `json:"policyVersion"`
	AppVersion    string `json:"appVersion"`
}

type Choice struct {
	Purpose Purpose `json:"purpose"`
	Granted bool    `json:"granted"`
}

type FirstLaunch struct {
	Choices       []Choice `json:"choices"`
	PolicyVersion string   `json:"policyVersion"`
	TermsVersion  string   `json:"termsVersion"`
	AppVersion    string   `json:"appVersion"`
	Source        string   `json:"source"`
}

const (
	SourceFirstLaunch = "first_launch"
	SourceSignIn      = "sign_in"
)

func (f FirstLaunch) RecordSource() string {
	if f.Source == "" {
		return SourceFirstLaunch
	}
	return f.Source
}

type Record struct {
	Choices
	PolicyVersion string `json:"policyVersion"`
	TermsVersion  string `json:"termsVersion"`
}

func (f FirstLaunch) Known() bool {
	if f.Source != "" && f.Source != SourceFirstLaunch && f.Source != SourceSignIn {
		return false
	}
	if !optionalVersion(f.TermsVersion) || !optionalVersion(f.PolicyVersion) {
		return false
	}
	for _, choice := range f.Choices {
		if choice.Purpose != Analytics && choice.Purpose != Diagnostics && choice.Purpose != PromotionalPush {
			return false
		}
	}
	return true
}

func optionalVersion(text string) bool {
	return text == "" || privacy.ValidVersion(text)
}

func (f FirstLaunch) Promotional() (granted, chosen bool) {
	for _, choice := range f.Choices {
		if choice.Purpose == PromotionalPush {
			granted, chosen = choice.Granted, true
		}
	}
	return granted, chosen
}

func (c Choices) With(change Change) Choices {
	if change.Analytics != nil {
		c.Analytics = *change.Analytics
	}
	if change.Diagnostics != nil {
		c.Diagnostics = *change.Diagnostics
	}
	return c
}

func (c Choices) Of(purpose Purpose) bool {
	switch purpose {
	case Analytics:
		return c.Analytics
	case Diagnostics:
		return c.Diagnostics
	}
	return false
}

func (c *Choices) set(purpose Purpose, granted bool) {
	switch purpose {
	case Analytics:
		c.Analytics = granted
	case Diagnostics:
		c.Diagnostics = granted
	}
}

func (c Choices) Changed(next Choices) []Purpose {
	var changed []Purpose
	for _, purpose := range []Purpose{Analytics, Diagnostics} {
		if c.Of(purpose) != next.Of(purpose) {
			changed = append(changed, purpose)
		}
	}
	return changed
}
