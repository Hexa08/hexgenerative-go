// Package hexgenerative provides the official Go SDK for Hexa AI API
package hexgenerative

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	DefaultBaseURL = "https://api.shipflowstore.store"
	DefaultTimeout = 30 * time.Second
)

// Client is the Hexa AI API client
type Client struct {
	APIKey  string
	BaseURL string
	Timeout time.Duration
	HTTP    *http.Client
	Chat    *ChatService
}

// NewClient creates a new Hexa AI client
func NewClient(apiKey string) *Client {
	c := &Client{
		APIKey:  apiKey,
		BaseURL: DefaultBaseURL,
		Timeout: DefaultTimeout,
		HTTP:    &http.Client{Timeout: DefaultTimeout},
	}
	c.Chat = &ChatService{client: c}
	return c
}

// WithBaseURL sets a custom base URL
func (c *Client) WithBaseURL(url string) *Client {
	c.BaseURL = url
	return c
}

// WithTimeout sets a custom timeout
func (c *Client) WithTimeout(timeout time.Duration) *Client {
	c.Timeout = timeout
	c.HTTP.Timeout = timeout
	return c
}

// ChatMessage represents a message in the conversation
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Usage represents token usage
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// HexaMetadata contains Hexa AI specific metadata
type HexaMetadata struct {
	ProcessingTimeMs float64 `json:"processing_time_ms"`
	TokensPerSecond  float64 `json:"tokens_per_second"`
	CostUSD          float64 `json:"cost_usd"`
	Infrastructure   string  `json:"infrastructure"`
}

// Choice represents a completion choice
type Choice struct {
	Index        int         `json:"index"`
	Message      ChatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

// ChatCompletion represents the API response
type ChatCompletion struct {
	ID           string        `json:"id"`
	Object       string        `json:"object"`
	Created      int64         `json:"created"`
	Model        string        `json:"model"`
	Choices      []Choice      `json:"choices"`
	Usage        Usage         `json:"usage"`
	Provider     string        `json:"provider"`
	HexaMetadata *HexaMetadata `json:"hexa_metadata,omitempty"`
}

// ChatCompletionRequest represents a chat completion request
type ChatCompletionRequest struct {
	Model       string        `json:"model,omitempty"`
	Messages    []ChatMessage `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Task        string        `json:"task,omitempty"`
	OptimizeFor string        `json:"optimize_for,omitempty"`
	AutoSelect  bool          `json:"auto_select,omitempty"`
}

// APIError represents an API error
type APIError struct {
	Message    string `json:"message"`
	Type       string `json:"type"`
	StatusCode int    `json:"-"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("hexa ai error: %s (status: %d)", e.Message, e.StatusCode)
}

// ChatService handles chat completions
type ChatService struct {
	client *Client
}

// Completions returns the completions service
func (s *ChatService) Completions() *CompletionsService {
	return &CompletionsService{client: s.client}
}

// CompletionsService handles completion requests
type CompletionsService struct {
	client *Client
}

// Create creates a new chat completion
func (s *CompletionsService) Create(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletion, error) {
	if req.Model == "" {
		req.Model = "hexa-balanced"
	}
	if req.Temperature == 0 {
		req.Temperature = 0.7
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(
		ctx,
		"POST",
		s.client.BaseURL+"/v1/chat/completions",
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Authorization", "Bearer "+s.client.APIKey)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", "hexgenerative-go/1.0.0")

	resp, err := s.client.HTTP.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Error struct {
				Message string `json:"message"`
				Type    string `json:"type"`
			} `json:"error"`
		}
		json.Unmarshal(respBody, &errResp)
		return nil, &APIError{
			Message:    errResp.Error.Message,
			Type:       errResp.Error.Type,
			StatusCode: resp.StatusCode,
		}
	}

	var result ChatCompletion
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
