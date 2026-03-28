// Example: Subscribe to real-time AIBIM security alerts via WebSocket.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	aibim "github.com/aibim-ai/go-sdk"
)

func main() {
	baseURL := os.Getenv("AIBIM_URL")
	if baseURL == "" {
		baseURL = "https://proxy.aibim.ai"
	}
	apiKey := os.Getenv("AIBIM_API_KEY")

	ws, err := aibim.NewAlertsWebSocket(baseURL, apiKey)
	if err != nil {
		log.Fatalf("Failed to connect WebSocket: %v", err)
	}
	defer ws.Close()

	fmt.Println("Connected to AIBIM alerts WebSocket. Listening for alerts...")

	// Register a callback for each alert.
	ws.OnAlert(func(alert map[string]interface{}) {
		decision, _ := alert["decision"].(string)
		score, _ := alert["risk_score"].(float64)
		correlationID, _ := alert["correlation_id"].(string)
		fmt.Printf("[ALERT] decision=%s score=%.2f correlation_id=%s\n",
			decision, score, correlationID)
	})

	// Listen until interrupted.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	alerts := ws.Listen(ctx)
	for alert := range alerts {
		// Process each alert (already handled by OnAlert callback above,
		// but you can also process them here).
		if matchedRules, ok := alert["matched_rules"]; ok {
			fmt.Printf("  Matched rules: %v\n", matchedRules)
		}
	}

	fmt.Println("WebSocket listener stopped.")
}
