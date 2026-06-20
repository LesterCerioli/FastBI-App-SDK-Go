package fastbi

import (
	"context"
	"fmt"
	"net/http"
)


type ExcelExportRequest struct {
	OrganizationName string         `json:"organization_name"`
	Options          map[string]any `json:"options,omitempty"`
}


type CSVExportRequest struct {
	OrganizationName string         `json:"organization_name"`
	ProfileName      string         `json:"profile_name,omitempty"`
	Options          map[string]any `json:"options,omitempty"`
}


type PDFRenderRequest struct {
	OrganizationName string         `json:"organization_name"`
	BrandName        string         `json:"brand_name,omitempty"`
	Options          map[string]any `json:"options,omitempty"`
}


type UpsertCSVProfileRequest struct {
	Fields []CSVFieldMapping `json:"fields"`
}


type CSVFieldMapping struct {
	SourceField string `json:"source_field"`
	ColumnName  string `json:"column_name"`
	Order       int    `json:"order"`
}


type ExportService struct{ c *Client }


func (s *ExportService) ExportExcel(ctx context.Context, runID string, req *ExcelExportRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, fmt.Sprintf("/reports/runs/%s/artifacts/excel", runID), req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ExportService) GetExcelArtifactInfo(ctx context.Context, runID string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/reports/runs/%s/artifacts/excel", runID), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ExportService) DownloadExcelURL(runID string) string {
	return s.c.cfg.BaseURL + fmt.Sprintf("/reports/runs/%s/artifacts/excel/download", runID)
}

func (s *ExportService) ExportCSV(ctx context.Context, createdAt string, req *CSVExportRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, fmt.Sprintf("/reports/runs/%s/artifacts/csv", createdAt), req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ExportService) GetCSVArtifactInfo(ctx context.Context, createdAt string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/reports/runs/%s/artifacts/csv", createdAt), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ExportService) DownloadCSVURL(createdAt string) string {
	return s.c.cfg.BaseURL + fmt.Sprintf("/reports/runs/%s/artifacts/csv/download", createdAt)
}


func (s *ExportService) UpsertCSVProfile(ctx context.Context, templateName string, req *UpsertCSVProfileRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, fmt.Sprintf("/reports/templates/%s/csv-profile", templateName), req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ExportService) GetCSVProfile(ctx context.Context, templateName string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/reports/templates/%s/csv-profile", templateName), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ExportService) RenderPDF(ctx context.Context, runID string, req *PDFRenderRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, fmt.Sprintf("/reports/runs/%s/artifacts/pdf", runID), req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ExportService) GetPDFArtifactInfo(ctx context.Context, runID string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/reports/runs/%s/artifacts/pdf", runID), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ExportService) DownloadPDFURL(runID string) string {
	return s.c.cfg.BaseURL + fmt.Sprintf("/reports/runs/%s/artifacts/pdf/download", runID)
}
