# Simple MCP Server

MCPプロトコル（Model Context Protocol）の簡易サーバー実装です。標準入出力（stdio）とHTTP with SSE（Server-Sent Events）の両方のトランスポートモードをサポートしています。

## 主な機能

- stdio/SSE両方のトランスポートモードに対応
- JSON-RPCベースのメッセージング
- MCP仕様に準拠したリクエスト・レスポンス処理
- タレント検索とユニットメンバー検索のツール実装
- セッション管理（SSEモード）

## 使い方

### ビルド

```bash
go build -o mcpserver .
```

### 起動（stdioモード）

```bash
./mcpserver -mode stdio
```

### 起動（SSEモード）

```bash
./mcpserver -mode sse -port 8080
```

### コマンドラインオプション

- `-mode`: トランスポートモード（stdio または sse）。デフォルトは stdio
- `-port`: SSEモード使用時のHTTPポート番号。デフォルトは 8080
- `-host`: SSEモード使用時のホスト名。デフォルトは localhost

## SSEモードの接続方法

1. SSEエンドポイントに接続
   ```
   GET http://localhost:8080/v1/sse
   ```

2. endpointイベントを受信してPOSTエンドポイントを取得
   ```
   event: endpoint
   data: {"uri": "http://localhost:8080/v1/client/xxxx-xxxx-xxxx-xxxx", "protocol": "mcp", "version": "2024-11-05"}
   ```

3. POSTエンドポイントにリクエストを送信
   ```
   POST http://localhost:8080/v1/client/xxxx-xxxx-xxxx-xxxx
   Content-Type: application/json
   
   {"jsonrpc": "2.0", "id": 1, "method": "tools/list", "params": {}}
   ```

4. SSE接続でレスポンスを受信
   ```
   event: message
   data: {"jsonrpc": "2.0", "id": 1, "result": {"tools": [...]}}
   ```

## 実装状況

- [x] Transport インターフェース定義
- [x] StdioTransport 実装
- [x] SSETransport 実装
- [x] HTTP サーバー基盤
- [x] SSE エンドポイント実装
- [x] HTTP POST エンドポイント実装
- [x] セッション管理
- [x] クライアントID生成
- [x] endpoint イベント送信
- [x] message イベント送信
- [x] リクエスト処理パイプライン
- [x] エラーハンドリング
- [x] テストコード（基本機能）
- [ ] クライアント通信のテスト
- [ ] 複数クライアント対応の強化
- [ ] リクエスト-レスポンス対応付けの改善

## ライセンス

MIT 