package events

import (
	"encoding/json"
	"time"
)

type SecurityEvent struct {
	ID         int64           `json:"id"`
	Timestamp  time.Time       `json:"timestamp"`
	Source     string          `json:"source"`
	SensorName *string         `json:"sensor_name,omitempty"`
	EventType  string          `json:"event_type"`
	SrcIP      *string         `json:"src_ip,omitempty"`
	DstIP      *string         `json:"dst_ip,omitempty"`
	Username   *string         `json:"username,omitempty"`
	Password   *string         `json:"password,omitempty"`
	Command    *string         `json:"command,omitempty"`
	URL        *string         `json:"url,omitempty"`
	UserAgent  *string         `json:"user_agent,omitempty"`
	StatusCode *int            `json:"status_code,omitempty"`
	SessionID  *string         `json:"session_id,omitempty"`
	Raw        json.RawMessage `json:"raw"`
	CreatedAt  time.Time       `json:"created_at"`
}

type CreateEventRequest struct {
	Timestamp  time.Time       `json:"timestamp" binding:"required"`
	Source     string          `json:"source" binding:"required"`
	SensorName *string         `json:"sensor_name"`
	EventType  string          `json:"event_type" binding:"required"`
	SrcIP      *string         `json:"src_ip"`
	DstIP      *string         `json:"dst_ip"`
	Username   *string         `json:"username"`
	Password   *string         `json:"password"`
	Command    *string         `json:"command"`
	URL        *string         `json:"url"`
	UserAgent  *string         `json:"user_agent"`
	StatusCode *int            `json:"status_code"`
	SessionID  *string         `json:"session_id"`
	Raw        json.RawMessage `json:"raw" binding:"required"`
}

type Filter struct {
	EventType string
	Source    string
	SrcIP     string
	Username  string
	SessionID string
	From      *time.Time
	To        *time.Time
	Limit     int
	Offset    int
}
