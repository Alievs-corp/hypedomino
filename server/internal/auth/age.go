package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/account"
	"github.com/Alievs-corp/hypedomino/server/internal/privacy"
)

var (
	errBirthRequired   = errors.New("auth: a new account needs the birth year and month")
	errBelowMinimumAge = errors.New("auth: below the minimum account age")
)

type AgeRecords interface {
	RecordAge(ctx context.Context, account string, result privacy.AgeResult) error
}

type AgeGate struct {
	Config  func() privacy.Config
	Records AgeRecords
	Now     func() time.Time
}

type ageCheck struct {
	gate     *AgeGate
	birth    privacy.Birth
	answered bool
	country  string
	now      time.Time
	result   *privacy.AgeResult
}

func (h *Handler) EnableAgeGate(gate AgeGate) {
	h.ages = &gate
}

func (h *Handler) newAgeCheck(r *http.Request, request signInRequest) (*ageCheck, bool) {
	if h.ages == nil {
		return nil, true
	}
	check := &ageCheck{gate: h.ages, now: h.ages.Now(), country: h.requestCountry(r)}
	if request.BirthYear == 0 && request.BirthMonth == 0 {
		return check, true
	}
	birth, ok := privacy.ParseBirth(request.BirthYear, request.BirthMonth, check.now)
	check.birth, check.answered = birth, ok
	return check, ok
}

func (h *Handler) requestCountry(r *http.Request) string {
	if h.countryHeader == "" {
		return ""
	}
	code := strings.ToUpper(strings.TrimSpace(r.Header.Get(h.countryHeader)))
	if !account.ValidCountry(code) {
		return ""
	}
	return code
}

func (c *ageCheck) admit(existing account.Account, found bool) error {
	if !c.answered {
		if found {
			return nil
		}
		return errBirthRequired
	}
	country := existing.Country
	if country == "" {
		country = c.country
	}
	limit := c.gate.Config().MinAccountAge(country)
	if !c.birth.Reached(limit, c.now) {
		return errBelowMinimumAge
	}
	c.result = &privacy.AgeResult{Birth: c.birth, Country: country, MinAccountAge: limit, At: c.now}
	return nil
}

func (c *ageCheck) checker() account.Check {
	if c == nil {
		return nil
	}
	return c.admit
}

func (c *ageCheck) record(ctx context.Context, accountID string) error {
	if c == nil || c.result == nil {
		return nil
	}
	return c.gate.Records.RecordAge(ctx, accountID, *c.result)
}
