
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

	
	fmt.Println("── Step 1: Register Database Connections ──────────────────────")

	connections := []fastbi.RegisterConnectionRequest{
		{
			OrganizationName:    org,
			ConnectionName:      "prod-postgres",
			Host:                env("DB_HOST", "db.acme.com"),
			Port:                5432,
			DatabaseName:        "analytics",
			Username:            env("DB_USER", "reader"),
			Password:            env("DB_PASS", "s3cr3t"),
			DBType:              fastbi.DBTypePostgres,
			SSLMode:             "require",
			MaxRowsLimit:        10_000,
			QueryTimeoutSeconds: 30,
		},
		{
			OrganizationName:    org,
			ConnectionName:      "sales-mysql",
			Host:                env("MYSQL_HOST", "mysql.acme.com"),
			Port:                3306,
			DatabaseName:        "crm",
			Username:            env("MYSQL_USER", "crm_reader"),
			Password:            env("MYSQL_PASS", "crm_pass"),
			DBType:              fastbi.DBTypeMySQL,
			MaxRowsLimit:        5_000,
			QueryTimeoutSeconds: 20,
		},
	}

	for _, req := range connections {
		result, err := client.Connections.Register(ctx, &req)
		if err != nil {
			log.Printf("  [WARN] register %q: %v", req.ConnectionName, err)
			continue
		}
		fmt.Printf("  ✓ Registered %q (%s) — %v\n", req.ConnectionName, req.DBType, result)
	}

	
	fmt.Println("\n── Step 2: List Connections ───────────────────────────────────")
	connList, err := client.Connections.List(ctx, org)
	if err != nil {
		log.Println("  list:", err)
	} else {
		fmt.Printf("  %d connection(s) registered:\n", len(connList))
		for _, c := range connList {
			fmt.Printf("    • %v\n", c)
		}
	}

	// ── 3. Test connectivity ──────────────────────────────────────────────────
	fmt.Println("\n── Step 3: Test Connectivity ──────────────────────────────────")
	testResult, err := client.Connections.Test(ctx, "prod-postgres")
	if err != nil {
		log.Println("  [WARN] test prod-postgres:", err)
	} else {
		fmt.Printf("  prod-postgres: %v\n", testResult)
	}

	
	fmt.Println("\n── Step 4: Schema Discovery ───────────────────────────────────")
	tables, err := client.Connections.ListTables(ctx, "prod-postgres")
	if err != nil {
		log.Println("  [WARN] list tables:", err)
	} else {
		fmt.Printf("  Tables in prod-postgres (%d):\n", len(tables))
		for _, t := range tables {
			fmt.Printf("    • %v\n", t)
		}
	}

	
	schema, err := client.Connections.GetTableSchema(ctx, "prod-postgres", "sales_transactions")
	if err != nil {
		log.Println("  [WARN] table schema:", err)
	} else {
		fmt.Println("  Schema for 'sales_transactions':")
		printJSON(schema)
	}

	
	fmt.Println("\n── Step 5: Query Validation ───────────────────────────────────")
	validateResult, err := client.Connections.ValidateQuery(ctx, "prod-postgres", &fastbi.ExecuteQueryRequest{
		OrganizationName: org,
		Query: `SELECT
			  product_category,
			  SUM(amount) AS total_revenue,
			  COUNT(*) AS transaction_count,
			  AVG(amount) AS avg_ticket
			FROM sales_transactions
			WHERE created_at >= $1
			GROUP BY product_category
			ORDER BY total_revenue DESC`,
		Params: []any{"2025-01-01"},
	})
	if err != nil {
		log.Println("  [WARN] validate:", err)
	} else {
		printJSON(validateResult)
	}

	
	fmt.Println("\n── Step 6: Row Count Estimate ─────────────────────────────────")
	estimate, err := client.Connections.EstimateRowCount(ctx, "prod-postgres", &fastbi.ExecuteQueryRequest{
		OrganizationName: org,
		Query:            "SELECT * FROM sales_transactions WHERE created_at >= $1",
		Params:           []any{"2025-01-01"},
	})
	if err != nil {
		log.Println("  [WARN] estimate:", err)
	} else {
		fmt.Printf("  Estimated rows: %v\n", estimate)
	}

	
	fmt.Println("\n── Step 7: Execute Queries ────────────────────────────────────")

	
	fmt.Println("  Revenue by category (cached for 5 minutes):")
	rows, err := client.Connections.ExecuteQuery(ctx, "prod-postgres", &fastbi.ExecuteQueryRequest{
		OrganizationName: org,
		Query: `SELECT product_category, SUM(amount) AS revenue
			FROM sales_transactions
			WHERE created_at >= $1
			GROUP BY product_category
			ORDER BY revenue DESC
			LIMIT 10`,
		Params:          []any{"2025-01-01"},
		UseCache:        true,
		CacheTTLSeconds: 300,
	})
	if err != nil {
		log.Println("  [WARN] execute:", err)
	} else {
		printJSON(rows)
	}

	
	fmt.Println("\n── Step 8: Batch Query Execution ──────────────────────────────")
	batchResult, err := client.Connections.ExecuteBatch(ctx, &fastbi.BatchExecuteRequest{
		OrganizationName: org,
		Queries: []fastbi.BatchQueryItem{
			{
				ConnectionName: "prod-postgres",
				Query:          "SELECT COUNT(*) AS total_customers FROM customers",
			},
			{
				ConnectionName: "prod-postgres",
				Query:          "SELECT COUNT(*) AS active_orders FROM orders WHERE status = $1",
				Params:         []any{"active"},
			},
			{
				ConnectionName: "sales-mysql",
				Query:          "SELECT COUNT(*) AS open_leads FROM leads WHERE stage = 'qualified'",
			},
		},
	})
	if err != nil {
		log.Println("  [WARN] batch:", err)
	} else {
		fmt.Println("  Batch results:")
		printJSON(batchResult)
	}

	// ── 9. Save named queries ─────────────────────────────────────────────────
	fmt.Println("\n── Step 9: Save Named Queries ─────────────────────────────────")
	savedQueries := []fastbi.SaveQueryRequest{
		{
			OrganizationName: org,
			Name:             "top-revenue-by-category",
			ConnectionName:   "prod-postgres",
			Query: `SELECT product_category, SUM(amount) AS revenue
				FROM sales_transactions
				WHERE created_at BETWEEN $1 AND $2
				GROUP BY product_category
				ORDER BY revenue DESC
				LIMIT 10`,
			Description: "Top 10 product categories by revenue for a given date range.",
		},
		{
			OrganizationName: org,
			Name:             "monthly-active-customers",
			ConnectionName:   "prod-postgres",
			Query: `SELECT DATE_TRUNC('month', last_order_at) AS month, COUNT(DISTINCT customer_id) AS mau
				FROM orders
				GROUP BY 1 ORDER BY 1 DESC`,
			Description: "Monthly active customers (MAU) trend.",
		},
	}

	for _, sq := range savedQueries {
		_, err := client.Connections.SaveQuery(ctx, &sq)
		if err != nil {
			log.Printf("  [WARN] save %q: %v", sq.Name, err)
		} else {
			fmt.Printf("  ✓ Saved query %q\n", sq.Name)
		}
	}

	
	saved, err := client.Connections.GetSavedQueries(ctx, org)
	if err != nil {
		log.Println("  [WARN] list saved:", err)
	} else {
		fmt.Printf("  %d saved query/queries:\n", len(saved))
		for _, q := range saved {
			fmt.Printf("    • %v\n", q)
		}
	}

	
	fmt.Println("\n── Step 10: Cache Management ──────────────────────────────────")
	cacheStats, err := client.Connections.GetCacheStats(ctx)
	if err != nil {
		log.Println("  [WARN] cache stats:", err)
	} else {
		fmt.Println("  Query cache stats:")
		printJSON(cacheStats)
	}

	
	connStats, err := client.Connections.GetConnectionStats(ctx)
	if err != nil {
		log.Println("  [WARN] conn stats:", err)
	} else {
		fmt.Println("  Connection stats:")
		printJSON(connStats)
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
