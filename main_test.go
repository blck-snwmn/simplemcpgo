package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// テスト用のセットアップとクリーンアップを行うヘルパー関数
func setupTest(t *testing.T) func() {
	t.Helper()

	// 元のロガーを保存
	originalHandler := slog.Default().Handler()

	// テスト中はログを無効化
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	// クリーンアップ関数を返す
	return func() {
		// 元のロガーに戻す
		slog.SetDefault(slog.New(originalHandler))
	}
}

func TestInitializeHandler_Handle(t *testing.T) {
	// テスト用のセットアップとクリーンアップ
	cleanup := setupTest(t)
	defer cleanup()

	handler := &InitializeHandler{}
	params := json.RawMessage(`{
		"protocolVersion": "2024-11-05",
		"capabilities": {
			"roots": {
				"listChanged": true
			}
		},
		"clientInfo": {
			"name": "test-client",
			"version": "1.0.0"
		}
	}`)

	result, err := handler.Handle(params)
	assert.NoError(t, err)

	initResponse, ok := result.(InitResponse)
	assert.True(t, ok, "Expected result to be InitResponse, got %T", result)

	assert.Equal(t, "2024-11-05", initResponse.ProtocolVersion)
	assert.Equal(t, "mcp-inspector", initResponse.ServerInfo.Name)
	assert.Equal(t, "0.0.1", initResponse.ServerInfo.Version)
}

func TestInitializedNotificationHandler_Handle(t *testing.T) {
	// テスト用のセットアップとクリーンアップ
	cleanup := setupTest(t)
	defer cleanup()

	handler := &InitializedNotificationHandler{}
	params := json.RawMessage(`{}`)

	result, err := handler.Handle(params)
	assert.NoError(t, err)
	assert.Nil(t, result)
}

func TestToolListHandler_Handle(t *testing.T) {
	// テスト用のセットアップとクリーンアップ
	cleanup := setupTest(t)
	defer cleanup()

	handler := &ToolListHandler{}
	params := json.RawMessage(`{}`)

	result, err := handler.Handle(params)
	assert.NoError(t, err)

	toolListResponse, ok := result.(ToolListResponse)
	assert.True(t, ok, "Expected result to be ToolListResponse, got %T", result)

	require.Len(t, toolListResponse.Tools, 1, "Expected 1 tool")

	tool := toolListResponse.Tools[0]
	assert.Equal(t, "hello", tool.Name)
	assert.Equal(t, "hello", tool.Description)
	assert.Equal(t, "object", tool.InputSchema.Type)

	require.Len(t, tool.InputSchema.Properties, 1, "Expected 1 property")

	nameProp, exists := tool.InputSchema.Properties["name"]
	assert.True(t, exists, "Expected name property to exist")
	assert.Equal(t, "string", nameProp.Type)
	assert.Equal(t, "name", nameProp.Description)
}

func TestToolCallHandler_Handle(t *testing.T) {
	// テスト用のセットアップとクリーンアップ
	cleanup := setupTest(t)
	defer cleanup()

	handler := &ToolCallHandler{}

	// テストケース1: 正常系 - helloツール
	t.Run("hello tool with valid params", func(t *testing.T) {
		params := json.RawMessage(`{
			"name": "hello",
			"arguments": {
				"name": "test-user"
			}
		}`)

		result, err := handler.Handle(params)
		assert.NoError(t, err)

		toolCallResponse, ok := result.(ToolCallResponse)
		assert.True(t, ok, "Expected result to be ToolCallResponse, got %T", result)

		require.Len(t, toolCallResponse.Content, 1, "Expected 1 content")

		content := toolCallResponse.Content[0]
		assert.Equal(t, "text", content.Typ)
		assert.Equal(t, "Hello, test-user!", content.Text)
	})

	// テストケース2: 異常系 - 不明なツール
	t.Run("unknown tool", func(t *testing.T) {
		params := json.RawMessage(`{
			"name": "unknown-tool",
			"arguments": {}
		}`)

		result, err := handler.Handle(params)
		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Equal(t, "unknown tool: unknown-tool", err.Error())
	})

	// テストケース3: 異常系 - 不正なJSON
	t.Run("invalid json", func(t *testing.T) {
		params := json.RawMessage(`{invalid json`)

		result, err := handler.Handle(params)
		assert.Error(t, err)
		assert.Nil(t, result)
	})
}

func TestHandleRequest(t *testing.T) {
	// テスト用のセットアップとクリーンアップ
	cleanup := setupTest(t)
	defer cleanup()

	// テストケース1: 正常系 - initialize
	t.Run("initialize method", func(t *testing.T) {
		req := JSONRPCRequest{
			JSONRPC: "2.0",
			ID:      1,
			Method:  "initialize",
			Params:  json.RawMessage(`{}`),
		}

		resp, err := handleRequest(req)
		assert.NoError(t, err)

		assert.Equal(t, "2.0", resp.JSONRPC)
		assert.Equal(t, 1, resp.ID)
		assert.Nil(t, resp.Error)
		assert.NotNil(t, resp.Result)
	})

	// テストケース2: 正常系 - notifications/initialized (レスポンスなし)
	t.Run("initialized notification", func(t *testing.T) {
		req := JSONRPCRequest{
			JSONRPC: "2.0",
			ID:      2,
			Method:  "notifications/initialized",
			Params:  json.RawMessage(`{}`),
		}

		resp, err := handleRequest(req)
		assert.NoError(t, err)

		// 通知の場合は空のレスポンスが返る
		emptyResp := JSONRPCResponse{}
		assert.Equal(t, emptyResp, resp)
	})

	// テストケース3: 異常系 - 不明なメソッド
	t.Run("unknown method", func(t *testing.T) {
		req := JSONRPCRequest{
			JSONRPC: "2.0",
			ID:      3,
			Method:  "unknown-method",
			Params:  json.RawMessage(`{}`),
		}

		resp, err := handleRequest(req)
		assert.NoError(t, err)

		assert.Equal(t, "2.0", resp.JSONRPC)
		assert.Equal(t, 3, resp.ID)

		require.NotNil(t, resp.Error)
		assert.Equal(t, -32601, resp.Error.Code)
		assert.Equal(t, "Method not found", resp.Error.Message)
	})
}

func TestCreateErrorResponse(t *testing.T) {
	// テスト用のセットアップとクリーンアップ
	cleanup := setupTest(t)
	defer cleanup()

	resp := createErrorResponse(1, 100, "Test error", "error data")

	assert.Equal(t, "2.0", resp.JSONRPC)
	assert.Equal(t, 1, resp.ID)

	require.NotNil(t, resp.Error)
	assert.Equal(t, 100, resp.Error.Code)
	assert.Equal(t, "Test error", resp.Error.Message)
	assert.Equal(t, "error data", resp.Error.Data)
}
