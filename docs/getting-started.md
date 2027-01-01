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

### Start it

Save the file above as `docker-compose.yml` in a new, empty folder, for example `cashpilot-mcp`. Do not add the service to CashPilotClub's `docker-compose.yml` or put the file in CashPilotClub's folder. Give every command below the same project name and file, `-p cashpilot-mcp -f docker-compose.yml`. Without `-p`, Compose takes the project name from `COMPOSE_PROJECT_NAME` when it is set, and only otherwise from the folder name, so the folder alone does not keep this server apart from CashPilotClub. Then run:

```sh
cd cashpilot-mcp
docker compose -p cashpilot-mcp -f docker-compose.yml up -d
docker compose -p cashpilot-mcp -f docker-compose.yml logs cashpilot-mcp
```

The log shows the startup message `... MCP bridge listening on 0.0.0.0:8081/mcp (auth enabled)`. The server prints it before it opens the port, and it does not check that CashPilotClub is reachable or that the key is right. To check both, connect a client to `http://127.0.0.1:8081/mcp` with the bearer token ([MCP client configuration](configuration.md#mcp-client-configuration)) and ask it to call `get_earnings_summary`. The server is ready when the answer is your earnings summary. If the MCP endpoint returns HTTP 401, check the client's bearer token against `MCP_AUTH_TOKEN`. If the earnings tool reports a 401 from CashPilotClub (v0.4.1 says `CashPilot answered 401`), check the bridge's `CASHPILOT_API_KEY`.

### Use another host port

If something on the host already uses port 8081, `docker compose up` fails with `port is already allocated` or `address already in use`. Change only the first port number in `ports`, for example to 9081:

```yaml
    ports:
      - "127.0.0.1:9081:8081"
```

Keep `LISTEN_ADDR=0.0.0.0:8081`: that is the port inside the container. Run `docker compose -p cashpilot-mcp -f docker-compose.yml up -d` again, and give clients the new host port: `http://127.0.0.1:9081/mcp`.

### Remove it

In this server's own folder, with the same project name and file as above:

```sh
docker compose -p cashpilot-mcp -f docker-compose.yml down
docker image rm drumsergio/cashpilot-mcp:v0.4.1
```

`down` stops and removes the containers of the services in that file, here only `cashpilot-mcp`, in the `cashpilot-mcp` project. It does not remove the `cashpilot_cashpilot_owned` network, because the file marks it `external: true`, so CashPilotClub keeps running. Then delete the folder with `docker-compose.yml`, and remove the server from each MCP client, for example `claude mcp remove cashpilot` in Claude Code.

## Docker (stdio)

`-e CASHPILOT_API_KEY` without `=value` copies the value from the environment that runs `docker`, and passes nothing when it is not set there. Export it first, for example `export CASHPILOT_API_KEY=<your CashPilotClub admin key>`, or set it in the `env` of the MCP client that starts this command.

```sh
docker run -i --rm --network cashpilot_cashpilot_owned -e TRANSPORT=stdio -e CASHPILOT_URL=http://cashpilot-ui:8080 -e CASHPILOT_API_KEY drumsergio/cashpilot-mcp:v0.4.1
```

`--network` takes the same network name as the Compose file above. `--rm` deletes the container when the client stops it. To remove the image too, run `docker image rm drumsergio/cashpilot-mcp:v0.4.1`.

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

The package downloads the Go binary for your platform from the matching [GitHub release](https://github.com/GeiserX/cashpilotclub-mcp/releases) and checks its SHA-256 against the `checksums.txt` shipped inside the npm package. It does this at install time, or on first run when the package manager skips install scripts (npm 12, pnpm, Bun).

## Local build

```sh
git clone https://github.com/GeiserX/cashpilotclub-mcp
cd cashpilotclub-mcp

# (optional) create .env from the sample
cp .env.example .env && $EDITOR .env

go run ./cmd/server
```
