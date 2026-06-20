package fastbi

import (
	"context"
	"net/http"
)

// TrainLinearRegressionRequest holds training data for a linear regression model.
type TrainLinearRegressionRequest struct {
	Features [][]float64 `json:"features"`
	Labels   []float64   `json:"labels"`
}

// PredictLinearRegressionRequest holds input features for a single prediction.
type PredictLinearRegressionRequest struct {
	Features []float64 `json:"features"`
}

// BatchPredictLinearRegressionRequest holds multiple feature vectors for batch prediction.
type BatchPredictLinearRegressionRequest struct {
	Features [][]float64 `json:"features"`
}

// MLService provides access to FastBI's machine learning endpoints.
type MLService struct{ c *Client }

// TrainLinearRegression trains a linear regression model with the provided data.
func (s *MLService) TrainLinearRegression(ctx context.Context, req *TrainLinearRegressionRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, "/ml/linear-regression/train", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// PredictLinearRegression returns a single prediction from the trained model.
func (s *MLService) PredictLinearRegression(ctx context.Context, req *PredictLinearRegressionRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, "/ml/linear-regression/predict", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// BatchPredictLinearRegression returns predictions for multiple feature vectors.
func (s *MLService) BatchPredictLinearRegression(ctx context.Context, req *BatchPredictLinearRegressionRequest) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodPost, "/ml/linear-regression/batch-predict", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// LinearRegressionHealth returns the health status of the linear regression model.
func (s *MLService) LinearRegressionHealth(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/ml/linear-regression/health", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// LinearRegressionInfo returns metadata about the trained linear regression model.
func (s *MLService) LinearRegressionInfo(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.c.do(ctx, http.MethodGet, "/ml/linear-regression/info", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
