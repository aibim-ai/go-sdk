package aibim

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
)

// AlertsWebSocket provides a real-time stream of security alerts from
// the AIBIM WebSocket endpoint.
//
//	ws, err := aibim.NewAlertsWebSocket("https://aibim.example.com", "api-key")
//	defer ws.Close()
//	for alert := range ws.Listen(ctx) {
//	    fmt.Println(alert)
//	}
type AlertsWebSocket struct {
	conn      *websocket.Conn
	callbacks []func(map[string]interface{})
	mu        sync.Mutex
	done      chan struct{}
	closed    bool
}

// NewAlertsWebSocket connects to the AIBIM WebSocket alerts endpoint.
// The baseURL should be the HTTP(S) base URL; it will be converted to ws(s).
func NewAlertsWebSocket(baseURL, apiKey string) (*AlertsWebSocket, error) {
	wsURL := httpToWS(baseURL) + "/ws/alerts"

	header := http.Header{}
	header.Set("X-API-Key", apiKey)

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, header)
	if err != nil {
		return nil, &AibimError{StatusCode: 0, Message: "websocket connect: " + err.Error()}
	}

	return &AlertsWebSocket{
		conn: conn,
		done: make(chan struct{}),
	}, nil
}

// Listen starts reading alerts and returns a channel that emits each alert
// as a map. The channel is closed when the context is cancelled, the
// connection drops, or Close() is called.
func (ws *AlertsWebSocket) Listen(ctx context.Context) <-chan map[string]interface{} {
	ch := make(chan map[string]interface{}, 64)

	go func() {
		defer close(ch)
		for {
			select {
			case <-ctx.Done():
				return
			case <-ws.done:
				return
			default:
			}

			_, message, err := ws.conn.ReadMessage()
			if err != nil {
				return
			}

			var alert map[string]interface{}
			if json.Unmarshal(message, &alert) != nil {
				continue
			}

			// Fire registered callbacks.
			ws.mu.Lock()
			for _, cb := range ws.callbacks {
				cb(alert)
			}
			ws.mu.Unlock()

			select {
			case ch <- alert:
			case <-ctx.Done():
				return
			case <-ws.done:
				return
			}
		}
	}()

	return ch
}

// OnAlert registers a callback that is invoked for every incoming alert.
// Callbacks run on the reader goroutine; keep them fast and non-blocking.
func (ws *AlertsWebSocket) OnAlert(callback func(map[string]interface{})) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.callbacks = append(ws.callbacks, callback)
}

// Close terminates the WebSocket connection and stops the listener.
func (ws *AlertsWebSocket) Close() error {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.closed {
		return nil
	}
	ws.closed = true
	close(ws.done)
	return ws.conn.Close()
}

// httpToWS converts an http(s) URL to ws(s).
func httpToWS(u string) string {
	u = strings.TrimRight(u, "/")
	if strings.HasPrefix(u, "https://") {
		return "wss://" + strings.TrimPrefix(u, "https://")
	}
	if strings.HasPrefix(u, "http://") {
		return "ws://" + strings.TrimPrefix(u, "http://")
	}
	// Already a ws URL or bare host.
	if strings.HasPrefix(u, "ws://") || strings.HasPrefix(u, "wss://") {
		return u
	}
	return "wss://" + u
}
