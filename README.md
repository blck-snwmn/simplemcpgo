# Simple MCP Server

MCPプロトコル（Model Context Protocol）の簡易サーバー実装です。標準入出力（stdio）とHTTP with SSE（Server-Sent Events）の両方のトランスポートモードをサポートしています。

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

## ライセンス

MIT 