# Configuration

Key selection differs between versions. v0.4.1, the current npm and Docker release, takes the key only from `CASHPILOT_API_KEY` and ignores `CASHPILOT_ADMIN_API_KEY` and `CASHPILOT_READONLY_API_KEY`; only `CASHPILOT_READ_ONLY` turns on read-only mode there. A build of `main` selects the key as the table below describes. `CASHPILOT_API_KEY` works in both. `CASHPILOT_URL`, `TRANSPORT`, `LISTEN_ADDR`, `MCP_AUTH_TOKEN` and `MCP_ALLOWED_ORIGINS` work the same in both.

| Variable                     | Default                 | Description |
|------------------------------|-------------------------|-------------|
| `CASHPILOT_URL`              | `http://localhost:8080` | CashPilotClub instance URL (without trailing `/`) |
| `CASHPILOT_ADMIN_API_KEY`    | _(unset)_               | CashPilotClub admin API key (allows every tool). Never the fleet key. |
| `CASHPILOT_READONLY_API_KEY` | _(unset)_               | CashPilotClub read-only API key (allows five tools: `get_earnings_summary`, `get_earnings_breakdown`, `list_deployed_services`, `get_fleet_summary` and `get_health_scores`). Selecting this key enables read-only mode automatically. Never the fleet key. |
| `CASHPILOT_API_KEY`          | _(legacy)_              | Legacy alias for `CASHPILOT_ADMIN_API_KEY` / `CASHPILOT_READONLY_API_KEY` (used when neither is set). Pair with `CASHPILOT_READ_ONLY=true` if passing a read-only key. Never the fleet key. |
| `CASHPILOT_READ_ONLY`        | `false`                 | `true` (or `1`) registers only the five tools and five resources the read-only key allows. Automatically enabled when `CASHPILOT_READONLY_API_KEY` is selected. |
| `TRANSPORT`                  | _(empty = HTTP)_        | `stdio` for stdio. The npm package always uses stdio. |
| `LISTEN_ADDR`                | `127.0.0.1:8081`        | HTTP listen address. The Docker image sets `0.0.0.0:8081` so a published port reaches it. |
| `MCP_AUTH_TOKEN`             | _(empty)_               | Bearer token for the HTTP endpoint, sent as `Authorization: Bearer <token>`. **Required** when `LISTEN_ADDR` is not loopback. |
| `MCP_ALLOWED_ORIGINS`        | _(empty)_               | Comma-separated browser origins (`https://app.example.com`) allowed to call the HTTP endpoint cross-site. Requests without an `Origin` header, which is what MCP clients send, are always allowed. |

In HTTP mode a `.env` file (from `.env.example`) in the working directory is read too; stdio mode reads only the environment.

## Protocol

The server speaks MCP 2026-07-28, 2025-11-25, 2025-06-18, 2025-03-26 and 2024-11-05. Clients that open with `initialize` negotiate up to 2025-11-25; 2026-07-28 clients call `server/discover` and send stateless requests. The HTTP endpoint is stateless and never issues `Mcp-Session-Id`.

HTTP limits: request bodies over 1 MiB get 413, a cross-site `Origin` gets 403, headers must arrive within 10 seconds, and idle connections close after 2 minutes.

For legacy clients, an authenticated `GET /mcp` without an `MCP-Protocol-Version` header opens a server-sent event stream that stays open until the client closes it, and `DELETE /mcp` answers 200 with nothing to delete. With `MCP-Protocol-Version: 2026-07-28`, `GET` answers 405.

## MCP client configuration

The README has ready snippets for Claude Code, Claude Desktop, Cursor, VS Code and Codex. For the HTTP server (Docker or `go run`), point a client that accepts remote servers at `/mcp` with the bearer token:

```json
{
  "mcpServers": {
    "cashpilot": {
      "type": "http",
      "url": "http://127.0.0.1:8081/mcp",
      "headers": { "Authorization": "Bearer <your MCP_AUTH_TOKEN>" }
    }
  }
}
```

Claude Code: `claude mcp add --transport http cashpilot http://127.0.0.1:8081/mcp --header "Authorization: Bearer <your MCP_AUTH_TOKEN>"`.
