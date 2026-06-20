package fastbi

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
)


type DashboardTemplate struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Layout      map[string]any `json:"layout,omitempty"`
	CreatedAt   string         `json:"created_at"`
	UpdatedAt   string         `json:"updated_at"`
}


type Dashboard struct {
	ID               string         `json:"id"`
	Slug             string         `json:"slug"`
	Name             string         `json:"name"`
	OrganizationName string         `json:"organization_name"`
	TemplateID       string         `json:"template_id,omitempty"`
	Layout           map[string]any `json:"layout,omitempty"`
	CreatedAt        string         `json:"created_at"`
	UpdatedAt        string         `json:"updated_at"`
}


type Widget struct {
	ID            string         `json:"id"`
	Title         string         `json:"title"`
	Type          string         `json:"type"`
	Config        map[string]any `json:"config,omitempty"`
	DashboardSlug string         `json:"dashboard_slug"`
	Position      map[string]any `json:"position,omitempty"`
	CreatedAt     string         `json:"created_at"`
	UpdatedAt     string         `json:"updated_at"`
}


type CreateDashboardTemplateRequest struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Layout      map[string]any `json:"layout,omitempty"`
}


type UpdateDashboardTemplateRequest struct {
	Name        *string        `json:"name,omitempty"`
	Description *string        `json:"description,omitempty"`
	Layout      map[string]any `json:"layout,omitempty"`
}


type CreateDashboardRequest struct {
	Name             string         `json:"name"`
	OrganizationName string         `json:"organization_name"`
	TemplateID       string         `json:"template_id,omitempty"`
	Layout           map[string]any `json:"layout,omitempty"`
}


type UpdateDashboardRequest struct {
	Name   *string        `json:"name,omitempty"`
	Layout map[string]any `json:"layout,omitempty"`
}


type AddWidgetRequest struct {
	Title    string         `json:"title"`
	Type     string         `json:"type"`
	Config   map[string]any `json:"config,omitempty"`
	Position map[string]any `json:"position,omitempty"`
}


type UpdateWidgetRequest struct {
	Title    *string        `json:"title,omitempty"`
	Type     *string        `json:"type,omitempty"`
	Config   map[string]any `json:"config,omitempty"`
	Position map[string]any `json:"position,omitempty"`
}


type DashboardListFilter struct {
	Limit  int
	Offset int
}


type DashboardService struct{ c *Client }


func (s *DashboardService) CreateTemplate(ctx context.Context, req *CreateDashboardTemplateRequest) (*DashboardTemplate, error) {
	var out DashboardTemplate
	if err := s.c.do(ctx, http.MethodPost, "/dashboards/templates", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *DashboardService) GetTemplate(ctx context.Context, name string) (*DashboardTemplate, error) {
	var out DashboardTemplate
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/dashboards/templates/%s", name), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *DashboardService) ListTemplates(ctx context.Context, f *DashboardListFilter) ([]DashboardTemplate, error) {
	params := listParams(f)
	var out []DashboardTemplate
	if err := s.c.do(ctx, http.MethodGet, s.c.url("/dashboards/templates", params...), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *DashboardService) UpdateTemplate(ctx context.Context, name string, req *UpdateDashboardTemplateRequest) (*DashboardTemplate, error) {
	var out DashboardTemplate
	if err := s.c.do(ctx, http.MethodPut, fmt.Sprintf("/dashboards/templates/%s", name), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *DashboardService) DeleteTemplate(ctx context.Context, name string) error {
	return s.c.do(ctx, http.MethodDelete, fmt.Sprintf("/dashboards/templates/%s", name), nil, nil)
}


func (s *DashboardService) Create(ctx context.Context, req *CreateDashboardRequest) (*Dashboard, error) {
	var out Dashboard
	if err := s.c.do(ctx, http.MethodPost, "/dashboards", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *DashboardService) Get(ctx context.Context, slug string) (*Dashboard, error) {
	var out Dashboard
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/dashboards/%s", slug), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *DashboardService) List(ctx context.Context, organizationName string, f *DashboardListFilter) ([]Dashboard, error) {
	params := append([]string{"organization_name", organizationName}, listParams(f)...)
	var out []Dashboard
	if err := s.c.do(ctx, http.MethodGet, s.c.url("/dashboards", params...), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *DashboardService) Update(ctx context.Context, slug string, req *UpdateDashboardRequest) (*Dashboard, error) {
	var out Dashboard
	if err := s.c.do(ctx, http.MethodPut, fmt.Sprintf("/dashboards/%s", slug), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *DashboardService) Delete(ctx context.Context, slug string) error {
	return s.c.do(ctx, http.MethodDelete, fmt.Sprintf("/dashboards/%s", slug), nil, nil)
}


func (s *DashboardService) AddWidget(ctx context.Context, dashboardSlug string, req *AddWidgetRequest) (*Widget, error) {
	var out Widget
	if err := s.c.do(ctx, http.MethodPost, fmt.Sprintf("/dashboards/%s/widgets", dashboardSlug), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *DashboardService) ListWidgets(ctx context.Context, dashboardSlug string) ([]Widget, error) {
	var out []Widget
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/dashboards/%s/widgets", dashboardSlug), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *DashboardService) UpdateWidget(ctx context.Context, dashboardSlug, widgetTitle string, req *UpdateWidgetRequest) (*Widget, error) {
	var out Widget
	if err := s.c.do(ctx, http.MethodPut, fmt.Sprintf("/dashboards/%s/widgets/%s", dashboardSlug, widgetTitle), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *DashboardService) DeleteWidget(ctx context.Context, dashboardSlug, widgetTitle string) error {
	return s.c.do(ctx, http.MethodDelete, fmt.Sprintf("/dashboards/%s/widgets/%s", dashboardSlug, widgetTitle), nil, nil)
}


func listParams(f *DashboardListFilter) []string {
	if f == nil {
		return nil
	}
	var p []string
	if f.Limit > 0 {
		p = append(p, "limit", strconv.Itoa(f.Limit))
	}
	if f.Offset > 0 {
		p = append(p, "offset", strconv.Itoa(f.Offset))
	}
	return p
}
