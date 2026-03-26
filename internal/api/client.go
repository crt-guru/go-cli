package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client communicates with the cert.guru CLI API.
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

// NewClient creates a new API client.
func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) do(method, path string, body any) ([]byte, int, error) {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal request: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, reqBody)
	if err != nil {
		return nil, 0, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("read response: %w", err)
	}

	return data, resp.StatusCode, nil
}

func (c *Client) parseError(data []byte, statusCode int) error {
	var errResp ErrorResponse
	if json.Unmarshal(data, &errResp) == nil && errResp.Error != "" {
		msg := errResp.Error
		if errResp.Message != "" {
			msg = errResp.Message
		}
		if errResp.Limit > 0 {
			msg += fmt.Sprintf(" (used %d/%d)", errResp.Used, errResp.Limit)
		}
		return &APIError{Code: statusCode, Msg: msg, Raw: errResp}
	}
	return &APIError{Code: statusCode, Msg: fmt.Sprintf("HTTP %d", statusCode)}
}

// APIError represents an error from the API.
type APIError struct {
	Code int
	Msg  string
	Raw  ErrorResponse
}

func (e *APIError) Error() string { return e.Msg }

// WhoAmI returns the authenticated key's info.
func (c *Client) WhoAmI() (*WhoAmI, error) {
	data, code, err := c.do("GET", "/cli/whoami", nil)
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, c.parseError(data, code)
	}
	var result WhoAmI
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &result, nil
}

// ListAssets returns all team assets.
func (c *Client) ListAssets() (*AssetsResponse, error) {
	data, code, err := c.do("GET", "/cli/assets", nil)
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, c.parseError(data, code)
	}
	var result AssetsResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &result, nil
}

// CreateAsset adds a new asset.
func (c *Client) CreateAsset(req CreateAssetRequest) (*CreateAssetResponse, error) {
	data, code, err := c.do("POST", "/cli/assets", req)
	if err != nil {
		return nil, err
	}
	if code != 201 {
		return nil, c.parseError(data, code)
	}
	var result CreateAssetResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &result, nil
}

// ScanAsset triggers a scan of an existing asset.
func (c *Client) ScanAsset(assetID string, req ScanAssetRequest) (*ScanResponse, error) {
	data, code, err := c.do("POST", "/cli/assets/"+assetID+"/scan", req)
	if err != nil {
		return nil, err
	}
	if code != 202 {
		return nil, c.parseError(data, code)
	}
	var result ScanResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &result, nil
}

// AdHocScan scans an arbitrary domain without creating an asset.
func (c *Client) AdHocScan(req AdHocScanRequest) (*ScanResponse, error) {
	data, code, err := c.do("POST", "/cli/scan", req)
	if err != nil {
		return nil, err
	}
	if code != 202 {
		return nil, c.parseError(data, code)
	}
	var result ScanResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &result, nil
}

// GetScanStatus returns the current status of a scan job.
func (c *Client) GetScanStatus(jobID string) (*ScanStatus, error) {
	data, code, err := c.do("GET", "/cli/scan/"+jobID, nil)
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, c.parseError(data, code)
	}
	var result ScanStatus
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &result, nil
}

// WaitForScan polls until the scan completes or times out.
func (c *Client) WaitForScan(jobID string, timeout time.Duration) (*ScanStatus, error) {
	deadline := time.Now().Add(timeout)
	for {
		status, err := c.GetScanStatus(jobID)
		if err != nil {
			return nil, err
		}
		if status.Status == "completed" || status.Status == "failed" {
			return status, nil
		}
		if time.Now().After(deadline) {
			return status, fmt.Errorf("scan timed out after %s (status: %s)", timeout, status.Status)
		}
		time.Sleep(2 * time.Second)
	}
}

// ListRegions returns available scan regions.
func (c *Client) ListRegions() (*RegionsResponse, error) {
	data, code, err := c.do("GET", "/cli/regions", nil)
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, c.parseError(data, code)
	}
	var result RegionsResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &result, nil
}
