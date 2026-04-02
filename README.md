# Wallos MCP Server (Go)

A [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server for [Wallos](https://github.com/ellite/Wallos) — the self-hosted subscription tracker.

Built with Go using [mcp-go](https://github.com/mark3labs/mcp-go). Docker image ~24MB, runtime memory ~1.5MB. Built-in Bearer token authentication.

## Features

| Tool | Description |
|------|-------------|
| `list_subscriptions` | List subscriptions with filters (member, category, payment method, state, sort) |
| `create_subscription` | Create subscription (auto-creates categories/payment methods as needed) |
| `edit_subscription` | Edit an existing subscription |
| `get_master_data` | Get all categories, currencies, payment methods, household members |
| `add_category` | Add a new category |
| `update_category` | Update a category name |
| `delete_category` | Delete a category |

## Quick Start

### Docker Compose

```yaml
services:
  wallos-mcp:
    image: wallos-mcp-go:latest
    container_name: wallos-mcp-go
    restart: unless-stopped
    ports:
      - "8796:8080"
    environment:
      - WALLOS_URL=https://your-wallos.com
      - WALLOS_API_KEY=your-api-key
      - MCP_TRANSPORT=sse
      - MCP_AUTH_TOKEN=your-secret-token
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `WALLOS_URL` | Wallos instance URL | `http://localhost:8282` |
| `WALLOS_API_KEY` | Wallos API key (Settings > API) | — |
| `MCP_TRANSPORT` | Transport: `stdio`, `sse`, or `http` | `stdio` |
| `MCP_PORT` | Port for SSE/HTTP | `8080` |
| `MCP_AUTH_TOKEN` | Bearer token for MCP auth (optional) | — |

## Build

```bash
docker build -t wallos-mcp-go:latest .
```

## Compared to wallos-mcp (TypeScript/Bun)

| | TypeScript (original) | Go (this) |
|---|---|---|
| Runtime | Bun + mcp-proxy + auth-proxy | Single binary |
| Image size | ~200MB+ | ~24MB |
| Memory | ~190MB (3 processes) | ~1.5MB |
| External proxy | Needs mcp-proxy + auth-proxy | Built-in SSE + auth |
| Processes | 3 | 1 |

## License

MIT
