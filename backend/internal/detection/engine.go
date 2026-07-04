package detection

import (
	"context"
	"fmt"
	"time"

	"minisoc/backend/internal/alerts"
	"minisoc/backend/internal/events"
)

type AlertStore interface {
	FindOpenRecent(ctx context.Context, ruleID, srcIP string, since time.Time) (*alerts.Alert, bool, error)
	CreateWithEvents(ctx context.Context, alert *alerts.Alert, eventIDs []int64) error
	AppendEvents(ctx context.Context, alertID int64, eventIDs []int64) error
}

type Engine struct {
	history EventHistory
	alerts  AlertStore
	rules   []Rule
}

func NewEngine(history EventHistory, alerts AlertStore) *Engine {
	return &Engine{
		history: history,
		alerts:  alerts,
		rules:   defaultRules(),
	}
}

func (e *Engine) EvaluateEvent(ctx context.Context, event events.SecurityEvent) error {
	for _, rule := range e.rules {
		result, err := rule.Evaluate(ctx, event, e.history)
		if err != nil {
			return fmt.Errorf("%s: %w", rule.ID, err)
		}
		if result == nil {
			continue
		}
		if err := e.upsertAlert(ctx, rule, result); err != nil {
			return fmt.Errorf("%s: %w", rule.ID, err)
		}
	}
	return nil
}

func (e *Engine) upsertAlert(ctx context.Context, rule Rule, result *DetectionResult) error {
	if result.SrcIP == nil || *result.SrcIP == "" {
		return nil
	}

	existing, ok, err := e.alerts.FindOpenRecent(ctx, rule.ID, *result.SrcIP, result.LastSeen.Add(-10*time.Minute))
	if err != nil {
		return err
	}
	if ok {
		return e.alerts.AppendEvents(ctx, existing.ID, result.EventIDs)
	}

	alert := &alerts.Alert{
		Title:              rule.Title,
		Description:        stringValue(rule.Description),
		Severity:           rule.Severity,
		Status:             "open",
		RuleID:             rule.ID,
		SrcIP:              result.SrcIP,
		FirstSeen:          &result.FirstSeen,
		LastSeen:           &result.LastSeen,
		MITRETactic:        stringValue(rule.MITRETactic),
		MITRETechniqueID:   stringValue(rule.MITRETechniqueID),
		MITRETechniqueName: stringValue(rule.MITRETechniqueName),
		Summary:            stringValue(result.Summary),
	}
	return e.alerts.CreateWithEvents(ctx, alert, result.EventIDs)
}

func stringValue(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
