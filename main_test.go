package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// テストパッケージの初期化時にログを無効化
func init() {
	// テスト中はログを無効化
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	// テスト用のTalentStoreを初期化
	var err error
	talentStore, err = NewTalentStore()
	if err != nil {
		panic(err)
	}

	// タレント関連ハンドラーの登録
	methodHandlers["talent/find"] = NewTalentFindHandler(talentStore)
	methodHandlers["unit/members"] = NewUnitMembersHandler(talentStore)
}

func TestInitializeHandler_Handle(t *testing.T) {
	t.Parallel() // 並列実行を有効化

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
	t.Parallel() // 並列実行を有効化

	handler := &InitializedNotificationHandler{}
	params := json.RawMessage(`{}`)

	result, err := handler.Handle(params)
	assert.NoError(t, err)
	assert.Nil(t, result)
}

func TestToolListHandler_Handle(t *testing.T) {
	t.Parallel() // 並列実行を有効化

	handler := &ToolListHandler{}
	params := json.RawMessage(`{}`)

	result, err := handler.Handle(params)
	assert.NoError(t, err)

	toolListResponse, ok := result.(ToolListResponse)
	assert.True(t, ok, "Expected result to be ToolListResponse, got %T", result)

	// 少なくとも3つのツールがあることを確認（hello, talent_find, unit_members）
	assert.GreaterOrEqual(t, len(toolListResponse.Tools), 3, "Expected at least 3 tools")

	// helloツールの確認
	var helloTool, talentFindTool, unitMembersTool *Tool
	for i := range toolListResponse.Tools {
		tool := &toolListResponse.Tools[i]
		switch tool.Name {
		case "hello":
			helloTool = tool
		case "talent_find":
			talentFindTool = tool
		case "unit_members":
			unitMembersTool = tool
		}
	}

	// helloツールの検証
	require.NotNil(t, helloTool, "Expected hello tool to exist")
	assert.Equal(t, "hello", helloTool.Name)
	assert.Equal(t, "hello", helloTool.Description)
	assert.Equal(t, "object", helloTool.InputSchema.Type)
	require.Contains(t, helloTool.InputSchema.Properties, "name")

	// talent_findツールの検証
	require.NotNil(t, talentFindTool, "Expected talent_find tool to exist")
	assert.Equal(t, "talent_find", talentFindTool.Name)
	assert.Equal(t, "タレント名から個人情報を取得する", talentFindTool.Description)
	assert.Equal(t, "object", talentFindTool.InputSchema.Type)
	require.Contains(t, talentFindTool.InputSchema.Properties, "name")
	assert.Contains(t, talentFindTool.InputSchema.Required, "name")

	// unit_membersツールの検証
	require.NotNil(t, unitMembersTool, "Expected unit_members tool to exist")
	assert.Equal(t, "unit_members", unitMembersTool.Name)
	assert.Equal(t, "ユニット名から所属タレント情報を取得する", unitMembersTool.Description)
	assert.Equal(t, "object", unitMembersTool.InputSchema.Type)
	require.Contains(t, unitMembersTool.InputSchema.Properties, "unit_name")
	assert.Contains(t, unitMembersTool.InputSchema.Required, "unit_name")
}

func TestToolCallHandler_Handle(t *testing.T) {
	t.Parallel() // 並列実行を有効化

	handler := &ToolCallHandler{}

	// テストケース1: 正常系 - helloツール
	t.Run("hello tool with valid params", func(t *testing.T) {
		t.Parallel() // サブテストも並列実行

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

	// テストケース2: 正常系 - talent_findツール
	t.Run("talent_find tool with valid params", func(t *testing.T) {
		t.Parallel() // サブテストも並列実行

		params := json.RawMessage(`{
			"name": "talent_find",
			"arguments": {
				"name": "さくらみこ"
			}
		}`)

		result, err := handler.Handle(params)
		assert.NoError(t, err)

		toolCallResponse, ok := result.(ToolCallResponse)
		assert.True(t, ok, "Expected result to be ToolCallResponse, got %T", result)

		require.Len(t, toolCallResponse.Content, 1, "Expected 1 content")

		content := toolCallResponse.Content[0]
		assert.Equal(t, "text", content.Typ)
		assert.Contains(t, content.Text, "さくらみこ")
		assert.Contains(t, content.Text, "ホロライブ")
	})

	// テストケース3: 正常系 - unit_membersツール
	t.Run("unit_members tool with valid params", func(t *testing.T) {
		t.Parallel() // サブテストも並列実行

		params := json.RawMessage(`{
			"name": "unit_members",
			"arguments": {
				"unit_name": "ホロライブ"
			}
		}`)

		result, err := handler.Handle(params)
		assert.NoError(t, err)

		toolCallResponse, ok := result.(ToolCallResponse)
		assert.True(t, ok, "Expected result to be ToolCallResponse, got %T", result)

		require.Len(t, toolCallResponse.Content, 1, "Expected 1 content")

		content := toolCallResponse.Content[0]
		assert.Equal(t, "text", content.Typ)
		assert.Contains(t, content.Text, "ホロライブ")
		assert.Contains(t, content.Text, "さくらみこ")
	})

	// テストケース4: 異常系 - 不明なツール
	t.Run("unknown tool", func(t *testing.T) {
		t.Parallel() // サブテストも並列実行

		params := json.RawMessage(`{
			"name": "unknown-tool",
			"arguments": {}
		}`)

		result, err := handler.Handle(params)
		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Equal(t, "unknown tool: unknown-tool", err.Error())
	})

	// テストケース5: 異常系 - 不正なJSON
	t.Run("invalid json", func(t *testing.T) {
		t.Parallel() // サブテストも並列実行

		params := json.RawMessage(`{invalid json`)

		result, err := handler.Handle(params)
		assert.Error(t, err)
		assert.Nil(t, result)
	})
}

func TestHandleRequest(t *testing.T) {
	t.Parallel() // 並列実行を有効化

	// テストケース1: 正常系 - initialize
	t.Run("initialize method", func(t *testing.T) {
		t.Parallel() // サブテストも並列実行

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
		t.Parallel() // サブテストも並列実行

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
		t.Parallel() // サブテストも並列実行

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
	t.Parallel() // 並列実行を有効化

	resp := createErrorResponse(1, 100, "Test error", "error data")

	assert.Equal(t, "2.0", resp.JSONRPC)
	assert.Equal(t, 1, resp.ID)

	require.NotNil(t, resp.Error)
	assert.Equal(t, 100, resp.Error.Code)
	assert.Equal(t, "Test error", resp.Error.Message)
	assert.Equal(t, "error data", resp.Error.Data)
}
