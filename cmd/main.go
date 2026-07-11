package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"logger-manager/internal/collector"
	"logger-manager/internal/config"
	"logger-manager/internal/database"
	"logger-manager/internal/fluentd"
	"logger-manager/internal/handler"
	"logger-manager/internal/kafka"
	"logger-manager/internal/repository"
	"logger-manager/internal/router"
	"logger-manager/internal/service"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Connect to PostgreSQL.
	db, err := database.NewPostgresDB(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Kafka producer.
	kafkaProducer := kafka.NewProducer(cfg.Kafka)
	defer func() { _ = kafkaProducer.Close() }()

	// Initialize Fluentd forwarder.
	fluentdFwd := fluentd.NewForwarder(cfg.Fluentd)
	if err := fluentdFwd.Start(ctx); err != nil {
		log.Printf("fluentd forwarder start warning: %v", err)
	}
	defer func() { _ = fluentdFwd.Close() }()

	// Initialize repositories.
	configRepo := repository.NewLogConfigRepository(db.Pool)
	entryRepo := repository.NewLogEntryRepository(db.Pool)
	registryRepo := repository.NewServiceRegistryRepository(db.Pool)
	jobRepo := repository.NewCollectionJobRepository(db.Pool)

	// Initialize services.
	configSvc := service.NewLogConfigService(configRepo, kafkaProducer, cfg.Kafka)
	ingestionSvc := service.NewLogIngestionService(entryRepo, fluentdFwd, kafkaProducer, cfg.Kafka)
	registrySvc := service.NewServiceRegistryService(registryRepo)

	// Initialize collector.
	logCollector := collector.NewCollector(cfg.Collector, registryRepo, jobRepo)

	// Initialize handlers.
	configHandler := handler.NewLogConfigHandler(configSvc)
	entryHandler := handler.NewLogEntryHandler(ingestionSvc)
	registryHandler := handler.NewServiceRegistryHandler(registrySvc)
	collectorHandler := handler.NewCollectorHandler(logCollector)
	healthHandler := handler.NewHealthHandler()

	// Build router.
	r := router.NewRouter(configHandler, entryHandler, registryHandler, collectorHandler, healthHandler)

	// Start Kafka log consumer.
	ingestionSvc.StartKafkaConsumer(ctx, cfg.Kafka)
	defer ingestionSvc.StopKafkaConsumer()

	// Start background goroutines.

	// Stale service detection.
	go func() {
		ticker := time.NewTicker(2 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				registrySvc.MarkStaleOffline(ctx, 5*time.Minute)
			}
		}
	}()

	// Old log purge.
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				count, err := ingestionSvc.PurgeLogs(ctx, 30)
				if err != nil {
					log.Printf("log purge error: %v", err)
				} else if count > 0 {
					log.Printf("purged %d old log entries", count)
				}
				logCollector.CleanupOldCollections()
			}
		}
	}()

	// Start HTTP server.
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	go func() {
		log.Printf("logger-manager service listening on :%s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down logger-manager...")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	log.Println("logger-manager stopped")
}
