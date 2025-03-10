package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
)

// Interface for method handlers
type MethodHandler interface {
	Handle(params json.RawMessage) (interface{}, error)
}

// Global TalentStore instance
var talentStore *TalentStore

// Global transport instance
var activeTransport Transport

// Handler map
var methodHandlers = map[string]MethodHandler{
	"initialize":                &InitializeHandler{},
	"notifications/initialized": &InitializedNotificationHandler{},
	"tools/list":                &ToolListHandler{},
	"tools/call":                &ToolCallHandler{},
}

// Command line arguments
var (
	transportMode = flag.String("mode", "stdio", "Transport mode: stdio or sse")
	httpPort      = flag.Int("port", 8080, "HTTP port when using SSE mode")
	httpHost      = flag.String("host", "localhost", "Host name when using SSE mode")
)

func main() {
	// Parse command line flags
	flag.Parse()

	// Setup slog with file handler
	setupLogger()
	slog.Info("Starting server", "mode", *transportMode)

	// TalentStore's initialization
	var err error
	talentStore, err = NewTalentStore()
	if err != nil {
		slog.Error("Failed to initialize talent store", "error", err)
		os.Exit(1)
	}

	// Register talent-related handlers
	methodHandlers["talent/find"] = NewTalentFindHandler(talentStore)
	methodHandlers["unit/members"] = NewUnitMembersHandler(talentStore)

	// Initialize and start transport
	initializeTransport()
}

// Initialize transport
func initializeTransport() {
	var err error

	switch TransportType(*transportMode) {
	case StdioTransportType:
		// Initialize stdio transport
		slog.Info("Using stdio transport")
		activeTransport = NewStdioTransport(os.Stdin, os.Stdout)

		// Main loop processing
		processRequests()

	case SSETransportType:
		// Initialize SSE transport
		serverAddr := fmt.Sprintf("%s:%d", *httpHost, *httpPort)
		slog.Info("Using SSE transport", "address", serverAddr)

		// Start SSE server
		startSSEServer(serverAddr)

	default:
		slog.Error("Unknown transport mode", "mode", *transportMode)
		os.Exit(1)
	}

	// Close transport
	if activeTransport != nil {
		if err = activeTransport.Close(); err != nil {
			slog.Error("Failed to close transport", "error", err)
		}
	}
}

// Start SSE server
func startSSEServer(serverAddr string) {
	// Call RunSSEServer function
	RunSSEServer(serverAddr)
}

func setupLogger() {
	logFile, err := os.OpenFile("log.txt", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		panic(err)
	}
	handler := slog.NewJSONHandler(logFile, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)
}

func processRequests() {
	// Initialize transport check
	if activeTransport == nil {
		slog.Error("Transport not initialized")
		return
	}

	for {
		slog.Info("Waiting for request")

		// Read request
		req, err := activeTransport.Receive()
		if err != nil {
			slog.Error("Failed to receive request", "error", err)
			return
		}
		slog.Info("Received request", "request", req)

		// Request processing
		response, err := handleRequest(req)
		if err != nil {
			slog.Error("Error handling request", "error", err)
			response = createErrorResponse(req.ID, -32603, "Internal error", err.Error())
		}

		// Send response (if response exists)
		if response != (JSONRPCResponse{}) {
			slog.Info("Sending response", "response", response)
			if err := activeTransport.Send(response); err != nil {
				slog.Error("Failed to send response", "error", err)
			}
		}
	}
}

func handleRequest(req JSONRPCRequest) (JSONRPCResponse, error) {
	method := req.Method
	id := req.ID

	slog.Info("Processing request", "method", method, "id", id)

	// Get handler
	handler, exists := methodHandlers[method]
	if !exists {
		slog.Error("Unknown method", "method", method)
		return createErrorResponse(id, -32601, "Method not found", nil), nil
	}

	// Execute handler
	result, err := handler.Handle(req.Params)
	if err != nil {
		return JSONRPCResponse{}, err
	}

	// If it's a notification, don't return a response
	if method == "notifications/initialized" {
		return JSONRPCResponse{}, nil
	}

	// Create normal response
	return JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}, nil
}

func createErrorResponse(id int, code int, message string, data interface{}) JSONRPCResponse {
	return JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &Error{
			Code:    code,
			Message: message,
			Data:    data,
		},
	}
}

// InitializeHandler handles the initialize method
type InitializeHandler struct{}

func (h *InitializeHandler) Handle(params json.RawMessage) (interface{}, error) {
	return InitResponse{
		ProtocolVersion: "2024-11-05",
		ServerInfo: struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		}{
			Name:    "mcp-inspector",
			Version: "0.0.1",
		},
		Capabilities: ServerCapabilities{
			Tools:     ServerCapabilitiesTools{},
			Prompts:   ServerCapabilitiesPrompts{},
			Resources: ServerCapabilitiesResources{},
		},
	}, nil
}

// InitializedNotificationHandler handles the notifications/initialized method
type InitializedNotificationHandler struct{}

func (h *InitializedNotificationHandler) Handle(params json.RawMessage) (interface{}, error) {
	slog.Info("Received initialized notification")
	return nil, nil
}

// ToolListHandler handles the tools/list method
type ToolListHandler struct{}

