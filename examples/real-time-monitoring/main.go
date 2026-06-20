
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	fastbi "github.com/fastbi/fastbi-app-sdk"
)

func main() {
	client := fastbi.New(fastbi.Config{
		BaseURL:  env("FASTBI_BASE_URL", "http://localhost:3050/api/v1"),
		ClientID: env("FASTBI_CLIENT_ID", "my_client"),
		Secret:   env("FASTBI_SECRET", "my_secret"),
	})

	org := "Acme Corp"

	
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	fmt.Println("FastBI Real-Time Monitor")
	fmt.Println("========================")
	fmt.Println("Press Ctrl-C to stop.")
	fmt.Println()

	
	snapCtx, snapCancel := context.WithTimeout(ctx, 10*time.Second)
	defer snapCancel()

	snapshot, err := client.Stream.MetricsSnapshot(snapCtx)
	if err != nil {
		log.Printf("[WARN] metrics snapshot: %v", err)
	} else {
		fmt.Println("── System Snapshot ────────────────────────────────────────────")
		printJSON(snapshot)
		fmt.Println()
	}

	
	pipeCtx, pipeCancel := context.WithTimeout(ctx, 10*time.Second)
	defer pipeCancel()

	_, err = client.Stream.CreatePipeline(pipeCtx, &fastbi.CreatePipelineRequest{
		Name:             "revenue-realtime",
		OrganizationName: org,
		Config: map[string]any{
			"aggregation":     "sum",
			"field":           "revenue",
			"window_seconds":  60,
			"emit_interval":   10,
		},
	})
	if err != nil {
		log.Printf("[WARN] create pipeline: %v", err)
	} else {
		fmt.Println("── Pipeline 'revenue-realtime' created ────────────────────────")
	}

	
	scanCtx, scanCancel := context.WithTimeout(ctx, 10*time.Second)
	defer scanCancel()

	scanResult, err := client.Stream.TriggerAnomalyScan(scanCtx)
	if err != nil {
		log.Printf("[WARN] trigger anomaly scan: %v", err)
	} else {
		fmt.Printf("── Anomaly scan triggered: %v\n\n", scanResult)
	}

	
	type streamDef struct {
		name    string
		open    func(context.Context) (<-chan fastbi.SSEEvent, error)
	}

	streams := []streamDef{
		{
			name: "KPIs (all)",
			open: client.Stream.KPIs,
		},
		{
			name: "KPI: NET_REVENUE",
			open: func(ctx context.Context) (<-chan fastbi.SSEEvent, error) {
				return client.Stream.KPIByCode(ctx, "NET_REVENUE")
			},
		},
		{
			name: "Anomalies",
			open: client.Stream.Anomalies,
		},
		{
			name: "Pipeline: revenue-realtime",
			open: func(ctx context.Context) (<-chan fastbi.SSEEvent, error) {
				return client.Stream.StreamPipeline(ctx, "revenue-realtime")
			},
		},
	}

	var wg sync.WaitGroup
	for _, sd := range streams {
		sd := sd
		wg.Add(1)
		go func() {
			defer wg.Done()
			ch, err := sd.open(ctx)
			if err != nil {
				log.Printf("[%s] failed to open stream: %v", sd.name, err)
				return
			}
			fmt.Printf("[%s] stream connected\n", sd.name)
			for ev := range ch {
				label := ev.Event
				if label == "" {
					label = "message"
				}
				fmt.Printf("[%s] event=%-20s data=%s\n", sd.name, label, truncate(ev.Data, 120))
			}
			fmt.Printf("[%s] stream closed\n", sd.name)
		}()
	}

	
	wg.Add(1)
	go func() {
		defer wg.Done()
		ch, err := client.Stream.Metrics(ctx)
		if err != nil {
			log.Printf("[Metrics] open: %v", err)
			return
		}
		fmt.Println("[Metrics] stream connected")
		for ev := range ch {
			// Metrics events typically contain JSON — pretty-print them.
			var m map[string]any
			if json.Unmarshal([]byte(ev.Data), &m) == nil {
				b, _ := json.Marshal(m)
				fmt.Printf("[Metrics] %s\n", b)
			} else {
				fmt.Printf("[Metrics] %s\n", ev.Data)
			}
		}
	}()

	
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				pollCtx, pollCancel := context.WithTimeout(ctx, 5*time.Second)
				result, err := client.Stream.GetPipelineResult(pollCtx, "revenue-realtime")
				pollCancel()
				if err != nil {
					log.Printf("[Pipeline Poll] %v", err)
					continue
				}
				fmt.Printf("[Pipeline Poll] latest aggregate: %v\n", result)
			}
		}
	}()

	
	<-ctx.Done()
	fmt.Println("\nShutting down…")

	
	cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cleanCancel()
	if err := client.Stream.StopPipeline(cleanCtx, "revenue-realtime"); err != nil {
		log.Printf("[WARN] stop pipeline: %v", err)
	} else {
		fmt.Println("Pipeline 'revenue-realtime' stopped.")
	}

	wg.Wait()
	fmt.Println("Done.")
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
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
