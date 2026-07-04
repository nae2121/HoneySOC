package events

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type Detector interface {
	EvaluateEvent(ctx context.Context, event SecurityEvent) error
}

type Service struct {
	repo     *Repository
	detector Detector
}

func NewService(repo *Repository, detector Detector) *Service {
	return &Service{repo: repo, detector: detector}
}

func (s *Service) Create(ctx context.Context, req CreateEventRequest) (*SecurityEvent, error) {
	if strings.TrimSpace(req.Source) == "" {
		return nil, errors.New("source is required")
	}
	if strings.TrimSpace(req.EventType) == "" {
		return nil, errors.New("event_type is required")
	}
	if !json.Valid(req.Raw) {
		return nil, errors.New("raw must be valid JSON")
	}

	event := &SecurityEvent{
		Timestamp:  req.Timestamp,
		Source:     strings.TrimSpace(req.Source),
		SensorName: cleanString(req.SensorName),
		EventType:  strings.TrimSpace(req.EventType),
		SrcIP:      cleanString(req.SrcIP),
		DstIP:      cleanString(req.DstIP),
		Username:   cleanString(req.Username),
		Password:   cleanString(req.Password),
		Command:    cleanString(req.Command),
		URL:        cleanString(req.URL),
		UserAgent:  cleanString(req.UserAgent),
		StatusCode: req.StatusCode,
		SessionID:  cleanString(req.SessionID),
		Raw:        req.Raw,
	}

	if err := s.repo.Create(ctx, event); err != nil {
		return nil, fmt.Errorf("store event: %w", err)
	}
	if s.detector != nil {
		if err := s.detector.EvaluateEvent(ctx, *event); err != nil {
			return nil, fmt.Errorf("evaluate detection rules: %w", err)
		}
	}
	return event, nil
}

func (s *Service) List(ctx context.Context, filter Filter) ([]SecurityEvent, error) {
	return s.repo.List(ctx, filter)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*SecurityEvent, error) {
	event, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("get event: %w", err)
	}
	return event, nil
}

func cleanString(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
