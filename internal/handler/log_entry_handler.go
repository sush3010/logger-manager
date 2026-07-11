package handler

import (
	"net/http"
	"time"

	"logger-manager/internal/models"
	"logger-manager/internal/service"
)

// LogEntryHandler handles HTTP requests for log ingestion and querying.
type LogEntryHandler struct {
	ingestionSvc *service.LogIngestionService
}

// NewLogEntryHandler creates a new LogEntryHandler.
func NewLogEntryHandler(ingestionSvc *service.LogIngestionService) *LogEntryHandler {
	return &LogEntryHandler{ingestionSvc: ingestionSvc}
}

// Ingest handles POST /api/v1/logs
func (h *LogEntryHandler) Ingest(w http.ResponseWriter, r *http.Request) {
	var entry models.LogEntry
	if err := decodeJSON(r, &entry); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.ingestionSvc.IngestEntry(r.Context(), entry); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(w, http.StatusAccepted, map[string]string{"message": "log entry accepted"})
}

// IngestBatch handles POST /api/v1/logs/batch
func (h *LogEntryHandler) IngestBatch(w http.ResponseWriter, r *http.Request) {
	var batch models.LogBatch
	if err := decodeJSON(r, &batch); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.ingestionSvc.IngestBatch(r.Context(), batch); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(w, http.StatusAccepted, map[string]int{"accepted": len(batch.Entries)})
}

// Query handles GET /api/v1/logs
func (h *LogEntryHandler) Query(w http.ResponseWriter, r *http.Request) {
	q := models.LogQuery{
		ServiceName: r.URL.Query().Get("service"),
		Level:       models.LogLevel(r.URL.Query().Get("level")),
		Search:      r.URL.Query().Get("search"),
		TraceID:     r.URL.Query().Get("trace_id"),
		Page:        queryInt(r, "page", 1),
		PageSize:    queryInt(r, "page_size", 50),
	}

	if v := r.URL.Query().Get("start_time"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			q.StartTime = t
		}
	}
	if v := r.URL.Query().Get("end_time"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			q.EndTime = t
		}
	}

	if q.PageSize > 200 {
		q.PageSize = 200
	}

	entries, total, err := h.ingestionSvc.QueryLogs(r.Context(), q)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to query logs")
		return
	}

	respondPaginated(w, entries, q.Page, q.PageSize, total)
}

// Purge handles DELETE /api/v1/logs?older_than_days=30
func (h *LogEntryHandler) Purge(w http.ResponseWriter, r *http.Request) {
	days := queryInt(r, "older_than_days", 30)

	count, err := h.ingestionSvc.PurgeLogs(r.Context(), days)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(w, http.StatusOK, map[string]int64{"purged": count})
}
