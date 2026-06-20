package fastbi

import (
	"context"
	"net/http"
)


type AIService struct{ c *Client }


func (s *AIService) CompareTiers(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/customers/tiers")
}


func (s *AIService) IdentifyAtRiskCustomers(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/customers/at-risk")
}


func (s *AIService) GetCustomerSegments(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/customers/segments")
}


func (s *AIService) GetChurnSignals(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/customers/churn-signals")
}


func (s *AIService) GetCOGSBreakdown(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/financial/cogs-breakdown")
}


func (s *AIService) CompareMarginByDimension(ctx context.Context, dimension string) (map[string]any, error) {
	return s.get(ctx, s.c.url("/ai/financial/margin-by-dimension", "dimension", dimension))
}


func (s *AIService) GetMarginLeaks(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/financial/margin-leaks")
}


func (s *AIService) GetChannelProfitability(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/financial/channel-profitability")
}


func (s *AIService) ComparePeriodMargins(ctx context.Context, startDate, endDate string) (map[string]any, error) {
	return s.get(ctx, s.c.url("/ai/financial/period-comparison", "start_date", startDate, "end_date", endDate))
}


func (s *AIService) GetKPIDeviations(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/kpis/deviations")
}


func (s *AIService) GetSustainedDeviations(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/kpis/sustained-deviations")
}


func (s *AIService) GetKPITrends(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/kpis/trends")
}


func (s *AIService) CorrelateKPIs(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/kpis/correlations")
}


func (s *AIService) GetBCGMatrix(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/products/bcg-matrix")
}


func (s *AIService) CompareMarginVsTarget(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/products/margin-vs-target")
}


func (s *AIService) GetProductLifecycle(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/products/lifecycle")
}


func (s *AIService) GetUnderperformingProducts(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/products/underperforming")
}


func (s *AIService) GetTopPatterns(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/intelligence/top-patterns")
}


func (s *AIService) GetInsightEffectiveness(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/intelligence/insight-effectiveness")
}


func (s *AIService) GetAnomalySeverityDistribution(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/intelligence/anomaly-severity")
}


func (s *AIService) GetLearningConfidenceDistribution(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/intelligence/learning-confidence")
}


func (s *AIService) GetOrganizationHealthScore(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/intelligence/health-score")
}


func (s *AIService) GetActiveInsightSummary(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/intelligence/active-insights")
}


func (s *AIService) GetAccountingWorkflowStatus(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/workflows/accounting/status")
}


func (s *AIService) GetBlockedWorkflows(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/workflows/accounting/blocked")
}

func (s *AIService) CompareAccountingCompletionByYear(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/workflows/accounting/completion-by-year")
}


func (s *AIService) GetSalesWorkflowStatus(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/workflows/sales/status")
}


func (s *AIService) GetTaskThroughput(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/tasks/throughput")
}


func (s *AIService) GetTaskBacklog(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/tasks/backlog")
}


func (s *AIService) GetTaskFailurePatterns(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/tasks/failure-patterns")
}


func (s *AIService) GetTaskDurationBenchmarks(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/tasks/duration-benchmarks")
}


func (s *AIService) GetFleetUtilization(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/automotive/fleet-utilization")
}


func (s *AIService) GetOverdueRentals(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/automotive/overdue-rentals")
}


func (s *AIService) GetRentalDurationPatterns(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/automotive/rental-duration")
}


func (s *AIService) CompareAutomotiveStatusCompletion(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/automotive/status-comparison")
}


func (s *AIService) GetFeedbackSentiment(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/feedback/sentiment")
}


func (s *AIService) GetInsightActionRate(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/feedback/insight-action-rate")
}


func (s *AIService) GetAnalysisResultPatterns(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/feedback/analysis-patterns")
}


func (s *AIService) GetDatasetProfileSummary(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/feedback/dataset-profile")
}


func (s *AIService) GetRunStatusDistribution(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/report-runs/status-distribution")
}


func (s *AIService) GetStageBottlenecks(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/report-runs/stage-bottlenecks")
}


func (s *AIService) GetReportRunFailureRate(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/report-runs/failure-rate")
}


func (s *AIService) GetDeliveryTimeTrend(ctx context.Context) (map[string]any, error) {
	return s.get(ctx, "/ai/report-runs/delivery-trend")
}


func (s *AIService) get(ctx context.Context, path string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
