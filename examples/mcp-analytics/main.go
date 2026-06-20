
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

	org := "Acme Corp"
	start := "2025-01-01"
	end := "2025-06-30"

	
	fmt.Println("── Step 1: Rebuild MCP Skill Index ────────────────────────────")
	rebuild, err := client.MCP.RebuildSkillIndex(ctx)
	if err != nil {
		log.Println("  [WARN] rebuild:", err)
	} else {
		printJSON(rebuild)
	}

	// ── 2. Route natural language queries ─────────────────────────────────────
	fmt.Println("\n── Step 2: Query Routing ──────────────────────────────────────")

	queries := []string{
		"which KPIs are below target this quarter?",
		"what caused the revenue decline in March?",
		"show me customer churn signals",
		"compare gross margin by product category",
		"forecast next quarter revenue",
	}

	for _, q := range queries {
		result, err := client.MCP.RouteQuery(ctx, &fastbi.MCPRouteQueryRequest{
			Query: q,
			TopK:  3,
		})
		if err != nil {
			log.Printf("  [WARN] route %q: %v", q, err)
			continue
		}
		fmt.Printf("\n  Query: %q\n", q)
		if skills, ok := result["skills"].([]any); ok {
			for i, s := range skills {
				if sm, ok := s.(map[string]any); ok {
					fmt.Printf("    %d. %-35s score=%.2f\n", i+1, sm["skill_name"], sm["score"])
				}
			}
		}
	}

	// ── 3. Domain-specific analytics ──────────────────────────────────────────
	fmt.Println("\n── Step 3: Domain Analytics ───────────────────────────────────")

	baseReq := &fastbi.MCPAnalyticsRequest{
		OrganizationName: org,
		StartDate:        start,
		EndDate:          end,
		MaxSkills:        5,
	}

	// KPI analysis
	fmt.Println("\n  KPI Analysis:")
	kpiResult, err := client.MCP.AnalyzeKPIs(ctx, baseReq)
	if err != nil {
		log.Println("  [WARN] kpi analysis:", err)
	} else {
		printJSON(kpiResult)
	}

	// Revenue analysis with dimension breakdown
	fmt.Println("\n  Revenue Analysis (by region):")
	revenueReq := *baseReq
	revenueReq.Dimension = "region"
	revenueReq.Limit = 10
	revenueResult, err := client.MCP.AnalyzeRevenue(ctx, &revenueReq)
	if err != nil {
		log.Println("  [WARN] revenue analysis:", err)
	} else {
		printJSON(revenueResult)
	}

	// Sales analysis
	fmt.Println("\n  Sales Analysis:")
	salesResult, err := client.MCP.AnalyzeSales(ctx, baseReq)
	if err != nil {
		log.Println("  [WARN] sales analysis:", err)
	} else {
		printJSON(salesResult)
	}

	// Product analysis
	fmt.Println("\n  Product Portfolio Analysis:")
	productResult, err := client.MCP.AnalyzeProducts(ctx, baseReq)
	if err != nil {
		log.Println("  [WARN] product analysis:", err)
	} else {
		printJSON(productResult)
	}

	// ── 4. Full cross-domain analysis ─────────────────────────────────────────
	fmt.Println("\n── Step 4: Full Cross-Domain Analysis ─────────────────────────")
	fullResult, err := client.MCP.FullAnalysis(ctx, &fastbi.MCPAnalyticsRequest{
		OrganizationName: org,
		StartDate:        start,
		EndDate:          end,
		MaxSkills:        8,
		Dimension:        "category",
	})
	if err != nil {
		log.Println("  [WARN] full analysis:", err)
	} else {
		printJSON(fullResult)
	}

	// ── 5. Anomaly detection ──────────────────────────────────────────────────
	fmt.Println("\n── Step 5: Anomaly Detection ──────────────────────────────────")
	anomalies, err := client.MCP.DetectAnomalies(ctx, &fastbi.MCPInsightRequest{
		OrganizationName: org,
		StartDate:        start,
		EndDate:          end,
	})
	if err != nil {
		log.Println("  [WARN] detect anomalies:", err)
	} else {
		printJSON(anomalies)
	}

	// ── 6. Decline diagnosis ──────────────────────────────────────────────────
	fmt.Println("\n── Step 6: Decline Diagnosis ──────────────────────────────────")
	diagnosis, err := client.MCP.DiagnoseDecline(ctx, &fastbi.MCPInsightRequest{
		OrganizationName: org,
		StartDate:        "2025-03-01",
		EndDate:          "2025-03-31",
	})
	if err != nil {
		log.Println("  [WARN] diagnose decline:", err)
	} else {
		printJSON(diagnosis)
	}

	// ── 7. Narrative generation ───────────────────────────────────────────────
	fmt.Println("\n── Step 7: Narrative Generation ───────────────────────────────")
	narrative, err := client.MCP.GenerateNarrative(ctx, &fastbi.MCPNarrativeRequest{
		OrganizationName: org,
		StartDate:        start,
		EndDate:          end,
		Language:         "en",
	})
	if err != nil {
		log.Println("  [WARN] generate narrative:", err)
	} else {
		printJSON(narrative)
	}

	// ── 8. Goal-directed execution ────────────────────────────────────────────
	fmt.Println("\n── Step 8: Goal-Directed Execution ────────────────────────────")

	goals := []struct {
		goal      string
		dimension string
	}{
		{"analyze_kpis", "category"},
		{"identify_revenue_opportunities", "region"},
		{"assess_customer_health", "tier"},
	}

	for _, g := range goals {
		result, err := client.MCP.ExecuteGoal(ctx, &fastbi.MCPExecuteGoalRequest{
			OrganizationName: org,
			Goal:             g.goal,
			StartDate:        start,
			EndDate:          end,
			Dimension:        g.dimension,
			MaxSkills:        4,
		})
		if err != nil {
			log.Printf("  [WARN] goal %q: %v", g.goal, err)
			continue
		}
		fmt.Printf("\n  Goal: %q (dimension: %s)\n", g.goal, g.dimension)
		if summary, ok := result["summary"]; ok {
			b, _ := json.Marshal(summary)
			fmt.Printf("  Summary: %s\n", b)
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
