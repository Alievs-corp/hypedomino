package privacy

import (
	"encoding/json"
	"fmt"
	"regexp"
	"time"
)

const (
	MinAccountAgeByCountry = "MinAccountAgeByCountry"
	DefaultAgeCountry      = "default"
	DefaultMinAccountAge   = 13
	MaxMinAccountAge       = 21
	EarliestBirthYear      = 1900
)

var countryPattern = regexp.MustCompile(`^[A-Z]{2}$`)

type Birth struct {
	Year  int
	Month int
}

type AgeResult struct {
	Birth         Birth
	Country       string
	MinAccountAge int
	At            time.Time
}

func ParseBirth(year, month int, now time.Time) (Birth, bool) {
	birth := Birth{Year: year, Month: month}
	if year < EarliestBirthYear || month < 1 || month > 12 || birth.monthIndex() > monthIndex(now) {
		return Birth{}, false
	}
	return birth, true
}

func (b Birth) Reached(age int, now time.Time) bool {
	return age <= 0 || monthIndex(now) > b.monthIndex()+12*age
}

func (b Birth) monthIndex() int {
	return b.Year*12 + b.Month - 1
}

func monthIndex(at time.Time) int {
	utc := at.UTC()
	return utc.Year()*12 + int(utc.Month()) - 1
}

func (c Config) MinAccountAge(country string) int {
	if age, ok := c.MinAccountAges[country]; ok && countryPattern.MatchString(country) {
		return age
	}
	if age, ok := c.MinAccountAges[DefaultAgeCountry]; ok {
		return age
	}
	return DefaultMinAccountAge
}

func ages(name string, field json.RawMessage, target *map[string]int) error {
	var parsed map[string]int
	if err := json.Unmarshal(field, &parsed); err != nil || parsed == nil {
		return fmt.Errorf("%w: %s must be an object of whole numbers of years, got %s", ErrInvalid, name, field)
	}
	for country, age := range parsed {
		if country != DefaultAgeCountry && !countryPattern.MatchString(country) {
			return fmt.Errorf("%w: %s key %q must be %s or a two-letter country code in capitals", ErrInvalid, name, country, DefaultAgeCountry)
		}
		if age < 0 || age > MaxMinAccountAge {
			return fmt.Errorf("%w: %s %s must be from 0 to %d years, got %d", ErrInvalid, name, country, MaxMinAccountAge, age)
		}
	}
	*target = parsed
	return nil
}
