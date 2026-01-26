# Hexa Generative AI - Go SDK

Official Go client for Hexa AI API.

## Installation

```bash
go get github.com/hexainnovate/hexgenerative-go/hexgenerative
```

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/hexainnovate/hexgenerative-go/hexgenerative"
)

func main() {
	client := hexgenerative.NewClient("hgx-your-api-key")

	resp, err := client.Chat.Completions().Create(context.Background(), &hexgenerative.ChatCompletionRequest{
		Model: "hexa-pro",
		Messages: []hexgenerative.ChatMessage{
			{Role: "user", Content: "Explain quantum computing in simple terms"},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(resp.Choices[0].Message.Content)
}
```

## Available Models

| Model | Description | Best For |
|-------|-------------|----------|
| `hexa-instant` | Fastest model | Quick responses |
| `hexa-balanced` | General purpose | Most use cases |
| `hexa-reasoning` | Deep analysis | Complex reasoning |
| `hexa-advanced` | Coding expert | Programming |
| `hexa-pro` | Premium quality | Best results |
| `hexa-vision-scout` | Vision model | Images |

## Smart Routing

```go
// By task type
resp, err := client.Chat.Completions().Create(ctx, &hexgenerative.ChatCompletionRequest{
	Task: "coding",
	Messages: []hexgenerative.ChatMessage{
		{Role: "user", Content: "Write a Go function"},
	},
})

// By optimization
resp, err := client.Chat.Completions().Create(ctx, &hexgenerative.ChatCompletionRequest{
	OptimizeFor: "speed",
	Messages: []hexgenerative.ChatMessage{
		{Role: "user", Content: "Quick answer please"},
	},
})

// Auto-select
resp, err := client.Chat.Completions().Create(ctx, &hexgenerative.ChatCompletionRequest{
	AutoSelect: true,
	Messages: []hexgenerative.ChatMessage{
		{Role: "user", Content: "Your message"},
	},
})
```

## Configuration

```go
// Custom base URL
client := hexgenerative.NewClient("hgx-your-key").
	WithBaseURL("https://custom.api.com")

// Custom timeout
client := hexgenerative.NewClient("hgx-your-key").
	WithTimeout(60 * time.Second)
```

## Error Handling

```go
resp, err := client.Chat.Completions().Create(ctx, req)
if err != nil {
	if apiErr, ok := err.(*hexgenerative.APIError); ok {
		fmt.Printf("API Error: %s (status: %d)\n", apiErr.Message, apiErr.StatusCode)
	} else {
		fmt.Printf("Error: %v\n", err)
	}
	return
}
```

## Agentic Features

### Agent Tasks
```go
result, err := client.Agent.Run(ctx, &hexgenerative.AgentRunRequest{
	Task:  "Research AI trends and summarize",
	Model: "hexa-ultra",
})
```

### RAG (Knowledge Base)
```go
// Upload document
client.RAG.Upload(ctx, &hexgenerative.RAGUploadRequest{
	Title:   "Company Policy",
	Content: "Employees get 30 days leave...",
})

// Search
results, _ := client.RAG.Search(ctx, &hexgenerative.RAGSearchRequest{
	Query: "leave policy",
})
```

### Context Management (300K Tokens)
```go
session, _ := client.Context.Create(ctx, &hexgenerative.ContextCreateRequest{
	SystemPrompt: "You are a helpful assistant",
})

client.Context.Add(ctx, &hexgenerative.ContextAddRequest{
	SessionID: session["data"].(map[string]interface{})["session_id"].(string),
	Message: hexgenerative.ChatMessage{Role: "user", Content: "Hello!"},
})
```

### Code Execution
```go
result, _ := client.Code.Execute(ctx, &hexgenerative.CodeExecuteRequest{
	Code: "print(sum(range(100)))",
})
```

### Tools
```go
tools, _ := client.Tools.List(ctx)
fmt.Printf("Found %v tools\n", tools["data"].(map[string]interface{})["count"])
```

## License

MIT
