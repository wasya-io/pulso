package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// RequestResult holds the response data returned to the frontend
type RequestResult struct {
	StatusCode int    `json:"statusCode"`
	Status     string `json:"status"`
	Headers    string `json:"headers"`
	Body       string `json:"body"`
	Duration   int64  `json:"duration"` // milliseconds
	Error      string `json:"error,omitempty"`
}

// SendRequest sends an HTTP request and returns the result
func (a *App) SendRequest(method, url, body string) RequestResult {
	start := time.Now()

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	var reqBody io.Reader
	if body != "" {
		reqBody = strings.NewReader(body)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return RequestResult{Error: fmt.Sprintf("Failed to create request: %v", err)}
	}

	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := client.Do(req)
	if err != nil {
		return RequestResult{
			Error:    fmt.Sprintf("Request failed: %v", err),
			Duration: time.Since(start).Milliseconds(),
		}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return RequestResult{
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
			Error:      fmt.Sprintf("Failed to read response body: %v", err),
			Duration:   time.Since(start).Milliseconds(),
		}
	}

	// Format headers
	var headers strings.Builder
	for key, values := range resp.Header {
		for _, value := range values {
			headers.WriteString(fmt.Sprintf("%s: %s\n", key, value))
		}
	}

	return RequestResult{
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Headers:    headers.String(),
		Body:       string(respBody),
		Duration:   time.Since(start).Milliseconds(),
	}
}
