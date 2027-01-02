// Package bobapi calls bob, the in-cluster app server, for the stat tasks.
package bobapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// StatusError is an error answer from bob; Status is its HTTP status.
type StatusError struct {
	Path    string
	Status  int
	Message string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("bob %s: status %d: %s", e.Path, e.Status, e.Message)
}

func NotServed(err error) bool {
	var status *StatusError
	return errors.As(err, &status) && status.Status == http.StatusNotFound
}

var httpClient = &http.Client{Timeout: 60 * time.Second}

// Get requests bobEndpoint+path with the query params and decodes the "result" of an
// {"status":"ok","result":...} response into out.
func Get(ctx context.Context, bobEndpoint, path string, params url.Values, out any) error {
	if bobEndpoint == "" {
		return fmt.Errorf("BOB_ENDPOINT is required")
	}
	u := bobEndpoint + path
	if len(params) > 0 {
		u += "?" + params.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	var body struct {
		Status string          `json:"status"`
		Error  string          `json:"error"`
		Result json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		if resp.StatusCode != http.StatusOK {
			return &StatusError{Path: path, Status: resp.StatusCode, Message: http.StatusText(resp.StatusCode)}
		}
		return fmt.Errorf("bob %s: status %d: %w", path, resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK || body.Status != "ok" {
		return &StatusError{Path: path, Status: resp.StatusCode, Message: body.Error}
	}
	return json.Unmarshal(body.Result, out)
}

// GetRaw requests a JSON endpoint that does not use bob's status/result envelope.
func GetRaw(ctx context.Context, bobEndpoint, path string, params url.Values, out any) error {
	if bobEndpoint == "" {
		return fmt.Errorf("BOB_ENDPOINT is required")
	}
	u := bobEndpoint + path
	if len(params) > 0 {
		u += "?" + params.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		var body struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(data, &body)
		if body.Error == "" {
			body.Error = body.Message
		}
		return &StatusError{Path: path, Status: resp.StatusCode, Message: body.Error}
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
