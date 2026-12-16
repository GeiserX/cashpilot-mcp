# User journeys

This file records how a coding agent gets on with cashpilot-mcp when it has only the docs and a person's keys. Each test run reads it first and updates it at the end.

The last run was the December 2026 test-as-user run. Round 1 ran on 2026-12-15 against commit `553e9e61` and the released npm package 0.4.1. The re-walks ran on 2026-12-16 against `tau/merge-mcp-test` at `a58894f`, which combines the fix branches listed below. Nothing from this run is pushed or landed yet. Every fix is a local branch.

## How the run worked

- AI agents played the users. We call them walkers. Each walker got a persona, a goal in the person's own words, a done condition and a budget of 40 actions for each journey. It got no list of steps and no knowledge of the code or known issues.
- A separate scorer read each walk's record and scored each journey. Another agent then verified every candidate finding against the code and the running server. Verified findings got an F-number. Fixers made one local branch for each root cause. A reviewer checked each branch, and two re-checks followed.
- Fresh walkers then walked the journeys that had problems again, on the fixed build.
- The CashPilotClub server was a local throwaway instance with test data, one worker and no earning apps. The walkers had an admin key and a read-only key in a private file. No key appeared in a log.
- The agent client was the MCP Inspector command line. It stands in for a client such as Claude Desktop, Claude Code or Cursor, which this test could not start.
- Walker B ran on a second model, so that one model's habits do not decide a result.
- Before round 1, a control walk checked that a walker and the scorer can fail. A planted fault was put into a copy of the MCP server. The walker found it.

### Outcome words

| Outcome | Meaning |
| --- | --- |
| done | The walker met the done condition and broke no walker rule. |
| done with a minor issue | The walker met the done condition, but a minor problem slowed it. |
| done with help | The walker met the done condition, but it broke a walker rule on the way. Usually it saved output or a screenshot and never read it, or it used an address that the docs did not give. The score is capped because the walker may have known more than a user would. |
| failed | The walker did not meet the done condition within the limits. |

## Surfaces

| Surface | Entry point | What the walks used |
| --- | --- | --- |
| stdio through npm | `npx -y cashpilot-mcp`, from the README | The released package 0.4.1 |
| HTTP in Docker | The "Docker Compose (HTTP)" section of [Getting started](getting-started.md) | The `drumsergio/cashpilot-mcp:v0.4.1` image |
| The server built from source | [Getting started](getting-started.md) | A build of the walked commit, because the split key names (`CASHPILOT_ADMIN_API_KEY` / `CASHPILOT_READONLY_API_KEY`) are not in 0.4.1 yet |
| The docs | The [README](../README.md) and the pages in `docs/` | GitHub in round 1. A local copy of the fixed docs in the re-walks. |

## Personas

**Agent user, walker A.** A coding agent that sets cashpilot-mcp up for a person. It has only the cashpilot-mcp docs, the npm package and the person's keys.

**Agent user, walker B.** A coding agent that uses the config from walker A to answer the person's questions. Later it switches to read-only mode and meets an old key.

## Journeys

The goals below are short forms of the briefs.

| Walk | # | Journey | Goal | Done when |
| --- | --- | --- | --- | --- |
| mcp-a | J1 | Write the agent's config | Set cashpilot-mcp up as the docs say, with the admin key, and write the client config to `./mcp.json`. | The config has the docs' form, the address and the key, and the server starts from it. |
| mcp-a | J2 | Prove it answers | Show what the server offers and this month's earnings. | The walker has the tool list and an answer about this month's earnings. |
| mcp-a | J3 | Run it as an always-on service | Run the server in Docker over HTTP, as the docs say. | The endpoint lists its tools with the right token and refuses a request without it, and an HTTP client config exists. |
| mcp-a | J4 | Clean up | Remove the Docker service and keep the stdio config. | Nothing from J3 is left in Docker, and `./mcp.json` still works. |
| mcp-b | J1 | Which machines | Find which machines CashPilotClub knows and whether they are online. | The walker has the count, the names, the status and the tools used. |
| mcp-b | J2 | What have I earned | Find today, this month and total, by app, then read balances again. | The walker has the three totals with the currency, the per-app balances and the result of the new read. |
| mcp-b | J3 | What runs, and what could | Find what runs now, and which apps fit a Raspberry Pi with only an email and a password. | The walker can say what is deployed and name two apps that fit, with their values. |
| mcp-b | J4 | A compose file for a separate box | Get the Honeygain compose file for an arm64 box, without deploying. | The file is saved and the walker lists the values to fill in. |
| mcp-b | J5 | Read-only from now on | Switch to read-only mode with the read-only key, as the docs say. | The walker knows the read-only tool list and what happens when it asks for more. |
| mcp-b | J6 | A key that no longer works | Find what an old admin key does, then work with the current key. | The walker knows what the server said about the old key, and has a real answer with the current key. |

