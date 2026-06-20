package fastbi

import (
	"context"
	"net/http"
)


type BrandConfig struct {
	OrganizationName string         `json:"organization_name"`
	PrimaryColor     string         `json:"primary_color,omitempty"`
	SecondaryColor   string         `json:"secondary_color,omitempty"`
	LogoURL          string         `json:"logo_url,omitempty"`
	FontFamily       string         `json:"font_family,omitempty"`
	Custom           map[string]any `json:"custom,omitempty"`
	CreatedAt        string         `json:"created_at"`
	UpdatedAt        string         `json:"updated_at"`
}


type CreateBrandConfigRequest struct {
	OrganizationName string         `json:"organization_name"`
	PrimaryColor     string         `json:"primary_color,omitempty"`
	SecondaryColor   string         `json:"secondary_color,omitempty"`
	LogoURL          string         `json:"logo_url,omitempty"`
	FontFamily       string         `json:"font_family,omitempty"`
	Custom           map[string]any `json:"custom,omitempty"`
}


type UpdateBrandConfigRequest struct {
	PrimaryColor   *string        `json:"primary_color,omitempty"`
	SecondaryColor *string        `json:"secondary_color,omitempty"`
	LogoURL        *string        `json:"logo_url,omitempty"`
	FontFamily     *string        `json:"font_family,omitempty"`
	Custom         map[string]any `json:"custom,omitempty"`
}


type OrganizationService struct{ c *Client }


func (s *OrganizationService) CreateBrandConfig(ctx context.Context, req *CreateBrandConfigRequest) (*BrandConfig, error) {
	var out BrandConfig
	if err := s.c.do(ctx, http.MethodPost, "/organizations/brand", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *OrganizationService) UpdateBrandConfig(ctx context.Context, organizationName string, req *UpdateBrandConfigRequest) (*BrandConfig, error) {
	path := s.c.url("/organizations/brand", "organization_name", organizationName)
	var out BrandConfig
	if err := s.c.do(ctx, http.MethodPut, path, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *OrganizationService) GetBrandConfig(ctx context.Context, organizationName string) (*BrandConfig, error) {
	path := s.c.url("/organizations/brand", "organization_name", organizationName)
	var out BrandConfig
	if err := s.c.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
