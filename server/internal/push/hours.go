package push

import "time"

type Hours struct {
	QuietStart int
	QuietEnd   int
	Scheduled  int
}

func (h Hours) QuietAt(hour int) bool {
	if h.QuietStart <= h.QuietEnd {
		return hour >= h.QuietStart && hour < h.QuietEnd
	}
	return hour >= h.QuietStart || hour < h.QuietEnd
}

func (h Hours) SendAt(message Message, local time.Time) (time.Time, bool) {
	at := local
	if !message.IgnoresQuietHours && h.QuietAt(local.Hour()) {
		at = h.quietEndAfter(local)
	}
	if !message.ExpiresAt.IsZero() && !message.ExpiresAt.After(at) {
		return time.Time{}, false
	}
	return at, true
}

func (h Hours) ScheduledOn(local time.Time) time.Time {
	return atHour(local, 0, h.Scheduled)
}

func (h Hours) quietEndAfter(local time.Time) time.Time {
	end := atHour(local, 0, h.QuietEnd)
	if !end.After(local) {
		end = atHour(local, 1, h.QuietEnd)
	}
	return end
}

func atHour(local time.Time, days, hour int) time.Time {
	year, month, day := local.Date()
	at := time.Date(year, month, day+days, hour, 0, 0, 0, local.Location())
	wanted := time.Date(year, month, day+days, hour, 0, 0, 0, time.UTC)
	got := time.Date(at.Year(), at.Month(), at.Day(), at.Hour(), at.Minute(), at.Second(), 0, time.UTC)
	if got.Equal(wanted) {
		return at
	}
	zoneStart, zoneEnd := at.ZoneBounds()
	if got.Before(wanted) {
		return zoneEnd
	}
	return zoneStart
}