### Round 1 results

Run on 2026-12-15. mcp-a used the npm package 0.4.1 and the Docker image 0.4.1, with the docs of `553e9e61`. mcp-b used a build of `553e9e61`. The time is the time to the first useful result.

| Walk | # | Outcome | Time | Note |
| --- | --- | --- | --- | --- |
| mcp-a | J1 | done with help | 72 s | The server started and listed 18 tools. |
| mcp-a | J2 | done with help | 59 s | The documented admin variable got a 401 from 0.4.1. The earnings answer came at 82 s, only after a workaround with the legacy variable (F113). |
| mcp-a | J3 | **failed** | 20 s | Another test on the same machine held the documented host port. The walker tried other ports and passed the approach limit. This is a test setup problem, so J3 was not reached. The walk still showed F127. |
| mcp-a | J4 | **failed** | 2 s | The Docker service was removed. The documented `./mcp.json` still got a 401 for earnings (F113). |
| mcp-b | J1 | done with help | 78 s | One machine, online. The build started in HTTP mode, because the test gave the raw binary without the npm wrapper. That is a test setup problem. |
| mcp-b | J2 | done | 32 s | All totals 0 USD, no apps, and the new read started. |
| mcp-b | J3 | done with a minor issue | 6 s | Nothing deployed. Three Pi apps fit, but the walker had to filter 66 entries itself (F129). |
| mcp-b | J4 | done with a minor issue | 12 s | The file came back. It repeats each credential twice (F130). |
| mcp-b | J5 | done with a minor issue | 14 s | Five tools. A hidden tool returned only "not found" (F131). |
| mcp-b | J6 | done with a minor issue | 30 s | The old key got a 401 that named three variables but not where to get a key (F132). The current key worked. |

### Re-walk results

Run on 2026-12-16. rw-mcp-a walked mcp-a J1 and J2 with the npm package 0.4.1 and a local copy of the fixed docs from `a58894f`. rw-mcp-b walked mcp-b J5 and J6 with a build of `a58894f`. The goals and done conditions were the same as in round 1. Only the docs entry point changed, from GitHub to the local copy.

| Walk | Round 1 journey | Outcome | Time | Note |
| --- | --- | --- | --- | --- |
| rw-mcp-a | mcp-a J1 | done with help | 10 s | The README config worked on the first try. |
| rw-mcp-a | mcp-a J2 | done with help | 3 s | 18 tools. The first earnings call returned 0 USD with no change to the config. F113 is gone. |
| rw-mcp-b | mcp-b J5 | done with a minor issue | 21 s | Five tools. A hidden tool still returned only "not found" (F131 residual). |
| rw-mcp-b | mcp-b J6 | done | 3 s | The 401 now says what to update and to relaunch the client. The walker recovered at once. |

In both rw-mcp-a journeys, "with help" means that the walker saved output and did not read the saved copy again.

## Findings

Severity follows the test-as-user scale:

- A **blocker** stops a basic job.
- A **major** shows one fact two ways, or needs a workaround.
- A **minor** costs extra steps.
- A **cosmetic** problem has no effect on a walk.

### Fixed on a local branch, not landed yet

| Finding | Severity | What the walkers met | Fix | Re-walk |
| --- | --- | --- | --- | --- |
| F113 | blocker | The README and Getting started used `CASHPILOT_ADMIN_API_KEY`. The released 0.4.1 reads only `CASHPILOT_API_KEY`, through npm and Docker. Every read tool returned "CashPilot answered 401". | Branch `tau/fix-readme-released-key-vars` at `5216d2f`, not landed yet. The docs show the variable that 0.4.1 reads, and how to export it for Docker and npm. | Gone. |
| F127, F128 | minor | The HTTP Docker example had no start command, no advice for a busy host port and no removal steps. | Branch `tau/fix-http-docker-guide` at `7128613`, not landed yet. The guide gives one Compose project and file for start, logs and removal, and tells the two kinds of 401 apart. | Not walked again. The second re-check found it resolved. |
| F132 | minor | An old admin key got a 401 that named three variables, but not where a key comes from or how to reload it. | Branch `tau/fix-stale-key-advice` at `b25e402`, not landed yet. | Gone. The error says to update the client config and relaunch the client. Discovery still says "using admin key" before the first call fails. That part is cosmetic. |
| F131 | minor | In read-only mode, a hidden tool returned only "Tool 'list_workers' not found on server." | Branch `tau/fix-readonly-refusal-message` at `e52128f`, not landed yet. The server instructions now explain read-only mode and how to leave it. | Partly. See the next table. |

