package fastbi

import (
	"fmt"
	"net/http"
)


type APIError struct {
	StatusCode int
	Status     string
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("fastbi: API error %d %s: %s", e.StatusCode, e.Status, e.Body)
}

func isSuccess(code int) bool {
	return code >= http.StatusOK && code < http.StatusMultipleChoices
}
