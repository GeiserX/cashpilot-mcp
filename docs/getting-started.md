# Getting started

The Docker examples run v0.4.1, the current release, and `npx` runs whichever version is installed or current on npm. v0.4.1 takes the CashPilotClub key only from `CASHPILOT_API_KEY`; for read-only access, put the read-only key there and add `CASHPILOT_READ_ONLY=true`. A build of `main` also reads `CASHPILOT_ADMIN_API_KEY` and `CASHPILOT_READONLY_API_KEY` ([Configuration](configuration.md)) and still uses `CASHPILOT_API_KEY` when neither is set, so the examples use `CASHPILOT_API_KEY`.

## Docker Compose (HTTP)

```yaml
services:
  cashpilot-mcp:
    image: drumsergio/cashpilot-mcp:v0.4.1
    ports:
      - "127.0.0.1:8081:8081"
    environment:
      - LISTEN_ADDR=0.0.0.0:8081
      - MCP_AUTH_TOKEN=<a long random string>
      - CASHPILOT_URL=http://cashpilot-ui:8080
      - CASHPILOT_API_KEY=<your CashPilotClub admin key>
    networks:
      - cashpilot

networks:
  cashpilot:
    name: cashpilot_cashpilot_owned
    external: true
```

The server reaches CashPilotClub by its container name, `cashpilot-ui`, on the network of CashPilotClub's compose file. Compose puts the project name in front of that network's name. The project name is the folder that holds CashPilotClub's `docker-compose.yml`, so `cashpilot_cashpilot_owned` is right when that folder is `cashpilot`. Run `docker network ls` to see the real name and put it in `name:`.

Inside a container the server has to listen on `0.0.0.0` for the published port to reach it, and on any non-loopback address it refuses to start without `MCP_AUTH_TOKEN`. Clients connect to `http://127.0.0.1:8081/mcp` with `Authorization: Bearer <token>`. The image runs as an unprivileged user (65532).

## Docker (stdio)

`-e CASHPILOT_API_KEY` without `=value` copies the value from the environment that runs `docker`, and passes nothing when it is not set there. Export it first, for example `export CASHPILOT_API_KEY=<your CashPilotClub admin key>`, or set it in the `env` of the MCP client that starts this command.

```sh
docker run -i --rm --network cashpilot_cashpilot_owned -e TRANSPORT=stdio -e CASHPILOT_URL=http://cashpilot-ui:8080 -e CASHPILOT_API_KEY drumsergio/cashpilot-mcp:v0.4.1
```

`--network` takes the same network name as the Compose file above.

For read-only access, export the read-only key as `CASHPILOT_API_KEY` and add `-e CASHPILOT_READ_ONLY=true`:

```sh
docker run -i --rm --network cashpilot_cashpilot_owned -e TRANSPORT=stdio -e CASHPILOT_URL=http://cashpilot-ui:8080 -e CASHPILOT_API_KEY -e CASHPILOT_READ_ONLY=true drumsergio/cashpilot-mcp:v0.4.1
```

## npm (stdio)

The npm package reads the same variables from its environment. Export them first, or set them in the MCP client's `env` as in the [README](../README.md#install):

```sh
export CASHPILOT_URL=http://localhost:8080
export CASHPILOT_API_KEY=<your CashPilotClub admin key>
npx -y cashpilot-mcp
```

Or install globally:

```sh
npm install -g cashpilot-mcp
cashpilot-mcp
```

The package downloads the Go binary for your platform from the matching [GitHub release](https://github.com/GeiserX/cashpilot-mcp/releases) and checks its SHA-256 against the `checksums.txt` shipped inside the npm package. It does this at install time, or on first run when the package manager skips install scripts (npm 12, pnpm, Bun).

## Local build

```sh
git clone https://github.com/GeiserX/cashpilot-mcp
cd cashpilot-mcp

# (optional) create .env from the sample
cp .env.example .env && $EDITOR .env

go run ./cmd/server
```
