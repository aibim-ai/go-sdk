// Example: Wrap an existing LLM client to route through AIBIM proxy.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	aibim "github.com/aibim-ai/go-sdk"
)

func main() {
	aibimURL := os.Getenv("AIBIM_URL")
	if aibimURL == "" {
		aibimURL = "https://proxy.aibim.ai"
	}
	aibimKey := os.Getenv("AIBIM_API_KEY")
	providerKey := os.Getenv("OPENAI_API_KEY")

	// Option 1: Use the Proxy client directly.
	proxy := aibim.NewProxy(aibimURL, aibimKey, providerKey)

	body := map[string]interface{}{
		"model": "gpt-4o",
		"messages": []map[string]string{
			{"role": "user", "content": "What is prompt injection?"},
		},
	}

	resp, meta, err := proxy.ChatCompletion(context.Background(), body)
	if err != nil {
		log.Fatalf("ChatCompletion error: %v", err)
	}

	fmt.Printf("Decision: %s\n", meta.Decision)
	fmt.Printf("Score:    %.2f\n", meta.Score)
	fmt.Printf("Cache:    %s\n", meta.Cache)
	fmt.Printf("Response: %v\n", resp)

	// Option 2: Wrap a third-party client (e.g., sashabaranov/go-openai).
	// Uncomment the following if using an OpenAI client with a BaseURL field:
	//
	//   type myClient struct { BaseURL string }
	//   client := &myClient{BaseURL: "https://api.openai.com"}
	//
	//   aibim.Wrap(client, &aibim.WrapOptions{
	//       URL:    aibimURL,
	//       APIKey: aibimKey,
	//   })
	//   fmt.Println("Wrapped:", aibim.IsWrapped(client))
	//
	//   // ... use client as normal, traffic flows through AIBIM ...
	//
	//   aibim.Unwrap(client)
	//   fmt.Println("Unwrapped:", !aibim.IsWrapped(client))
}
