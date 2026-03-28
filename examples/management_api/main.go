// Example: Use the full AIBIM management client for tenant, rules, and data operations.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	aibim "github.com/aibim-ai/go-sdk"
)

func main() {
	baseURL := os.Getenv("AIBIM_URL")
	if baseURL == "" {
		baseURL = "https://proxy.aibim.ai"
	}
	apiKey := os.Getenv("AIBIM_API_KEY")

	client := aibim.NewClient(&aibim.ClientConfig{
		BaseURL: baseURL,
		APIKey:  apiKey,
	})
	ctx := context.Background()

	// Health check.
	health, err := client.Health(ctx)
	if err != nil {
		log.Fatalf("Health check failed: %v", err)
	}
	fmt.Printf("Health: %v\n\n", health)

	// Get tenant info.
	tenant, err := client.Tenant.Me(ctx)
	if err != nil {
		log.Fatalf("Tenant.Me error: %v", err)
	}
	fmt.Printf("Tenant: %v\n\n", tenant)

	// Get tenant configuration.
	config, err := client.Tenant.GetConfig(ctx)
	if err != nil {
		log.Fatalf("Tenant.GetConfig error: %v", err)
	}
	fmt.Printf("Config: %v\n\n", config)

	// List detection rules.
	rules, err := client.Rules.List(ctx)
	if err != nil {
		log.Fatalf("Rules.List error: %v", err)
	}
	fmt.Printf("Detection rules (%d):\n", len(rules))
	for _, r := range rules {
		fmt.Printf("  - %v\n", r["name"])
	}
	fmt.Println()

	// Create a custom detection rule.
	newRule, err := client.Rules.Create(ctx, map[string]interface{}{
		"name":     "block-system-prompt-leak",
		"pattern":  "(?i)(system prompt|reveal.*instructions)",
		"severity": 0.9,
		"action":   "block",
	})
	if err != nil {
		log.Printf("Rules.Create error (may already exist): %v", err)
	} else {
		fmt.Printf("Created rule: %v\n\n", newRule)
	}

	// Get detection mode.
	mode, err := client.Tenant.GetDetectionMode(ctx)
	if err != nil {
		log.Fatalf("GetDetectionMode error: %v", err)
	}
	fmt.Printf("Detection mode: %v\n\n", mode)

	// List API keys.
	keys, err := client.Tenant.ListAPIKeys(ctx)
	if err != nil {
		log.Fatalf("ListAPIKeys error: %v", err)
	}
	fmt.Printf("API keys (%d):\n", len(keys))
	for _, k := range keys {
		fmt.Printf("  - %v\n", k["name"])
	}

	// Get usage stats.
	usage, err := client.Tenant.GetUsage(ctx)
	if err != nil {
		log.Fatalf("GetUsage error: %v", err)
	}
	fmt.Printf("\nUsage: %v\n", usage)
}
