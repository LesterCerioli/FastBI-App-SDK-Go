package fastbi

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
)


type KPICategory string


type KPIStatus string


type ReportingPeriod string


type KPI struct {
	ID               string          `json:"id"`
	Code             string          `json:"code"`
	Name             string          `json:"name"`
	OrganizationID   string          `json:"organization_id"`
	OrganizationName string          `json:"organization_name"`
	Category         KPICategory     `json:"category"`
	Status           KPIStatus       `json:"status"`
	CurrentValue     float64         `json:"current_value"`
	TargetValue      float64         `json:"target_value"`
	Unit             string          `json:"unit"`
	ReportingPeriod  ReportingPeriod `json:"reporting_period"`
	ApplicableRegion string          `json:"applicable_region,omitempty"`
	AlertEnabled     bool            `json:"alert_enabled"`
	AlertThreshold   *float64        `json:"alert_threshold,omitempty"`
	CreatedBy        string          `json:"created_by,omitempty"`
	UpdatedBy        string          `json:"updated_by,omitempty"`
	CreatedAt        string          `json:"created_at"`
	UpdatedAt        string          `json:"updated_at"`
}


type CreateKPIRequest struct {
	Code             string          `json:"code"`
	Name             string          `json:"name"`
	OrganizationName string          `json:"organization_name"`
	Category         KPICategory     `json:"category"`
	CurrentValue     float64         `json:"current_value"`
	TargetValue      float64         `json:"target_value"`
	Unit             string          `json:"unit"`
	ReportingPeriod  ReportingPeriod `json:"reporting_period"`
	ApplicableRegion string          `json:"applicable_region,omitempty"`
	AlertEnabled     bool            `json:"alert_enabled"`
	AlertThreshold   *float64        `json:"alert_threshold,omitempty"`
}


type UpdateKPIRequest struct {
	OrganizationName string           `json:"organization_name"`
	Name             *string          `json:"name,omitempty"`
	Category         *KPICategory     `json:"category,omitempty"`
	CurrentValue     *float64         `json:"current_value,omitempty"`
	TargetValue      *float64         `json:"target_value,omitempty"`
	Unit             *string          `json:"unit,omitempty"`
	ReportingPeriod  *ReportingPeriod `json:"reporting_period,omitempty"`
	ApplicableRegion *string          `json:"applicable_region,omitempty"`
	AlertEnabled     *bool            `json:"alert_enabled,omitempty"`
	AlertThreshold   *float64         `json:"alert_threshold,omitempty"`
}


type KPIListFilter struct {
	Category         KPICategory
	Status           KPIStatus
	Code             string
	Name             string
	ReportingPeriod  ReportingPeriod
	ApplicableRegion string
	AlertEnabled     *bool
	Limit            int
	Offset           int
	OrderBy          string
	OrderDir         string
}


type KPIListResponse struct {
	Data   []KPI `json:"data"`
	Total  int   `json:"total"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}


type KPIHistoryResponse struct {
	Data   []map[string]any `json:"data"`
	Total  int              `json:"total"`
	Limit  int              `json:"limit"`
	Offset int              `json:"offset"`
}


type KPIService struct{ c *Client }

func (s *KPIService) Create(ctx context.Context, req *CreateKPIRequest) (*KPI, error) {
	var out KPI
	if err := s.c.do(ctx, http.MethodPost, "/kpis", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *KPIService) Get(ctx context.Context, code, organizationName string) (*KPI, error) {
	path := s.c.url(fmt.Sprintf("/kpis/%s", code), "organization_name", organizationName)
	var out KPI
	if err := s.c.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *KPIService) Update(ctx context.Context, code string, req *UpdateKPIRequest) (*KPI, error) {
	var out KPI
	if err := s.c.do(ctx, http.MethodPut, fmt.Sprintf("/kpis/%s", code), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *KPIService) Delete(ctx context.Context, code, organizationName string) error {
	path := s.c.url(fmt.Sprintf("/kpis/%s", code), "organization_name", organizationName)
	return s.c.do(ctx, http.MethodDelete, path, nil, nil)
}


func (s *KPIService) List(ctx context.Context, organizationName string, f *KPIListFilter) (*KPIListResponse, error) {
	params := []string{"organization_name", organizationName}
	if f != nil {
		if f.Category != "" {
			params = append(params, "category", string(f.Category))
		}
		if f.Status != "" {
			params = append(params, "status", string(f.Status))
		}
		if f.Code != "" {
			params = append(params, "code", f.Code)
		}
		if f.Name != "" {
			params = append(params, "name", f.Name)
		}
		if f.ReportingPeriod != "" {
			params = append(params, "reporting_period", string(f.ReportingPeriod))
		}
		if f.ApplicableRegion != "" {
			params = append(params, "applicable_region", f.ApplicableRegion)
		}
		if f.AlertEnabled != nil {
			params = append(params, "alert_enabled", strconv.FormatBool(*f.AlertEnabled))
		}
		if f.Limit > 0 {
			params = append(params, "limit", strconv.Itoa(f.Limit))
		}
		if f.Offset > 0 {
			params = append(params, "offset", strconv.Itoa(f.Offset))
		}
		if f.OrderBy != "" {
			params = append(params, "order_by", f.OrderBy)
		}
		if f.OrderDir != "" {
			params = append(params, "order_dir", f.OrderDir)
		}
	}

	var out KPIListResponse
	if err := s.c.do(ctx, http.MethodGet, s.c.url("/kpis", params...), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *KPIService) History(ctx context.Context, code, organizationName string, limit, offset int) (*KPIHistoryResponse, error) {
	params := []string{
		"organization_name", organizationName,
		"limit", strconv.Itoa(limit),
		"offset", strconv.Itoa(offset),
	}
	path := s.c.url(fmt.Sprintf("/kpis/%s/history", code), params...)
	var out KPIHistoryResponse
	if err := s.c.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
