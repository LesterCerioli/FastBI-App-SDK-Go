package fastbi

import (
	"context"
	"net/http"
)

// MCPAnalyticsRequest is the common payload for MCP analytics operations.
type MCPAnalyticsRequest struct {
	OrganizationName string `json:"organization_name"`
	StartDate        string `json:"start_date,omitempty"`
	EndDate          string `json:"end_date,omitempty"`
	Dimension        string `json:"dimension,omitempty"`
	Limit            int    `json:"limit,omitempty"`
	MaxSkills        int    `json:"max_skills,omitempty"`
}

// MCPInsightRequest is the common payload for MCP insight operations.
type MCPInsightRequest struct {
	OrganizationName string `json:"organization_name"`
	StartDate        string `json:"start_date,omitempty"`
	EndDate          string `json:"end_date,omitempty"`
}

// MCPNarrativeRequest requests an AI-generated narrative for a given report.
type MCPNarrativeRequest struct {
	OrganizationName string `json:"organization_name"`
	StartDate        string `json:"start_date,omitempty"`
	EndDate          string `json:"end_date,omitempty"`
	ReportID         string `json:"report_id,omitempty"`
	Language         string `json:"language,omitempty"`
}

// MCPExecuteGoalRequest asks the MCP orchestrator to achieve a high-level goal.
type MCPExecuteGoalRequest struct {
	OrganizationName string `json:"organization_name"`
	Goal             string `json:"goal"`
	StartDate        string `json:"start_date,omitempty"`
	EndDate          string `json:"end_date,omitempty"`
	Dimension        string `json:"dimension,omitempty"`
	MaxSkills        int    `json:"max_skills,omitempty"`
}

// MCPRouteQueryRequest asks the MCP orchestrator to route a natural language query.
type MCPRouteQueryRequest struct {
	Query string `json:"query"`
	TopK  int    `json:"top_k,omitempty"`
}

// MCPService wraps the FastBI MCP (Multi-Component Pipeline) orchestration endpoints.
type MCPService struct{ c *Client }

// ─── Analytics ───────────────────────────────────────────────────────────────

// AnalyzeKPIs runs an MCP-driven KPI analysis.
func (s *MCPService) AnalyzeKPIs(ctx context.Context, req *MCPAnalyticsRequest) (map[string]any, error) {
	return s.post(ctx, "/mcp/analytics/kpis", req)
}

// AnalyzeRevenue runs an MCP-driven revenue analysis.
func (s *MCPService) AnalyzeRevenue(ctx context.Context, req *MCPAnalyticsRequest) (map[string]any, error) {
	return s.post(ctx, "/mcp/analytics/revenue", req)
}

// AnalyzeSales runs an MCP-driven sales analysis.
func (s *MCPService) AnalyzeSales(ctx context.Context, req *MCPAnalyticsRequest) (map[string]any, error) {
	return s.post(ctx, "/mcp/analytics/sales", req)
}

// AnalyzeProducts runs an MCP-driven product portfolio analysis.
func (s *MCPService) AnalyzeProducts(ctx context.Context, req *MCPAnalyticsRequest) (map[string]any, error) {
	return s.post(ctx, "/mcp/analytics/products", req)
}

// FullAnalysis runs a comprehensive MCP analysis across all dimensions.
func (s *MCPService) FullAnalysis(ctx context.Context, req *MCPAnalyticsRequest) (map[string]any, error) {
	return s.post(ctx, "/mcp/analytics/full", req)
}

// ─── Insights ────────────────────────────────────────────────────────────────

// DetectAnomalies asks the MCP engine to detect anomalies in the dataset.
func (s *MCPService) DetectAnomalies(ctx context.Context, req *MCPInsightRequest) (map[string]any, error) {
	return s.post(ctx, "/mcp/insights/anomalies", req)
}

// DiagnoseDecline asks the MCP engine to diagnose a performance decline.
func (s *MCPService) DiagnoseDecline(ctx context.Context, req *MCPInsightRequest) (map[string]any, error) {
	return s.post(ctx, "/mcp/insights/decline", req)
}

// GenerateNarrative asks the MCP engine to generate a human-readable narrative.
func (s *MCPService) GenerateNarrative(ctx context.Context, req *MCPNarrativeRequest) (map[string]any, error) {
	return s.post(ctx, "/mcp/insights/narrative", req)
}

// ─── Orchestrate ─────────────────────────────────────────────────────────────

// RouteQuery routes a natural language query to the best-matched MCP skill.
func (s *MCPService) RouteQuery(ctx context.Context, req *MCPRouteQueryRequest) (map[string]any, error) {
	return s.post(ctx, "/mcp/orchestrate/route", req)
}

// ExecuteGoal asks the MCP orchestrator to achieve a high-level analytical goal.
func (s *MCPService) ExecuteGoal(ctx context.Context, req *MCPExecuteGoalRequest) (map[string]any, error) {
	return s.post(ctx, "/mcp/orchestrate/execute", req)
}

// RebuildSkillIndex forces a rebuild of the MCP skill index used for query routing.
func (s *MCPService) RebuildSkillIndex(ctx context.Context) (map[string]any, error) {
	return s.post(ctx, "/mcp/orchestrate/rebuild", nil)
}

func (s *MCPService) post(ctx context.Context, path string, body any) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, path, body, &out); err != nil {
		return nil, err
	}
	return out, nil
}
