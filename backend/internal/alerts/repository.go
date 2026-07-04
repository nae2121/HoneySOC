package alerts

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"minisoc/backend/internal/events"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateWithEvents(ctx context.Context, alert *Alert, eventIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer rollbackQuietly(tx)

	query := `
		INSERT INTO alerts (
			title, description, severity, status, rule_id, src_ip, event_count,
			first_seen, last_seen, mitre_tactic, mitre_technique_id,
			mitre_technique_name, summary
		)
		VALUES (
			$1, $2, $3, $4, $5, NULLIF($6, '')::inet, 0,
			$7, $8, $9, $10, $11, $12
		)
		RETURNING id, created_at, updated_at`

	if alert.Status == "" {
		alert.Status = "open"
	}

	if err := tx.QueryRowContext(
		ctx,
		query,
		alert.Title,
		nullableString(alert.Description),
		alert.Severity,
		alert.Status,
		alert.RuleID,
		nullableString(alert.SrcIP),
		nullableTime(alert.FirstSeen),
		nullableTime(alert.LastSeen),
		nullableString(alert.MITRETactic),
		nullableString(alert.MITRETechniqueID),
		nullableString(alert.MITRETechniqueName),
		nullableString(alert.Summary),
	).Scan(&alert.ID, &alert.CreatedAt, &alert.UpdatedAt); err != nil {
		return err
	}

	if err := attachEvents(ctx, tx, alert.ID, eventIDs); err != nil {
		return err
	}
	if err := refreshAlertAggregation(ctx, tx, alert.ID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (r *Repository) AppendEvents(ctx context.Context, alertID int64, eventIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer rollbackQuietly(tx)

	if err := attachEvents(ctx, tx, alertID, eventIDs); err != nil {
		return err
	}
	if err := refreshAlertAggregation(ctx, tx, alertID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) FindOpenRecent(ctx context.Context, ruleID, srcIP string, since time.Time) (*Alert, bool, error) {
	query := `
		SELECT id, title, description, severity, status, rule_id, src_ip::text,
		       event_count, first_seen, last_seen, mitre_tactic, mitre_technique_id,
		       mitre_technique_name, summary, created_at, updated_at
		FROM alerts
		WHERE rule_id = $1
		  AND status = 'open'
		  AND src_ip = $2::inet
		  AND last_seen >= $3
		ORDER BY last_seen DESC, id DESC
		LIMIT 1`

	rows, err := r.db.QueryContext(ctx, query, ruleID, srcIP, since)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	alerts, err := scanAlerts(rows)
	if err != nil {
		return nil, false, err
	}
	if len(alerts) == 0 {
		return nil, false, nil
	}
	return &alerts[0], true, nil
}

func (r *Repository) List(ctx context.Context, filter Filter) ([]Alert, error) {
	filter.Limit = normalizeLimit(filter.Limit)
	clauses := []string{"1=1"}
	args := make([]any, 0)

	if filter.Severity != "" {
		args = append(args, filter.Severity)
		clauses = append(clauses, fmt.Sprintf("severity = $%d", len(args)))
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		clauses = append(clauses, fmt.Sprintf("status = $%d", len(args)))
	}
	if filter.SrcIP != "" {
		args = append(args, filter.SrcIP)
		clauses = append(clauses, fmt.Sprintf("src_ip = $%d::inet", len(args)))
	}
	if filter.RuleID != "" {
		args = append(args, filter.RuleID)
		clauses = append(clauses, fmt.Sprintf("rule_id = $%d", len(args)))
	}
	if filter.From != nil {
		args = append(args, *filter.From)
		clauses = append(clauses, fmt.Sprintf("created_at >= $%d", len(args)))
	}
	if filter.To != nil {
		args = append(args, *filter.To)
		clauses = append(clauses, fmt.Sprintf("created_at <= $%d", len(args)))
	}

	args = append(args, filter.Limit)
	limitPlaceholder := len(args)
	args = append(args, filter.Offset)
	offsetPlaceholder := len(args)

	query := fmt.Sprintf(`
		SELECT id, title, description, severity, status, rule_id, src_ip::text,
		       event_count, first_seen, last_seen, mitre_tactic, mitre_technique_id,
		       mitre_technique_name, summary, created_at, updated_at
		FROM alerts
		WHERE %s
		ORDER BY updated_at DESC, created_at DESC, id DESC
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
	return scanAlerts(rows)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Alert, error) {
	alertQuery := `
		SELECT id, title, description, severity, status, rule_id, src_ip::text,
		       event_count, first_seen, last_seen, mitre_tactic, mitre_technique_id,
		       mitre_technique_name, summary, created_at, updated_at
		FROM alerts
		WHERE id = $1`

	rows, err := r.db.QueryContext(ctx, alertQuery, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	alerts, err := scanAlerts(rows)
	if err != nil {
		return nil, err
	}
	if len(alerts) == 0 {
		return nil, sql.ErrNoRows
	}
	alert := alerts[0]

	eventQuery := `
		SELECT se.id, se.timestamp, se.source, se.sensor_name, se.event_type,
		       se.src_ip::text, se.dst_ip::text, se.username, se.password,
		       se.command, se.url, se.user_agent, se.status_code, se.session_id,
		       se.raw, se.created_at
		FROM security_events se
		INNER JOIN alert_events ae ON ae.event_id = se.id
		WHERE ae.alert_id = $1
		ORDER BY se.timestamp ASC, se.id ASC`

	eventRows, err := r.db.QueryContext(ctx, eventQuery, id)
	if err != nil {
		return nil, err
	}
	defer eventRows.Close()

	relatedEvents, err := scanRelatedEvents(eventRows)
	if err != nil {
		return nil, err
	}
	alert.Events = relatedEvents
	return &alert, nil
}

func (r *Repository) UpdateStatus(ctx context.Context, id int64, status string) (*Alert, error) {
	query := `
		UPDATE alerts
		SET status = $1
		WHERE id = $2
		RETURNING id, title, description, severity, status, rule_id, src_ip::text,
		          event_count, first_seen, last_seen, mitre_tactic, mitre_technique_id,
		          mitre_technique_name, summary, created_at, updated_at`

	rows, err := r.db.QueryContext(ctx, query, status, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	alerts, err := scanAlerts(rows)
	if err != nil {
		return nil, err
	}
	if len(alerts) == 0 {
		return nil, sql.ErrNoRows
	}
	return &alerts[0], nil
}

func attachEvents(ctx context.Context, tx *sql.Tx, alertID int64, eventIDs []int64) error {
	for _, eventID := range eventIDs {
		if eventID <= 0 {
			continue
		}
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO alert_events(alert_id, event_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			alertID,
			eventID,
		); err != nil {
			return err
		}
	}
	return nil
}

func refreshAlertAggregation(ctx context.Context, tx *sql.Tx, alertID int64) error {
	_, err := tx.ExecContext(
		ctx,
		`
		UPDATE alerts
		SET event_count = (
		        SELECT COUNT(*)::int FROM alert_events WHERE alert_id = $1
		    ),
		    first_seen = (
		        SELECT MIN(se.timestamp)
		        FROM security_events se
		        INNER JOIN alert_events ae ON ae.event_id = se.id
		        WHERE ae.alert_id = $1
		    ),
		    last_seen = (
		        SELECT MAX(se.timestamp)
		        FROM security_events se
		        INNER JOIN alert_events ae ON ae.event_id = se.id
		        WHERE ae.alert_id = $1
		    )
		WHERE id = $1`,
		alertID,
	)
	return err
}

func scanAlerts(rows *sql.Rows) ([]Alert, error) {
	out := []Alert{}
	for rows.Next() {
		var alert Alert
		var description, srcIP, tactic, techniqueID, techniqueName, summary sql.NullString
		var firstSeen, lastSeen sql.NullTime
		if err := rows.Scan(
			&alert.ID,
			&alert.Title,
			&description,
			&alert.Severity,
			&alert.Status,
			&alert.RuleID,
			&srcIP,
			&alert.EventCount,
			&firstSeen,
			&lastSeen,
			&tactic,
			&techniqueID,
			&techniqueName,
			&summary,
			&alert.CreatedAt,
			&alert.UpdatedAt,
		); err != nil {
			return nil, err
		}
		alert.Description = stringPtr(description)
		alert.SrcIP = stringPtr(srcIP)
		alert.FirstSeen = timePtr(firstSeen)
		alert.LastSeen = timePtr(lastSeen)
		alert.MITRETactic = stringPtr(tactic)
		alert.MITRETechniqueID = stringPtr(techniqueID)
		alert.MITRETechniqueName = stringPtr(techniqueName)
		alert.Summary = stringPtr(summary)
		out = append(out, alert)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func scanRelatedEvents(rows *sql.Rows) ([]events.SecurityEvent, error) {
	out := []events.SecurityEvent{}
	for rows.Next() {
		var event events.SecurityEvent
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

func rollbackQuietly(tx *sql.Tx) {
	_ = tx.Rollback()
}

func nullableString(value *string) any {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	return strings.TrimSpace(*value)
}

func nullableTime(value *time.Time) any {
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

func timePtr(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	return &value.Time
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
