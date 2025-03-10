package main

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync"
)

// Transport はMCPトランスポートを表すインターフェース
type Transport interface {
	// Receive はJSONRPCリクエストを受信する
	Receive() (JSONRPCRequest, error)

	// Send はJSONRPCレスポンスを送信する
	Send(JSONRPCResponse) error

	// Close はトランスポートを閉じる
	Close() error
}

// TransportType はトランスポートの種類を表す型
type TransportType string

const (
	// StdioTransportType は標準入出力トランスポート
	StdioTransportType TransportType = "stdio"

	// SSETransportType はServer-Sent Eventsトランスポート
	SSETransportType TransportType = "sse"
)

// StdioTransport は標準入出力を使用したトランスポート
type StdioTransport struct {
	reader *json.Decoder
	writer *json.Encoder
}

// NewStdioTransport は標準入出力トランスポートを作成する
func NewStdioTransport(reader io.Reader, writer io.Writer) *StdioTransport {
	return &StdioTransport{
		reader: json.NewDecoder(reader),
		writer: json.NewEncoder(writer),
	}
}

// Receive はJSONRPCリクエストを標準入力から受信する
func (t *StdioTransport) Receive() (JSONRPCRequest, error) {
	var req JSONRPCRequest
	err := t.reader.Decode(&req)
	if err != nil {
		return JSONRPCRequest{}, err
	}
	return req, nil
}

// Send はJSONRPCレスポンスを標準出力に送信する
func (t *StdioTransport) Send(res JSONRPCResponse) error {
	return t.writer.Encode(res)
}

// Close は標準入出力トランスポートを閉じる（何もしない）
func (t *StdioTransport) Close() error {
	return nil
}

// SSETransport はSSEを使用したトランスポート
type SSETransport struct {
	// クライアントセッション管理用マップ
	clients    map[string]*SSEClient
	clientsMux sync.RWMutex

	// SSEトランスポート設定
	serverAddr string
}

// SSEClient は単一のSSEクライアント接続を表す
type SSEClient struct {
	id            string
	responseChans chan JSONRPCResponse
	flusher       http.Flusher
	writer        http.ResponseWriter
	closed        bool
	closedMux     sync.RWMutex
}

// NewSSETransport はSSEトランスポートを作成する
func NewSSETransport(serverAddr string) *SSETransport {
	return &SSETransport{
		clients:    make(map[string]*SSEClient),
		serverAddr: serverAddr,
	}
}

// Receive はJSONRPCリクエストを受信する
// 注意: SSEトランスポートではHTTPハンドラーから呼び出すため、
// このメソッドは常にエラーを返す
func (t *SSETransport) Receive() (JSONRPCRequest, error) {
	return JSONRPCRequest{}, errors.New("SSE transport does not support direct receive. Use HTTP handlers")
}

// Send はJSONRPCレスポンスを送信する
// クライアントIDに基づいて適切なSSEクライアントにメッセージを送信する
func (t *SSETransport) Send(res JSONRPCResponse) error {
	// クライアントIDの取得（レスポンスをどのクライアントに送信するか）
	// このメソッドはリクエスト処理時に呼ばれるため、現在アクティブなクライアントを特定する必要がある
	// この実装では、最後にリクエストを送信したクライアントにレスポンスを送信する

	// クライアントの特定（現在は単一クライアントの場合のみ対応）
	var targetClient *SSEClient

	t.clientsMux.RLock()
	// クライアントが1つしかない場合は、そのクライアントにレスポンスを送信
	if len(t.clients) == 1 {
		for _, client := range t.clients {
			targetClient = client
			break
		}
	}
	t.clientsMux.RUnlock()

	if targetClient == nil {
		// 複数クライアントがある場合や、クライアントが見つからない場合
		// より洗練された実装では、リクエストとレスポンスの対応付けが必要
		return errors.New("no client found or multiple clients exist")
	}

	// クライアントが閉じられていないか確認
	targetClient.closedMux.RLock()
	closed := targetClient.closed
	targetClient.closedMux.RUnlock()

	if closed {
		return errors.New("client connection closed")
	}

	// レスポンスの送信
	select {
	case targetClient.responseChans <- res:
		slog.Info("Response queued for client", "clientID", targetClient.id)
		return nil
	default:
		return errors.New("response channel full")
	}
}

// Close はSSEトランスポートを閉じる
func (t *SSETransport) Close() error {
	t.clientsMux.Lock()
	defer t.clientsMux.Unlock()

	for _, client := range t.clients {
		client.closedMux.Lock()
		client.closed = true
		client.closedMux.Unlock()
		close(client.responseChans)
	}

	// クライアントマップをクリア
	t.clients = make(map[string]*SSEClient)

	return nil
}
