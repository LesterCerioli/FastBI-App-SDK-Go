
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

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	org := "Acme Corp"

	
	fmt.Println("── Brand Configuration ────────────────────────────────────────")
	brand, err := client.Organizations.CreateBrandConfig(ctx, &fastbi.CreateBrandConfigRequest{
		OrganizationName: org,
		PrimaryColor:     "#0056b3",
		SecondaryColor:   "#6c757d",
		LogoURL:          "https://cdn.acme.com/logo.svg",
		FontFamily:       "Inter",
		Custom: map[string]any{
			"header_style": "dark",
			"chart_theme":  "corporate",
		},
	})
	if err != nil {
		log.Println("  [WARN] create brand config:", err, "(may already exist)")
	} else {
		fmt.Printf("  ✓ Brand created for %q — primary: %s\n", brand.OrganizationName, brand.PrimaryColor)
	}

	
	fmt.Println("\n── Fetch Brand Config ─────────────────────────────────────────")
	fetchedBrand, err := client.Organizations.GetBrandConfig(ctx, org)
	if err != nil {
		log.Println("  [WARN] get brand:", err)
	} else {
		printJSON(fetchedBrand)
	}

	
	fmt.Println("\n── Dashboard Template ─────────────────────────────────────────")
	tmpl, err := client.Dashboards.CreateTemplate(ctx, &fastbi.CreateDashboardTemplateRequest{
		Name:        "Executive Overview",
		Description: "High-level KPI summary for C-level stakeholders",
		Layout: map[string]any{
			"columns": 12,
			"rows":    8,
			"theme":   "corporate",
		},
	})
	if err != nil {
		log.Println("  [WARN] create template:", err)
	} else {
		fmt.Printf("  ✓ Template %q created (ID: %s)\n", tmpl.Name, tmpl.ID)
	}

	
	templates, err := client.Dashboards.ListTemplates(ctx, nil)
	if err != nil {
		log.Println("  [WARN] list templates:", err)
	} else {
		fmt.Printf("  Available templates (%d):\n", len(templates))
		for _, t := range templates {
			fmt.Printf("    • %s — %s\n", t.Name, t.Description)
		}
	}

	
	fmt.Println("\n── Creating Dashboard ─────────────────────────────────────────")
	templateID := ""
	if tmpl != nil {
		templateID = tmpl.ID
	}

	dash, err := client.Dashboards.Create(ctx, &fastbi.CreateDashboardRequest{
		Name:             "Q2 2025 Executive Dashboard",
		OrganizationName: org,
		TemplateID:       templateID,
		Layout: map[string]any{
			"columns": 12,
		},
	})
	if err != nil {
		log.Fatal("create dashboard:", err)
	}
	fmt.Printf("  ✓ Dashboard %q created (slug: %s)\n", dash.Name, dash.Slug)

	
	fmt.Println("\n── Adding Widgets ─────────────────────────────────────────────")

	widgets := []fastbi.AddWidgetRequest{
		{
			Title: "Net Revenue MTD",
			Type:  "metric_card",
			Config: map[string]any{
				"kpi_code":         "NET_REVENUE",
				"format":           "currency",
				"show_trend":       true,
				"comparison":       "previous_month",
			},
			Position: map[string]any{"x": 0, "y": 0, "w": 4, "h": 2},
		},
		{
			Title: "Customer Retention Trend",
			Type:  "line_chart",
			Config: map[string]any{
				"kpi_code": "CUSTOMER_RETENTION",
				"period":   "12m",
				"color":    "#0056b3",
			},
			Position: map[string]any{"x": 4, "y": 0, "w": 8, "h": 4},
		},
		{
			Title: "Gross Margin by Product",
			Type:  "bar_chart",
			Config: map[string]any{
				"data_source": "gross_margin",
				"breakdown":   "product",
				"top_n":       10,
				"sort":        "desc",
			},
			Position: map[string]any{"x": 0, "y": 4, "w": 6, "h": 4},
		},
		{
			Title: "Revenue by Region",
			Type:  "map_chart",
			Config: map[string]any{
				"data_source": "revenue",
				"dimension":   "region",
				"color_scale": "blue",
			},
			Position: map[string]any{"x": 6, "y": 4, "w": 6, "h": 4},
		},
	}

	var createdWidgetTitles []string
	for _, wReq := range widgets {
		w, err := client.Dashboards.AddWidget(ctx, dash.Slug, &wReq)
		if err != nil {
			log.Printf("  [WARN] add widget %q: %v", wReq.Title, err)
			continue
		}
		createdWidgetTitles = append(createdWidgetTitles, w.Title)
		fmt.Printf("  ✓ Added widget %q (%s)\n", w.Title, w.Type)
	}

	
	fmt.Println("\n── Listing Widgets ────────────────────────────────────────────")
	existingWidgets, err := client.Dashboards.ListWidgets(ctx, dash.Slug)
	if err != nil {
		log.Println("  list widgets:", err)
	} else {
		fmt.Printf("  %d widget(s) on dashboard %q:\n", len(existingWidgets), dash.Name)
		for _, w := range existingWidgets {
			fmt.Printf("    • %-30s type=%-15s pos=%v\n", w.Title, w.Type, w.Position)
		}
	}

	
	if len(createdWidgetTitles) > 0 {
		fmt.Println("\n── Updating First Widget ──────────────────────────────────────")
		newTitle := "Net Revenue MTD (USD)"
		updatedW, err := client.Dashboards.UpdateWidget(ctx, dash.Slug, createdWidgetTitles[0], &fastbi.UpdateWidgetRequest{
			Title: &newTitle,
			Config: map[string]any{
				"kpi_code":   "NET_REVENUE",
				"format":     "currency",
				"show_trend": true,
				"threshold":  80,
			},
		})
		if err != nil {
			log.Println("  [WARN] update widget:", err)
		} else {
			fmt.Printf("  ✓ Widget renamed to %q\n", updatedW.Title)
		}
	}

	
	fmt.Println("\n── Updating Dashboard ─────────────────────────────────────────")
	newName := "Q2 2025 Executive Dashboard (Final)"
	_, err = client.Dashboards.Update(ctx, dash.Slug, &fastbi.UpdateDashboardRequest{
		Name: &newName,
	})
	if err != nil {
		log.Println("  [WARN] update dashboard:", err)
	} else {
		fmt.Printf("  ✓ Dashboard renamed to %q\n", newName)
	}

	
	fmt.Println("\n── Final Dashboard State ──────────────────────────────────────")
	finalDash, err := client.Dashboards.Get(ctx, dash.Slug)
	if err != nil {
		log.Println("  get dashboard:", err)
	} else {
		printJSON(finalDash)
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
