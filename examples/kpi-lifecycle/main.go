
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
	client := newClient()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	org := "Acme Corp"

	
	fmt.Println("── Creating KPIs ──────────────────────────────────────────────")

	threshold80 := 80.0
	threshold95 := 95.0

	kpis := []fastbi.CreateKPIRequest{
		{
			Code:             "NET_REVENUE",
			Name:             "Net Revenue",
			OrganizationName: org,
			Category:         "financial",
			CurrentValue:     1_450_000,
			TargetValue:      1_600_000,
			Unit:             "USD",
			ReportingPeriod:  "monthly",
			AlertEnabled:     true,
			AlertThreshold:   &threshold80,
		},
		{
			Code:             "CUSTOMER_RETENTION",
			Name:             "Customer Retention Rate",
			OrganizationName: org,
			Category:         "operational",
			CurrentValue:     87.3,
			TargetValue:      92.0,
			Unit:             "%",
			ReportingPeriod:  "quarterly",
			AlertEnabled:     true,
			AlertThreshold:   &threshold95,
		},
		{
			Code:             "GROSS_MARGIN_PCT",
			Name:             "Gross Margin %",
			OrganizationName: org,
			Category:         "financial",
			CurrentValue:     34.8,
			TargetValue:      38.0,
			Unit:             "%",
			ReportingPeriod:  "monthly",
			AlertEnabled:     false,
		},
	}

	for _, req := range kpis {
		kpi, err := client.KPIs.Create(ctx, &req)
		if err != nil {
			log.Printf("  [WARN] create %s: %v", req.Code, err)
			continue
		}
		fmt.Printf("  ✓ Created %s — current: %.2f %s (target: %.2f)\n",
			kpi.Code, kpi.CurrentValue, kpi.Unit, kpi.TargetValue)
	}

	
	fmt.Println("\n── Reading NET_REVENUE ────────────────────────────────────────")
	kpi, err := client.KPIs.Get(ctx, "NET_REVENUE", org)
	if err != nil {
		log.Fatal("get:", err)
	}
	printJSON(kpi)

	
	fmt.Println("\n── Updating NET_REVENUE value ─────────────────────────────────")
	newValue := 1_530_000.0
	updated, err := client.KPIs.Update(ctx, "NET_REVENUE", &fastbi.UpdateKPIRequest{
		OrganizationName: org,
		CurrentValue:     &newValue,
	})
	if err != nil {
		log.Println("update:", err)
	} else {
		fmt.Printf("  ✓ Updated current value: %.0f → %.0f\n", kpi.CurrentValue, updated.CurrentValue)
	}

	
	fmt.Println("\n── Listing financial KPIs ─────────────────────────────────────")
	list, err := client.KPIs.List(ctx, org, &fastbi.KPIListFilter{
		Category: "financial",
		Limit:    10,
		OrderBy:  "created_at",
		OrderDir: "DESC",
	})
	if err != nil {
		log.Println("list:", err)
	} else {
		fmt.Printf("  Found %d financial KPIs (total: %d)\n", len(list.Data), list.Total)
		for _, k := range list.Data {
			pct := 0.0
			if k.TargetValue > 0 {
				pct = k.CurrentValue / k.TargetValue * 100
			}
			fmt.Printf("    • %-25s %.2f / %.2f %s  (%.1f%% of target)\n",
				k.Code, k.CurrentValue, k.TargetValue, k.Unit, pct)
		}
	}

	
	fmt.Println("\n── History for NET_REVENUE ────────────────────────────────────")
	history, err := client.KPIs.History(ctx, "NET_REVENUE", org, 5, 0)
	if err != nil {
		log.Println("history:", err)
	} else {
		fmt.Printf("  %d history entries (total: %d)\n", len(history.Data), history.Total)
		for _, entry := range history.Data {
			fmt.Printf("    • %v\n", entry)
		}
	}

	
	fmt.Println("\n── Alert-enabled KPIs ─────────────────────────────────────────")
	alertEnabled := true
	alertList, err := client.KPIs.List(ctx, org, &fastbi.KPIListFilter{
		AlertEnabled: &alertEnabled,
		Limit:        20,
	})
	if err != nil {
		log.Println("alert list:", err)
	} else {
		fmt.Printf("  %d KPI(s) have alerts enabled\n", alertList.Total)
	}

	
	fmt.Println("\n── Deleting created KPIs ──────────────────────────────────────")
	for _, req := range kpis {
		err := client.KPIs.Delete(ctx, req.Code, org)
		if err != nil {
			log.Printf("  [WARN] delete %s: %v", req.Code, err)
		} else {
			fmt.Printf("  ✓ Deleted %s\n", req.Code)
		}
	}

	fmt.Println("\nDone.")
}

func newClient() *fastbi.Client {
	return fastbi.New(fastbi.Config{
		BaseURL:  env("FASTBI_BASE_URL", "http://localhost:3050/api/v1"),
		ClientID: env("FASTBI_CLIENT_ID", "my_client"),
		Secret:   env("FASTBI_SECRET", "my_secret"),
	})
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
