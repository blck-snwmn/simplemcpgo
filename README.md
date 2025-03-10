# Simple MCP Server

A simple server implementation of the MCP protocol (Model Context Protocol). It supports both standard input/output (stdio) and HTTP with SSE (Server-Sent Events) transport modes.

## Usage

### Build

```bash
go build -o mcpserver .
```

### Launch (stdio mode)

```bash
./mcpserver -mode stdio
```

### Launch (SSE mode)

```bash
./mcpserver -mode sse -port 8080
```

### Command Line Options

- `-mode`: Transport mode (stdio or sse). Default is stdio
- `-port`: HTTP port number when using SSE mode. Default is 8080
- `-host`: Host name when using SSE mode. Default is localhost

## Connection Method in SSE Mode

1. Connect to the SSE endpoint
   ```
   GET http://localhost:8080/v1/sse
   ```

## License

MIT 