package router

import (
	"github.com/gorilla/mux"

	"logger-manager/internal/handler"
	"logger-manager/internal/middleware"
)

// NewRouter wires up all routes with middleware.
func NewRouter(
	configHandler *handler.LogConfigHandler,
	entryHandler *handler.LogEntryHandler,
	registryHandler *handler.ServiceRegistryHandler,
	collectorHandler *handler.CollectorHandler,
	healthHandler *handler.HealthHandler,
) *mux.Router {
	r := mux.NewRouter()

	// Global middleware.
	r.Use(middleware.CORS)
	r.Use(middleware.ContentTypeJSON)
	r.Use(middleware.RequestLogger)

	// Health endpoints.
	r.HandleFunc("/health", healthHandler.Health).Methods("GET")
	r.HandleFunc("/ready", healthHandler.Ready).Methods("GET")

	api := r.PathPrefix("/api/v1").Subrouter()

	// --- Log Config routes ---
	api.HandleFunc("/log-configs", configHandler.Create).Methods("POST")
	api.HandleFunc("/log-configs", configHandler.List).Methods("GET")
	api.HandleFunc("/log-configs/{id}", configHandler.Get).Methods("GET")
	api.HandleFunc("/log-configs/service/{name}", configHandler.GetByService).Methods("GET")
	api.HandleFunc("/log-configs/{id}", configHandler.Update).Methods("PUT")
	api.HandleFunc("/log-configs/{id}", configHandler.Delete).Methods("DELETE")

	// --- Log Entry routes ---
	api.HandleFunc("/logs", entryHandler.Ingest).Methods("POST")
	api.HandleFunc("/logs/batch", entryHandler.IngestBatch).Methods("POST")
	api.HandleFunc("/logs", entryHandler.Query).Methods("GET")
	api.HandleFunc("/logs", entryHandler.Purge).Methods("DELETE")

	// --- Service Registry routes ---
	api.HandleFunc("/services", registryHandler.Register).Methods("POST")
	api.HandleFunc("/services", registryHandler.List).Methods("GET")
	api.HandleFunc("/services/{name}/heartbeat", registryHandler.Heartbeat).Methods("POST")
	api.HandleFunc("/services/{name}", registryHandler.Deregister).Methods("DELETE")

	// --- Log Collection routes ---
	api.HandleFunc("/collect", collectorHandler.StartJob).Methods("POST")
	api.HandleFunc("/collect", collectorHandler.ListJobs).Methods("GET")
	api.HandleFunc("/collect/{id}", collectorHandler.GetJob).Methods("GET")

	return r
}
