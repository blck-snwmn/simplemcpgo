package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// TestStdioTransport はStdioTransportの基本機能をテストする
func TestStdioTransport(t *testing.T) {
	// モックの入出力を設定
	inputJSON := `{"jsonrpc": "2.0", "id": 1, "method": "test_method", "params": {"key": "value"}}`
	inputReader := strings.NewReader(inputJSON)
	outputBuffer := new(bytes.Buffer)

	// StdioTransportの作成
	transport := NewStdioTransport(inputReader, outputBuffer)

	// リクエスト受信テスト
	req, err := transport.Receive()
	if err != nil {
		t.Fatalf("Failed to receive request: %v", err)
	}

	// 受信したリクエストの検証
	if req.JSONRPC != "2.0" {
		t.Errorf("Expected JSONRPC version 2.0, got %s", req.JSONRPC)
	}
	if req.ID != 1 {
		t.Errorf("Expected ID 1, got %d", req.ID)
	}
	if req.Method != "test_method" {
		t.Errorf("Expected method 'test_method', got %s", req.Method)
	}

	// レスポンスの作成
	response := JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      1,
		Result:  map[string]string{"status": "success"},
	}

	// レスポンス送信テスト
	err = transport.Send(response)
	if err != nil {
		t.Fatalf("Failed to send response: %v", err)
	}

	// 送信されたレスポンスの検証
	var sentResponse JSONRPCResponse
	if err := json.NewDecoder(outputBuffer).Decode(&sentResponse); err != nil {
		t.Fatalf("Failed to decode sent response: %v", err)
	}

	if sentResponse.JSONRPC != "2.0" {
		t.Errorf("Expected JSONRPC version 2.0, got %s", sentResponse.JSONRPC)
	}
	if sentResponse.ID != 1 {
		t.Errorf("Expected ID 1, got %d", sentResponse.ID)
	}

	// 結果の検証（型アサーションが必要）
	resultMap, ok := sentResponse.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("Expected result to be map[string]interface{}, got %T", sentResponse.Result)
	}

	status, exists := resultMap["status"]
	if !exists {
		t.Error("Expected result to contain 'status' key")
	} else if status != "success" {
		t.Errorf("Expected status 'success', got %v", status)
	}

	// クローズテスト
	err = transport.Close()
	if err != nil {
		t.Errorf("Expected no error on close, got %v", err)
	}
}

// TestSSETransportBasic はSSETransportの基本機能をテストする
func TestSSETransportBasic(t *testing.T) {
	// SSETransportの作成
	transport := NewSSETransport("localhost:8080")

	// Receive メソッドは直接呼び出すとエラーになることを確認
	_, err := transport.Receive()
	if err == nil {
		t.Error("Expected error when calling Receive on SSETransport, got nil")
	}

	// Close メソッドのテスト
	err = transport.Close()
	if err != nil {
		t.Errorf("Expected no error on close, got %v", err)
	}
}
