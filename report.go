package fastbi

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
)


type ReportRun struct {
	ID          string         `json:"id"`
	CreatedAt   string         `json:"created_at"`
	Stage       string         `json:"stage"`
	Status      string         `json:"status"`
	TemplateName string        `json:"template_name,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}


type CreateRunRequest struct {
	TemplateName     string         `json:"template_name"`
	OrganizationName string         `json:"organization_name"`
	Parameters       map[string]any `json:"parameters,omitempty"`
}


type TransitionRunRequest struct {
	TargetStage string         `json:"target_stage"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}


type ApproveReviewRequest struct {
	ApprovedBy string `json:"approved_by"`
	Comment    string `json:"comment,omitempty"`
}


type RejectReviewRequest struct {
	RejectedBy string `json:"rejected_by"`
	Reason     string `json:"reason"`
}


type OverrideSectionRequest struct {
	Override  map[string]any `json:"override"`
	UpdatedBy string         `json:"updated_by"`
}


type ReportSchedule struct {
	Name         string `json:"name"`
	TemplateName string `json:"template_name"`
	CronExpr     string `json:"cron_expr"`
	Enabled      bool   `json:"enabled"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}


type CreateScheduleRequest struct {
	Name         string         `json:"name"`
	TemplateName string         `json:"template_name"`
	CronExpr     string         `json:"cron_expr"`
	Parameters   map[string]any `json:"parameters,omitempty"`
}


type UpdateScheduleRequest struct {
	CronExpr   *string        `json:"cron_expr,omitempty"`
	Enabled    *bool          `json:"enabled,omitempty"`
	Parameters map[string]any `json:"parameters,omitempty"`
}


type GenerateNarrativeRequest struct {
	RunID            string `json:"run_id"`
	OrganizationName string `json:"organization_name"`
	Language         string `json:"language,omitempty"`
}


type ReportService struct{ c *Client }


func (s *ReportService) CreateRun(ctx context.Context, req *CreateRunRequest) (*ReportRun, error) {
	var out ReportRun
	if err := s.c.do(ctx, http.MethodPost, "/reports/runs", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *ReportService) ListRuns(ctx context.Context, organizationName string, limit, offset int) ([]ReportRun, error) {
	params := []string{
		"organization_name", organizationName,
		"limit", strconv.Itoa(limit),
		"offset", strconv.Itoa(offset),
	}
	var out []ReportRun
	if err := s.c.do(ctx, http.MethodGet, s.c.url("/reports/runs", params...), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ReportService) TransitionRun(ctx context.Context, createdAt string, req *TransitionRunRequest) (*ReportRun, error) {
	var out ReportRun
	if err := s.c.do(ctx, http.MethodPost, fmt.Sprintf("/reports/runs/%s/transition", createdAt), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *ReportService) ApproveRun(ctx context.Context, createdAt string, req *ApproveReviewRequest) (*ReportRun, error) {
	var out ReportRun
	if err := s.c.do(ctx, http.MethodPost, fmt.Sprintf("/reports/runs/%s/approve", createdAt), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *ReportService) GetRunsByStage(ctx context.Context, stageStartedAt string) ([]ReportRun, error) {
	var out []ReportRun
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/reports/runs/%s", stageStartedAt), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ReportService) GetReviewDetails(ctx context.Context, runID string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/reports/runs/%s/review", runID), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ReportService) ApproveReview(ctx context.Context, runID string, req *ApproveReviewRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, fmt.Sprintf("/reports/runs/%s/review/approve", runID), req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ReportService) RejectReview(ctx context.Context, runID string, req *RejectReviewRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, fmt.Sprintf("/reports/runs/%s/review/reject", runID), req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *ReportService) OverrideSection(ctx context.Context, runID, sectionID string, req *OverrideSectionRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPut, fmt.Sprintf("/reports/runs/%s/sections/%s/override", runID, sectionID), req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ReportService) ListJobs(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/reports/jobs", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ReportService) GetJob(ctx context.Context, id string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/reports/jobs/%s", id), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ReportService) GetQueueMetrics(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/reports/jobs/metrics", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ReportService) RetryJob(ctx context.Context, id string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, fmt.Sprintf("/reports/jobs/%s/retry", id), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ReportService) CreateSchedule(ctx context.Context, req *CreateScheduleRequest) (*ReportSchedule, error) {
	var out ReportSchedule
	if err := s.c.do(ctx, http.MethodPost, "/reports/schedules", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *ReportService) ListSchedules(ctx context.Context) ([]ReportSchedule, error) {
	var out []ReportSchedule
	if err := s.c.do(ctx, http.MethodGet, "/reports/schedules", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ReportService) GetSchedule(ctx context.Context, name string) (*ReportSchedule, error) {
	var out ReportSchedule
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/reports/schedules/%s", name), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *ReportService) UpdateSchedule(ctx context.Context, name string, req *UpdateScheduleRequest) (*ReportSchedule, error) {
	var out ReportSchedule
	if err := s.c.do(ctx, http.MethodPut, fmt.Sprintf("/reports/schedules/%s", name), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *ReportService) DeleteSchedule(ctx context.Context, name string) error {
	return s.c.do(ctx, http.MethodDelete, fmt.Sprintf("/reports/schedules/%s", name), nil, nil)
}


func (s *ReportService) TriggerSchedule(ctx context.Context, name string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, fmt.Sprintf("/reports/schedules/%s/trigger", name), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ReportService) GenerateNarrative(ctx context.Context, req *GenerateNarrativeRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, "/reports/narratives/generate", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ReportService) GetNarrativeSections(ctx context.Context, runID string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/reports/narratives/%s", runID), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ReportService) ListKnowledgeSources(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/reports/knowledge-base/sources", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ReportService) RetrieveContext(ctx context.Context, query string, limit int) (map[string]any, error) {
	params := []string{"query", query, "limit", strconv.Itoa(limit)}
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, s.c.url("/reports/knowledge-base", params...), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ReportService) ForceReindex(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, "/reports/knowledge-base/reindex", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