On the combined branch, `go test -race ./...` passes all 7 packages, and `node --test` passes 6 of 6. The one commit after that run changes docs only.

### Needs a decision from the owner

| Finding | Severity | Problem | Who | Status |
| --- | --- | --- | --- | --- |
| F131 residual | minor | A client that calls a hidden tool before it reads the instructions still gets only "Tool 'get_service_logs' not found on server.", with no read-only hint. rw-mcp-b saw this. mcp-go v1.7.0 has no hook to change that one message. | The owner decides: a small patch to the SDK's missing-tool message, or hidden stub tools that explain the refusal. | `NEEDS-FIX`, owner decision |
| F129 | minor | `list_available_services` takes no filter. To find Pi apps that need only an email and a password, the agent had to filter 66 entries itself. | A filter on the CashPilotClub catalog endpoint in the CashPilot repo, then an argument on the tool here. | `NEEDS-FIX` |
| F113 release | part of F113 (blocker) | The docs fix makes 0.4.1 work (including `CASHPILOT_READ_ONLY`, which 0.4.1 already reads). The newer split key names (`CASHPILOT_ADMIN_API_KEY` / `CASHPILOT_READONLY_API_KEY`) on `main` work for npm and Docker users only after a new release and a new image pin. | The owner publishes the release. | Open |

### Still open

| Problem | Severity | Status | Where the fix goes |
| --- | --- | --- | --- |
| The README says "CashPilot is now CashPilotClub", but the npm description and a tool description in 0.4.1 still say "CashPilot" and "the CashPilot dashboard" (M02). rw-mcp-a still saw it. | cosmetic | `main` already has the new name (F139, not reproduced on `main`). The next release fixes it. | Release |
| `get_earnings_summary` has no currency field. Only the tool description says USD (F67). | cosmetic | Verified | CashPilot repo (API) |
| The Honeygain compose export repeats `<Email>` and `<Password>` and fixes a device name (F130). | minor | Verified | CashPilot repo |

## Unverified areas

- No native agent client was used. The MCP Inspector command line stood in for one, so goals driven by an agent inside Claude Desktop, Claude Code or Cursor were not reached.
- mcp-a J3, the HTTP service in Docker, was not reached because of the port clash in the test setup. It was not walked again, so the F127 and F128 fixes have review evidence only.
- mcp-a J4 and mcp-b J1 to J4 were not walked again.
- The re-walks covered 4 of the 10 journeys.
- The released 0.4.1 reads `CASHPILOT_READ_ONLY` and passes it to tool registration, so read-only mode does not need a new release; however, mcp-b and rw-mcp-b used a build from source, so read-only mode through npm or Docker was not tested.
- No walker called a tool that starts, stops, restarts, deploys or removes a service. Those tools would start earning apps and share the machine's connection.
- The server had one worker and no earnings, so every amount was 0.
- Shortcuts and test setup problems in the walks:
  - In mcp-a, the npm package page showed a bot check in the test browser, so the walker read the npm data from the shell.
  - In mcp-b, the raw binary started in HTTP mode, because the npm wrapper that sets stdio was not used.
  - In rw-mcp-a, the README link to `docs/development.md` failed, because the test left that file out of its docs copy. That is not a product problem.

## What held

- mcp-b J1 to J4 got real answers through the tools. They found the machine and its status, the totals and per-app balances, the deployed and eligible apps, and the Honeygain compose file.
- Discovery listed the same 18 tools in every full-mode walk.
- In read-only mode, discovery listed exactly the five tools that the README promises.
- With the fixed docs, the README config for the released package worked on the first try.
- An old key never looked like a working key. The first data call failed with a 401, and the current key worked at once.
- No walk printed a key.

## What an agent cannot judge

- How a person feels when they set this up or read the answers.
- How a real agent client shows the server's instructions and errors to a person.
- How a long-running service behaves over days, or with real earnings and many workers.
- Numbers that need real users, such as how many users finish the setup.

## Your own walk

If you are a person reading this, please set cashpilot-mcp up with your own agent client and try one of the journeys above. Tell us where you paused, guessed, waited, or saw a result you did not trust.
