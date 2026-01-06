package graph

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{
		BaseURL:    "https://graph.microsoft.com/v1.0",
		HTTPClient: httpClient,
	}
}

type GraphError struct {
	StatusCode int
	Code       string
	Message    string
	Raw        string
}

func (e GraphError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("graph error (%d): %s: %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("graph error (%d): %s", e.StatusCode, e.Message)
}

func (c *Client) DoJSON(ctx context.Context, method, path string, in any, out any) error {
	return c.DoJSONWithHeaders(ctx, method, path, in, out, nil)
}

func (c *Client) DoJSONWithHeaders(ctx context.Context, method, path string, in any, out any, headers map[string]string) error {
	var body io.Reader
	if in != nil {
		buf := &bytes.Buffer{}
		if err := json.NewEncoder(buf).Encode(in); err != nil {
			return err
		}
		body = buf
	}

	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseGraphError(resp.StatusCode, raw)
	}

	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return err
	}
	return nil
}

func parseGraphError(status int, raw []byte) error {
	type graphErrorBody struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	var body graphErrorBody
	if err := json.Unmarshal(raw, &body); err == nil {
		if body.Error.Code != "" || body.Error.Message != "" {
			return GraphError{
				StatusCode: status,
				Code:       body.Error.Code,
				Message:    body.Error.Message,
				Raw:        string(raw),
			}
		}
	}
	return GraphError{
		StatusCode: status,
		Message:    string(raw),
		Raw:        string(raw),
	}
}