func (h *ToolListHandler) Handle(params json.RawMessage) (interface{}, error) {
	return ToolListResponse{
		Tools: []Tool{
			{
				Name:        "talent_find",
				Description: "Get talent information by name",
				InputSchema: ToolInputSchema{
					Type: "object",
					Properties: map[string]ToolInputSchemaProperty{
						"name": {
							Type:        "string",
							Description: "Talent name",
						},
					},
					Required: []string{"name"},
				},
			},
			{
				Name:        "unit_members",
				Description: "Get talent information by unit name",
				InputSchema: ToolInputSchema{
					Type: "object",
					Properties: map[string]ToolInputSchemaProperty{
						"unit_name": {
							Type:        "string",
							Description: "Unit name",
						},
					},
					Required: []string{"unit_name"},
				},
			},
		},
	}, nil
}

// ToolCallHandler handles the tools/call method
type ToolCallHandler struct{}

func (h *ToolCallHandler) Handle(params json.RawMessage) (interface{}, error) {
	var toolCallParams ToolCallParams
	if err := json.Unmarshal(params, &toolCallParams); err != nil {
		slog.Error("Failed to unmarshal tool call params", "error", err)
		return nil, err
	}
	slog.Info("Tool call params", "params", toolCallParams)

	name, args := toolCallParams.Name, toolCallParams.Arguments
	switch name {
	case "talent_find":
		talentName, ok := args["name"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid name parameter")
		}

		talent, err := talentStore.FindTalentByName(talentName)
		if err != nil {
			if errors.Is(err, ErrTalentNotFound) {
				return ToolCallResponse{
					Content: []TextContent{
						{
							Typ:  "text",
							Text: fmt.Sprintf("Talent \"%s\" not found.", talentName),
						},
					},
				}, nil
			}
			return nil, err
		}

		result := fmt.Sprintf("Talent information: Name=%s, Group=%s", talent.Name, talent.Group)
		return ToolCallResponse{
			Content: []TextContent{
				{
					Typ:  "text",
					Text: result,
				},
			},
		}, nil
	case "unit_members":
		unitName, ok := args["unit_name"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid unit_name parameter")
		}

		talents, err := talentStore.FindTalentsByUnit(unitName)
		if err != nil {
			if errors.Is(err, ErrUnitNotFound) {
				return ToolCallResponse{
					Content: []TextContent{
						{
							Typ:  "text",
							Text: fmt.Sprintf("Unit \"%s\" not found.", unitName),
						},
					},
				}, nil
			}
			return nil, err
		}

		if len(talents) == 0 {
			return ToolCallResponse{
				Content: []TextContent{
					{
						Typ:  "text",
						Text: fmt.Sprintf("No talents found in unit \"%s\".", unitName),
					},
				},
			}, nil
		}

		var result string
		result = fmt.Sprintf("Talents in unit \"%s\":\n", unitName)
		for i, talent := range talents {
			result += fmt.Sprintf("%d. %s (Group: %s)\n", i+1, talent.Name, talent.Group)
		}

		return ToolCallResponse{
			Content: []TextContent{
				{
					Typ:  "text",
					Text: result,
				},
			},
		}, nil
	default:
		slog.Error("Unknown tool", "tool", name)
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}

// JSONRPCResponse is the JSON-RPC response representation
type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int         `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *Error      `json:"error,omitempty"`
}

// Error is the JSON-RPC error representation
type Error struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// InitResponse is the response representation for the initialize method
type InitResponse struct {
	ProtocolVersion string `json:"protocolVersion"`
	ServerInfo      struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	} `json:"serverInfo"`
	Capabilities ServerCapabilities `json:"capabilities"`
}

// ServerCapabilities is the representation of server capabilities
type ServerCapabilities struct {
	Prompts   ServerCapabilitiesPrompts   `json:"prompts"`
	Resources ServerCapabilitiesResources `json:"resources"`
	Tools     ServerCapabilitiesTools     `json:"tools"`
}

type ServerCapabilitiesPrompts struct{}

type ServerCapabilitiesResources struct{}

type ServerCapabilitiesTools struct{}

// ToolListResponse is the response representation for the tools/list method
type ToolListResponse struct {
	Tools []Tool `json:"tools"`
}

// Tool is the representation of a tool
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema ToolInputSchema `json:"inputSchema"`
}

// ToolCallResponse is the response representation for the tools/call method
type ToolCallResponse struct {
	Content []TextContent `json:"content"`
}

// TextContent is the representation of text content
type TextContent struct {
	Typ  string `json:"type"`
	Text string `json:"text"`
}

// ToolInputSchema is the representation of tool input schema
type ToolInputSchema struct {
	Type       string                             `json:"type"`
	Properties map[string]ToolInputSchemaProperty `json:"properties"`
	Required   []string                           `json:"required,omitempty"`
}

// ToolInputSchemaProperty is the representation of tool input schema property
type ToolInputSchemaProperty struct {
	Type        string `json:"type"`
	Description string `json:"description"`
}

// JSONRPCRequest is the representation of JSON-RPC request
type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

// ToolCallParams is the representation of parameters for the tools/call method
type ToolCallParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

// InitParams is the representation of parameters for the initialize method
type InitParams struct {
	ProtocolVersion string             `json:"protocolVersion"`
	Capabilities    ClientCapabilities `json:"capabilities"`
	ClientInfo      ClientInfo         `json:"clientInfo"`
}

// ClientCapabilities is the representation of client capabilities
type ClientCapabilities struct {
	Sampling map[string]interface{} `json:"sampling,omitempty"`
	Roots    Roots                  `json:"roots"`
}

// Roots is the representation of roots
type Roots struct {
	ListChanged bool `json:"listChanged"`
}

// ClientInfo is the representation of client information
type ClientInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}
