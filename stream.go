package fastbi

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)


type SSEEvent struct {
	
	ID string
	
	Event string
	
	Data string
}


type CreatePipelineRequest struct {
	Name             string         `json:"name"`
	OrganizationName string         `json:"organization_name"`
	Config           map[string]any `json:"config,omitempty"`
}


type GenerateReportStreamRequest struct {
	TemplateName     string         `json:"template_name"`
	OrganizationName string         `json:"organization_name"`
	Parameters       map[string]any `json:"parameters,omitempty"`
}


type StreamService struct{ c *Client }


func (s *StreamService) Events(ctx context.Context) (<-chan SSEEvent, error) {
	return s.openStream(ctx, http.MethodGet, "/stream/events", nil)
}


func (s *StreamService) Health(ctx context.Context) (<-chan SSEEvent, error) {
	return s.openStream(ctx, http.MethodGet, "/stream/health", nil)
}


func (s *StreamService) KPIs(ctx context.Context) (<-chan SSEEvent, error) {
	return s.openStream(ctx, http.MethodGet, "/stream/kpis", nil)
}


func (s *StreamService) KPIByCode(ctx context.Context, code string) (<-chan SSEEvent, error) {
	return s.openStream(ctx, http.MethodGet, fmt.Sprintf("/stream/kpis/%s", code), nil)
}


func (s *StreamService) Anomalies(ctx context.Context) (<-chan SSEEvent, error) {
	return s.openStream(ctx, http.MethodGet, "/stream/anomalies", nil)
}


func (s *StreamService) AnomaliesByOrg(ctx context.Context, organizationName string) (<-chan SSEEvent, error) {
	return s.openStream(ctx, http.MethodGet, fmt.Sprintf("/stream/anomalies/%s", organizationName), nil)
}


func (s *StreamService) TriggerAnomalyScan(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, "/stream/anomalies/trigger", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *StreamService) CreatePipeline(ctx context.Context, req *CreatePipelineRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, "/stream/pipelines", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *StreamService) ListPipelines(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/stream/pipelines", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *StreamService) StreamPipeline(ctx context.Context, name string) (<-chan SSEEvent, error) {
	return s.openStream(ctx, http.MethodGet, fmt.Sprintf("/stream/pipelines/%s", name), nil)
}


func (s *StreamService) GetPipelineResult(ctx context.Context, name string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/stream/pipelines/%s/result", name), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *StreamService) StopPipeline(ctx context.Context, name string) error {
	return s.c.do(ctx, http.MethodDelete, fmt.Sprintf("/stream/pipelines/%s", name), nil, nil)
}


func (s *StreamService) Metrics(ctx context.Context) (<-chan SSEEvent, error) {
	return s.openStream(ctx, http.MethodGet, "/stream/metrics", nil)
}


func (s *StreamService) MetricsSnapshot(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/stream/metrics/snapshot", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *StreamService) GenerateReport(ctx context.Context, req *GenerateReportStreamRequest) (<-chan SSEEvent, error) {
	return s.openStream(ctx, http.MethodPost, "/stream/reports/generate", req)
}


func (s *StreamService) StreamReport(ctx context.Context, jobName string) (<-chan SSEEvent, error) {
	return s.openStream(ctx, http.MethodGet, fmt.Sprintf("/stream/reports/%s", jobName), nil)
}


func (s *StreamService) GetReportStatus(ctx context.Context, jobName string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/stream/reports/%s/status", jobName), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *StreamService) StreamRunState(ctx context.Context, createdAt string) (<-chan SSEEvent, error) {
	return s.openStream(ctx, http.MethodGet, fmt.Sprintf("/stream/reports/runs/%s", createdAt), nil)
}


func (s *StreamService) openStream(ctx context.Context, method, path string, body any) (<-chan SSEEvent, error) {
	tok, err := s.c.ensureToken(ctx)
	if err != nil {
		return nil, err
	}

	req, err := buildSSERequest(ctx, method, s.c.cfg.BaseURL+path, tok, body)
	if err != nil {
		return nil, err
	}

	
	sseClient := &http.Client{}
	resp, err := sseClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fastbi: open SSE stream: %w", err)
	}
	if !isSuccess(resp.StatusCode) {
		resp.Body.Close()
		return nil, &APIError{StatusCode: resp.StatusCode, Status: resp.Status}
	}

	ch := make(chan SSEEvent, 16)
	go func() {
		defer resp.Body.Close()
		defer close(ch)
		scanner := bufio.NewScanner(resp.Body)
		var ev SSEEvent
		for scanner.Scan() {
			select {
			case <-ctx.Done():
				return
			default:
			}
			line := scanner.Text()
			if line == "" {
				// An empty line signals the end of an event.
				if ev.Data != "" {
					select {
					case ch <- ev:
					case <-ctx.Done():
						return
					}
				}
				ev = SSEEvent{}
				continue
			}
			if strings.HasPrefix(line, "id:") {
				ev.ID = strings.TrimSpace(strings.TrimPrefix(line, "id:"))
			} else if strings.HasPrefix(line, "event:") {
				ev.Event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			} else if strings.HasPrefix(line, "data:") {
				ev.Data = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			}
		}
	}()

	return ch, nil
}

func buildSSERequest(ctx context.Context, method, url, token string, body any) (*http.Request, error) {
	var req *http.Request
	var err error

	if body != nil {
		encoded, jerr := json.Marshal(body)
		if jerr != nil {
			return nil, fmt.Errorf("fastbi: marshal SSE request body: %w", jerr)
		}
		req, err = http.NewRequestWithContext(ctx, method, url, bytes.NewReader(encoded))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
	} else {
		req, err = http.NewRequestWithContext(ctx, method, url, nil)
		if err != nil {
			return nil, err
		}
	}

	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Cache-Control", "no-cache")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req, nil
}
