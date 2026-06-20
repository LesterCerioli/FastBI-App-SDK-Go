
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

	
	fmt.Println("── Step 1: Sales Engine Health ────────────────────────────────")
	health, err := client.Sales.Health(ctx)
	if err != nil {
		log.Fatal("  health:", err)
	}
	printJSON(health)

	
	fmt.Println("\n── Step 2: Discover Data Tables ───────────────────────────────")
	tables, err := client.Sales.DiscoverTables(ctx)
	if err != nil {
		log.Println("  [WARN]:", err)
	} else {
		fmt.Println("  Tables available for sales analysis:")
		printJSON(tables)
	}

	
	fmt.Println("\n── Step 3: Natural Language Q&A ───────────────────────────────")

	questions := []string{
		"What are our top 5 products by revenue this quarter?",
		"Which sales rep closed the most deals in June 2025?",
		"What is the average deal size by customer segment?",
		"Where did we lose the most deals in the funnel last month?",
		"How does our win rate compare across industry verticals?",
		"Which regions are growing fastest month over month?",
		"What percentage of our revenue comes from recurring vs. new business?",
	}

	for _, q := range questions {
		fmt.Printf("\n  Q: %q\n", q)
		answer, err := client.Sales.Ask(ctx, &fastbi.AskQuestionRequest{
			Question:         q,
			OrganizationName: org,
		})
		if err != nil {
			log.Printf("  [WARN] %v", err)
			continue
		}
		// Print just the answer field if present, otherwise print all.
		if a, ok := answer["answer"]; ok {
			fmt.Printf("  A: %v\n", a)
		} else {
			printJSON(answer)
		}
	}

	
	fmt.Println("\n── Step 4: Semantic Context Retrieval ─────────────────────────")

	contextQueries := []struct {
		query string
		topK  int
	}{
		{"revenue growth drivers enterprise segment", 5},
		{"customer churn prediction signals", 3},
		{"seasonal sales patterns Q4", 5},
	}

	for _, cq := range contextQueries {
		fmt.Printf("\n  Context for: %q (top %d)\n", cq.query, cq.topK)
		ctx_, err := client.Sales.RetrieveContext(ctx, &fastbi.RetrieveSalesContextRequest{
			Query:            cq.query,
			OrganizationName: org,
			TopK:             cq.topK,
		})
		if err != nil {
			log.Printf("  [WARN] %v", err)
			continue
		}
		printJSON(ctx_)
	}

	
	fmt.Println("\n── Step 5: Sales Trend Predictions ────────────────────────────")

	predictions := []fastbi.PredictSalesTrendRequest{
		{
			OrganizationName: org,
			MonthsAhead:      3,
			ProductCategory:  "SaaS",
		},
		{
			OrganizationName: org,
			MonthsAhead:      6,
			Region:           "southeast",
		},
		{
			OrganizationName: org,
			MonthsAhead:      12,
		},
	}

	for _, req := range predictions {
		label := fmt.Sprintf("%d months ahead", req.MonthsAhead)
		if req.ProductCategory != "" {
			label += " | category=" + req.ProductCategory
		}
		if req.Region != "" {
			label += " | region=" + req.Region
		}
		fmt.Printf("\n  Prediction: %s\n", label)
		pred, err := client.Sales.PredictTrend(ctx, &req)
		if err != nil {
			log.Printf("  [WARN] %v", err)
			continue
		}
		printJSON(pred)
	}

	
	fmt.Println("\n── Step 6: AI-Generated Sales Insights ────────────────────────")
	insights, err := client.Sales.GenerateInsights(ctx)
	if err != nil {
		log.Println("  [WARN]:", err)
	} else {
		printJSON(insights)
	}

	
	fmt.Println("\n── Step 7: MCP Goal-Directed Sales Analysis ───────────────────")
	mcpResult, err := client.MCP.AnalyzeSales(ctx, &fastbi.MCPAnalyticsRequest{
		OrganizationName: org,
		StartDate:        "2025-01-01",
		EndDate:          "2025-06-30",
		Dimension:        "product_category",
		Limit:            10,
		MaxSkills:        5,
	})
	if err != nil {
		log.Println("  [WARN] mcp sales:", err)
	} else {
		printJSON(mcpResult)
	}

	
	fmt.Println("\n── Step 8: Action-Oriented Query Routing ──────────────────────")
	actionQueries := []string{
		"increase revenue in the northeast region",
		"reduce churn in the SMB segment",
		"improve sales cycle length for enterprise deals",
	}

	for _, q := range actionQueries {
		fmt.Printf("\n  Goal: %q\n", q)
		result, err := client.MCP.RouteQuery(ctx, &fastbi.MCPRouteQueryRequest{
			Query: q,
			TopK:  3,
		})
		if err != nil {
			log.Printf("  [WARN] %v", err)
			continue
		}
		if skills, ok := result["skills"].([]any); ok {
			fmt.Printf("  Recommended skills (%d):\n", len(skills))
			for _, s := range skills {
				if sm, ok := s.(map[string]any); ok {
					fmt.Printf("    • %-35s score=%.2f\n", sm["skill_name"], sm["score"])
				}
			}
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
