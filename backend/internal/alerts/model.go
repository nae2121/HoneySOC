package alerts

import (
	"time"

	"minisoc/backend/internal/events"
)

type Alert struct {
	ID                 int64                  `json:"id"`
	Title              string                 `json:"title"`
	Description        *string                `json:"description,omitempty"`
	Severity           string                 `json:"severity"`
	Status             string                 `json:"status"`
	RuleID             string                 `json:"rule_id"`
	SrcIP              *string                `json:"src_ip,omitempty"`
	EventCount         int                    `json:"event_count"`
	FirstSeen          *time.Time             `json:"first_seen,omitempty"`
	LastSeen           *time.Time             `json:"last_seen,omitempty"`
	MITRETactic        *string                `json:"mitre_tactic,omitempty"`
	MITRETechniqueID   *string                `json:"mitre_technique_id,omitempty"`
	MITRETechniqueName *string                `json:"mitre_technique_name,omitempty"`
	Summary            *string                `json:"summary,omitempty"`
	CreatedAt          time.Time              `json:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at"`
	Events             []events.SecurityEvent `json:"events,omitempty"`
}

type Filter struct {
	Severity string
	Status   string
	SrcIP    string
	RuleID   string
	From     *time.Time
	To       *time.Time
	Limit    int
	Offset   int
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}
