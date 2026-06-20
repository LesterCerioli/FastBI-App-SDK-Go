
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	fastbi "github.com/fastbi/fastbi-app-sdk"
)

func main() {
	client := fastbi.New(fastbi.Config{
		BaseURL:  env("FASTBI_BASE_URL", "http://localhost:3050/api/v1"),
		ClientID: env("FASTBI_CLIENT_ID", "my_client"),
		Secret:   env("FASTBI_SECRET", "my_secret"),
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	run := func(label string, fn func(context.Context) (map[string]any, error)) {
		fmt.Printf("\n  ── %s\n", label)
		result, err := fn(ctx)
		if err != nil {
			log.Printf("     [WARN] %v", err)
			return
		}
		printJSON(result)
	}

	
	fmt.Println("=== Customer Intelligence =============================================")
	run("Tier Comparison", client.AI.CompareTiers)
	run("At-Risk Customers", client.AI.IdentifyAtRiskCustomers)
	run("Segment Patterns", client.AI.GetCustomerSegments)
	run("Churn Signals", client.AI.GetChurnSignals)

	
	fmt.Println("\n=== Financial Analysis ================================================")
	run("COGS Breakdown", client.AI.GetCOGSBreakdown)
	run("Margin Leaks", client.AI.GetMarginLeaks)
	run("Channel Profitability", client.AI.GetChannelProfitability)
	run("Period Margin Comparison (Q1 vs Q2)", func(c context.Context) (map[string]any, error) {
		return client.AI.ComparePeriodMargins(c, "2025-01-01", "2025-03-31")
	})
	run("Margin by Region", func(c context.Context) (map[string]any, error) {
		return client.AI.CompareMarginByDimension(c, "region")
	})

	
	fmt.Println("\n=== KPI Intelligence ==================================================")
	run("Current Deviations", client.AI.GetKPIDeviations)
	run("Sustained Deviations", client.AI.GetSustainedDeviations)
	run("KPI Trends", client.AI.GetKPITrends)
	run("KPI Correlations", client.AI.CorrelateKPIs)

	
	fmt.Println("\n=== Product Portfolio =================================================")
	run("BCG Matrix", client.AI.GetBCGMatrix)
	run("Margin vs Target", client.AI.CompareMarginVsTarget)
	run("Lifecycle Distribution", client.AI.GetProductLifecycle)
	run("Underperforming Products", client.AI.GetUnderperformingProducts)

	
	fmt.Println("\n=== Agent Intelligence ================================================")
	run("Top Patterns", client.AI.GetTopPatterns)
	run("Insight Effectiveness", client.AI.GetInsightEffectiveness)
	run("Anomaly Severity Distribution", client.AI.GetAnomalySeverityDistribution)
	run("Learning Confidence Distribution", client.AI.GetLearningConfidenceDistribution)
	run("Organization Health Score", client.AI.GetOrganizationHealthScore)
	run("Active Insights Summary", client.AI.GetActiveInsightSummary)

	
	fmt.Println("\n=== Workflow Behavior =================================================")
	run("Accounting Workflow Status", client.AI.GetAccountingWorkflowStatus)
	run("Blocked Workflows", client.AI.GetBlockedWorkflows)
	run("Completion by Year", client.AI.CompareAccountingCompletionByYear)
	run("Sales Workflow Status", client.AI.GetSalesWorkflowStatus)

	
	fmt.Println("\n=== Agent Tasks =======================================================")
	run("Task Throughput", client.AI.GetTaskThroughput)
	run("Task Backlog", client.AI.GetTaskBacklog)
	run("Failure Patterns", client.AI.GetTaskFailurePatterns)
	run("Duration Benchmarks", client.AI.GetTaskDurationBenchmarks)

	
	fmt.Println("\n=== Automotive / Fleet ================================================")
	run("Fleet Utilization", client.AI.GetFleetUtilization)
	run("Overdue Rentals", client.AI.GetOverdueRentals)
	run("Rental Duration Patterns", client.AI.GetRentalDurationPatterns)
	run("Status Completion Comparison", client.AI.CompareAutomotiveStatusCompletion)

	
	fmt.Println("\n=== Feedback Analysis =================================================")
	run("Sentiment", client.AI.GetFeedbackSentiment)
	run("Insight Action Rate", client.AI.GetInsightActionRate)
	run("Analysis Patterns", client.AI.GetAnalysisResultPatterns)
	run("Dataset Profile", client.AI.GetDatasetProfileSummary)

	
	fmt.Println("\n=== Report Run Analytics ==============================================")
	run("Status Distribution", client.AI.GetRunStatusDistribution)
	run("Stage Bottlenecks", client.AI.GetStageBottlenecks)
	run("Failure Rate", client.AI.GetReportRunFailureRate)
	run("Delivery Time Trend", client.AI.GetDeliveryTimeTrend)

	
	fmt.Println("\n=== Revenue Reports ===================================================")

	fmt.Println("\n  ── Executive Report")
	exec, err := client.Revenue.ExecutiveReport(ctx)
	if err != nil {
		log.Println("     [WARN]", err)
	} else {
		printJSON(exec)
	}

	fmt.Println("\n  ── Regional Report (southeast)")
	regional, err := client.Revenue.RegionalReport(ctx, "southeast")
	if err != nil {
		log.Println("     [WARN]", err)
	} else {
		printJSON(regional)
	}

	fmt.Println("\n  ── Revenue Time Series (H1 2025)")
	ts, err := client.Revenue.TimeSeries(ctx, "Acme Corp", "2025-01-01", "2025-06-30")
	if err != nil {
		log.Println("     [WARN]", err)
	} else {
		printJSON(ts)
	}

	
	fmt.Println("\n=== Gross Margin Reports ==============================================")

	type gmReport struct {
		label string
		fn    func(context.Context) (map[string]any, error)
	}

	gmReports := []gmReport{
		{"Overall", client.GrossMargin.Overall},
		{"By Product", client.GrossMargin.ByProduct},
		{"By Customer Tier", client.GrossMargin.ByCustomerTier},
		{"By Region", client.GrossMargin.ByRegion},
		{"By Channel", client.GrossMargin.ByChannel},
		{"Forecast", client.GrossMargin.Forecast},
	}

	for _, r := range gmReports {
		fmt.Printf("\n  ── %s\n", r.label)
		result, err := r.fn(ctx)
		if err != nil {
			log.Printf("     [WARN] %v", err)
		} else {
			printJSON(result)
		}
	}

	fmt.Println("\nDone.")
}

func printJSON(v any) {
	b, _ := json.MarshalIndent(v, "  ", "  ")
	fmt.Println(" ", string(b))
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
