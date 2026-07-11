# Logger Manager

Centralized log management microservice for collecting, routing, querying, and archiving logs from all microservices in the PLATFORMX platform.

## Architecture

```
┌──────────────┐     ┌──────────────────┐     ┌──────────┐
│ Microservices│────▶│  Logger Manager   │────▶│ Fluentd  │──▶ Central Log Server
│ (producers)  │     │                   │     └──────────┘
└──────────────┘     │ ┌──────────────┐  │
     Kafka ─────────▶│ │ Ingestion    │  │     ┌──────────┐
                     │ │ Service      │──┼────▶│PostgreSQL│
                     │ └──────────────┘  │     └──────────┘
                     │ ┌──────────────┐  │
         HTTP ──────▶│ │ Config API   │  │
                     │ └──────────────┘  │
                     │ ┌──────────────┐  │
         HTTP ──────▶│ │ Collector    │  │
                     │ └──────────────┘  │
                     └──────────────────┘
```

## Features

- **Dual logging backend** — zerolog (high-performance structured) or logrus (feature-rich) per service
- **Centralized ingestion** — accepts logs via Kafka or HTTP, stores in PostgreSQL
- **Fluentd forwarding** — relays logs to a Fluentd instance for centralized log shipping
- **Per-service configuration** — custom log level, format (JSON/text/console), output paths, caller info, custom fields
- **Log querying** — filter by service, level, time range, trace ID, full-text search with pagination
- **Service registry** — microservices self-register with heartbeat; stale services auto-marked offline
- **Log collection** — on-demand collection from running services via HTTP or file paths, with tar.gz packaging
- **Kafka-driven** — config changes broadcast to all services; log ingestion via Kafka consumer
- **Background maintenance** — automatic purge of old logs, stale service detection, collection cleanup

## Project Structure

```
logger-manager/
├── cmd/main.go                          # Entry point
├── internal/
│   ├── config/config.go                 # Environment-based configuration
│   ├── database/postgres.go             # PostgreSQL connection + migrations
│   ├── engine/
│   │   ├── logger.go                    # Logger interface
│   │   ├── zerolog_engine.go            # zerolog implementation
│   │   └── logrus_engine.go             # logrus implementation
│   ├── fluentd/forwarder.go             # TCP forwarder to Fluentd
│   ├── kafka/kafka.go                   # Kafka producer + consumer
│   ├── models/
│   │   ├── log_config.go                # Log configuration model
│   │   ├── log_entry.go                 # Log entry + query models
│   │   ├── service_info.go              # Service registry + collection job models
│   │   └── common.go                    # Shared response types
│   ├── repository/
│   │   ├── log_config_repo.go           # Config CRUD
│   │   ├── log_entry_repo.go            # Log storage + query
│   │   ├── service_registry_repo.go     # Service registry ops
│   │   └── collection_job_repo.go       # Collection job tracking
│   ├── service/
│   │   ├── log_config_service.go        # Config business logic
│   │   ├── log_ingestion_service.go     # Ingestion + Kafka consumer
│   │   └── service_registry_service.go  # Registry business logic
│   ├── collector/collector.go           # Log collection engine
│   ├── handler/
│   │   ├── helpers.go                   # Response utilities
│   │   ├── log_config_handler.go        # Config endpoints
│   │   ├── log_entry_handler.go         # Log endpoints
│   │   ├── service_handler.go           # Registry + collector endpoints
│   │   └── health_handler.go            # Health check
│   ├── middleware/middleware.go          # CORS, logging, content-type
│   └── router/router.go                # Route wiring
├── scripts/collect_logs.sh              # CLI collection tool
├── deploy/fluentd/fluent.conf           # Fluentd config
├── Dockerfile
├── Makefile
├── docker-compose.yml
└── go.mod
```

## API Reference

### Health

| Method | Path     | Description    |
|--------|----------|----------------|
| GET    | /health  | Service health |
| GET    | /ready   | Readiness      |

### Log Configuration

| Method | Path                              | Description                    |
|--------|-----------------------------------|--------------------------------|
| POST   | /api/v1/log-configs               | Create config for a service    |
| GET    | /api/v1/log-configs               | List all configs (paginated)   |
| GET    | /api/v1/log-configs/{id}          | Get config by ID               |
| GET    | /api/v1/log-configs/service/{name}| Get config by service name     |
| PUT    | /api/v1/log-configs/{id}          | Update config                  |
| DELETE | /api/v1/log-configs/{id}          | Delete config                  |

### Log Ingestion & Query

| Method | Path                 | Description                               |
|--------|----------------------|-------------------------------------------|
| POST   | /api/v1/logs         | Ingest a single log entry                 |
| POST   | /api/v1/logs/batch   | Ingest a batch of log entries             |
| GET    | /api/v1/logs         | Query logs (filters: service, level, time, trace_id, search) |
| DELETE | /api/v1/logs         | Purge logs older than N days              |

### Service Registry

