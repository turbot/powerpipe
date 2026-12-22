## [1.9.4] - 2026-12-22

- Fixed `benchmark run` and `detection run` crashing with a nil pointer when a detection's query fails; each detection now shows its own error and the command exits 2. (#1379)

## [1.9.3] - 2026-12-15

- Powerpipe's Linux binaries (amd64 and arm64) now run on systems with glibc 2.28, such as RHEL 8. (#1373)

## [1.9.2] - 2026-12-11

This release changes only internal code, with nothing a user sees.

## [1.9.0] - 2026-11-24

### Security

- Dashboard UI no longer bundles the unused elliptic cryptography library. (#1302)
- Compiled with Go 1.26.11, which fixes GO-2026-6859, an HTTP/1 server crash in net/http. (#1310)
- Move to pipe-fittings v2.10.0, with the opt-in `POWERPIPE_PERMITTED_ROOT_PATHS` setting and a safer `mod install`. (#1312)

## [1.8.1] - 2026-11-23

### Security

- Powerpipe now refuses to unpack a dashboard assets archive entry that would land outside its assets folder. (#1278)

### Bug fixes

- A dashboard link with a damaged `table` parameter now opens the dashboard with default table columns instead of an error. (#1282)

## [1.8.0] - 2026-11-22

### What's new

- When you change a mod or variable file, or run `mod install`, `update` or `uninstall`, the dashboard now shows "Reloading the workspace…" until `powerpipe server` has loaded the change, also on a page you open during the reload. (#1268)

### Bug fixes

- A dashboard link with a broken or out-of-date `grouping` parameter now opens the benchmark with its default grouping, instead of an error that hides the whole dashboard. (#1110)
- The benchmark Filter & Group editor now adds new levels above Result, says why Apply is disabled, and stops you saving empty or repeated levels. Reset always brings back the default grouping, and your edits stay while a benchmark is still running. (#1111)
- A `powerpipe server` on SQLite now keeps running benchmarks and dashboards after cancelled or timed-out benchmark runs, which used to leave it stuck after 10 such runs. (#1261)
- `powerpipe server --watch=false` and `watch = false` in a workspace now stop the server reloading when mod files or installed mods change. (#1264)
- `benchmark run --host` now makes sure your results use the values you expect: it stops with a clear error when a `PP_VAR_<name>` variable is set, as it already does for `--var`, because a run on a server always uses the server's variable values. (#1271)
- A SQLite dashboard panel that runs past the dashboard timeout now shows the timeout error, so you can tell a slow query from an empty result. It used to show as complete with no rows. (#1273)

## [1.7.0] - 2026-11-21

### Before you upgrade

- `benchmark`, `control`, `dashboard` and `detection run` no longer install or update mods, so a run never rewrites the mod lock file. Their `--mod-install` and `--pull` flags are deprecated: still accepted, but ignored, with a warning. (#1212)
  - Update needs: If you pass `--pull` to a run command to update mods, run `powerpipe mod update` before the run instead.

### What's new

- `powerpipe server` reports its workspace load state at `GET /api/v0/workspace`, and answers a benchmark run request during a reload with 503 and a Retry-After header. `benchmark run --host` waits for the reload to end, then runs. (#1251)

### Improvements

- `powerpipe server` reloads when mods are installed, updated or uninstalled in its workspace folder. (#1253)

## [1.6.1] - 2026-11-20

### Changed

- Bump `github.com/marcboeker/go-duckdb/v2` from v2.4.0 to v2.4.3, which updates the DuckDB backend from DuckDB 1.4.0 to 1.4.1. (#1198)

### Security

- Bump `go.opentelemetry.io/otel/sdk` (and `otel`, `otel/metric`, `otel/sdk/metric`, `otel/trace`) from v1.45.0 to v1.47.0 to fix GHSA-q7gw-24fr-5p69 (CVE-2026-128085). (#1218)
- Updated five dashboard UI dependencies to versions with security fixes: qs 6.16.1, ip-address 10.7.4, pbkdf2 3.1.7, serialize-javascript 7.1.3 and postcss-selector-parser 6.1.6. (#1240)

### Internal

- Bump `@tanstack/react-table` from 8.21.3 to 9.2.4 in the dashboard UI. (#1127)
- Bump `web-vitals` from 4.2.4 to 6.2.3 in the dashboard UI. (#1205)
- Bump `semver` from 7.8.5 to 7.8.6 in the dashboard UI. (#1206)
- Bump `react-day-picker` from 9.11.0 to 10.0.2 in the dashboard UI. (#1207)
- Bump `@material-symbols/svg-300` from 0.47.0 to 0.48.3 in the dashboard UI. (#1209)
- Bump `github.com/hashicorp/hcl/v2` from v2.20.1 to v2.25.0 and `github.com/zclconf/go-cty` from v1.17.0 to v1.19.0. (#1210)
- Brought the history of the v1.5.x releases from `main` into `develop`, with no change to the code. (#1237)
- Each release now gets release notes on GitHub, and the same release updates Homebrew and the powerpipe.io changelog page. (#1238)

## v1.6.0 [2026-11-13]
_What's new_
- Add a benchmark run API to `powerpipe server`: `POST /api/v0/benchmark/<benchmark>/run` starts a benchmark run, `GET` on the run returns its status, `GET .../snapshot` returns the same snapshot as `--export=<file>.pps`, and `DELETE` cancels and removes it. Many runs share the one loaded mod and the server's database connections, so a server running several benchmarks at once uses much less memory and time than a process for each run. At most 10 runs run at once; a run that no client has read for a minute is removed. **Note:** the run API has no authentication. Anyone who can reach the server can start and read benchmark runs, so use it only on a network you trust.
- Add `powerpipe benchmark run <benchmark> --host <url>` to run a benchmark on a `powerpipe server` through the run API. It writes the same snapshot and exits with the same codes as a local run. It supports `--output=snapshot|none`, `--export=<file>.pps|pps`, `--benchmark-timeout` and `--progress`, for one benchmark.

_Enhancements_
- `powerpipe benchmark run` and `powerpipe control run` now load only the resources the benchmark or control uses, which cuts load time and memory.
- `powerpipe benchmark run --export` now streams control results to the export file, and keeps them on disk when the output does not print them, so memory no longer grows with the number of result rows.

_Dependencies_
- Bump `pipe-fittings/v2` to v2.9.5, `github.com/mattn/go-sqlite3` to v1.14.52, `github.com/spf13/cobra` to v1.10.2 and `github.com/spf13/viper` to v1.21.0.
- Bump `go.opentelemetry.io/otel` to v1.45.0 and `github.com/klauspost/compress` to v1.20.3.

## v1.5.9 [2026-11-12]
_Security_
- Fix `powerpipe server` accepting dashboard WebSocket connections from any website, and requests sent through DNS rebinding, which let a web page run dashboards and read their results. The WebSocket now accepts a connection only with no `Origin`, an `Origin` on the server's own host and port, or an `Origin` host named in `--allowed-hosts`. With `--listen local` (the default), the server also accepts a request only when its `Host` is `localhost`, a loopback IP or a host named in `--allowed-hosts`. ([GHSA-6w7w-97wr-rqhf](https://github.com/turbot/powerpipe/security/advisories/GHSA-6w7w-97wr-rqhf))

_What's new_
- Add `--allowed-hosts` to `powerpipe server`, also set by `POWERPIPE_ALLOWED_HOSTS`: a comma-separated list of extra host names the server accepts, for the `Host` header and the WebSocket `Origin`. A name starting with a dot, such as `.example.com`, matches that domain and its subdomains.

_Breaking changes_
- If you reach `powerpipe server` through a reverse proxy or under any host name other than `localhost` or a loopback IP, set `--allowed-hosts` (or `POWERPIPE_ALLOWED_HOSTS`) to that host name. Without it, a `--listen local` server answers every request with 403, and a `--listen network` server behind a proxy that rewrites the `Host` header refuses the dashboard WebSocket.
- If you develop the dashboard UI on its dev server (port 3000), set `POWERPIPE_ALLOWED_HOSTS=localhost`.
- `--listen network` gets the `Origin` check only, not the `Host` check: any client that can reach the server can still use it, including a web page that reaches it through DNS rebinding from a browser on that network. Use `--listen network` only on a network you trust.

_Bug Fixes_
- Fix results being exported while controls are still writing them when `--benchmark-timeout` ends a run. ([#1180](https://github.com/turbot/powerpipe/issues/1180))
- Fix a crash when a cancelled query used its database connection after the connection was closed. ([#1181](https://github.com/turbot/powerpipe/issues/1181))

## v1.5.8 [2026-11-10]
_Bug Fixes_
- Fix chart dashboards crashing with "Cannot read properties of undefined (reading 'get')". ([#1144](https://github.com/turbot/powerpipe/issues/1144))
- Fix text output hanging on multi-line dimension values. ([#1146](https://github.com/turbot/powerpipe/issues/1146))

_Dependencies_
- Bump dashboard UI dependencies `brace-expansion` to v1.1.21, `follow-redirects` to v1.16.2, `launch-editor` to v2.14.2, `compression` to v1.8.2 and `source-map-js` to v1.2.2 to remediate security findings.

## v1.5.7 [2026-10-29]
_Dependencies_
- Bump `github.com/klauspost/compress` from v1.18.5 to v1.18.7 to remediate CVE-2026-63209.
- Bump `github.com/go-jose/go-jose/v4` from v4.1.4 to v4.1.6 to remediate CVE-2026-116587.

## v1.5.6 [2026-10-22]
_Dependencies_
- Compiled with Go 1.26.10, which rejects certificate chains through the compromised eMudhra intermediate CAs ([golang/go#82345](https://github.com/golang/go/issues/82345)).

## v1.5.5 [2026-09-16]
_Dependencies_
- Bump `golang.org/x/crypto` from v0.52.0 to v0.55.0 to remediate CVE-2026-56854.
- Bump `google.golang.org/grpc` from v1.82.1 to v1.83.2 to remediate CVE-2026-84445.
- Bump `github.com/containerd/containerd` from v1.7.33 to v1.7.35 to remediate CVE-2026-53495.
- Bump `github.com/go-git/go-git/v5` from v5.19.1 to v5.19.2 to remediate CVE-2026-71556 and CVE-2026-71557.
- Bump `github.com/gorilla/websocket` from v1.5.1 to v1.5.3 to remediate GHSA-w67g-5rqw-f597.
- Bump `golang.org/x/net` from v0.55.0 to v0.58.0.

## v1.5.4 [2026-09-09]
_Dependencies_
- Compiled with Go 1.26.7 to remediate CVE-2026-39821.

## v1.5.3 [2026-08-10]
_Dependencies_
- Compiled with Go 1.26.5 to remediate CVE-2026-27143 and other Go standard-library CVEs.
- Bump `golang.org/x/crypto` from v0.46.0 to v0.52.0 to remediate CVE-2026-39830 through CVE-2026-39834, CVE-2026-42508 and CVE-2026-46595.
- Bump `github.com/go-git/go-git/v5` from v5.16.5 to v5.19.1 to remediate CVE-2026-45022, CVE-2026-34165 and CVE-2026-41506.
- Bump `github.com/containerd/containerd` from v1.7.29 to v1.7.33 to remediate CVE-2026-46680 and CVE-2026-53488.
- Bump `github.com/go-git/go-billy/v5` from v5.8.0 to v5.9.0 to remediate CVE-2026-44973.
- Bump `oras.land/oras-go/v2` from v2.5.0 to v2.6.2 to remediate CVE-2026-50151.
- Bump `github.com/hashicorp/go-getter` from v1.7.9 to v1.8.6 to remediate CVE-2026-4660.
- Bump `pipe-fittings/v2` from v2.9.1 to v2.9.2.
- Refresh dashboard UI dependency pins to remediate published npm CVEs (lodash, uuid, echarts, ws, webpack-dev-server, js-yaml, qs, tar, react-router, postcss, brace-expansion, fast-uri, form-data, and others).

## v1.5.2 [2026-05-19]
_What's new_
- Compiled with Go 1.26.1.

_Dependencies_
- Bump `github.com/jackc/pgx/v5` to v5.9.2 to remediate CVE-2026-41889 (GHSA-j88v-2chj-qfwx).
- Bump `github.com/go-jose/go-jose/v4` to v4.1.4 to remediate security vulnerabilities.
- Bump `go.opentelemetry.io/otel/sdk` to v1.43.0 to remediate security vulnerabilities.

## v1.5.0 [2026-02-27]
_What's new_
- Compiled with Go 1.26.

_Dependencies_
- Upgrade go and npm dependencies to remediate security vulnerabilities.

## v1.4.4 [2026-02-20]
_Dependencies_
- Upgrade go and npm dependencies to remediate security vulnerabilities.

## v1.4.3 [2026-02-12]
_Dependencies_
- Upgrade go and npm dependencies to remediate vulnerabilities.

## v1.4.2 [2025-11-21]
_Bug Fixes_
- Fix issue where cell controls were not appearing after scrolling. ([#956](https://github.com/turbot/powerpipe/issues/956))
- Align dashboard UI tag filters behaviour with CLI. ([#969](https://github.com/turbot/powerpipe/issues/969))

_Dependencies_
- Upgrade `containerd`, `webpack-dev-server`, `js-yaml`, `glob` packages to remediate vulnerabilities.

## v1.4.1 [2025-10-07]
_Bug Fixes_
- Build: Restored CentOS/RHEL 9 compatibility by pinning the build image to an older libstdc++/GCC baseline. Previous build linked against newer GLIBCXX symbols, causing Powerpipe to fail on CentOS/RHEL 9.
- Improve benchmark/detection summary chart width calculations. ([#945](https://github.com/turbot/powerpipe/issues/945))
- Fix filtering by false boolean values in tables. ([#946](https://github.com/turbot/powerpipe/issues/946))

## v1.4.0 [2025-09-22]
_What's new_
- Updated the `tailpipe` connection to support the new Tailpipe v0.7.0 DuckLake backend. ([#889](https://github.com/turbot/powerpipe/issues/889))  
  **Note:** When using Powerpipe with Tailpipe v0.7.0, existing Tailpipe data must be migrated to DuckLake **before** running a dashboard that uses a Tailpipe backend. Data can be migrated by running `tailpipe query`.
- Updated pipe-fittings to v2.7.0. ([#760](https://github.com/turbot/pipe-fittings/issues/760))
  **Note:** For CentOS/RHEL users, the minimum supported version is now **CentOS Stream 10 / RHEL 10** due to `libstdc++` library compatibility.

## v1.3.1 [2025-08-25]
_Bug Fixes_
- Fix issue where the `database` argument from a query resource was not respected. ([#829](https://github.com/turbot/powerpipe/issues/829))
- Fix issue where the default config path was not resolved correctly. The default is the `mod-location`, followed by the `$POWERPIPE_INSTALL_DIR/config`. Also the `POWERPIPE_CONFIG_PATH` environment variable was not respected. ([#898](https://github.com/turbot/powerpipe/issues/898))
- Fix issue where `pie/donut` charts were not rendering correctly on boolean values. ([#433](https://github.com/turbot/powerpipe/issues/433))

_Dependencies_
- Upgrade `hashicorp/go-getter`, `sha.js` and `cipher-base` to remediate critical and high vulnerabilities.

## v1.3.0 [2025-08-05]
_Whats new_
- Compiled with Go 1.24.

_Bug Fixes_
- Fix issue where the `--where` arg was not correctly filtering the benchmarks/controls when JSON path expressions were passed. ([#740](https://github.com/turbot/powerpipe/issues/740))
- Fix error handling for JSON output/export incase of database failures. ([#665](https://github.com/turbot/powerpipe/issues/665))

_Dependencies_
- Upgrade `form-data` and `go-viper/mapstructure/v2` packages to remediate critical and high vulnerabilities.

## v1.2.8 [2025-07-10]
_Bug Fixes_
- Fix regression where powerpipe was failing to run detections from dependant mods if steampipe service was not running. ([#824](https://github.com/turbot/powerpipe/issues/824))
- Fix issue where powerpipe server was failing to resolve the default pipes token. ([#818](https://github.com/turbot/powerpipe/issues/818))
- Fix issue where query run snapshot output was returning a 0 exit code even incase of query failures. ([#816](https://github.com/turbot/powerpipe/issues/816))

_Dependencies_
- Upgrade `pbkdf2` package to remediate critical vulnerabilities.

## v1.2.7 [2025-05-21]
_Bug Fixes_
* Fix issue where powerpipe was exposing the server port to the internet even when listen was local. ([#761](https://github.com/turbot/powerpipe/issues/761))
* Fix issue where benchmark/control json output was not printing the complete JSON to stdout. ([#791](https://github.com/turbot/powerpipe/issues/791))
* Fix issue where the `from` property in Tailpipe connections was getting parsed incorrectly. ([#790](https://github.com/turbot/powerpipe/issues/790))

## v1.2.6 [2025-05-08]
_Bug Fixes_
* Fix issue where powerpipe was failing to run detections from dependant mods if steampipe service was not running. ([#788](https://github.com/turbot/powerpipe/issues/788))
* Fix issue where detection benchmarks were not showing date range selector in powerpipe server. ([#789](https://github.com/turbot/powerpipe/issues/789))
* Fix issue where powerpipe was failing to export detection benchmarks. ([#796](https://github.com/turbot/powerpipe/issues/796))

## v1.2.5 [2025-04-14]
_Bug Fixes_
* Fix the table data cells displaying a vertical scroll in some browsers. ([#765](https://github.com/turbot/powerpipe/issues/765))
* Fix issue where setting custom relative duration not shown in presets does not update the relative timestamp. ([#769](https://github.com/turbot/powerpipe/issues/769))

## v1.2.4 [2025-04-04]
_Bug Fixes_
* Table headers for numeric columns are now right-aligned like the row-level cell content. ([#755](https://github.com/turbot/powerpipe/issues/755)) 

## v1.2.3 [2025-04-02]
_Bug Fixes_
- Fix the supported export formats in `powerpipe query run` command. ([#539](https://github.com/turbot/powerpipe/issues/539))
- Ensure dashboard UI Table component fetches external link from registry when used rather than during module import. ([#720](https://github.com/turbot/powerpipe/issues/720))

_Dependencies_
- Upgrade `containerd` and `golang.org/x/net` packages to remediate moderate vulnerabilities.

## v1.2.2 [2025-02-05]
_Bug Fixes_
- When DashboardServer executes a dashboard, ensure search path prefix is respected. ([#717](https://github.com/turbot/powerpipe/issues/717))

## v1.2.1 [2025-02-04]
_Bug Fixes_
- Fix backend support if the database is specified by a connection string. ([#713](https://github.com/turbot/powerpipe/issues/713))
- Improve search path button config popover to handle narrower screens. ([#711](https://github.com/turbot/powerpipe/issues/711))
- Dashboard UI sending `changed_input` field at wrong level in `input_changed` event. ([#708](https://github.com/turbot/powerpipe/issues/708))

## v1.2.0 [2025-01-30]
_Whats new_
- Add support for `tailpipe` detections and detection benchmarks.
- Add `tailpipe` connection type.
- Add `detection` command. 
- Add default column support for tables. ([#567](https://github.com/turbot/powerpipe/issues/567))
- Allow multiple benchmarks/controls to be filtered/grouped on a single dashboard. ([#588](https://github.com/turbot/powerpipe/issues/588))
- Add support for equal / not_equal / in / not_in filters. ([#594](https://github.com/turbot/powerpipe/issues/594))
- Show documentation in Benchmark UI. ([#591](https://github.com/turbot/powerpipe/issues/591))
- Combine snap / open button into single split button. ([#606](https://github.com/turbot/powerpipe/issues/606))
- Add table column selection to table panel controls. ([#631](https://github.com/turbot/powerpipe/issues/631))
- Add table row view. ([#636](https://github.com/turbot/powerpipe/issues/636))
- Add support for draggable split pane for dashboard UI right content section. ([#648](https://github.com/turbot/powerpipe/issues/648))
- Update default date_range input to be 7 days. ([#641](https://github.com/turbot/powerpipe/issues/641))
- Add cell filtering to tables. ([#662](https://github.com/turbot/powerpipe/issues/662))
- Add href support to detection column data. ([#642](https://github.com/turbot/powerpipe/issues/642))
- Add table filter side panel for regular tables. ([#670](https://github.com/turbot/powerpipe/issues/670))
- Add 500 MB limit for opening snapshots. ([#671](https://github.com/turbot/powerpipe/issues/671))
- Add control row detail side panel view. ([#672](https://github.com/turbot/powerpipe/issues/672))
- Add heatmap chart. ([#673](https://github.com/turbot/powerpipe/issues/673))

## v1.1.0 [2025-01-20]
_Whats new_
- Add support for installing mods from GitLab repositories. ([#656](https://github.com/turbot/powerpipe/issues/656))

_Dependencies_
- Upgrade `crypto`, `net` and `go-git` packages to remediate critical and high vulnerabilities.

## v1.0.1 [2024-11-21]
_Bug fixes_
- Fix minor spelling issue in query help output. ([#542](https://github.com/turbot/powerpipe/issues/542))
- Update error message to inform users to run `make dashboard_assets` when dashboard assets are not present. ([#524](https://github.com/turbot/powerpipe/issues/524))

## v1.0.0 [2024-10-22]
_Whats new_
- `connection` resource to manage credentials. [Documentation](https://powerpipe.io/docs/reference/config-files/connection).
- `database` property has been added to [mod](https://powerpipe.io/docs/powerpipe-hcl/mod). A database can be a connection reference, connection string, or Pipes workspace to query.

_Deprecations_
- Deprecated `database` CLI arg. See [Setting the Database](https://powerpipe.io/docs/run#selecting-a-database) for the new syntax to set the database.
- Deprecated `POWERPIPE_DATABASE` env var. See [Setting the Database](https://powerpipe.io/docs/run#selecting-a-database) for the new syntax to set the database.
- Deprecated `database` workspace profile arg. See [Setting the Database](https://powerpipe.io/docs/run#selecting-a-database) for the new syntax to set the database.

## v0.4.4 [2024-10-01]
_Bug fixes_
- Fixed the issue where the search path setting was not being retained while navigating to a different dashboard. ([#325](https://github.com/turbot/powerpipe/issues/325))

## v0.4.3 [2024-08-22]
_Whats new_
- Add `json` extension support for duckdb backends. ([#467](https://github.com/turbot/powerpipe/issues/467))

_Bug fixes_
- Fix incorrect mod name in powerpipe help command output. ([#471](https://github.com/turbot/powerpipe/issues/471))

## v0.4.2 [2024-08-14]
_Whats new_
- Compiled with Go 1.22. ([#448](https://github.com/turbot/powerpipe/issues/448))

_Bug fixes_
- Fix issue where CLI notifications were interfering with the Powerpipe JSON outputs resulting in invalid JSON outputs. ([#452](https://github.com/turbot/powerpipe/issues/452))
- Fix issue where powerpipe crashed when running a benchmark with `--dry-run` flag set. ([#455](https://github.com/turbot/powerpipe/issues/455))

## v0.4.1 [2024-07-26]
_Bug fixes_
- Fix issue where the `--arg` flag was not working for control and query runs. ([#439](https://github.com/turbot/powerpipe/issues/439))
- Fix data inconsistency issue in snapshot output when the same control was included in multiple benchmarks. ([#436](https://github.com/turbot/powerpipe/issues/436))

## v0.4.0 [2024-06-10]
_Whats new_
- Update JSON output to handle duplicate column names - append a unique suffix to duplicate column names. ([#375](https://github.com/turbot/powerpipe/issues/375))
- Update snapshot schema and dashboard event schema versions to `20240607`.  ([#406](https://github.com/turbot/powerpipe/issues/406))

_Bug fixes_
- When generating a snapshot  from a benchmark run, the row data is empty any of the rows are in error. ([#366](https://github.com/turbot/powerpipe/issues/366))
- Update mod install to only install or update mods which are command targets (and their dependencies). Set default pull mode for install is latest if there is a target, and minimal if no target is given. ([#381](https://github.com/turbot/powerpipe/issues/381))
- Fix incorrect help message for output in powerpipe benchmark/control run. ([#367](https://github.com/turbot/powerpipe/issues/367))
- Fix issue where `POWERPIPE_PORT` env var was not being honoured. ([#362](https://github.com/turbot/powerpipe/issues/362))
- Update timing metadata output to rename `duration` field to `duration_ms` for consistency with steampipe. ([#368](https://github.com/turbot/powerpipe/issues/368))
- Dashboard graph should not crash if an invalid edge category color is provided. ([#364](https://github.com/turbot/powerpipe/issues/364))
- Dashboard flow/hierarchy components should show panel controls. ([#363](https://github.com/turbot/powerpipe/issues/363))

## v0.3.1 [2024-05-23]
_Bug fixes_
- Respect the app version defined `powerpipe` block of the mod `require` block. ([#405](https://github.com/turbot/pipe-fittings/issues/405))
- Dashboard UI should handle graph categories containing `resource_name` rather than `name`. ([#360](https://github.com/turbot/powerpipe/issues/360))

## v0.3.0 [2024-05-14]
_Whats new_
- Add support for installing mods from a branch or from the local file system. ([#285](https://github.com/turbot/powerpipe/issues/285))

To install from a branch:
```
powerpipe mod install github.com/turbot/steampipe-mod-aws-well-architected#main
```
To reference a mod in the local file system:
```
powerpipe mod install ../mods/local_mod_folder
```

- Add `--pull` flag to `mod`, `dashboard` and `benchmark` commands to control the mod update strategy. ([#352](https://github.com/turbot/powerpipe/issues/352)). Possible update strategies are:

  - `full` - check branch and tags for both latest and accuracy
  - `latest` - update everything to latest, but only branches - not tags - are commit checked (which is the same as latest)
  - `development` - update branches and broken constraints to latest, leave satisfied constraints unchanged
  - `minimal` - only update broken constraints, do not check branches for new commits

## v0.2.0 [2024-04-26]
_Whats new_
- It is now possible to set a timeout for benchmark and dashboard execution. These can be set:
    - in the workspace using config `dashboard_timeout` and `benchmark_timeout`
    - using the `--dashboard-timeout` flag for the the `dashboard run` and `server` commands 
    - using the `--benchmark-timeout` flag for the `benchmark run` commands. 
    - using the environment variables `POWERPIPE_DASHBOARD_TIMEOUT` and `POWERPIPE_BENCHMARK_TIMEOUT` respectively.
  ([#336](https://github.com/turbot/powerpipe/issues/336))
- Support installing private mods using a github app token. ([#381](https://github.com/turbot/pipe-fittings/issues/381)).
- Improve layout of filter and grouping components for control tags and dimensions. ([#263](https://github.com/turbot/powerpipe/issues/263))
- Remove `dashboard input list` and `dashboard input show` commands.
- Add thousands separator to numeric values in dashboard tables. ([#315](https://github.com/turbot/powerpipe/issues/315))
- Only show benchmark cards for statuses that are contained in the current filter and add status to filter on card click. ([#322](https://github.com/turbot/powerpipe/issues/322))

_Bug fixes_
- When calling mod update, respect the argument (if any) and only update specified mods. ([#331](https://github.com/turbot/powerpipe/issues/331))
- Fix `mod update` display of updates to transitive dependencies. ([#288](https://github.com/turbot/powerpipe/issues/288))

## v0.1.3 [2024-03-18]
_Bug fixes_
- When exporting or displaying a check run as a snapshot, ensure the top level panel has a valid summary. ([#274](https://github.com/turbot/powerpipe/issues/274))
- Update `mod list` output to include `resource_name` and `mod` fields. 

## v0.1.2 [2024-03-15]
_Whats new_
- Optimize workspace load time for large workspaces with multiple dependent mods. ([#365](https://github.com/turbot/pipe-fittings/issues/365))

## v0.1.1 [2024-03-07]
_Bug fixes_
* Fix CLI available version check. ([#250](https://github.com/turbot/powerpipe/issues/250))
* Notify when `mod install` creates a default mod. ([#246](https://github.com/turbot/powerpipe/issues/246))
* Remove newline from end of `mod install` output.  ([#247](https://github.com/turbot/powerpipe/issues/247))
* Fix issue where `asff` output was always missing the first row.


## v0.1.0 [2024-03-06]
Introducing Powerpipe - Dashboards for DevOps.

*Benchmarks* - 5,000+ open-source controls from CIS, NIST, PCI, HIPAA, FedRamp and more. Run instantly on your machine or as part of your deployment pipeline.

*Relationship Diagrams* - The only dashboarding tool designed from the ground up to visualize DevOps data. Explore your cloud,understand relationships and drill down to the details.

*Dashboards & Reports* - High level dashboards provide a quick management view. Reports highlight misconfigurations and attention areas. Filter, pivot and snapshot results.

*Code, not clicks* - Our dashboards are code. Version controlled, composable, shareable, easy to edit - designed for the way you work. Join our open-source community!

Learn more at:
- Website - https://powerpipe.io
- Docs - https://powerpipe.io/docs
- Hub - https://hub.powerpipe.io
- Introduction - https://powerpipe.io/blog/introducing-powerpipe