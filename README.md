<p align="center">
  <img src="https://raw.githubusercontent.com/GeiserX/cashpilotclub-mcp/main/docs/images/banner.svg" alt="CashPilotClub MCP" width="900"/>
</p>

<h1 align="center">CashPilotClub MCP</h1>

<p align="center">
  <a href="https://www.npmjs.com/package/cashpilot-mcp"><img src="https://img.shields.io/npm/v/cashpilot-mcp?style=flat-square&logo=npm" alt="npm"/></a>
  <a href="https://github.com/GeiserX/cashpilotclub-mcp/actions/workflows/ci.yml"><img src="https://github.com/GeiserX/cashpilotclub-mcp/actions/workflows/ci.yml/badge.svg" alt="CI"/></a>
  <a href="https://hub.docker.com/r/drumsergio/cashpilot-mcp"><img src="https://img.shields.io/docker/pulls/drumsergio/cashpilot-mcp?style=flat-square&logo=docker" alt="Docker Pulls"/></a>
  <a href="https://github.com/GeiserX/cashpilotclub-mcp/stargazers"><img src="https://img.shields.io/github/stars/GeiserX/cashpilotclub-mcp?style=flat-square&logo=github" alt="GitHub Stars"/></a>
  <a href="https://github.com/GeiserX/cashpilotclub-mcp/blob/main/LICENSE"><img src="https://img.shields.io/github/license/GeiserX/cashpilotclub-mcp?style=flat-square" alt="License"/></a>
</p>

<p align="center"><strong>Every earner, every box, one view, for your AI agent.</strong><br><a href="https://cashpilot.club">cashpilot.club</a> · <a href="https://x.com/CashPilotClub">@CashPilotClub on X</a></p>

A small bridge that exposes any CashPilotClub instance as an MCP server. CashPilotClub is the self-hosted dashboard for bandwidth sharing, DePIN, mining, GPU compute and storage earners. With this server, an AI agent can read your earnings and the health of every box, and start, stop or deploy earners on any worker.

