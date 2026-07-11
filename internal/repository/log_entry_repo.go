package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"logger-manager/internal/models"
)

// LogEntryRepository handles log_entries table operations.
type LogEntryRepository struct {
	pool *pgxpool.Pool
}

// NewLogEntryRepository creates a new LogEntryRepository.
func NewLogEntryRepository(pool *pgxpool.Pool) *LogEntryRepository {
	return &LogEntryRepository{pool: pool}
}

// Insert stores a single log entry.
func (r *LogEntryRepository) Insert(ctx context.Context, entry *models.LogEntry) error {
	fieldsJSON, _ := json.Marshal(entry.Fields)
	query := `INSERT INTO log_entries
		(id, service_name, level, message, timestamp, caller, stack_trace,
		 trace_id, span_id, fields, hostname)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`

	_, err := r.pool.Exec(ctx, query,
		entry.ID, entry.ServiceName, entry.Level, entry.Message, entry.Timestamp,
		entry.Caller, entry.StackTrace, entry.TraceID, entry.SpanID,
		fieldsJSON, entry.Hostname)
	return err
}

// InsertBatch stores multiple log entries in a transaction.
func (r *LogEntryRepository) InsertBatch(ctx context.Context, entries []models.LogEntry) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for i := range entries {
		fieldsJSON, _ := json.Marshal(entries[i].Fields)
		_, err := tx.Exec(ctx,
			`INSERT INTO log_entries
			 (id, service_name, level, message, timestamp, caller, stack_trace,
			  trace_id, span_id, fields, hostname)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
			entries[i].ID, entries[i].ServiceName, entries[i].Level,
			entries[i].Message, entries[i].Timestamp,
			entries[i].Caller, entries[i].StackTrace,
			entries[i].TraceID, entries[i].SpanID,
			fieldsJSON, entries[i].Hostname)
		if err != nil {
			return fmt.Errorf("insert entry %d: %w", i, err)
		}
	}

	return tx.Commit(ctx)
}

// Query retrieves log entries based on filters.
func (r *LogEntryRepository) Query(ctx context.Context, q models.LogQuery) ([]models.LogEntry, int64, error) {
	// Build WHERE clause dynamically.
	where := "WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if q.ServiceName != "" {
		where += fmt.Sprintf(" AND service_name = $%d", argIdx)
		args = append(args, q.ServiceName)
		argIdx++
	}
	if q.Level != "" {
		where += fmt.Sprintf(" AND level = $%d", argIdx)
		args = append(args, q.Level)
		argIdx++
	}
	if !q.StartTime.IsZero() {
		where += fmt.Sprintf(" AND timestamp >= $%d", argIdx)
		args = append(args, q.StartTime)
		argIdx++
	}
	if !q.EndTime.IsZero() {
		where += fmt.Sprintf(" AND timestamp <= $%d", argIdx)
		args = append(args, q.EndTime)
		argIdx++
	}
	if q.TraceID != "" {
		where += fmt.Sprintf(" AND trace_id = $%d", argIdx)
		args = append(args, q.TraceID)
		argIdx++
	}
	if q.Search != "" {
		where += fmt.Sprintf(" AND message ILIKE $%d", argIdx)
		args = append(args, "%"+q.Search+"%")
		argIdx++
	}

	// Count total.
	var total int64
	countQuery := "SELECT COUNT(*) FROM log_entries " + where
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Fetch page.
	if q.PageSize <= 0 {
		q.PageSize = 50
	}
	if q.Page <= 0 {
		q.Page = 1
	}
	offset := (q.Page - 1) * q.PageSize

	dataQuery := fmt.Sprintf(
		`SELECT id, service_name, level, message, timestamp, caller, stack_trace,
		 trace_id, span_id, fields, hostname
		 FROM log_entries %s ORDER BY timestamp DESC LIMIT $%d OFFSET $%d`,
		where, argIdx, argIdx+1)
	args = append(args, q.PageSize, offset)

	rows, err := r.pool.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var entries []models.LogEntry
	for rows.Next() {
		var e models.LogEntry
		var fieldsJSON []byte
		if err := rows.Scan(&e.ID, &e.ServiceName, &e.Level, &e.Message,
			&e.Timestamp, &e.Caller, &e.StackTrace,
			&e.TraceID, &e.SpanID, &fieldsJSON, &e.Hostname); err != nil {
			return nil, 0, err
		}
		if fieldsJSON != nil {
			_ = json.Unmarshal(fieldsJSON, &e.Fields)
		}
		entries = append(entries, e)
	}
	return entries, total, nil
}

// PurgeOlderThan deletes log entries older than the given number of days.
func (r *LogEntryRepository) PurgeOlderThan(ctx context.Context, days int) (int64, error) {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM log_entries WHERE timestamp < NOW() - ($1 || ' days')::INTERVAL`, days)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
