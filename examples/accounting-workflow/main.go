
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

	
	fmt.Println("── Step 1: Create Accounting Templates ────────────────────────")

	templates := []fastbi.CreateAccountingTemplateRequest{
		{
			Name:     "ICMS Monthly",
			Category: "tax",
			Structure: map[string]any{
				"steps": []map[string]any{
					{"id": "collect", "name": "Data Collection", "required": true},
					{"id": "calculate", "name": "ICMS Calculation", "required": true},
					{"id": "reconcile", "name": "Reconciliation", "required": true},
					{"id": "file", "name": "Filing", "required": true},
					{"id": "pay", "name": "Payment", "required": true},
				},
				"deadline_day": 20,
			},
			TaxRegime:      strPtr("simples_nacional"),
			FiscalPeriod:   strPtr("monthly"),
			RegulatoryBody: strPtr("sefaz"),
		},
		{
			Name:     "PIS/COFINS Quarterly",
			Category: "tax",
			Structure: map[string]any{
				"steps": []map[string]any{
					{"id": "collect", "name": "Revenue Data Collection", "required": true},
					{"id": "calculate", "name": "PIS/COFINS Calculation", "required": true},
					{"id": "deductions", "name": "Credit Deductions", "required": false},
					{"id": "file", "name": "SPED Fiscal Submission", "required": true},
				},
				"deadline_day": 25,
			},
			TaxRegime:      strPtr("lucro_presumido"),
			FiscalPeriod:   strPtr("quarterly"),
			RegulatoryBody: strPtr("receita_federal"),
		},
		{
			Name:     "Annual Financial Close",
			Category: "financial_close",
			Structure: map[string]any{
				"steps": []map[string]any{
					{"id": "trial_balance", "name": "Trial Balance", "required": true},
					{"id": "adjustments", "name": "Year-End Adjustments", "required": true},
					{"id": "depreciation", "name": "Depreciation Run", "required": true},
					{"id": "accruals", "name": "Accruals & Deferrals", "required": true},
					{"id": "statements", "name": "Financial Statements", "required": true},
					{"id": "audit", "name": "External Audit", "required": false},
					{"id": "sign_off", "name": "Board Sign-Off", "required": true},
				},
				"deadline_month": 3,
				"deadline_day":   31,
			},
			FiscalPeriod:   strPtr("annual"),
			RegulatoryBody: strPtr("cfc"),
		},
	}

	var createdNames []string
	for _, req := range templates {
		tmpl, err := client.Accounting.CreateTemplate(ctx, &req)
		if err != nil {
			log.Printf("  [WARN] create %q: %v", req.Name, err)
			continue
		}
		createdNames = append(createdNames, tmpl.Name)
		fmt.Printf("  ✓ Template %q — category: %s, fiscal period: %s\n",
			tmpl.Name, tmpl.Category, tmpl.FiscalPeriod)
	}

	
	fmt.Println("\n── Step 2: List All Templates ─────────────────────────────────")
	all, err := client.Accounting.GetAllTemplates(ctx)
	if err != nil {
		log.Println("  [WARN] get all:", err)
	} else {
		fmt.Printf("  %d template(s) registered:\n", len(all))
		for _, t := range all {
			fmt.Printf("    • %-35s category=%-20s regime=%s\n",
				t.Name, t.Category, t.TaxRegime)
		}
	}

	
	fmt.Println("\n── Step 3: Filter Templates ───────────────────────────────────")

	taxTemplates, err := client.Accounting.GetTemplatesByCategory(ctx, "tax")
	if err != nil {
		log.Println("  [WARN] by category:", err)
	} else {
		fmt.Printf("  Tax templates (%d):\n", len(taxTemplates))
		for _, t := range taxTemplates {
			fmt.Printf("    • %s\n", t.Name)
		}
	}

	snTemplates, err := client.Accounting.GetTemplatesByTaxRegime(ctx, "simples_nacional")
	if err != nil {
		log.Println("  [WARN] by tax regime:", err)
	} else {
		fmt.Printf("  Simples Nacional templates (%d):\n", len(snTemplates))
		for _, t := range snTemplates {
			fmt.Printf("    • %s\n", t.Name)
		}
	}

	
	fmt.Println("\n── Step 4: Update Template ────────────────────────────────────")
	newName := "ICMS Monthly (v2)"
	updatedTmpl, err := client.Accounting.UpdateTemplate(ctx, "ICMS Monthly", &fastbi.UpdateAccountingTemplateRequest{
		Name: &newName,
		Structure: map[string]any{
			"steps": []map[string]any{
				{"id": "collect", "name": "Data Collection", "required": true},
				{"id": "validate", "name": "Data Validation", "required": true},
				{"id": "calculate", "name": "ICMS Calculation", "required": true},
				{"id": "reconcile", "name": "Reconciliation", "required": true},
				{"id": "file", "name": "SEFAZ Submission", "required": true},
				{"id": "pay", "name": "Payment", "required": true},
			},
			"deadline_day": 20,
			"notes":        "Added data validation step.",
		},
	})
	if err != nil {
		log.Println("  [WARN] update:", err)
	} else {
		fmt.Printf("  ✓ Template updated to %q\n", updatedTmpl.Name)
	}

	
	fmt.Println("\n── Step 5: Create Workflows for FY 2025 ───────────────────────")

	fiscalYear := 2025
	workflowDefs := []fastbi.CreateWorkflowFromTemplateRequest{
		{
			TemplateName:     "ICMS Monthly (v2)",
			TemplateCategory: "tax",
			FiscalYear:       fiscalYear,
			FiscalPeriod:     strPtr("monthly"),
			Name:             strPtr("ICMS Jan/2025"),
			Customization: map[string]any{
				"month":     "2025-01",
				"state":     "SP",
				"due_date":  "2025-01-20",
			},
		},
		{
			TemplateName:     "PIS/COFINS Quarterly",
			TemplateCategory: "tax",
			FiscalYear:       fiscalYear,
			FiscalPeriod:     strPtr("quarterly"),
			Name:             strPtr("PIS/COFINS Q1/2025"),
			Customization: map[string]any{
				"quarter":    "Q1",
				"due_date":   "2025-04-25",
			},
		},
		{
			TemplateName:     "Annual Financial Close",
			TemplateCategory: "financial_close",
			FiscalYear:       fiscalYear,
			FiscalPeriod:     strPtr("annual"),
			Name:             strPtr("Annual Close FY 2025"),
			Customization: map[string]any{
				"auditor":    "Ernst & Young",
				"due_date":   "2026-03-31",
			},
		},
	}

	for _, wf := range workflowDefs {
		result, err := client.Accounting.CreateWorkflowFromTemplate(ctx, &wf)
		if err != nil {
			log.Printf("  [WARN] create workflow from %q: %v", wf.TemplateName, err)
			continue
		}
		fmt.Printf("  ✓ Workflow %q created\n", *wf.Name)
		printJSON(result)
	}

	
	fmt.Println("\n── Step 6: Workflows for FY 2025 ─────────────────────────────")
	workflows, err := client.Accounting.GetWorkflowsByFiscalPeriod(ctx, "2025")
	if err != nil {
		log.Println("  [WARN] get workflows:", err)
	} else {
		fmt.Printf("  %d workflow(s) for FY 2025:\n", len(workflows))
		for _, w := range workflows {
			printJSON(w)
		}
	}

	
	fmt.Println("\n── Step 7: Compliance Calendar 2025 ───────────────────────────")
	calendar, err := client.Accounting.GetComplianceCalendar(ctx, "2025")
	if err != nil {
		log.Println("  [WARN] calendar:", err)
	} else {
		printJSON(calendar)
	}

	
	fmt.Println("\n── Step 8: AI Workflow Analytics ──────────────────────────────")

	status, err := client.AI.GetAccountingWorkflowStatus(ctx)
	if err != nil {
		log.Println("  [WARN] workflow status:", err)
	} else {
		fmt.Println("  Accounting Workflow Status:")
		printJSON(status)
	}

	blocked, err := client.AI.GetBlockedWorkflows(ctx)
	if err != nil {
		log.Println("  [WARN] blocked:", err)
	} else {
		fmt.Println("  Blocked Workflows:")
		printJSON(blocked)
	}

	completion, err := client.AI.CompareAccountingCompletionByYear(ctx)
	if err != nil {
		log.Println("  [WARN] completion by year:", err)
	} else {
		fmt.Println("  Completion by Year:")
		printJSON(completion)
	}

	fmt.Println("\nDone.")
}

func strPtr(s string) *string { return &s }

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
