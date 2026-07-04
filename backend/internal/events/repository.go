package events

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, event *SecurityEvent) error {
	if len(event.Raw) == 0 {
		event.Raw = json.RawMessage(`{}`)
	}

	query := `
		INSERT INTO security_events (
			timestamp, source, sensor_name, event_type, src_ip, dst_ip,
			username, password, command, url, user_agent, status_code,
			session_id, raw
		)
		VALUES (
			$1, $2, $3, $4, NULLIF($5, '')::inet, NULLIF($6, '')::inet,
			$7, $8, $9, $10, $11, $12, $13, $14::jsonb
		)
		RETURNING id, created_at`

	return r.db.QueryRowContext(
		ctx,
		query,
		event.Timestamp,
		event.Source,
		nullableString(event.SensorName),
		event.EventType,
		nullableString(event.SrcIP),
		nullableString(event.DstIP),
		nullableString(event.Username),
		nullableString(event.Password),
		nullableString(event.Command),
		nullableString(event.URL),
		nullableString(event.UserAgent),
		nullableInt(event.StatusCode),
		nullableString(event.SessionID),
		string(event.Raw),
	).Scan(&event.ID, &event.CreatedAt)
}

func (r *Repository) List(ctx context.Context, filter Filter) ([]SecurityEvent, error) {
	filter.Limit = normalizeLimit(filter.Limit)
	clauses := []string{"1=1"}
	args := make([]any, 0)

	if filter.EventType != "" {
		args = append(args, filter.EventType)
		clauses = append(clauses, fmt.Sprintf("event_type = $%d", len(args)))
	}
	if filter.Source != "" {
		args = append(args, filter.Source)
		clauses = append(clauses, fmt.Sprintf("source = $%d", len(args)))
	}
	if filter.SrcIP != "" {
		args = append(args, filter.SrcIP)
		clauses = append(clauses, fmt.Sprintf("src_ip = $%d::inet", len(args)))
	}
	if filter.Username != "" {
		args = append(args, filter.Username)
		clauses = append(clauses, fmt.Sprintf("username = $%d", len(args)))
	}
	if filter.SessionID != "" {
		args = append(args, filter.SessionID)
		clauses = append(clauses, fmt.Sprintf("session_id = $%d", len(args)))
	}
	if filter.From != nil {
		args = append(args, *filter.From)
		clauses = append(clauses, fmt.Sprintf("timestamp >= $%d", len(args)))
	}
	if filter.To != nil {
		args = append(args, *filter.To)
		clauses = append(clauses, fmt.Sprintf("timestamp <= $%d", len(args)))
	}

	args = append(args, filter.Limit)
	limitPlaceholder := len(args)
	args = append(args, filter.Offset)
	offsetPlaceholder := len(args)

	query := fmt.Sprintf(`
		SELECT id, timestamp, source, sensor_name, event_type, src_ip::text, dst_ip::text,
		       username, password, command, url, user_agent, status_code, session_id,
		       raw, created_at
		FROM security_events
		WHERE %s
		ORDER BY timestamp DESC, id DESC
		LIMIT $%d OFFSET $%d`,
		strings.Join(clauses, " AND "),
		limitPlaceholder,
		offsetPlaceholder,
	)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanEvents(rows)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*SecurityEvent, error) {
	query := `
		SELECT id, timestamp, source, sensor_name, event_type, src_ip::text, dst_ip::text,
		       username, password, command, url, user_agent, status_code, session_id,
		       raw, created_at
		FROM security_events
		WHERE id = $1`

	rows, err := r.db.QueryContext(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events, err := scanEvents(rows)
	if err != nil {
		return nil, err
	}
	if len(events) == 0 {
		return nil, sql.ErrNoRows
	}
	return &events[0], nil
}

func (r *Repository) RecentEventsBySrcIP(ctx context.Context, srcIP, eventType string, from, to time.Time) ([]SecurityEvent, error) {
	query := `
		SELECT id, timestamp, source, sensor_name, event_type, src_ip::text, dst_ip::text,
		       username, password, command, url, user_agent, status_code, session_id,
		       raw, created_at
		FROM security_events
		WHERE src_ip = $1::inet
		  AND event_type = $2
		  AND timestamp >= $3
		  AND timestamp <= $4
		ORDER BY timestamp ASC, id ASC`

	rows, err := r.db.QueryContext(ctx, query, srcIP, eventType, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanEvents(rows)
}

func scanEvents(rows *sql.Rows) ([]SecurityEvent, error) {
	out := []SecurityEvent{}
	for rows.Next() {
		var event SecurityEvent
		var sensorName, srcIP, dstIP, username, password, command, url, userAgent, sessionID sql.NullString
		var statusCode sql.NullInt64
		var raw []byte

		if err := rows.Scan(
			&event.ID,
			&event.Timestamp,
			&event.Source,
			&sensorName,
			&event.EventType,
			&srcIP,
			&dstIP,
			&username,
			&password,
			&command,
			&url,
			&userAgent,
			&statusCode,
			&sessionID,
			&raw,
			&event.CreatedAt,
		); err != nil {
			return nil, err
		}

		event.SensorName = stringPtr(sensorName)
		event.SrcIP = stringPtr(srcIP)
		event.DstIP = stringPtr(dstIP)
		event.Username = stringPtr(username)
		event.Password = stringPtr(password)
		event.Command = stringPtr(command)
		event.URL = stringPtr(url)
		event.UserAgent = stringPtr(userAgent)
		event.StatusCode = intPtr(statusCode)
		event.SessionID = stringPtr(sessionID)
		event.Raw = json.RawMessage(raw)
		out = append(out, event)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func nullableString(value *string) any {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	return strings.TrimSpace(*value)
}

func nullableInt(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

func stringPtr(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func intPtr(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	asInt := int(value.Int64)
	return &asInt
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return 100
	}
	if limit > 500 {
		return 500
	}
	return limit
}
