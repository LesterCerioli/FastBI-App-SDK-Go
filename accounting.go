package fastbi

import (
	"context"
	"fmt"
	"net/http"
)


type AccountingTemplate struct {
	Name           string         `json:"name"`
	Category       string         `json:"category"`
	Structure      map[string]any `json:"structure"`
	TaxRegime      string         `json:"tax_regime,omitempty"`
	FiscalPeriod   string         `json:"fiscal_period,omitempty"`
	RegulatoryBody string         `json:"regulatory_body,omitempty"`
	CreatedAt      string         `json:"created_at"`
	UpdatedAt      string         `json:"updated_at"`
}


type CreateAccountingTemplateRequest struct {
	Name           string         `json:"name"`
	Category       string         `json:"category"`
	Structure      map[string]any `json:"structure"`
	TaxRegime      *string        `json:"tax_regime,omitempty"`
	FiscalPeriod   *string        `json:"fiscal_period,omitempty"`
	RegulatoryBody *string        `json:"regulatory_body,omitempty"`
}


type UpdateAccountingTemplateRequest struct {
	Name         *string        `json:"name,omitempty"`
	Category     *string        `json:"category,omitempty"`
	Structure    map[string]any `json:"structure,omitempty"`
	TaxRegime    *string        `json:"tax_regime,omitempty"`
	FiscalPeriod *string        `json:"fiscal_period,omitempty"`
}


type CreateWorkflowFromTemplateRequest struct {
	TemplateName     string         `json:"template_name"`
	TemplateCategory string         `json:"template_category"`
	FiscalYear       int            `json:"fiscal_year"`
	FiscalPeriod     *string        `json:"fiscal_period,omitempty"`
	Name             *string        `json:"name,omitempty"`
	Customization    map[string]any `json:"customization,omitempty"`
}


type AccountingService struct{ c *Client }


func (s *AccountingService) CreateTemplate(ctx context.Context, req *CreateAccountingTemplateRequest) (*AccountingTemplate, error) {
	var out AccountingTemplate
	if err := s.c.do(ctx, http.MethodPost, "/accounting/templates", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *AccountingService) GetAllTemplates(ctx context.Context) ([]AccountingTemplate, error) {
	var out []AccountingTemplate
	if err := s.c.do(ctx, http.MethodGet, "/accounting/templates", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *AccountingService) GetTemplatesByCategory(ctx context.Context, category string) ([]AccountingTemplate, error) {
	var out []AccountingTemplate
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/accounting/templates/category/%s", category), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *AccountingService) GetTemplatesByTaxRegime(ctx context.Context, taxRegime string) ([]AccountingTemplate, error) {
	var out []AccountingTemplate
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/accounting/templates/tax-regime/%s", taxRegime), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *AccountingService) UpdateTemplate(ctx context.Context, name string, req *UpdateAccountingTemplateRequest) (*AccountingTemplate, error) {
	var out AccountingTemplate
	if err := s.c.do(ctx, http.MethodPut, fmt.Sprintf("/accounting/templates/%s", name), req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *AccountingService) CreateWorkflowFromTemplate(ctx context.Context, req *CreateWorkflowFromTemplateRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, "/accounting/workflows", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *AccountingService) GetWorkflowsByFiscalPeriod(ctx context.Context, fiscalYear string) ([]map[string]any, error) {
	var out []map[string]any
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/accounting/workflows/%s", fiscalYear), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *AccountingService) GetComplianceCalendar(ctx context.Context, fiscalYear string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/accounting/compliance-calendar/%s", fiscalYear), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
