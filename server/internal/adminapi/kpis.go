package adminapi

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/kpi"
)

func (h *Handler) kpis(w http.ResponseWriter, r *http.Request, p principal) {
	weeks, ok := boundedQuery(r, "weeks", kpi.DefaultWeeks, kpi.MaxWeeks)
	if !ok {
		h.refuse(w, errMalformed)
		return
	}
	funnelDays, ok := boundedQuery(r, "funnelDays", kpi.DefaultFunnelDays, kpi.MaxFunnelDays)
	if !ok {
		h.refuse(w, errMalformed)
		return
	}
	end, ok := economyDayQuery(r, "to")
	if !ok {
		h.refuse(w, errMalformed)
		return
	}
	report, err := kpi.Build(r.Context(), h.pool, h.now(), end, weeks, funnelDays)
	if errors.Is(err, kpi.ErrInvalidEnd) {
		h.refuse(w, errMalformed)
		return
	}
	if err != nil {
		h.refuse(w, err)
		return
	}
	reply(w, http.StatusOK, report)
}

func boundedQuery(r *http.Request, name string, fallback, limit int) (int, bool) {
	text := r.URL.Query().Get(name)
	if text == "" {
		return fallback, true
	}
	parsed, err := strconv.Atoi(text)
	if err != nil || parsed < 1 || parsed > limit {
		return 0, false
	}
	return parsed, true
}

func economyDayQuery(r *http.Request, name string) (time.Time, bool) {
	text := r.URL.Query().Get(name)
	if text == "" {
		return time.Time{}, true
	}
	parsed, err := time.Parse(time.DateOnly, text)
	return parsed, err == nil
}
