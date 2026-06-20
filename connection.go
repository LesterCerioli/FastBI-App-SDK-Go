package fastbi

import (
	"context"
	"fmt"
	"net/http"
)


type DBType string

const (
	DBTypePostgres DBType = "postgres"
	DBTypeMySQL    DBType = "mysql"
	DBTypeSQLServer DBType = "sqlserver"
)


type RegisterConnectionRequest struct {
	OrganizationName    string `json:"organization_name"`
	ConnectionName      string `json:"connection_name"`
	Host                string `json:"host"`
	Port                int    `json:"port"`
	DatabaseName        string `json:"database_name"`
	Username            string `json:"username"`
	Password            string `json:"password"`
	DBType              DBType `json:"db_type"`
	SSLMode             string `json:"ssl_mode,omitempty"`
	MaxRowsLimit        int    `json:"max_rows_limit,omitempty"`
	QueryTimeoutSeconds int    `json:"query_timeout_seconds,omitempty"`
}


type ExecuteQueryRequest struct {
	OrganizationName string `json:"organization_name"`
	Query            string `json:"query"`
	Params           []any  `json:"params,omitempty"`
	UseCache         bool   `json:"use_cache,omitempty"`
	CacheTTLSeconds  int    `json:"cache_ttl_seconds,omitempty"`
}


type BatchQueryItem struct {
	ConnectionName string `json:"connection_name"`
	Query          string `json:"query"`
	Params         []any  `json:"params,omitempty"`
}


type BatchExecuteRequest struct {
	OrganizationName string           `json:"organization_name"`
	Queries          []BatchQueryItem `json:"queries"`
}


type SaveQueryRequest struct {
	OrganizationName string `json:"organization_name"`
	Name             string `json:"name"`
	ConnectionName   string `json:"connection_name"`
	Query            string `json:"query"`
	Description      string `json:"description,omitempty"`
}


type UpdateSavedQueryRequest struct {
	Query       *string `json:"query,omitempty"`
	Description *string `json:"description,omitempty"`
}


type ConnectionService struct{ c *Client }


func (s *ConnectionService) Register(ctx context.Context, req *RegisterConnectionRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, "/connections", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ConnectionService) List(ctx context.Context, organizationName string) ([]map[string]any, error) {
	path := s.c.url("/connections", "organization_name", organizationName)
	var out []map[string]any
	if err := s.c.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ConnectionService) Delete(ctx context.Context, connectionName string) error {
	return s.c.do(ctx, http.MethodDelete, fmt.Sprintf("/connections/%s", connectionName), nil, nil)
}


func (s *ConnectionService) Test(ctx context.Context, connectionName string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, fmt.Sprintf("/connections/%s/test", connectionName), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ConnectionService) ExecuteQuery(ctx context.Context, connectionName string, req *ExecuteQueryRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, fmt.Sprintf("/connections/%s/query", connectionName), req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ConnectionService) ValidateQuery(ctx context.Context, connectionName string, req *ExecuteQueryRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, fmt.Sprintf("/connections/%s/query/validate", connectionName), req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ConnectionService) EstimateRowCount(ctx context.Context, connectionName string, req *ExecuteQueryRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, fmt.Sprintf("/connections/%s/query/estimate", connectionName), req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ConnectionService) ExecuteBatch(ctx context.Context, req *BatchExecuteRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, "/connections/query/batch", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ConnectionService) ListTables(ctx context.Context, connectionName string) ([]map[string]any, error) {
	var out []map[string]any
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/connections/%s/tables", connectionName), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ConnectionService) GetTableSchema(ctx context.Context, connectionName, tableName string) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, fmt.Sprintf("/connections/%s/tables/%s/schema", connectionName, tableName), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ConnectionService) GetConnectionStats(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/connections/stats", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ConnectionService) GetCacheStats(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/connections/cache/stats", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ConnectionService) ClearCache(ctx context.Context) error {
	return s.c.do(ctx, http.MethodDelete, "/connections/cache", nil, nil)
}


func (s *ConnectionService) SaveQuery(ctx context.Context, req *SaveQueryRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, "/connections/saved-queries", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ConnectionService) GetSavedQueries(ctx context.Context, organizationName string) ([]map[string]any, error) {
	path := s.c.url("/connections/saved-queries", "organization_name", organizationName)
	var out []map[string]any
	if err := s.c.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}


func (s *ConnectionService) UpdateSavedQuery(ctx context.Context, name string, req *UpdateSavedQueryRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPut, fmt.Sprintf("/connections/saved-queries/%s", name), req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *ConnectionService) DeleteSavedQuery(ctx context.Context, name string) error {
	return s.c.do(ctx, http.MethodDelete, fmt.Sprintf("/connections/saved-queries/%s", name), nil, nil)
}
