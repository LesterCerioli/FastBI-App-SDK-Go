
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
	template := "monthly-financial"

	
	fmt.Println("── Step 1: Create Report Run ──────────────────────────────────")
	run, err := client.Reports.CreateRun(ctx, &fastbi.CreateRunRequest{
		TemplateName:     template,
		OrganizationName: org,
		Parameters: map[string]any{
			"period":    "2025-06",
			"currency":  "USD",
			"precision": 2,
		},
	})
	if err != nil {
		log.Fatal("create run:", err)
	}
	fmt.Printf("  ✓ Run created — ID: %s | Stage: %s | Status: %s\n",
		run.ID, run.Stage, run.Status)

	
	fmt.Println("\n── Step 2: Job Queue Overview ─────────────────────────────────")
	metrics, err := client.Reports.GetQueueMetrics(ctx)
	if err != nil {
		log.Println("  [WARN] queue metrics:", err)
	} else {
		printJSON(metrics)
	}

	jobs, err := client.Reports.ListJobs(ctx)
	if err != nil {
		log.Println("  [WARN] list jobs:", err)
	} else {
		fmt.Printf("  %d job(s) in the queue\n", len(jobs))
	}

	
	fmt.Println("\n── Step 3: Advance Through Lifecycle Stages ───────────────────")

	stages := []struct {
		target   string
		metadata map[string]any
	}{
		{"data_collection", map[string]any{"source": "prod-db", "rows": 125_430}},
		{"analysis", map[string]any{"engine": "fastbi-analytics-v2"}},
		{"in_review", map[string]any{"reviewer": "finance@acme.com"}},
	}

	for _, s := range stages {
		transitioned, err := client.Reports.TransitionRun(ctx, run.CreatedAt, &fastbi.TransitionRunRequest{
			TargetStage: s.target,
			Metadata:    s.metadata,
		})
		if err != nil {
			log.Printf("  [WARN] transition to %q: %v", s.target, err)
			continue
		}
		fmt.Printf("  ✓ Stage: %s → %s (status: %s)\n", run.Stage, transitioned.Stage, transitioned.Status)
		run = transitioned
	}

	
	fmt.Println("\n── Step 4: Review Details ─────────────────────────────────────")
	review, err := client.Reports.GetReviewDetails(ctx, run.ID)
	if err != nil {
		log.Println("  [WARN] get review:", err)
	} else {
		printJSON(review)
	}

	
	fmt.Println("\n── Step 5: Generate AI Narrative ──────────────────────────────")
	narrative, err := client.Reports.GenerateNarrative(ctx, &fastbi.GenerateNarrativeRequest{
		RunID:            run.ID,
		OrganizationName: org,
		Language:         "en",
	})
	if err != nil {
		log.Println("  [WARN] generate narrative:", err)
	} else {
		printJSON(narrative)
	}

	
	fmt.Println("\n── Step 6: Override Report Section ────────────────────────────")
	_, err = client.Reports.OverrideSection(ctx, run.ID, "revenue-summary", &fastbi.OverrideSectionRequest{
		Override:  map[string]any{"commentary": "Revenue increased by 8.2% driven by enterprise segment growth."},
		UpdatedBy: "cfo@acme.com",
	})
	if err != nil {
		log.Println("  [WARN] override section:", err)
	} else {
		fmt.Println("  ✓ Revenue summary section overridden")
	}

	
	fmt.Println("\n── Step 7: Approve Review ─────────────────────────────────────")
	_, err = client.Reports.ApproveReview(ctx, run.ID, &fastbi.ApproveReviewRequest{
		ApprovedBy: "cfo@acme.com",
		Comment:    "Approved after reviewing the revenue section override.",
	})
	if err != nil {
		log.Println("  [WARN] approve review:", err)
	} else {
		fmt.Println("  ✓ Review approved by cfo@acme.com")
	}

	
	fmt.Println("\n── Step 8: Export Artifacts ───────────────────────────────────")

	
	_, err = client.Exports.ExportExcel(ctx, run.ID, &fastbi.ExcelExportRequest{
		OrganizationName: org,
		Options: map[string]any{
			"include_charts": true,
			"sheet_per_kpi":  true,
		},
	})
	if err != nil {
		log.Println("  [WARN] excel export:", err)
	} else {
		excelURL := client.Exports.DownloadExcelURL(run.ID)
		fmt.Printf("  ✓ Excel ready — download: %s\n", excelURL)
	}

	
	_, err = client.Exports.UpsertCSVProfile(ctx, template, &fastbi.UpsertCSVProfileRequest{
		Fields: []fastbi.CSVFieldMapping{
			{SourceField: "period", ColumnName: "Reporting Period", Order: 1},
			{SourceField: "revenue", ColumnName: "Total Revenue (USD)", Order: 2},
			{SourceField: "gross_margin_pct", ColumnName: "Gross Margin %", Order: 3},
			{SourceField: "net_income", ColumnName: "Net Income (USD)", Order: 4},
		},
	})
	if err != nil {
		log.Println("  [WARN] upsert CSV profile:", err)
	}

	_, err = client.Exports.ExportCSV(ctx, run.CreatedAt, &fastbi.CSVExportRequest{
		OrganizationName: org,
		ProfileName:      template,
	})
	if err != nil {
		log.Println("  [WARN] csv export:", err)
	} else {
		csvURL := client.Exports.DownloadCSVURL(run.CreatedAt)
		fmt.Printf("  ✓ CSV ready — download: %s\n", csvURL)
	}

	
	_, err = client.Exports.RenderPDF(ctx, run.ID, &fastbi.PDFRenderRequest{
		OrganizationName: org,
		BrandName:        "acme-brand",
		Options: map[string]any{
			"page_size":   "A4",
			"orientation": "portrait",
			"watermark":   "CONFIDENTIAL",
		},
	})
	if err != nil {
		log.Println("  [WARN] pdf render:", err)
	} else {
		pdfURL := client.Exports.DownloadPDFURL(run.ID)
		fmt.Printf("  ✓ PDF ready — download: %s\n", pdfURL)
	}

	
	fmt.Println("\n── Step 9: List Recent Runs ───────────────────────────────────")
	runs, err := client.Reports.ListRuns(ctx, org, 5, 0)
	if err != nil {
		log.Println("  list runs:", err)
	} else {
		for _, r := range runs {
			fmt.Printf("  • %s — stage: %-20s status: %s\n", r.ID, r.Stage, r.Status)
		}
	}

	
	fmt.Println("\n── Step 10: Schedule Recurring Report ─────────────────────────")
	schedule, err := client.Reports.CreateSchedule(ctx, &fastbi.CreateScheduleRequest{
		Name:         "monthly-financial-close",
		TemplateName: template,
		CronExpr:     "0 6 1 * *", // 06:00 AM on the 1st of every month
		Parameters: map[string]any{
			"currency":  "USD",
			"precision": 2,
		},
	})
	if err != nil {
		log.Println("  [WARN] create schedule:", err)
	} else {
		fmt.Printf("  ✓ Schedule %q created — cron: %s\n", schedule.Name, schedule.CronExpr)
	}

	
	schedules, err := client.Reports.ListSchedules(ctx)
	if err != nil {
		log.Println("  list schedules:", err)
	} else {
		fmt.Printf("  Active schedules (%d):\n", len(schedules))
		for _, s := range schedules {
			status := "disabled"
			if s.Enabled {
				status = "enabled"
			}
			fmt.Printf("    • %-35s cron: %-15s [%s]\n", s.Name, s.CronExpr, status)
		}
	}

	
	fmt.Println("\n── Step 11: Knowledge Base ────────────────────────────────────")
	sources, err := client.Reports.ListKnowledgeSources(ctx)
	if err != nil {
		log.Println("  [WARN] list sources:", err)
	} else {
		fmt.Printf("  %d knowledge source(s) indexed\n", len(sources))
	}

	context_, err := client.Reports.RetrieveContext(ctx, "revenue growth drivers Q2 2025", 5)
	if err != nil {
		log.Println("  [WARN] retrieve context:", err)
	} else {
		printJSON(context_)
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
