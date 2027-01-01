package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type HealthHandler struct {
	pool *pgxpool.Pool
}

func NewHealthHandler(pool *pgxpool.Pool) *HealthHandler {
	return &HealthHandler{pool: pool}
}

func (h *HealthHandler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "liveness",
		Method:      http.MethodGet,
		Path:        "/healthz",
		Summary:     "Liveness probe",
		Tags:        []string{"Health"},
	}, h.liveness)

	huma.Register(api, huma.Operation{
		OperationID: "readiness",
		Method:      http.MethodGet,
		Path:        "/readyz",
		Summary:     "Readiness probe",
		Tags:        []string{"Health"},
	}, h.readiness)
}

type LivenessInput struct{}

type LivenessResponse struct {
	Body LivenessBody
}

type LivenessBody struct {
	Status string `json:"status" example:"alive"`
}

func (h *HealthHandler) liveness(ctx context.Context, input *struct{}) (*LivenessResponse, error) {
	return &LivenessResponse{Body: LivenessBody{Status: "alive"}}, nil
}

type ReadinessInput struct{}

type ReadinessResponse struct {
	Body struct {
		Status string            `json:"status" example:"ready"`
		Checks map[string]string `json:"checks"`
	}
}

func (h *HealthHandler) readiness(ctx context.Context, input *struct{}) (*ReadinessResponse, error) {
	checks := map[string]string{"status": "ready"}
	status := http.StatusOK

	// Database check
	if h.pool != nil {
		if err := h.pool.Ping(context.Background()); err != nil {
			checks["database"] = err.Error()
			status = http.StatusServiceUnavailable
		} else {
			checks["database"] = "ok"
		}
	} else {
		checks["database"] = "not configured"
	}

	if status != http.StatusOK {
		checks["status"] = "not ready"
	}

	resp := &ReadinessResponse{}
	resp.Body.Status = "ready"
	resp.Body.Checks = checks
	return resp, nil
}