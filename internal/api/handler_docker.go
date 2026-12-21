package api

import (
	"context"
	"go-data/internal/domain"
	"net/http"
	"time"
)

type containersResponse struct {
	Containers []domain.Container `json:"containers"`
	Enabled    bool               `json:"enabled"`         // false when DOCKER_ENABLED is off
	Available  bool               `json:"available"`       // last poll reached the Docker API
	Error      string             `json:"error,omitempty"` // why it didn't
}

func (h *Handler) Containers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, h.containersStatus())
}

// ContainersRetry polls the Docker API right away instead of waiting for the
// next tick, then answers with the fresh state.
func (h *Handler) ContainersRetry(w http.ResponseWriter, r *http.Request) {
	if h.Docker != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		h.Docker.Retry(ctx)
		cancel()
	}
	writeJSON(w, h.containersStatus())
}

func (h *Handler) containersStatus() containersResponse {
	resp := containersResponse{Containers: []domain.Container{}}
	if h.Docker == nil {
		return resp
	}
	resp.Enabled = true
	resp.Available, resp.Error = h.Docker.Status()
	if snap := h.Docker.Snapshot(); snap != nil {
		resp.Containers = snap
	}
	return resp
}
