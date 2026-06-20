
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
		BaseURL:  getenv("FASTBI_BASE_URL", "http://localhost:3050/api/v1"),
		ClientID: getenv("FASTBI_CLIENT_ID", "my_client"),
		Secret:   getenv("FASTBI_SECRET", "my_secret"),
	})

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	clientID := getenv("FASTBI_CLIENT_ID", "my_client")
	secret := getenv("FASTBI_SECRET", "my_secret")

	
	fmt.Println("=== Token generation ===")
	tok, err := client.Auth.GenerateToken(ctx, clientID, secret)
	if err != nil {
		log.Fatal("auth:", err)
	}
	fmt.Printf("token expires at: %s\n\n", tok.ExpiresAt)

	
	fmt.Println("=== Create KPI ===")
	threshold := 90.0
	kpi, err := client.KPIs.Create(ctx, &fastbi.CreateKPIRequest{
		Code:             "REVENUE_GROWTH",
		Name:             "Monthly Revenue Growth",
		OrganizationName: "Acme Corp",
		Category:         "financial",
		CurrentValue:     105000,
		TargetValue:      120000,
		Unit:             "USD",
		ReportingPeriod:  "monthly",
		AlertEnabled:     true,
		AlertThreshold:   &threshold,
	})
	if err != nil {
		log.Println("create KPI:", err)
	} else {
		printJSON(kpi)
	}

	
	fmt.Println("\n=== List KPIs ===")
	list, err := client.KPIs.List(ctx, "Acme Corp", &fastbi.KPIListFilter{
		Limit: 5,
	})
	if err != nil {
		log.Println("list KPIs:", err)
	} else {
		fmt.Printf("total: %d, showing: %d\n", list.Total, len(list.Data))
	}

	
	fmt.Println("\n=== Sales AI ===")
	answer, err := client.Sales.Ask(ctx, &fastbi.AskQuestionRequest{
		Question:         "What are our top 3 revenue drivers this quarter?",
		OrganizationName: "Acme Corp",
	})
	if err != nil {
		log.Println("sales ask:", err)
	} else {
		printJSON(answer)
	}

	
	fmt.Println("\n=== MCP Full Analysis ===")
	analysis, err := client.MCP.FullAnalysis(ctx, &fastbi.MCPAnalyticsRequest{
		OrganizationName: "Acme Corp",
		StartDate:        "2025-01-01",
		EndDate:          "2025-12-31",
		MaxSkills:        6,
	})
	if err != nil {
		log.Println("mcp full:", err)
	} else {
		printJSON(analysis)
	}

	
	fmt.Println("\n=== KPI Live Stream (3s) ===")
	streamCtx, streamCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer streamCancel()

	events, err := client.Stream.KPIs(streamCtx)
	if err != nil {
		log.Println("stream kpis:", err)
	} else {
		for ev := range events {
			fmt.Printf("event=%q data=%s\n", ev.Event, ev.Data)
		}
	}

	fmt.Println("\nDone.")
}

func printJSON(v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
