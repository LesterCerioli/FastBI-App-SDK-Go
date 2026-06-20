
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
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

	
	fmt.Println("── Step 1: Model Health Check ─────────────────────────────────")
	health, err := client.ML.LinearRegressionHealth(ctx)
	if err != nil {
		log.Println("  [WARN] health:", err)
	} else {
		printJSON(health)
	}

	
	fmt.Println("\n── Step 2: Generate Training Data ─────────────────────────────")
	
	rng := rand.New(rand.NewSource(42))
	var features [][]float64
	var labels []float64

	baseRevenue := 500_000.0
	for i := 0; i < 24; i++ {
		monthIdx := float64(i + 1)
		marketing := 20_000 + rng.Float64()*30_000
		headcount := 50 + float64(i/3) // grows quarterly
		noise := (rng.Float64() - 0.5) * 40_000

		// Simple linear relationship + trend + noise
		revenue := baseRevenue + monthIdx*8_000 + marketing*3.2 + headcount*500 + noise

		features = append(features, []float64{monthIdx, marketing, headcount})
		labels = append(labels, revenue)
	}

	fmt.Printf("  Training samples: %d\n", len(features))
	fmt.Printf("  Features: [month_index, marketing_spend, headcount]\n")
	fmt.Printf("  Label:    monthly_revenue\n\n")

	
	for i := 0; i < 3; i++ {
		fmt.Printf("  Sample %d: features=%v → revenue=%.0f\n",
			i+1, features[i], labels[i])
	}
	fmt.Println("  ...")

	
	fmt.Println("\n── Step 3: Train Linear Regression ────────────────────────────")
	trainResult, err := client.ML.TrainLinearRegression(ctx, &fastbi.TrainLinearRegressionRequest{
		Features: features,
		Labels:   labels,
	})
	if err != nil {
		log.Fatal("  train:", err)
	}
	fmt.Println("  Training result:")
	printJSON(trainResult)

	
	fmt.Println("\n── Step 4: Model Info ─────────────────────────────────────────")
	info, err := client.ML.LinearRegressionInfo(ctx)
	if err != nil {
		log.Println("  [WARN] info:", err)
	} else {
		printJSON(info)
	}

	
	fmt.Println("\n── Step 5: Single Prediction ──────────────────────────────────")
	
	singlePred, err := client.ML.PredictLinearRegression(ctx, &fastbi.PredictLinearRegressionRequest{
		Features: []float64{25, 45_000, 58},
	})
	if err != nil {
		log.Println("  [WARN] predict:", err)
	} else {
		fmt.Printf("  Input:  month=25, marketing=45000, headcount=58\n")
		fmt.Printf("  Output: %v\n", singlePred)
	}

	
	fmt.Println("\n── Step 6: 6-Month Revenue Forecast (Batch) ───────────────────")
	var batchFeatures [][]float64
	forecastMonths := []struct {
		month     int
		marketing float64
		headcount float64
	}{
		{25, 45_000, 58},
		{26, 48_000, 58},
		{27, 50_000, 60},
		{28, 52_000, 62},
		{29, 55_000, 64},
		{30, 58_000, 65},
	}

	for _, m := range forecastMonths {
		batchFeatures = append(batchFeatures, []float64{float64(m.month), m.marketing, m.headcount})
	}

	batchResult, err := client.ML.BatchPredictLinearRegression(ctx, &fastbi.BatchPredictLinearRegressionRequest{
		Features: batchFeatures,
	})
	if err != nil {
		log.Println("  [WARN] batch predict:", err)
	} else {
		fmt.Println("  Forecast:")
		if preds, ok := batchResult["predictions"].([]any); ok {
			for i, p := range preds {
				m := forecastMonths[i]
				fmt.Printf("    Month %d (mktg=%.0f, hc=%.0f): predicted revenue = %v\n",
					m.month, m.marketing, m.headcount, p)
			}
		} else {
			printJSON(batchResult)
		}
	}

	
	fmt.Println("\n── Step 7: Sales AI Complement ────────────────────────────────")
	insight, err := client.Sales.GenerateInsights(ctx)
	if err != nil {
		log.Println("  [WARN] insights:", err)
	} else {
		fmt.Println("  AI-generated sales insights (qualitative complement to the regression forecast):")
		printJSON(insight)
	}

	salesPred, err := client.Sales.PredictTrend(ctx, &fastbi.PredictSalesTrendRequest{
		OrganizationName: "Acme Corp",
		MonthsAhead:      6,
		Region:           "southeast",
	})
	if err != nil {
		log.Println("  [WARN] sales predict:", err)
	} else {
		fmt.Println("  Sales trend prediction:")
		printJSON(salesPred)
	}

	
	fmt.Println("\n── Step 8: Post-Training Health Check ─────────────────────────")
	health2, err := client.ML.LinearRegressionHealth(ctx)
	if err != nil {
		log.Println("  [WARN] health:", err)
	} else {
		printJSON(health2)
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
