package fastbi

import "context"


type TokenResponse struct {
	Token     string `json:"token"`
	ClientID  string `json:"client_id"`
	ExpiresAt string `json:"expires_at"`
}


type ValidateResponse struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}


type AuthService struct{ c *Client }


func (s *AuthService) GenerateToken(ctx context.Context, clientID, secret string) (*TokenResponse, error) {
	req := map[string]string{"client_id": clientID, "secret": secret}
	var out TokenResponse
	if err := s.c.doPublic(ctx, "POST", "/auth/token", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (s *AuthService) ValidateToken(ctx context.Context, token string) (*ValidateResponse, error) {
	req := map[string]string{"token": token}
	var out ValidateResponse
	if err := s.c.doPublic(ctx, "POST", "/auth/validate", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
