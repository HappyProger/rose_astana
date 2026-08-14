package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// readyTimeout keeps a hung database from turning the readiness probe itself
// into a hanging request; a probe that never answers is treated as a failure
// by most orchestrators anyway, but slowly and with less information.
const readyTimeout = 2 * time.Second

// HealthHandler serves the two probes an orchestrator needs.
//
// They answer different questions and must not be conflated: liveness asks
// "is this process wedged, should it be restarted?", readiness asks "can it
// serve traffic right now?". A database outage makes the service unready but
// not dead — restarting the process would not fix it and would only add a
// cold start to an existing incident.
type HealthHandler struct {
	pool      *pgxpool.Pool
	version   string
	startedAt time.Time
}

func NewHealthHandler(pool *pgxpool.Pool, version string) *HealthHandler {
	return &HealthHandler{
		pool:      pool,
		version:   version,
		startedAt: time.Now(),
	}
}

type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
	Uptime  string `json:"uptime"`
}

type readyResponse struct {
	Status    string            `json:"status"`
	Checks    map[string]string `json:"checks"`
	Version   string            `json:"version"`
	CheckedAt time.Time         `json:"checked_at"`
}

// Live godoc
//
//	@Summary		Liveness probe
//	@Description	Returns 200 while the process is running. Does not touch the database.
//	@Tags			health
//	@Produce		json
//	@Success		200	{object}	healthResponse
//	@Router			/health [get]
func (h *HealthHandler) Live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{
		Status:  "ok",
		Version: h.version,
		Uptime:  time.Since(h.startedAt).Round(time.Second).String(),
	})
}

// Ready godoc
//
//	@Summary		Readiness probe
//	@Description	Returns 503 when a dependency needed to serve traffic is unavailable.
//	@Tags			health
//	@Produce		json
//	@Success		200	{object}	readyResponse
//	@Failure		503	{object}	readyResponse
//	@Router			/ready [get]
func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
	defer cancel()

	checks := map[string]string{}
	status := http.StatusOK

	if err := h.pool.Ping(ctx); err != nil {
		checks["database"] = "unavailable: " + err.Error()
		status = http.StatusServiceUnavailable
	} else {
		checks["database"] = "ok"
	}

	body := readyResponse{
		Status:    "ready",
		Checks:    checks,
		Version:   h.version,
		CheckedAt: time.Now(),
	}
	if status != http.StatusOK {
		body.Status = "not_ready"
	}

	writeJSON(w, status, body)
}

// writeJSON is a local helper rather than the response package: probes are
// deliberately outside the API's data/error envelope, because the tools that
// read them expect a flat object.
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	// Probe results must never be cached by an intermediary.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
