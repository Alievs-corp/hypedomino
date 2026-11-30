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

func (h Hours) Allows(message Message, local time.Time) bool {
	return message.IgnoresQuietHours || !h.QuietAt(local.Hour())
}

func (h Hours) ScheduledOn(local time.Time) time.Time {
	year, month, day := local.Date()
	return time.Date(year, month, day, h.Scheduled, 0, 0, 0, local.Location())
}
