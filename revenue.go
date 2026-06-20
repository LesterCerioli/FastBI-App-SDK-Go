package fastbi

import (
	"context"
	"net/http"
)


type CalculateRevenueRequest struct {
	OrganizationName string  `json:"organization_name"`
	StartDate        *string `json:"start_date,omitempty"`
	EndDate          *string `json:"end_date,omitempty"`
	Breakdown        string  `json:"breakdown,omitempty"`
}


type RevenueService struct{ c *Client }


func (s *RevenueService) ExecutiveReport(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/reports/revenue/executive", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *RevenueService) RegionalReport(ctx context.Context, region string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/reports/revenue/regional/"+region, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *RevenueService) BusinessUnitReport(ctx context.Context, businessUnit string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/reports/revenue/business-unit/"+businessUnit, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *RevenueService) Calculate(ctx context.Context, req *CalculateRevenueRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, "/reports/revenue/calculate", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *RevenueService) TimeSeries(ctx context.Context, organizationName, startDate, endDate string) (map[string]any, error) {
	params := []string{
		"organization_name", organizationName,
		"start_date", startDate,
		"end_date", endDate,
	}
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, s.c.url("/reports/revenue/time-series", params...), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


type GrossMarginService struct{ c *Client }


func (s *GrossMarginService) Overall(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/reports/gross-margin", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *GrossMarginService) ByProduct(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/reports/gross-margin/by-product", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *GrossMarginService) ByCustomerTier(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/reports/gross-margin/by-customer-tier", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *GrossMarginService) ByRegion(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/reports/gross-margin/by-region", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *GrossMarginService) ByChannel(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/reports/gross-margin/by-channel", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *GrossMarginService) Forecast(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/reports/gross-margin/forecast", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
