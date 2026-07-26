package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type convertRequest struct {
	Value     string `json:"value"`
	Direction string `json:"direction"`
}

type convertResponse struct {
	Result string `json:"result"`
	Error  string `json:"error"`
}

// convertRemote posts a conversion request to an endpoint and returns the
// result field of the JSON reply. Transport, decode, and status failures are
// reported as errors so the caller can pick an exit code.
func convertRemote(ctx context.Context, endpoint, value, direction string) (string, error) {
	payload, err := json.Marshal(convertRequest{Value: value, Direction: direction})
	if err != nil {
		return "", fmt.Errorf("encode request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("call endpoint: %w", err)
	}
	defer resp.Body.Close()

	var out convertResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&out); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	if out.Error != "" {
		return "", fmt.Errorf("endpoint error: %s", out.Error)
	}
	return strings.TrimSpace(out.Result), nil
}
