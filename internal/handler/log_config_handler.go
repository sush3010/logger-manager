package handler

import (
	"net/http"

	"github.com/gorilla/mux"

	"logger-manager/internal/models"
	"logger-manager/internal/service"
)

// LogConfigHandler handles HTTP requests for log configuration CRUD.
type LogConfigHandler struct {
	configSvc *service.LogConfigService
}

// NewLogConfigHandler creates a new LogConfigHandler.
func NewLogConfigHandler(configSvc *service.LogConfigService) *LogConfigHandler {
	return &LogConfigHandler{configSvc: configSvc}
}

// Create handles POST /api/v1/log-configs
func (h *LogConfigHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateLogConfigRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	cfg, err := h.configSvc.Create(r.Context(), req)
	if err != nil {
		respondError(w, http.StatusConflict, err.Error())
		return
	}

	respondSuccess(w, http.StatusCreated, cfg)
}

// Get handles GET /api/v1/log-configs/{id}
func (h *LogConfigHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	cfg, err := h.configSvc.Get(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "config not found")
		return
	}

	respondSuccess(w, http.StatusOK, cfg)
}

// GetByService handles GET /api/v1/log-configs/service/{name}
func (h *LogConfigHandler) GetByService(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]

	cfg, err := h.configSvc.GetByServiceName(r.Context(), name)
	if err != nil {
		respondError(w, http.StatusNotFound, "config not found for service")
		return
	}

	respondSuccess(w, http.StatusOK, cfg)
}

// List handles GET /api/v1/log-configs
func (h *LogConfigHandler) List(w http.ResponseWriter, r *http.Request) {
	page := queryInt(r, "page", 1)
	pageSize := queryInt(r, "page_size", 20)

	configs, total, err := h.configSvc.List(r.Context(), page, pageSize)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list configs")
		return
	}

	respondPaginated(w, configs, page, pageSize, total)
}

// Update handles PUT /api/v1/log-configs/{id}
func (h *LogConfigHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var req models.UpdateLogConfigRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	cfg, err := h.configSvc.Update(r.Context(), id, req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(w, http.StatusOK, cfg)
}

// Delete handles DELETE /api/v1/log-configs/{id}
func (h *LogConfigHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	if err := h.configSvc.Delete(r.Context(), id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(w, http.StatusNoContent, nil)
}
