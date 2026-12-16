package api

import (
	"go-data/internal/domain"
	"go-data/internal/storage"
	"net/http"
	"slices"
	"strconv"
)

// Stats returns the latest snapshot.
func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	latest, _ := h.Mem.Latest()
	writeJSON(w, latest)
}

type historyPoint struct {
	Time  int64   `json:"time"` // unix seconds
	Value float64 `json:"value"`
}

type historyResponse struct {
	Metric string         `json:"metric"`
	Points []historyPoint `json:"points"`
}

// History serves sparkline data by bucket-averaging over the in-memory ring
// buffer (~300 samples / 5 minutes) — no Influx read path required.
func (h *Handler) History(w http.ResponseWriter, r *http.Request) {
	metric := r.URL.Query().Get("metric")
	selector := r.URL.Query().Get("of")
	points, _ := strconv.Atoi(r.URL.Query().Get("points"))
	if points <= 0 {
		points = 60
	}

	samples := make([]historyPoint, 0, storage.HistoryCapacity)
	h.Mem.Range(func(m domain.Metrics) {
		if v, ok := metricValue(m, metric, selector); ok {
			samples = append(samples, historyPoint{Time: m.Time.Unix(), Value: v})
		}
	})

	// Each average replaces an already consumed sample.
	var out []historyPoint
	if len(samples) > 0 {
		out = samples[:0]
	}
	bucketSize := max(1, len(samples)/points)
	for bucket := range slices.Chunk(samples, bucketSize) {
		var sumV, sumT float64
		for _, s := range bucket {
			sumV += s.Value
			sumT += float64(s.Time)
		}
		n := float64(len(bucket))
		out = append(out, historyPoint{Time: int64(sumT / n), Value: sumV / n})
	}

	writeJSON(w, historyResponse{Metric: metric, Points: out})
}