It talks to your own [CashPilotClub](https://github.com/GeiserX/CashPilotClub) instance with its API key, over stdio or Streamable HTTP.

CashPilot is now CashPilotClub, and this repository is now `GeiserX/cashpilotclub-mcp`; old links to it redirect. Nothing changes in your setup: the npm package, the `cashpilot-mcp` command, the MCP registry name, the Docker image and the `CASHPILOT_*` variables keep their names.

Speaks MCP 2026-07-28 and every earlier revision down to 2024-11-05 from the same binary: current clients that still use the `initialize` handshake (Claude Code, Claude Desktop, Cursor, VS Code) and 2026-07-28 clients (`server/discover`, stateless requests) both work.

## Features

- Earnings: totals, per-service balances with cashout eligibility, daily series and history.
- Fleet: deployed services, the deployable catalog, workers, health scores and collector alerts, as tools and as `cashpilot://` resources.
- Service control on any worker: start, stop, restart, deploy, remove, logs, plus `trigger_collection` and a Docker Compose export per architecture.
- Read-only mode: `CASHPILOT_READ_ONLY=true` registers only the five tools the read-only key allows, and none of them changes anything.
- Every tool has a title and read-only/destructive hints, list tools return structured JSON, inputs are validated.
- HTTP mode listens on `127.0.0.1:8081`, checks `Origin`, caps request size and requires `MCP_AUTH_TOKEN` on any non-loopback address.

## Install

Every snippet runs the npm package over stdio. Put the CashPilotClub admin key in `CASHPILOT_API_KEY` for full control. For read-only access, put the read-only key there instead and add `CASHPILOT_READ_ONLY=true`: the server then exposes only the five read tools (earnings summary and breakdown, deployed services, fleet summary and health scores). Never use the fleet key.

Key selection differs between versions. v0.4.1, the current npm and Docker release, takes the key only from `CASHPILOT_API_KEY`, and only `CASHPILOT_READ_ONLY` turns on read-only mode. `main` also reads `CASHPILOT_ADMIN_API_KEY` and `CASHPILOT_READONLY_API_KEY` (see [Configuration](https://github.com/GeiserX/cashpilotclub-mcp/blob/main/docs/configuration.md)) and uses `CASHPILOT_API_KEY` when neither is set. `npx -y cashpilot-mcp` runs whichever version is installed or current on npm, so the snippets use `CASHPILOT_API_KEY`, which works in both.

**Claude Code**

```sh
claude mcp add --transport stdio cashpilot --env CASHPILOT_URL=http://localhost:8080 --env CASHPILOT_API_KEY=<key> -- npx -y cashpilot-mcp
```

**Claude Desktop** (`claude_desktop_config.json`) and **Cursor** (`~/.cursor/mcp.json` or `.cursor/mcp.json`)

```json
{
  "mcpServers": {
    "cashpilot": {
      "command": "npx",
      "args": ["-y", "cashpilot-mcp"],
      "env": {
        "CASHPILOT_URL": "http://localhost:8080",
        "CASHPILOT_API_KEY": "<key>"
      }
    }
  }
}
```

**VS Code** (`.vscode/mcp.json`; the key is asked once and stored by VS Code)

```json
{
  "inputs": [
    { "id": "cashpilot-key", "type": "promptString", "description": "CashPilotClub API key", "password": true }
  ],
  "servers": {
    "cashpilot": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "cashpilot-mcp"],
      "env": { "CASHPILOT_URL": "http://localhost:8080", "CASHPILOT_API_KEY": "${input:cashpilot-key}" }
    }
  }
}
```

**Codex** (`~/.codex/config.toml`)

```toml
[mcp_servers.cashpilot]
command = "npx"
args = ["-y", "cashpilot-mcp"]
env = { CASHPILOT_URL = "http://localhost:8080", CASHPILOT_API_KEY = "<key>" }
```

Docker, the HTTP server and local builds are in [Getting started](https://github.com/GeiserX/cashpilotclub-mcp/blob/main/docs/getting-started.md); every variable is in [Configuration](https://github.com/GeiserX/cashpilotclub-mcp/blob/main/docs/configuration.md).

## Tools

| Tool | What it does | Changes the fleet |
|------|--------------|-------------------|
| `get_earnings_summary` | Totals: today, this month, all time | no |
| `get_earnings_breakdown` | Balance and cashout eligibility per service | no |
| `get_earnings_daily` | One total per day, 1 to 365 days | no |
| `get_earnings_history` | Records for a week, month, year or all | no |
| `list_deployed_services` | What runs where, with status and resources | no |
| `list_available_services` | Deployable catalog with the env keys each needs | no |
| `get_fleet_summary` | Workers and containers, online and total | no |
| `list_workers` | Worker ids for `worker_id` | no |
| `get_health_scores` | Health per service over 1 to 90 days | no |
| `get_collector_alerts` | Errors from the last earnings collection | no |
| `get_service_logs` | Latest container log lines (untrusted content) | no |
| `get_compose` | docker-compose.yml for amd64, arm64 or arm | no |
| `trigger_collection` | Collect earnings now, in the background | yes |
| `start_service` / `restart_service` | Start or restart a container | yes |
| `stop_service` | Stop a container; it stops earning | yes, destructive |
| `deploy_service` | Deploy with env, hostname, instances; on CashPilotClub 3.0+ a redeploy runs only after the owner agrees (`replace_containers`) | yes, destructive |
| `remove_service` | Remove a deployment; volumes are kept | yes, destructive |

With more than one worker online, service tools need `worker_id` (from `list_workers`). Resources and details are in [Usage](https://github.com/GeiserX/cashpilotclub-mcp/blob/main/docs/usage.md).

## Documentation

- [Getting started](https://github.com/GeiserX/cashpilotclub-mcp/blob/main/docs/getting-started.md): Docker Compose, npm, local build
- [Configuration](https://github.com/GeiserX/cashpilotclub-mcp/blob/main/docs/configuration.md): environment variables and MCP client configuration
- [Usage](https://github.com/GeiserX/cashpilotclub-mcp/blob/main/docs/usage.md): resources and tools
- [Development](https://github.com/GeiserX/cashpilotclub-mcp/blob/main/docs/development.md): testing, contributing, credits
- [Related projects](https://github.com/GeiserX/cashpilotclub-mcp/blob/main/docs/related.md): the family and registry listings

## Related projects

[CashPilotClub](https://github.com/GeiserX/CashPilotClub), the self-hosted dashboard for every earner and every box that this server talks to.

Questions and ideas: [GitHub Discussions](https://github.com/GeiserX/CashPilotClub/discussions) or the [Discord server](https://discord.gg/UzsZYAh2yk).

## Useful tools & discounts

If you are growing the fleet that CashPilotClub runs, these tools and discounts pair well with CashPilotClub MCP:

- **[Seeed Studio](https://www.seeedstudio.com/?ref=z9chjIn)** — single-board computers and reComputer mini PCs to run more CashPilotClub workers at home.
- **[FreshMiners](https://freshminers.com/?ref=35)** — miners and homelab hardware shipped from the EU, for more devices earning in CashPilotClub.
- **[CoinTracking](https://cointracking.info?ref=G962413)** — crypto tax reports and portfolio tracking for what your CashPilotClub services pay out; **10% off** paid plans with code `G962413`.
- **[CoinLedger](https://coinledger.io?fpr=yzipn7)** — crypto tax reports built from your wallet and exchange history; **10% off** with code `CRYPTOTAX10`.
- **[Better Stack](https://betterstack.com/?ref=b-kcns)** — uptime monitoring and alerts for your CashPilotClub dashboard and workers.
- More tools and discounts across GeiserX projects: **[geiserx.github.io/referrals](https://geiserx.github.io/referrals/)**.

<sub>Some links above may be affiliate links — if you use them, the author may earn a small commission at no extra cost to you, which helps keep this project maintained. Direct support: [GitHub Sponsors](https://github.com/sponsors/geiserx) · [Buy Me a Coffee](https://www.buymeacoffee.com/geiser).</sub>

## License

[GPL-3.0-or-later](https://github.com/GeiserX/cashpilotclub-mcp/blob/main/LICENSE)
