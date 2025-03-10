package main

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync"
)

// Transport is an interface representing MCP transport
type Transport interface {
	// Receive receives a JSONRPC request
	Receive() (JSONRPCRequest, error)

	// Send sends a JSONRPC response
	Send(JSONRPCResponse) error

	// Close closes the transport
	Close() error
}

// TransportType represents the type of transport
type TransportType string

const (
	// StdioTransportType is standard input/output transport
	StdioTransportType TransportType = "stdio"

	// SSETransportType is Server-Sent Events transport
	SSETransportType TransportType = "sse"
)

// StdioTransport is a transport using standard input/output
type StdioTransport struct {
	reader *json.Decoder
	writer *json.Encoder
}

// NewStdioTransport creates a standard input/output transport
func NewStdioTransport(reader io.Reader, writer io.Writer) *StdioTransport {
	return &StdioTransport{
		reader: json.NewDecoder(reader),
		writer: json.NewEncoder(writer),
	}
}

// Receive receives a JSONRPC request from standard input
func (t *StdioTransport) Receive() (JSONRPCRequest, error) {
	var req JSONRPCRequest
	err := t.reader.Decode(&req)
	if err != nil {
		return JSONRPCRequest{}, err
	}
	return req, nil
}

// Send sends a JSONRPC response to standard output
func (t *StdioTransport) Send(res JSONRPCResponse) error {
	return t.writer.Encode(res)
}

// Close closes the standard input/output transport (does nothing)
func (t *StdioTransport) Close() error {
	return nil
}

// SSETransport is a transport using SSE
type SSETransport struct {
	// Map for client session management
	clients    map[string]*SSEClient
	clientsMux sync.RWMutex

	// SSE transport configuration
	serverAddr string
}

// SSEClient represents a single SSE client connection
type SSEClient struct {
	id            string
	responseChans chan JSONRPCResponse
	flusher       http.Flusher
	writer        http.ResponseWriter
	closed        bool
	closedMux     sync.RWMutex
}

// NewSSETransport creates an SSE transport
func NewSSETransport(serverAddr string) *SSETransport {
	return &SSETransport{
		clients:    make(map[string]*SSEClient),
		serverAddr: serverAddr,
	}
}

// Receive receives a JSONRPC request
// Note: In SSE transport, this is called from HTTP handlers,
// so this method always returns an error
func (t *SSETransport) Receive() (JSONRPCRequest, error) {
	return JSONRPCRequest{}, errors.New("SSE transport does not support direct receive. Use HTTP handlers")
}

// Send sends a JSONRPC response
// Sends a message to the appropriate SSE client based on client ID
func (t *SSETransport) Send(res JSONRPCResponse) error {
	// Get client ID (which client to send the response to)
	// This method is called during request processing, so we need to identify the currently active client
	// In this implementation, we send the response to the client that sent the last request

	// Identify client (currently only supports single client)
	var targetClient *SSEClient

	t.clientsMux.RLock()
	// If there is only one client, send the response to that client
	if len(t.clients) == 1 {
		for _, client := range t.clients {
			targetClient = client
			break
		}
	}
	t.clientsMux.RUnlock()

	if targetClient == nil {
		// If there are multiple clients or no client found
		// A more sophisticated implementation would require mapping between requests and responses
		return errors.New("no client found or multiple clients exist")
	}

	// Check if client is not closed
	targetClient.closedMux.RLock()
	closed := targetClient.closed
	targetClient.closedMux.RUnlock()

	if closed {
		return errors.New("client connection closed")
	}

	// Send response
	select {
	case targetClient.responseChans <- res:
		slog.Info("Response queued for client", "clientID", targetClient.id)
		return nil
	default:
		return errors.New("response channel full")
	}
}

// Close closes the SSE transport
func (t *SSETransport) Close() error {
	t.clientsMux.Lock()
	defer t.clientsMux.Unlock()

	for _, client := range t.clients {
		client.closedMux.Lock()
		client.closed = true
		client.closedMux.Unlock()
		close(client.responseChans)
	}

	// Clear client map
	t.clients = make(map[string]*SSEClient)

	return nil
}