| Method | Path                                | Description            |
|--------|-------------------------------------|------------------------|
| POST   | /api/v1/services                    | Register a service     |
| GET    | /api/v1/services                    | List all services      |
| POST   | /api/v1/services/{name}/heartbeat   | Send heartbeat         |
| DELETE | /api/v1/services/{name}             | Deregister a service   |

### Log Collection

| Method | Path                  | Description              |
|--------|-----------------------|--------------------------|
| POST   | /api/v1/collect       | Start a collection job   |
| GET    | /api/v1/collect       | List recent jobs         |
| GET    | /api/v1/collect/{id}  | Get job status           |

## Configuration

All settings are loaded from environment variables:

| Variable             | Default               | Description                           |
|----------------------|-----------------------|---------------------------------------|
| SERVER_PORT          | 8090                  | HTTP listen port                      |
| SERVER_READ_TIMEOUT  | 30s                   | HTTP read timeout                     |
| SERVER_WRITE_TIMEOUT | 30s                   | HTTP write timeout                    |
| DB_HOST              | localhost             | PostgreSQL host                       |
| DB_PORT              | 5432                  | PostgreSQL port                       |
| DB_USER              | loggermgr             | PostgreSQL user                       |
| DB_PASSWORD          | loggermgr_pass        | PostgreSQL password                   |
| DB_NAME              | loggermanager         | PostgreSQL database                   |
| DB_MAX_CONNS         | 20                    | Max DB connections                    |
| KAFKA_BROKERS        | localhost:9092        | Kafka brokers (comma-separated)       |
| KAFKA_LOG_TOPIC      | logmgr.logs           | Topic for log ingestion               |
| KAFKA_CONFIG_TOPIC   | logmgr.config-changes | Topic for config change broadcasts    |
| KAFKA_COLLECT_CMD    | logmgr.collect-cmd    | Topic for collection commands         |
| KAFKA_COLLECT_REPLY  | logmgr.collect-reply  | Topic for collection replies          |
| FLUENTD_ENABLED      | false                 | Enable Fluentd forwarding             |
| FLUENTD_HOST         | localhost             | Fluentd host                          |
| FLUENTD_PORT         | 24224                 | Fluentd port                          |
| FLUENTD_BUFFER_SIZE  | 1000                  | Fluentd send buffer size              |
| FLUENTD_FLUSH_SEC    | 5                     | Fluentd flush interval (seconds)      |
| FLUENTD_MAX_RETRIES  | 3                     | Fluentd reconnect max retries         |
| COLLECTOR_OUTPUT_DIR | /var/log/logger-manager/collected | Collection output dir     |
| COLLECTOR_TEMP_DIR   | /tmp/logger-manager   | Collection temp dir                   |
| COLLECTOR_CONCURRENT | 5                     | Max concurrent collections            |
| COLLECTOR_TIMEOUT    | 30s                   | Per-service collection timeout        |
| COLLECTOR_RETENTION  | 7                     | Days to retain collection outputs     |

## Quick Start

```bash
# Build and run locally
make build
make run

# Run with Docker Compose (includes Postgres, Kafka, Fluentd)
docker-compose up -d

# Register a service
curl -X POST http://localhost:8090/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{"name":"myapp","host":"10.0.0.5","port":8080,"log_paths":["/var/log/myapp/*.log"]}'

# Create a log config for it
curl -X POST http://localhost:8090/api/v1/log-configs \
  -H "Content-Type: application/json" \
  -d '{"service_name":"myapp","backend":"zerolog","level":"info","format":"json","fluentd_enabled":true}'

# Send a log entry
curl -X POST http://localhost:8090/api/v1/logs \
  -H "Content-Type: application/json" \
  -d '{"service_name":"myapp","level":"info","message":"hello from myapp","fields":{"request_id":"abc"}}'

# Query logs
curl "http://localhost:8090/api/v1/logs?service=myapp&level=error&page=1&page_size=20"

# Start a log collection job
./scripts/collect_logs.sh start --services myapp --compress

# Check collection status
./scripts/collect_logs.sh status --id <job-id>
```

## Kafka Integration

Services publish logs to `logmgr.logs` topic. The logger-manager consumes them, stores in PostgreSQL, and optionally forwards to Fluentd.

Config changes are broadcast on `logmgr.config-changes` so services can dynamically update their logging settings.

## Fluentd Integration

When enabled, every ingested log entry is also forwarded to Fluentd via TCP using the JSON line protocol `[tag, timestamp, record]`. The included `deploy/fluentd/fluent.conf` routes logs to per-service files.

## Log Collection Script

The `scripts/collect_logs.sh` CLI tool triggers log collection:

```bash
# Collect from all online services
./scripts/collect_logs.sh start

# Collect from specific services with time range
./scripts/collect_logs.sh start --services svc1,svc2 --from 2024-01-01T00:00:00Z

# List recent jobs
./scripts/collect_logs.sh list
```

## Build

```bash
make build        # Build binary
make test         # Run tests
make lint         # Run linter
make docker-build # Build Docker image
make clean        # Clean build artifacts
```
