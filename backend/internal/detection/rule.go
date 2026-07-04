package detection

import (
	"context"
	"time"

	"minisoc/backend/internal/events"
)

type EventHistory interface {
	RecentEventsBySrcIP(ctx context.Context, srcIP, eventType string, from, to time.Time) ([]events.SecurityEvent, error)
}

type Rule struct {
	ID                 string                                                                                                `json:"rule_id"`
	Title              string                                                                                                `json:"title"`
	Description        string                                                                                                `json:"description"`
	Severity           string                                                                                                `json:"severity"`
	MITRETactic        string                                                                                                `json:"mitre_tactic"`
	MITRETechniqueID   string                                                                                                `json:"mitre_technique_id"`
	MITRETechniqueName string                                                                                                `json:"mitre_technique_name"`
	Condition          string                                                                                                `json:"condition"`
	Evaluate           func(ctx context.Context, event events.SecurityEvent, history EventHistory) (*DetectionResult, error) `json:"-"`
}

type DetectionResult struct {
	EventIDs  []int64
	SrcIP     *string
	FirstSeen time.Time
	LastSeen  time.Time
	Summary   string
}

func RuleCatalog() []Rule {
	rules := defaultRules()
	catalog := make([]Rule, 0, len(rules))
	for _, rule := range rules {
		rule.Evaluate = nil
		catalog = append(catalog, rule)
	}
	return catalog
}
