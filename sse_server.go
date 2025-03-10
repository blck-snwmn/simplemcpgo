package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

// SSEServerConfig represents the SSE server configuration
type SSEServerConfig struct {
	Host         string        // Server hostname
	Port         int           // Server port number
	ReadTimeout  time.Duration // Request read timeout
	WriteTimeout time.Duration // Response write timeout
	IdleTimeout  time.Duration // Idle timeout
}

// DefaultSSEServerConfig returns the default SSE server configuration
func DefaultSSEServerConfig() SSEServerConfig {
	return SSEServerConfig{
		Host:         "localhost",
		Port:         8080,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

// SSEServer represents an SSE server
type SSEServer struct {
	config     SSEServerConfig
	mux        *http.ServeMux
	httpServer *http.Server
	transport  *SSETransport
}

// NewSSEServer creates a new SSE server
func NewSSEServer(config SSEServerConfig) *SSEServer {
	mux := http.NewServeMux()

	serverAddr := fmt.Sprintf("%s:%d", config.Host, config.Port)

	server := &SSEServer{
		config: config,
		mux:    mux,
		httpServer: &http.Server{
			Addr:         serverAddr,
			Handler:      mux,
			ReadTimeout:  config.ReadTimeout,
			WriteTimeout: config.WriteTimeout,
			IdleTimeout:  config.IdleTimeout,
		},
		transport: NewSSETransport(serverAddr),
	}

	// Setup routes
	server.setupRoutes()

	return server
}

// setupRoutes configures the routes
func (s *SSEServer) setupRoutes() {
	// SSE endpoint
	s.mux.HandleFunc("/v1/sse", s.handleSSE)

	// Router for POST endpoint (for dynamically generated client IDs)
	s.mux.HandleFunc("/v1/client/", s.handleClientMessage)
}

// Start starts the server
func (s *SSEServer) Start() error {
	// Set as global transport
	activeTransport = s.transport

	slog.Info("Starting SSE server", "address", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}

// Stop stops the server
func (s *SSEServer) Stop() error {
	slog.Info("Stopping SSE server")
	return s.httpServer.Close()
}

// handleSSE handles SSE connections
func (s *SSEServer) handleSSE(w http.ResponseWriter, r *http.Request) {
	// Check HTTP flusher
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	// Set headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Generate client ID
	clientID := uuid.New().String()
	slog.Info("New SSE connection", "clientID", clientID)

	// Create response channel
	responseChans := make(chan JSONRPCResponse, 10)

	// Create and register SSE client
	client := &SSEClient{
		id:            clientID,
		responseChans: responseChans,
		flusher:       flusher,
		writer:        w,
		closed:        false,
	}

	// Register client
	s.transport.clientsMux.Lock()
	s.transport.clients[clientID] = client
	s.transport.clientsMux.Unlock()

	// Cleanup when client disconnects
	defer func() {
		slog.Info("SSE connection closed", "clientID", clientID)
		s.transport.clientsMux.Lock()
		delete(s.transport.clients, clientID)
		s.transport.clientsMux.Unlock()

		client.closedMux.Lock()
		client.closed = true
		client.closedMux.Unlock()

		close(responseChans)
	}()

	// Send endpoint event
	clientEndpoint := fmt.Sprintf("http://%s/v1/client/%s", s.transport.serverAddr, clientID)

	// Send endpoint event (simple URL string)
	fmt.Fprintf(w, "event: endpoint\ndata: %s\r\n\r\n", clientEndpoint)
	flusher.Flush()

	// Loop until client connection closes
	for {
		select {
		case <-r.Context().Done():
			// Client disconnected
			return

		case response, ok := <-responseChans:
			if !ok {
				// Channel closed
				return
			}

			// JSON encode response
			jsonData, err := json.Marshal(response)
			if err != nil {
				slog.Error("Failed to marshal response", "error", err)
				continue
			}

			// Send as SSE message (with line break correction)
			fmt.Fprintf(w, "event: message\ndata: %s\r\n\r\n", jsonData)
			flusher.Flush()
		}
	}
}

// extractClientIDFromPath extracts the client ID from the URL path
func extractClientIDFromPath(path string) string {
	// Extract client ID from path format /v1/client/{clientID}
	parts := strings.Split(path, "/")
	if len(parts) < 4 {
		return ""
	}

	// Check path format
	if parts[1] != "v1" || parts[2] != "client" {
		return ""
	}

	return parts[3]
}

// handleClientMessage handles messages from clients
func (s *SSEServer) handleClientMessage(w http.ResponseWriter, r *http.Request) {
	slog.Info("Received client message")
	// Check request method
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get client ID
	clientID := extractClientIDFromPath(r.URL.Path)
	if clientID == "" {
		http.Error(w, "Invalid client ID", http.StatusBadRequest)
		return
	}

	// Verify client exists
	s.transport.clientsMux.RLock()
	client, exists := s.transport.clients[clientID]
	s.transport.clientsMux.RUnlock()

	if !exists {
		http.Error(w, "Client not found", http.StatusNotFound)
		return
	}

	// Decode request
	var req JSONRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Process request
	slog.Info("Received client message", "clientID", clientID, "request", req)

	// Process request (asynchronously)
	go func() {
		// Process response
		response, err := handleRequest(req)
		if err != nil {
			slog.Error("Error handling request", "error", err)
			response = createErrorResponse(req.ID, -32603, "Internal error", err.Error())
		}

		// Send if there is a response
		if response != (JSONRPCResponse{}) {
			// Check if client is not closed before sending
			client.closedMux.RLock()
			closed := client.closed
			client.closedMux.RUnlock()

			if !closed {
				select {
				case client.responseChans <- response:
					slog.Info("Response queued", "clientID", clientID)
				default:
					slog.Error("Response channel full", "clientID", clientID)
				}
			}
		}
	}()

	// Return OK status
	w.WriteHeader(http.StatusOK)
}

// RunSSEServer runs an SSE server with the given address
func RunSSEServer(serverAddr string) {
	// Parse host and port from serverAddr
	parts := strings.Split(serverAddr, ":")
	if len(parts) != 2 {
		slog.Error("Invalid server address format", "address", serverAddr)
		os.Exit(1)
	}

	host := parts[0]
	port := 8080
	fmt.Sscanf(parts[1], "%d", &port)

	// Create server configuration
	config := SSEServerConfig{
		Host:         host,
		Port:         port,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Create and start SSE server
	server := NewSSEServer(config)
	slog.Info("Server created")

	// Start server
	if err := server.Start(); err != nil {
		slog.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}
