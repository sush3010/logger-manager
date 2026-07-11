package handler

import (
	"net/http"

	"github.com/gorilla/mux"

	"logger-manager/internal/collector"
	"logger-manager/internal/models"
	"logger-manager/internal/service"
)

// ServiceRegistryHandler handles HTTP requests for the service registry.
type ServiceRegistryHandler struct {
	registrySvc *service.ServiceRegistryService
}

// NewServiceRegistryHandler creates a new ServiceRegistryHandler.
func NewServiceRegistryHandler(registrySvc *service.ServiceRegistryService) *ServiceRegistryHandler {
	return &ServiceRegistryHandler{registrySvc: registrySvc}
}

// Register handles POST /api/v1/services
func (h *ServiceRegistryHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterServiceRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	svc, err := h.registrySvc.Register(r.Context(), req)
	if err != nil {
		respondError(w, http.StatusConflict, err.Error())
		return
	}

	respondSuccess(w, http.StatusCreated, svc)
}

// List handles GET /api/v1/services
func (h *ServiceRegistryHandler) List(w http.ResponseWriter, r *http.Request) {
	services, err := h.registrySvc.List(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list services")
		return
	}

	respondSuccess(w, http.StatusOK, services)
}

// Heartbeat handles POST /api/v1/services/{name}/heartbeat
func (h *ServiceRegistryHandler) Heartbeat(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]

	if err := h.registrySvc.Heartbeat(r.Context(), name); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(w, http.StatusOK, map[string]string{"message": "heartbeat recorded"})
}

// Deregister handles DELETE /api/v1/services/{name}
func (h *ServiceRegistryHandler) Deregister(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]

	if err := h.registrySvc.Deregister(r.Context(), name); err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}

	respondSuccess(w, http.StatusOK, map[string]string{"message": "service deregistered"})
}

// CollectorHandler handles HTTP requests for log collection jobs.
type CollectorHandler struct {
	collector *collector.Collector
}

// NewCollectorHandler creates a new CollectorHandler.
func NewCollectorHandler(c *collector.Collector) *CollectorHandler {
	return &CollectorHandler{collector: c}
}

// StartJob handles POST /api/v1/collect
func (ch *CollectorHandler) StartJob(w http.ResponseWriter, r *http.Request) {
	var req models.CreateCollectionJobRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	job, err := ch.collector.StartJob(r.Context(), req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(w, http.StatusAccepted, job)
}

// GetJob handles GET /api/v1/collect/{id}
func (ch *CollectorHandler) GetJob(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	job, err := ch.collector.GetJob(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "job not found")
		return
	}

	respondSuccess(w, http.StatusOK, job)
}

// ListJobs handles GET /api/v1/collect
func (ch *CollectorHandler) ListJobs(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 20)

	jobs, err := ch.collector.ListJobs(r.Context(), limit)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list jobs")
		return
	}

	respondSuccess(w, http.StatusOK, jobs)
}
