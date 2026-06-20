package fastbi

import (
	"context"
	"net/http"
)


type AskQuestionRequest struct {
	Question         string `json:"question"`
	OrganizationName string `json:"organization_name"`
}


type RetrieveSalesContextRequest struct {
	Query            string `json:"query"`
	OrganizationName string `json:"organization_name"`
	TopK             int    `json:"top_k,omitempty"`
}


type PredictSalesTrendRequest struct {
	OrganizationName string `json:"organization_name"`
	MonthsAhead      int    `json:"months_ahead"`
	ProductCategory  string `json:"product_category,omitempty"`
	Region           string `json:"region,omitempty"`
}


type SalesService struct{ c *Client }


func (s *SalesService) Ask(ctx context.Context, req *AskQuestionRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, "/sales/ask", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *SalesService) RetrieveContext(ctx context.Context, req *RetrieveSalesContextRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, "/sales/context", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *SalesService) DiscoverTables(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/sales/tables", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *SalesService) PredictTrend(ctx context.Context, req *PredictSalesTrendRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, "/sales/predict", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *SalesService) GenerateInsights(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/sales/insights", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *SalesService) Health(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/sales/health", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
