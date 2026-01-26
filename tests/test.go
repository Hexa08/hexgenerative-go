package main

import (
	"context"
	"fmt"
	"time"

	"github.com/Hexa08/hexgenerative-go/hexgenerative"
)

func main() {
	client := hexgenerative.NewClient("hgx-hQzGz5V7RrXgz2bMkuUso0HQgMzMi0D8Pt859Lqx7Xg").
		WithBaseURL("http://127.0.0.1:8001").
		WithTimeout(60 * time.Second)

	ctx := context.Background()

	fmt.Println("==================================================")
	fmt.Println("TESTING GO SDK")
	fmt.Println("==================================================")
	fmt.Println()

	// Test Tools
	fmt.Println("[1] Tools List:")
	tools, err := client.Tools.List(ctx)
	if err != nil {
		fmt.Printf("   Error: %v\n\n", err)
	} else {
		if data, ok := tools["data"].(map[string]interface{}); ok {
			fmt.Printf("   Found %v tools\n\n", data["count"])
		}
	}

	// Test RAG
	fmt.Println("[2] RAG Search:")
	results, err := client.RAG.Search(ctx, &hexgenerative.RAGSearchRequest{Query: "platform"})
	if err != nil {
		fmt.Printf("   Error: %v\n\n", err)
	} else {
		if data, ok := results["data"].(map[string]interface{}); ok {
			if res, ok := data["results"].([]interface{}); ok {
				fmt.Printf("   Found %d results\n\n", len(res))
			}
		}
	}

	// Test Code
	fmt.Println("[3] Code Execution:")
	codeResult, err := client.Code.Execute(ctx, &hexgenerative.CodeExecuteRequest{Code: "print(42 * 4)"})
	if err != nil {
		fmt.Printf("   Error: %v\n\n", err)
	} else {
		if data, ok := codeResult["data"].(map[string]interface{}); ok {
			fmt.Printf("   Result: %v\n\n", data["output"])
		}
	}

	fmt.Println("Go SDK Test Complete.")
}
