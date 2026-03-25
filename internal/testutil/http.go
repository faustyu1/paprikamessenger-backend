package testutil

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"github.com/labstack/echo/v4"
)

// NewEcho returns a bare-bones Echo instance for handler tests.
func NewEcho() *echo.Echo {
	return echo.New()
}

// NewRequest creates an HTTP request with a JSON body and optional Bearer token.
func NewRequest(method, path string, body interface{}, token string) (*http.Request, *httptest.ResponseRecorder) {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	return req, httptest.NewRecorder()
}

// DecodeJSON decodes the response body into dest.
func DecodeJSON(rec *httptest.ResponseRecorder, dest interface{}) error {
	return json.NewDecoder(rec.Body).Decode(dest)
}
