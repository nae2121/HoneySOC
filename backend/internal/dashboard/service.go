package dashboard

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"minisoc/backend/internal/alerts"
)

type KeyCount struct {
	Key   string `json:"key"`
	Count int64  `json:"count"`
}

type Summary struct {
	TotalEventsToday     int64          `json:"total_events_today"`
	TotalAlertsToday     int64          `json:"total_alerts_today"`
	OpenAlerts           int64          `json:"open_alerts"`
	CriticalAlerts       int64          `json:"critical_alerts"`
	HighAlerts           int64          `json:"high_alerts"`
	TopSrcIPs            []KeyCount     `json:"top_src_ips"`
	TopUsernames         []KeyCount     `json:"top_usernames"`
	RecentAlerts         []alerts.Alert `json:"recent_alerts"`
	EventCountByType     []KeyCount     `json:"event_count_by_type"`
	AlertCountBySeverity []KeyCount     `json:"alert_count_by_severity"`
}

type Service struct {
	db        *sql.DB
	alertRepo *alerts.Repository
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db, alertRepo: alerts.NewRepository(db)}
}

func (s *Service) Summary(ctx context.Context) (*Summary, error) {
	now := time.Now().UTC()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	totalEventsToday, err := count(ctx, s.db, `SELECT COUNT(*) FROM security_events WHERE timestamp >= $1`, todayStart)
	if err != nil {
		return nil, fmt.Errorf("count events today: %w", err)
	}
	totalAlertsToday, err := count(ctx, s.db, `SELECT COUNT(*) FROM alerts WHERE created_at >= $1`, todayStart)
	if err != nil {
		return nil, fmt.Errorf("count alerts today: %w", err)
	}
	openAlerts, err := count(ctx, s.db, `SELECT COUNT(*) FROM alerts WHERE status = 'open'`)
	if err != nil {
		return nil, fmt.Errorf("count open alerts: %w", err)
	}
	criticalAlerts, err := count(ctx, s.db, `SELECT COUNT(*) FROM alerts WHERE severity = 'critical' AND status IN ('open', 'investigating')`)
	if err != nil {
		return nil, fmt.Errorf("count critical alerts: %w", err)
	}
	highAlerts, err := count(ctx, s.db, `SELECT COUNT(*) FROM alerts WHERE severity = 'high' AND status IN ('open', 'investigating')`)
	if err != nil {
		return nil, fmt.Errorf("count high alerts: %w", err)
	}

	topSrcIPs, err := keyCounts(ctx, s.db, `
		SELECT src_ip::text AS key, COUNT(*) AS count
		FROM security_events
		WHERE src_ip IS NOT NULL
		GROUP BY key
		ORDER BY count DESC, key ASC
		LIMIT 5`)
	if err != nil {
		return nil, fmt.Errorf("top source ips: %w", err)
	}
	topUsernames, err := keyCounts(ctx, s.db, `
		SELECT username AS key, COUNT(*) AS count
		FROM security_events
		WHERE username IS NOT NULL AND username <> ''
		GROUP BY key
		ORDER BY count DESC, key ASC
		LIMIT 5`)
	if err != nil {
		return nil, fmt.Errorf("top usernames: %w", err)
	}
	eventCountByType, err := keyCounts(ctx, s.db, `
		SELECT event_type AS key, COUNT(*) AS count
		FROM security_events
		WHERE timestamp >= $1
		GROUP BY key
		ORDER BY count DESC, key ASC`, todayStart)
	if err != nil {
		return nil, fmt.Errorf("event count by type: %w", err)
	}
	alertCountBySeverity, err := keyCounts(ctx, s.db, `
		SELECT severity AS key, COUNT(*) AS count
		FROM alerts
		WHERE status IN ('open', 'investigating')
		GROUP BY key
		ORDER BY count DESC, key ASC`)
	if err != nil {
		return nil, fmt.Errorf("alert count by severity: %w", err)
	}
	recentAlerts, err := s.alertRepo.List(ctx, alerts.Filter{Limit: 8})
	if err != nil {
		return nil, fmt.Errorf("recent alerts: %w", err)
	}

	return &Summary{
		TotalEventsToday:     totalEventsToday,
		TotalAlertsToday:     totalAlertsToday,
		OpenAlerts:           openAlerts,
		CriticalAlerts:       criticalAlerts,
		HighAlerts:           highAlerts,
		TopSrcIPs:            topSrcIPs,
		TopUsernames:         topUsernames,
		RecentAlerts:         recentAlerts,
		EventCountByType:     eventCountByType,
		AlertCountBySeverity: alertCountBySeverity,
	}, nil
}

func count(ctx context.Context, db *sql.DB, query string, args ...any) (int64, error) {
	var value int64
	if err := db.QueryRowContext(ctx, query, args...).Scan(&value); err != nil {
		return 0, err
	}
	return value, nil
}

func keyCounts(ctx context.Context, db *sql.DB, query string, args ...any) ([]KeyCount, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []KeyCount{}
	for rows.Next() {
		var item KeyCount
		if err := rows.Scan(&item.Key, &item.Count); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
