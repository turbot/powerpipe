# Powerpipe threat model

This file says what Powerpipe protects, where an attacker can reach it, and which control stands at each boundary. A change that adds an entry point, or weakens or removes a control named here, is reviewed against this file and updates it in the same PR. `internal/service/api/threat_model_test.go` fails when a control named here no longer exists where this file says it is.

## What this covers

The server (`powerpipe server`) serves dashboards, queries and benchmark runs over HTTP and a WebSocket. The command-line commands run on the user's own machine under the user's own account, so the CLI is not a trust boundary. The threats below are those of a remote party reaching the server, and of content the user installs or downloads.

## Assets

- **Database credentials and connection strings.** They come from `--database`, `POWERPIPE_DATABASE`, a mod's `database` setting and the connection config files. The server holds open connections made with them, so anyone who can make the server run a query can use them.
- **The Pipes token.** `--pipes-token`, `PIPES_TOKEN`, or the token file that `powerpipe login` writes in the user's home folder. It opens the user's Turbot Pipes workspaces.
- **Query results.** Dashboards, controls and benchmarks return the user's cloud configuration and findings, which are often sensitive.
- **The user's machine.** A mod is code that the server runs: its queries run against the database, and a mod's files are read from the local disk.

## Entry points

| Entry point | Who can reach it | Control | Where |
|---|---|---|---|
| `powerpipe server` HTTP, `--listen local` (the default) | Processes on this machine, and web pages in the user's browser | Host allow-list | `allowedHostMiddleware` in `internal/service/api/host.go`, installed by `newRouter` in `internal/service/api/api.go` |
| `powerpipe server` WebSocket (`/ws`), either listen mode | Any page the user's browser opens, and clients that are not browsers | Origin check | `webSocketOriginCheck` in `internal/service/api/origin.go` |
| Benchmark run API (`POST /api/v0/benchmark/:benchmark_name/run` and the run URLs), either listen mode | The same as the HTTP server | JSON-only POST, 64 KiB body limit | `registerBenchmarkRun` in `internal/service/api/benchmark_run.go`, `maxRequestBodySize` in `internal/service/api/api.go` |
| `powerpipe server --listen network` | Every host that can reach the port | None, and none against DNS rebinding either: see below | `internal/service/api/api.go` |
| `powerpipe benchmark run --host` | The user runs it, and it calls the server at the URL given | The user chooses the URL: it sends no credentials | `internal/benchmarkrun/client.go` |
| `powerpipe mod install` from git | The mod's author, and whoever controls the git host | None beyond the user naming the mod | `internal/cmd/mod.go`, and the mod installer in pipe-fittings |
| Dashboard assets | The build that made the binary | Embedded in the binary: no network download at run time | `Ensure` in `internal/dashboardassets/ensure.go` |
| The `cloud-tests` CI secret (`SPIPETOOLS_TOKEN`) | A workflow that runs on `develop` or `main` | A GitHub environment that only `develop` and `main` can use; a pull request's jobs get no secret | `.github/workflows/11-test-acceptance.yaml` |

## The boundaries and their controls

### A web page against a server that listens on localhost (DNS rebinding)

A page can point its own domain at `127.0.0.1` and then call the local server as a page of the same origin, which the browser allows. Its requests still carry its own domain in the `Host` header. With `--listen local`, `allowedHostMiddleware` rejects any request whose `Host` is not `localhost`, a loopback IP, or a name in `--allowed-hosts` (a name that starts with a dot also matches its subdomains). It is installed on the router before any route group, so it covers the API, the assets and `/ws`. A request with no `Host` is not from a browser and passes. With `--listen network` it is not installed, because the server is meant to answer for other host names, so DNS rebinding is not blocked in that mode.

Where: `internal/service/api/host.go` (`allowedHostMiddleware`, `ParseAllowedHosts`), `internal/service/api/api.go` (`newRouter`).

### A web page against the WebSocket (cross-site WebSocket hijacking)

Browsers let any page open a WebSocket to any server, with no preflight. Through `/ws` a page could request dashboards and read their results. `webSocketOriginCheck` accepts a connection with no `Origin` header (not a browser), an `Origin` with the same host and port as the request, or an `Origin` on an allowed host. It applies in both listen modes. The scheme is not compared, so a proxy that ends TLS works.

Where: `internal/service/api/origin.go` (`webSocketOriginCheck`), set on the WebSocket upgrader in `newRouter` in `internal/service/api/api.go`.

### A web page against the benchmark run API (cross-site request)

A page can send a cross-site `POST` without a preflight when its content type is a form type or `text/plain`. The start-run handler accepts only `application/json`, which makes the browser preflight the request. The server sets no CORS headers, so the preflight fails and another site's page cannot read a response. The request body is read through a 64 KiB limit (`maxRequestBodySize`), with unknown fields refused.

Where: `internal/service/api/benchmark_run.go` (`registerBenchmarkRun`), `internal/service/api/api.go` (`maxRequestBodySize`, applied in `newRouter`).

### A host on the network against `--listen network`

`powerpipe server --listen network` listens on all interfaces and has **no authentication, by design**. Anyone who can reach the port can open dashboards, read their results, start benchmark runs and read their snapshots, with the server's database credentials and Pipes token. The Host allow-list is off in this mode, and the Origin check and the JSON-only POST do not stand in for it. They stop a page on another site from using the server, but a page whose domain is rebound to the server's address is a page of the same origin: its `Host` and `Origin` match, its JSON POST needs no preflight, and it can read the responses. So in this mode a browser on a network that can reach the server is no safer than a client that calls the server directly. The user who chooses `--listen network` is responsible for the network around it: a firewall or a private network is not enough against a rebinding page in a browser inside it, so use a reverse proxy that authenticates callers and checks the `Host` header (name its domain with `--allowed-hosts`, which the Origin check reads), or use `--listen local`.

Where: `internal/service/api/api.go` (`Start` chooses the listen address), `internal/cmd/server.go` (the `--listen` flag).

### A mod

A mod is trusted code. Installing one from git (`powerpipe mod install`) lets its author decide which queries run against the user's database, with the user's credentials. The server does not sandbox a mod. The only defence is that the user chooses what to install.

Where: `internal/cmd/mod.go`, and the mod installer in pipe-fittings.

## What is out of scope

- A local user or process that can already run commands as the user, read `~/.powerpipe` or attach to the server's port: it has the user's access already.
- The security of the databases and plugins that Powerpipe connects to, and of Turbot Pipes itself.
- Denial of service against a server that is open to the network.

## Changing a control

A change that touches a control above says so in its PR, and updates this file with it. It does three things:

- It adds a test for the boundary it changes: the tests for these controls are in `internal/service/api` (`host_test.go`, `origin_test.go`, `router_test.go`, `benchmark_run_test.go`).
- It keeps every route registered under `newRouter` behind the controls that cover it. A new route group is created after the middleware above, so that it inherits them.
- It does not add an unauthenticated way for a page in a browser to start a run or read a result.
