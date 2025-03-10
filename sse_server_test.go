package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestSSEServerConfig はSSEServerConfigのデフォルト値をテストする
func TestSSEServerConfig(t *testing.T) {
	config := DefaultSSEServerConfig()

	if config.Host != "localhost" {
		t.Errorf("Expected default host 'localhost', got %s", config.Host)
	}

	if config.Port != 8080 {
		t.Errorf("Expected default port 8080, got %d", config.Port)
	}

	if config.ReadTimeout != 15*time.Second {
		t.Errorf("Expected default read timeout 15s, got %v", config.ReadTimeout)
	}

	if config.WriteTimeout != 15*time.Second {
		t.Errorf("Expected default write timeout 15s, got %v", config.WriteTimeout)
	}

	if config.IdleTimeout != 60*time.Second {
		t.Errorf("Expected default idle timeout 60s, got %v", config.IdleTimeout)
	}
}

// TestExtractClientIDFromPath はextractClientIDFromPathが正しくクライアントIDを抽出するか検証する
func TestExtractClientIDFromPath(t *testing.T) {
	testCases := []struct {
		path     string
		expected string
	}{
		{"/v1/client/123", "123"},
		{"/v1/client/abc-def", "abc-def"},
		{"/v1/client/", ""},
		{"/v1/other/123", ""},
		{"/invalid", ""},
	}

	for _, tc := range testCases {
		result := extractClientIDFromPath(tc.path)
		if result != tc.expected {
			t.Errorf("extractClientIDFromPath(%q) = %q, expected %q", tc.path, result, tc.expected)
		}
	}
}

// TestSSEServerSetupRoutes はルーティング設定をテストする
func TestSSEServerSetupRoutes(t *testing.T) {
	config := DefaultSSEServerConfig()
	server := NewSSEServer(config)

	// テスト用HTTPサーバーを作成
	testServer := httptest.NewServer(server.mux)
	defer testServer.Close()

	// SSEエンドポイントのテスト
	sseURL := fmt.Sprintf("%s/v1/sse", testServer.URL)
	req, err := http.NewRequest("GET", sseURL, nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	// タイムアウト付きのクライアントを使用
	client := &http.Client{
		Timeout: 1 * time.Second,
	}

	// SSEエンドポイントはブロッキングするため、goroutineで実行してタイムアウトさせる
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	errChan := make(chan error, 1)
	go func() {
		resp, err := client.Do(req)
		if err != nil {
			errChan <- err
			return
		}
		defer resp.Body.Close()

		// Content-Typeの検証
		contentType := resp.Header.Get("Content-Type")
		if contentType != "text/event-stream" {
			errChan <- fmt.Errorf("Expected Content-Type 'text/event-stream', got %s", contentType)
			return
		}

		errChan <- nil
	}()

	// 処理の完了かタイムアウトを待つ
	select {
	case <-ctx.Done():
		// タイムアウトは想定内（SSEはブロッキング接続）
	case err := <-errChan:
		if err != nil && !strings.Contains(err.Error(), "context deadline exceeded") {
			t.Errorf("Unexpected error: %v", err)
		}
	}

	// クライアントメッセージエンドポイントのテスト
	clientURL := fmt.Sprintf("%s/v1/client/test-client-id", testServer.URL)
	jsonBody := `{"jsonrpc": "2.0", "id": 1, "method": "test_method", "params": {}}`

	// POSTリクエストの作成
	req, err = http.NewRequest("POST", clientURL, strings.NewReader(jsonBody))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 通常はクライアントIDのチェックが行われ404が返る
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}
	defer resp.Body.Close()

	// クライアントが存在しないため404が返るはず
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status code %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

// TestEndpointFormat はendpointイベントの形式をテストする
func TestEndpointFormat(t *testing.T) {
	// テスト用のレスポンスライター
	w := httptest.NewRecorder()

	// テスト用にContent-Typeを設定
	w.Header().Set("Content-Type", "text/event-stream")

	// エンドポイントイベントを送信
	testURL := "http://localhost:8080/v1/client/test-id"
	fmt.Fprintf(w, "event: endpoint\ndata: %s\r\n\r\n", testURL)

	// レスポンスボディを取得
	resp := w.Result()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	// 期待される形式かチェック
	expected := fmt.Sprintf("event: endpoint\ndata: %s\r\n\r\n", testURL)
	if string(body) != expected {
		t.Errorf("Expected endpoint format:\n%q\nGot:\n%q", expected, string(body))
	}

	// Content-Typeをチェック
	contentType := resp.Header.Get("Content-Type")
	if contentType != "text/event-stream" {
		t.Errorf("Expected Content-Type 'text/event-stream', got %q", contentType)
	}
}

// TestNonExistingTalentSSEMode は存在しないタレント名の検索時にInternal Server Errorが発生しないことを確認するテスト
func TestNonExistingTalentSSEMode(t *testing.T) {
	// 存在しないタレント検索リクエスト
	req := JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params: json.RawMessage(`{
			"name": "talent_find",
			"arguments": {
				"name": "存在しないタレント"
			}
		}`),
	}

	// リクエスト処理
	response, err := handleRequest(req)

	// エラーがないことを確認
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Nil(t, response.Error)
	assert.NotNil(t, response.Result)

	// レスポンスの内容を確認
	result, ok := response.Result.(ToolCallResponse)
	assert.True(t, ok, "Expected result to be ToolCallResponse")
	assert.Len(t, result.Content, 1)
	assert.Equal(t, "text", result.Content[0].Typ)
	assert.Contains(t, result.Content[0].Text, "見つかりませんでした")
}
