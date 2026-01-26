// Package hexgenerative provides a Go client for the Hexa AI API.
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

const DefaultBaseURL = "https://api.shipflowstore.store"

// Client is the main Hexa AI client
type Client struct {
	apiKey  string
	baseURL string
	timeout time.Duration
	http    *http.Client

	Chat     *ChatService
	Agent    *AgentService
	RAG      *RAGService
	Context  *ContextService
	Code     *CodeService
	Tools    *ToolsService
	Disaster *DisasterService
	Audio    *AudioService
}

// NewClient creates a new Hexa AI client
func NewClient(apiKey string) *Client {
	c := &Client{
		apiKey:  apiKey,
		baseURL: DefaultBaseURL,
		timeout: 30 * time.Second,
	}
	c.http = &http.Client{Timeout: c.timeout}
	c.Chat = &ChatService{client: c}
	c.Agent = &AgentService{client: c}
	c.RAG = &RAGService{client: c}
	c.Context = &ContextService{client: c}
	c.Code = &CodeService{client: c}
	c.Tools = &ToolsService{client: c}
	c.Disaster = &DisasterService{client: c}
	c.Audio = &AudioService{client: c}
	return c
}

// WithBaseURL sets a custom base URL
func (c *Client) WithBaseURL(url string) *Client {
	c.baseURL = url
	return c
}

// WithTimeout sets a custom timeout
func (c *Client) WithTimeout(d time.Duration) *Client {
	c.timeout = d
	c.http.Timeout = d
	return c
}

func (c *Client) request(ctx context.Context, method, endpoint string, body interface{}) (map[string]interface{}, error) {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+endpoint, reqBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "hexgenerative-go/1.1.0")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		msg := "Request failed"
		if errData, ok := result["error"].(map[string]interface{}); ok {
			if m, ok := errData["message"].(string); ok {
				msg = m
			}
		}
		return nil, &APIError{Message: msg, StatusCode: resp.StatusCode}
	}

	return result, nil
}

// APIError represents an API error
type APIError struct {
	Message    string
	StatusCode int
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API Error %d: %s", e.StatusCode, e.Message)
}

// ChatMessage represents a chat message
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatCompletionRequest is the request for chat completions
type ChatCompletionRequest struct {
	Model       string        `json:"model,omitempty"`
	Messages    []ChatMessage `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Task        string        `json:"task,omitempty"`
	OptimizeFor string        `json:"optimize_for,omitempty"`
	AutoSelect  bool          `json:"auto_select,omitempty"`
}

// ChatService handles chat operations
type ChatService struct {
	client *Client
}

// Completions returns a completions service
func (s *ChatService) Completions() *CompletionsService {
	return &CompletionsService{client: s.client}
}

type CompletionsService struct {
	client *Client
}

// Create creates a chat completion
func (s *CompletionsService) Create(ctx context.Context, req *ChatCompletionRequest) (map[string]interface{}, error) {
	if req.Model == "" {
		req.Model = "hexa-balanced"
	}
	return s.client.request(ctx, "POST", "/v1/chat/completions", req)
}

// --- Agent Service ---

type AgentService struct {
	client *Client
}

type AgentRunRequest struct {
	Task     string   `json:"task"`
	Model    string   `json:"model,omitempty"`
	Servers  []string `json:"servers,omitempty"`
	MaxSteps int      `json:"max_steps,omitempty"`
}

// Run executes an agentic task
func (s *AgentService) Run(ctx context.Context, req *AgentRunRequest) (map[string]interface{}, error) {
	if req.Model == "" {
		req.Model = "hexa-ultra"
	}
	if req.MaxSteps == 0 {
		req.MaxSteps = 10
	}
	return s.client.request(ctx, "POST", "/v1/agent/run", req)
}

// --- RAG Service ---

type RAGService struct {
	client *Client
}

type RAGUploadRequest struct {
	Title    string                 `json:"title"`
	Content  string                 `json:"content"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

type RAGSearchRequest struct {
	Query string `json:"query"`
	TopK  int    `json:"top_k,omitempty"`
}

// Upload uploads a document to knowledge base
func (s *RAGService) Upload(ctx context.Context, req *RAGUploadRequest) (map[string]interface{}, error) {
	return s.client.request(ctx, "POST", "/v1/rag/upload", req)
}

// Search searches the knowledge base
func (s *RAGService) Search(ctx context.Context, req *RAGSearchRequest) (map[string]interface{}, error) {
	if req.TopK == 0 {
		req.TopK = 5
	}
	return s.client.request(ctx, "POST", "/v1/rag/search", req)
}

// --- Context Service ---

type ContextService struct {
	client *Client
}

type ContextCreateRequest struct {
	SystemPrompt string `json:"system_prompt,omitempty"`
}

type ContextAddRequest struct {
	SessionID string      `json:"session_id"`
	Message   ChatMessage `json:"message"`
}

// Create creates a 300K token context session
func (s *ContextService) Create(ctx context.Context, req *ContextCreateRequest) (map[string]interface{}, error) {
	if req.SystemPrompt == "" {
		req.SystemPrompt = "You are a helpful assistant."
	}
	return s.client.request(ctx, "POST", "/v1/context/create", req)
}

// Add adds a message to context session
func (s *ContextService) Add(ctx context.Context, req *ContextAddRequest) (map[string]interface{}, error) {
	return s.client.request(ctx, "POST", "/v1/context/add", req)
}

// --- Code Service ---

type CodeService struct {
	client *Client
}

type CodeExecuteRequest struct {
	Code    string                 `json:"code"`
	Context map[string]interface{} `json:"context,omitempty"`
}

// Execute runs Python code in sandbox
func (s *CodeService) Execute(ctx context.Context, req *CodeExecuteRequest) (map[string]interface{}, error) {
	return s.client.request(ctx, "POST", "/v1/code/execute", req)
}

// --- Tools Service ---

type ToolsService struct {
	client *Client
}

// List lists available MCP tools
func (s *ToolsService) List(ctx context.Context) (map[string]interface{}, error) {
	return s.client.request(ctx, "GET", "/v1/tools", nil)
}

// --- Disaster Service ---

type DisasterService struct {
	client *Client
}

type EmergencyCheckRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	RadiusKM  float64 `json:"radius_km,omitempty"`
}

// CheckEmergency checks for emergencies in the area
func (s *DisasterService) CheckEmergency(ctx context.Context, req *EmergencyCheckRequest) (map[string]interface{}, error) {
	if req.RadiusKM == 0 {
		req.RadiusKM = 111
	}
	return s.client.request(ctx, "POST", "/v1/emergency/check", req)
}

// --- Audio Service ---

type AudioService struct {
	client *Client
}

type TTSRequest struct {
	Input  string  `json:"input"`
	Model  string  `json:"model,omitempty"`
	Voice  string  `json:"voice,omitempty"`
	Speed  float64 `json:"speed,omitempty"`
	Stream bool    `json:"stream,omitempty"`
}

// Speech generates audio from text
// Returns raw bytes (for now, streaming support via io.Reader requires requestRaw equivalent)
func (s *AudioService) Speech(ctx context.Context, req *TTSRequest) ([]byte, error) {
	if req.Model == "" {
		req.Model = "hexa-tts"
	}
	if req.Voice == "" {
		req.Voice = "tara"
	}
	if req.Speed == 0 {
		req.Speed = 1.0
	}

	// We need to bypass the client.request automatic JSON decoding
	c := s.client

	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/v1/audio/speech", bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", "hexgenerative-go/1.1.0")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API Error %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return io.ReadAll(resp.Body)
}
