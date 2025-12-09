package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/go-resty/resty/v2"
)

// https://dot.mindreset.tech/docs/service/studio/api
const defaultBaseURL = "https://dot.mindreset.tech"

type ClientOption func(*resty.Client)

func WithBaseURL(baseURL string) ClientOption {
	return func(c *resty.Client) {
		c.SetBaseURL(baseURL)
	}
}

func WithResty(fn func(*resty.Client)) ClientOption {
	return func(c *resty.Client) {
		fn(c)
	}
}

type Client struct {
	resty *resty.Client
}

func NewClient(apiKey string, opts ...ClientOption) *Client {
	rc := resty.New().
		SetBaseURL(defaultBaseURL).
		SetHeader("Authorization", "Bearer "+apiKey).
		SetHeader("Content-Type", "application/json")

	for _, opt := range opts {
		opt(rc)
	}

	return &Client{resty: rc}
}

type APIResponse[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Result  T      `json:"result"`
}

type APIResult struct {
	Message string `json:"message"`
}

type APIError struct {
	Code    int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("dot api error: code=%d message=%s", e.Code, e.Message)
}

type TextRequest struct {
	RefreshNow *bool  `json:"refreshNow,omitempty"`
	DeviceID   string `json:"deviceId"`
	Title      string `json:"title,omitempty"`
	Message    string `json:"message,omitempty"`
	Signature  string `json:"signature,omitempty"`
	Icon       string `json:"icon,omitempty"` // base64 PNG
	Link       string `json:"link,omitempty"`
}

type DitherType string
type DitherKernel string

const (
	DitherDiffusion DitherType = "DIFFUSION"
	DitherOrdered   DitherType = "ORDERED"
	DitherNone      DitherType = "NONE"

	KernelThreshold         DitherKernel = "THRESHOLD"
	KernelAtkinson          DitherKernel = "ATKINSON"
	KernelBurkes            DitherKernel = "BURKES"
	KernelFloydSteinberg    DitherKernel = "FLOYD_STEINBERG"
	KernelSierra2           DitherKernel = "SIERRA2"
	KernelStucki            DitherKernel = "STUCKI"
	KernelJarvisJudiceNinke DitherKernel = "JARVIS_JUDICE_NINKE"
	KernelDiffusionRow      DitherKernel = "DIFFUSION_ROW"
	KernelDiffusionColumn   DitherKernel = "DIFFUSION_COLUMN"
	KernelDiffusion2D       DitherKernel = "DIFFUSION2_D"
)

type ImageRequest struct {
	RefreshNow   *bool        `json:"refreshNow,omitempty"`
	DeviceID     string       `json:"deviceId"`
	Image        string       `json:"image"` // base64 PNG 296x152
	Link         string       `json:"link,omitempty"`
	Border       *int         `json:"border,omitempty"` // 0=white, 1=black
	DitherType   DitherType   `json:"ditherType,omitempty"`
	DitherKernel DitherKernel `json:"ditherKernel,omitempty"`
}

func (c *Client) post(ctx context.Context, path string, body any) (*APIResult, error) {
	resp, err := c.resty.R().
		SetContext(ctx).
		SetBody(body).
		Post(path)
	if err != nil {
		return nil, err
	}

	if resp.IsError() {
		return nil, fmt.Errorf("dot api http %d: %s", resp.StatusCode(), strings.TrimSpace(string(resp.Body())))
	}

	var envelope struct {
		Code    *int            `json:"code,omitempty"`
		Message string          `json:"message,omitempty"`
		Result  json.RawMessage `json:"result,omitempty"`
	}
	if err := json.Unmarshal(resp.Body(), &envelope); err != nil {
		return nil, fmt.Errorf("dot api decode error: %w (body: %s)", err, strings.TrimSpace(string(resp.Body())))
	}

	if envelope.Code != nil && *envelope.Code != 200 {
		return nil, &APIError{Code: *envelope.Code, Message: envelope.Message}
	}

	resultMsg := envelope.Message
	if len(envelope.Result) > 0 {
		var r APIResult
		if err := json.Unmarshal(envelope.Result, &r); err == nil && r.Message != "" {
			resultMsg = r.Message
		}
	}
	return &APIResult{Message: resultMsg}, nil
}

func (c *Client) SendText(ctx context.Context, req TextRequest) (*APIResult, error) {
	if req.DeviceID == "" {
		return nil, fmt.Errorf("deviceId is required")
	}

	return c.post(ctx, "/api/open/text", req)
}

func (c *Client) SendDeviceText(ctx context.Context, req TextRequest) (*APIResult, error) {
	if req.DeviceID == "" {
		return nil, fmt.Errorf("deviceId is required")
	}
	return c.post(ctx, "/api/authV2/open/device/text", req)
}

func (c *Client) SendImage(ctx context.Context, req ImageRequest) (*APIResult, error) {
	if req.DeviceID == "" {
		return nil, fmt.Errorf("deviceId is required")
	}
	if req.Image == "" {
		return nil, fmt.Errorf("image is required")
	}

	return c.post(ctx, "/api/open/image", req)
}

func (c *Client) SendDeviceImage(ctx context.Context, req ImageRequest) (*APIResult, error) {
	if req.DeviceID == "" {
		return nil, fmt.Errorf("deviceId is required")
	}
	if req.Image == "" {
		return nil, fmt.Errorf("image is required")
	}
	return c.post(ctx, "/api/authV2/open/device/image", req)
}
