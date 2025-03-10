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

// SSEServerConfig はSSEサーバーの設定
type SSEServerConfig struct {
	Host         string        // サーバーのホスト名
	Port         int           // サーバーのポート番号
	ReadTimeout  time.Duration // リクエスト読み取りタイムアウト
	WriteTimeout time.Duration // レスポンス書き込みタイムアウト
	IdleTimeout  time.Duration // アイドルタイムアウト
}

// DefaultSSEServerConfig はデフォルトのSSEサーバー設定を返す
func DefaultSSEServerConfig() SSEServerConfig {
	return SSEServerConfig{
		Host:         "localhost",
		Port:         8080,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

// SSEServer はSSEサーバーを表す
type SSEServer struct {
	config     SSEServerConfig
	mux        *http.ServeMux
	httpServer *http.Server
	transport  *SSETransport
}

// NewSSEServer は新しいSSEサーバーを作成する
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

	// ルートの設定
	server.setupRoutes()

	return server
}

// setupRoutes はルートを設定する
func (s *SSEServer) setupRoutes() {
	// SSEエンドポイント
	s.mux.HandleFunc("/v1/sse", s.handleSSE)

	// POSTエンドポイント用のルーター (動的に生成されるクライアントIDに対応)
	s.mux.HandleFunc("/v1/client/", s.handleClientMessage)
}

// Start はサーバーを起動する
func (s *SSEServer) Start() error {
	// グローバルなトランスポートとして設定
	activeTransport = s.transport

	slog.Info("Starting SSE server", "address", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}

// Stop はサーバーを停止する
func (s *SSEServer) Stop() error {
	slog.Info("Stopping SSE server")
	return s.httpServer.Close()
}

// handleSSE はSSE接続を処理する
func (s *SSEServer) handleSSE(w http.ResponseWriter, r *http.Request) {
	// HTTPフラッシャーのチェック
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	// ヘッダー設定
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// クライアントIDの生成
	clientID := uuid.New().String()
	slog.Info("New SSE connection", "clientID", clientID)

	// レスポンスチャネルの作成
	responseChans := make(chan JSONRPCResponse, 10)

	// SSEクライアントの作成と登録
	client := &SSEClient{
		id:            clientID,
		responseChans: responseChans,
		flusher:       flusher,
		writer:        w,
		closed:        false,
	}

	// クライアントの登録
	s.transport.clientsMux.Lock()
	s.transport.clients[clientID] = client
	s.transport.clientsMux.Unlock()

	// クライアント切断時のクリーンアップ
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

	// エンドポイントイベントの送信
	clientEndpoint := fmt.Sprintf("http://%s/v1/client/%s", s.transport.serverAddr, clientID)

	// エンドポイントイベントの送信（単純なURL文字列を送信）
	fmt.Fprintf(w, "event: endpoint\ndata: %s\r\n\r\n", clientEndpoint)
	flusher.Flush()

	// クライアントの接続が閉じるまでループ
	for {
		select {
		case <-r.Context().Done():
			// クライアントが切断した
			return

		case response, ok := <-responseChans:
			if !ok {
				// チャネルが閉じられた
				return
			}

			// レスポンスのJSONエンコード
			jsonData, err := json.Marshal(response)
			if err != nil {
				slog.Error("Failed to marshal response", "error", err)
				continue
			}

			// SSEメッセージとして送信（改行コードを修正）
			fmt.Fprintf(w, "event: message\ndata: %s\r\n\r\n", jsonData)
			flusher.Flush()
		}
	}
}

// extractClientIDFromPath はURLパスからクライアントIDを抽出する
func extractClientIDFromPath(path string) string {
	// /v1/client/{clientID} 形式のパスからクライアントIDを抽出
	parts := strings.Split(path, "/")
	if len(parts) < 4 {
		return ""
	}

	// パスの形式を確認
	if parts[1] != "v1" || parts[2] != "client" {
		return ""
	}

	return parts[3]
}

// handleClientMessage はクライアントからのメッセージを処理する
func (s *SSEServer) handleClientMessage(w http.ResponseWriter, r *http.Request) {
	slog.Info("Received client message")
	// リクエストメソッドのチェック
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// クライアントIDの取得
	clientID := extractClientIDFromPath(r.URL.Path)
	if clientID == "" {
		http.Error(w, "Invalid client ID", http.StatusBadRequest)
		return
	}

	// クライアントの存在確認
	s.transport.clientsMux.RLock()
	client, exists := s.transport.clients[clientID]
	s.transport.clientsMux.RUnlock()

	if !exists {
		http.Error(w, "Client not found", http.StatusNotFound)
		return
	}

	// リクエストのデコード
	var req JSONRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// リクエストの処理
	slog.Info("Received client message", "clientID", clientID, "request", req)

	// リクエスト処理（非同期）
	go func() {
		// レスポンスの処理
		response, err := handleRequest(req)
		if err != nil {
			slog.Error("Error handling request", "error", err)
			response = createErrorResponse(req.ID, -32603, "Internal error", err.Error())
		}

		// レスポンスがある場合は送信
		if response != (JSONRPCResponse{}) {
			// 送信前にクライアントが閉じられていないか確認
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

	// クライアントへの即時応答
	w.WriteHeader(http.StatusAccepted)
}

// RunSSEServer はSSEサーバーを起動する
func RunSSEServer(serverAddr string) {
	// アドレスからホストとポートを抽出
	host := *httpHost
	port := *httpPort

	config := DefaultSSEServerConfig()
	config.Host = host
	config.Port = port

	server := NewSSEServer(config)

	// SSEトランスポートをグローバル変数に設定
	activeTransport = server.transport

	// サーバー起動（このメソッドはブロッキング）
	if err := server.Start(); err != nil {
		slog.Error("Failed to start SSE server", "error", err)
		os.Exit(1)
	}
}
