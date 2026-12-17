
# Release Notes - Flow Pipeline & ETL Engine (v1.6.1)

## Flow Pipeline & ETL Engine (v1.6.1) Fixing etl-madness/flow/main/xsd References to etl-madness/flowcore/main/xsd

- Updated all references to the XSD schema location from `https://raw.githubusercontent.com/etl-madness/flow/main/xsd/pipeline.xsd` to `https://raw.githubusercontent.com/etl-madness/flowcore/main/xsd/pipeline.xsd` in documentation and code examples.
  
  
## Highlights Rebranding - Flow Pipeline & ETL Engine (v1.6.0)

- Updated branding and documentation to reflect the new Flow Pipeline & ETL Engine identity.
- Repository URLs and references have been updated to reflect the new branding. 
- Renaming flow go package to [FlowCore](https://github.com/etl-madness/flowcore.git)
  

|Product|Branding|Repository|
|---|---|---|
|Core library|FlowCore|flowcore|
|Main application|Flow|flow|
|Command-line runtime|FlowCLI|flow-cli|
|REST service|FlowAPI|flow-api|
|Web interface|FlowUI|flow-ui|

## FreeBSD / BSD C# (`csx`) `execution-cache` Fix & Isolated `dotnet-script` Temp/Cache Subdirectories

- **FreeBSD / BSD `dotnet-script` `execution-cache` Workaround (`dotnet_env.go`, `executor.go`)**:
  - Upstream `dotnet-script` (`ScriptEnvironment.GetPlatformIdentifier()`) only checks `osx` and `linux`, misidentifying FreeBSD/OpenBSD/other Unix platforms as `"win"` (`IsWindows == true`) and causing `FileUtils.GetPathToScriptTempFolder` to return the `.csx` file path itself (`DirectoryNotFoundException` on `.../flow_script_*.csx/execution-cache`).
  - On non-Linux/non-macOS Unix platforms (including FreeBSD and OpenBSD), `flow` now invokes `dotnet-script --no-cache eval '#load "<tempPath>"'`, routing through `ExecuteCodeCommand` while preserving full `#r "nuget: ..."`, `#load`, `async`/`await`, and file/line stack traces.
- **Disjoint Temp/Cache Subdirectories & Clean MSBuild Teardown (`dotnet_env.go`, `executor.go`, `dotnet_env_test.go`)**:
  - Isolates `TMPDIR`/`TEMP`/`TMP` (`<cliHome>/tmp`), `DOTNET_SCRIPT_CACHE_LOCATION` (`<cliHome>/script-cache`), and `XDG_CACHE_HOME` (`<cliHome>/cache`) into dedicated subdirectories disjoint from `flow_script_*.csx`, materializes standalone (`workDir == ""`) `.csx` scripts inside a dedicated `flow_csx_*` subdirectory, passes `--no-cache` across all platforms, and sets `MSBUILDDISABLENODEREUSE=1` and `DOTNET_CLI_DO_NOT_USE_MSBUILD_SERVER=1` so background MSBuild workers never hold open handles during workspace cleanup.

---

# Release Notes - Flow Pipeline & ETL Engine (v1.5.4)

## C# (`csx`) Per-Job `.NET` Home Isolation & XSD `XMLSchema-instance` Compatibility

- **C# (`csx` / `dotnet-script`) Per-Job `.NET` Home Isolation & Unwritable `HOME` Fallback (`dotnet_env.go`, `executor.go`)**:
  - When `workDir` is set (such as `go-flowAPI` per-job workspaces), `DOTNET_CLI_HOME`, `HOME`/`USERPROFILE`, and `NUGET_PACKAGES` automatically default to `<workDir>/.dotnet_home` (preserving explicit writable `DOTNET_CLI_HOME` or `NUGET_PACKAGES` overrides) so all `.NET` CLI sentinel files, Roslyn caches, and NuGet packages are isolated per run and cleaned up automatically when the job workspace is removed.
  - When `workDir` is empty and `HOME`/`USERPROFILE` is unset, `/`, or unwritable (e.g., `systemd` `ProtectHome=true` or non-root containers), `flow` falls back to a writable directory under `os.TempDir()` instead of failing with `UnauthorizedAccessException` on `/.dotnet`.
  - Sets `DOTNET_SKIP_FIRST_TIME_EXPERIENCE=1`, `DOTNET_NOLOGO=1`, and `DOTNET_CLI_TELEMETRY_OPTOUT=1` by default (preventing first-run CLI banners from polluting `output_variable`) and checks `/opt/dotnet-tools`, `/usr/local/bin`, and `.dotnet/tools` when resolving `dotnet-script`.
- **XSD `http://` & `https://` `XMLSchema-instance` Validation (`xsd/pipeline.xsd`, `schema_test.go`)**:
  - Added `<xs:anyAttribute namespace="https://www.w3.org/2001/XMLSchema-instance" processContents="skip" />` to `<pipeline>` in `xsd/pipeline.xsd` so pipelines validate cleanly with either `http://` or `https://` for both `xmlns:xsi` and `xsi:noNamespaceSchemaLocation` while continuing to reject unknown attributes.
- **Tests & Documentation**: Added `dotnet_env_test.go` and `schema_test.go` coverage and updated [docs/package_guide.md](docs/package_guide.md).

---

# Release Notes - Flow Pipeline & ETL Engine (v1.5.3)

## `<kafka>` Read-Without-Commit & Idle Timeout Options

- **Non-Committing Reads (`commit_offsets="false"`)**: Added the optional boolean
  `commit_offsets` attribute on `<kafka operation="read">` (default `true`) in
  `KafkaElement`, AST validation, and `xsd/pipeline.xsd`:
  - **Consumer-Group Peek (`group` set)**: Joins the consumer group to read from
    its committed offsets (or `start_offset` when none exist), stores output in
    `output_variable` or `db`/`target_table`, and closes cleanly without
    advancing committed offsets.
  - **Direct / Groupless Read (`group` omitted)**: Makes `group` optional when
    `commit_offsets="false"`, consuming all partitions of `topic` directly from
    `start_offset` (`earliest` default, or `latest`) without consumer-group
    coordination or offset commits.
  - **Immediate Close in SQL Transactions**: Inside `<group transaction="true">`,
    non-committing database reads insert rows into the active SQL transaction
    and close the Kafka consumer immediately rather than holding partition
    assignments open until SQL commit.
- **Clean Empty-Poll Timeout (`idle_timeout`)**: Added the optional
  `idle_timeout` duration attribute (`0 < idle_timeout <= timeout`) on
  `<kafka operation="read">`:
  - Verifies broker reachability, topic metadata, and (when `group` is set)
    consumer-group partition assignment within the outer `timeout` before
    starting the `idle_timeout` poll timer.
  - Unreachable brokers, TLS/SASL errors, missing or unauthorized topics, fatal
    group errors, and outer `timeout` expirations continue to fail the node,
    while an empty/caught-up poll cleanly returns `0` messages (`[]` in
    `output_variable` or `"0"` in `LAST_OUTPUT`).
- **Tests & Documentation**: Added unit, XSD schema (`xmllint`), and opt-in
  live-broker integration tests covering non-committing group/direct reads and
  `idle_timeout` behavior, and updated [docs/kafka.md](docs/kafka.md) and
  [docs/timeouts.md](docs/timeouts.md). All changes are backwards-compatible
  with existing XML pipelines and Go callers.

---

# Release Notes - Flow Pipeline & ETL Engine (v1.5.2)

## Apache Kafka Support

- Added the `<kafka>` node and XML schema validation for bounded reads from a
  topic into a variable or an existing database table, and writes from a
  variable or database SELECT to a topic.
- Variable messages use JSON arrays with base64-encoded key, value, and header
  bytes; explicit `null` values support Kafka tombstones. Database reads retain
  message metadata and headers, and database writes use the query's `key`,
  `value`, `headers`, and `timestamp` columns.
- Configure broker addresses, topics, consumer groups, starting offsets,
  operation timeouts, and message and batch limits through node attributes.
  TLS supports CA and client certificates; SASL supports PLAIN, SCRAM-SHA-256,
  and SCRAM-SHA-512 over TLS. Connection attributes support variable
  interpolation.
- Variable reads commit consumer-group offsets after storing output. Database
  reads commit offsets after the SQL transaction commits, including after the
  outermost matching transaction group; rollback does not commit offsets.
  Kafka and SQL commits are not atomic, so database consumers should handle
  possible redelivery. A later pipeline failure can occur after variable
  offsets have already been committed.
- Writes use an idempotent producer and wait for acknowledgments from all
  in-sync replicas. Application-level retries after failed or ambiguous
  acknowledgments can still produce duplicates; Kafka writes are not rolled
  back with a database transaction.
- Clients connect to Kafka brokers directly; no ZooKeeper connection is
  required, whether the cluster uses ZooKeeper or KRaft.
- Added unit and opt-in broker integration tests, plus runnable
  [variable round-trip](docs/examples/kafka/variable-roundtrip.xml),
  [Kafka-to-SQLite](docs/examples/kafka/kafka-to-sqlite.xml), and
  [SQLite-to-Kafka](docs/examples/kafka/sqlite-to-kafka.xml) examples.
  See the [Kafka guide](docs/kafka.md) for configuration, delivery semantics,
  setup, and test instructions.

---

# Release Notes - Flow Pipeline & ETL Engine (v1.5.0)

## Overview

Version **v1.5.0** standardizes pipeline variable attributes around explicit data direction.
This is a **breaking XML schema change**: legacy general-purpose variable aliases are no
longer accepted by `xsd/pipeline.xsd`.

### Breaking XML Changes

| Previous attribute | v1.5.0 attribute | Applies to |
| --- | --- | --- |
| `var`, `variable`, `if_var` | `input_variable` | Input values, query/script sources, and control conditions |
| `output_var`, `out_var` | `output_variable` | Node output values |
| `fail_var` | `output_variable` | `<assert>` failure flag |
| `var` on output-only nodes | `output_variable` | `<template>`, `<html_template>`, `<file_read>`, `<excel_read>`, `<http_client>` |

The old aliases are not accepted by the v1.5.0 schema and are not parsed by the v1.5.0 package
runtime. Update existing pipeline XML before upgrading.

Specialized HTTP and Hadoop attributes are unchanged:

- `status_code_var`, `status_code_variable`, `status_var`, `status_variable`
- `job_id_var`, `app_id_var`

### Runtime and Schema Updates

- Refactored XML model fields and parser switches to use `input_variable` and
  `output_variable`.
- Updated condition parsing for `<group>`, `<if>`, `<foreach>`, `<loop>`, and `<while>`.
- Updated dynamic source handling for scripts, SQL, KV, file save, Excel write, and
  structured XML/JSON/YAML path nodes.
- Updated assertions so `output_variable` stores the failure flag configured through
  `fail_val`.
- Updated HTTP, template, file, Excel, HDFS, and Hadoop output handling.
- Updated AST validation messages to name the v1.5.0 canonical attributes.
- Migrated package tests, examples, and documentation to the v1.5.0 XML contract.

### Migration Example

```xml
<!-- v1 -->
<sql db="main" var="QUERY_TEXT" output_var="RESULT">SELECT 1</sql>

<!-- v2 -->
<sql db="main" input_variable="QUERY_TEXT" output_variable="RESULT">SELECT 1</sql>
```

For conditional nodes:

```xml
<!-- v1 -->
<if var="STATUS" equals="ready">...</if>

<!-- v2 -->
<if input_variable="STATUS" equals="ready">...</if>
```

### Validation

- `go test ./...` passes.
- Canonical v2 XML validates successfully with `xsd/pipeline.xsd`.

---

# Release Notes - Flow Pipeline & ETL Engine (v1.4.8)

## Overview

Version **v1.4.8** delivers engine hardening, reliability, observability, and pure-Go Hadoop ecosystem support across SQL safety, parallel execution guardrails, Yaegi sandboxing, node-level retries, distributed locking, live progress streaming, per-run cancellation, built-in Prometheus & OpenTelemetry sinks, and HDFS/WebHDFS, Hive/Impala/SparkSQL/Trino, and YARN/Apache Livy integration. All additions are **100% backwards-compatible** with existing XML pipelines and Go API callers.

### What's New in v1.4.8

#### 1. SQL Safety, Identifier Quoting & AST Guardrails
- **State-Machine SQL Lexer (`executor.go`)**: Replaced fragile `strings.Contains` checks in `isDMLQuery` and `executeSQLQuery` with `scanFirstSQLStatement` / `scanSQLStatement`, skipping `--` line comments, `/* ... */` block comments, string literals (`'...'`), and quoted identifiers (`"..."`, `[...]`, `` `...` ``) while tracking parenthesis depth and statement boundaries. `INSERT`/`UPDATE`/`DELETE` statements containing words like `'Customer returning item'` or `'Select option'` in string literals are no longer misrouted to `QueryContext`.
- **Dialect-Aware Identifier Validation & Quoting (`tables.go`, `etl.go`)**: Exported `ValidateSQLTableRef(fieldName, raw string)` in `tables.go` and invoked it on `targetTable` at the start of `StreamETL`. Added dialect-aware `quoteIdent` and `quoteTableRef` in `etl.go` (`[...]` for MSSQL, `` `...` `` for MySQL/MariaDB, `"..."` for Postgres/Oracle/SQLite) so reserved-word or spaced column names (`order`, `group`, `user`, `first name`) insert cleanly across non-MSSQL drivers while continuing to pass unquoted columns to `mssql.CopyIn`.
- **Parallel Transaction & Session Concurrency Guardrails (`validator.go`, `executor.go`)**: Updated `ValidateAST` to track active transaction/session databases and reject `<parallel>` blocks whose descendants share an active transaction or pinned session on the same database. Fixed `executeParallelNode` to propagate `workDir`, `optionsPath`, and sandbox settings to parallel worker executors.

#### 2. Yaegi Sandboxing, Node Retries & Distributed Locking
- **Confinement-Aware Yaegi Symbol Exports (`executor.go`, `workdir.go`)**: Added `Executor.SetSandboxMode(enabled bool)` (defaulting to enabled whenever `workDir != ""`) and `buildConfinementSymbols(workDir)` to strip `os/exec`, `syscall`, `unsafe`, `plugin`, and `runtime/debug` from embedded Go scripts and confine `os` file operations (`Open`, `OpenFile`, `ReadFile`, `WriteFile`, `Create`, `Remove`, `RemoveAll`, `Mkdir`, `MkdirAll`, `Stat`, `Lstat`, `Rename`) via `ResolveConfinedPath`.
- **Node-Level Retries & Exponential Backoff (`config.go`, `http_client.go`, `observability.go`, `executor.go`, `xsd/pipeline.xsd`)**: Added `RetryPolicy` (`retries`, `retry_delay`, `retry_backoff="fixed|linear|exponential"`, `retry_max_delay`, `retry_on`) to `<sql>`, `<sql_bulk>`, `<http_client>`, `<script>`, `<kv>`, and `<kv_bulk>` nodes. Wired `runCollector.recordAttemptRetry` to emit `attempt.finished` / `attempt.started` events and populate `NodeResult.Attempts`, with ±20% jitter, context-aware waits, and fail-fast skipping for `ErrorClassCanceled`, `ErrorClassValidation`, and `ErrorClassConfiguration`.
- **Distributed Pipeline & Resource Locking (`tables.go`, `registry.go`, `config.go`, `validator.go`, `executor.go`, `observability.go`, `xsd/pipeline.xsd`)**:
  - Added `DefaultTableLocks = "flow_locks"` and `TableConfig.Locks` DDL across all 5 SQL dialects (`sqlite`, `postgres`, `sqlserver`, `mysql`, `oracle`).
  - Added `Registry.AcquireLock(ctx, dbName, lockKey, ttl)` supporting Redis (`SET NX PX` + atomic Lua compare-and-delete), etcd (`concurrency.NewSession` + `concurrency.NewMutex`), Postgres (`pg_try_advisory_lock`), MSSQL (`sp_getapplock`), MySQL/MariaDB (`GET_LOCK`), and SQLite/Oracle transactional lease rows in `flow_locks`.
  - Added the `<lock id="..." db="..." key="..." timeout="..." ttl="...">` container node with AST validation and execution support.

#### 3. Live Progress Heartbeats, Run Cancellation & Prometheus/OTel Sinks
- **Live Streaming Progress Events (`observability.go`, `etl.go`, `executor.go`)**: Added `EventNodeProgress` (`"node.progress"`) with `RowsPerSec` and `ElapsedMs` on `ExecutionEvent`, `ProgressInterval` / `ProgressCallback` on `ETLOptions`, and live progress emission in `StreamETL`, `executeSQLBulkNode`, and `executeKVBulkNode`.
- **Per-Run Cancellation Registry (`executor.go`)**: Tracked active runs on `Executor` and exposed `CancelRun(runID string) bool` and `ActiveRunIDs() []string` so callers (such as `go-flowAPI` / `FlowUI`) can abort individual in-flight runs without canceling sibling runs.
- **Built-In Prometheus & OpenTelemetry Sinks (`observability.go`, `go.mod`)**:
  - Added zero-dependency `PrometheusSink` (`NewPrometheusSink()`), implementing both `EventSink` and `http.Handler` to expose `flow_runs_total`, `flow_node_duration_seconds`, `flow_rows_processed_total`, and `flow_active_nodes` (see [`docs/prometheus.md`](docs/prometheus.md)).
  - Added `OTelTraceSink` (`NewOTelTraceSink(tracer)`), correlating `RunID` to a root span and `ExecutionID` / `ParentExecutionID` to child spans with `status`, `error_class`, `rows_read`, `rows_written`, and `rows_affected` attributes.

#### 4. Pure-Go Hadoop Ecosystem Support (`CGO_ENABLED=0`)
- **Shared Kerberos & SPNEGO Auth (`krb5_client.go`)**: Added `Krb5AuthOptions`, `NewKerberosClient` (keytab, `KRB5CCNAME` ccache, or password), and `NewSPNEGOHTTPClient` reusing `gokrb5/v8` across HDFS RPC, WebHDFS/Knox, HiveServer2, and YARN/Livy.
- **HDFS & WebHDFS / Apache Knox Storage (`hdfs.go`, `registry.go`, `config.go`, `validator.go`, `executor.go`, `xsd/pipeline.xsd`)**:
  - Added `HDFSStore` supporting both native HDFS RPC (`driver="hdfs"`, HA NameNodes, Kerberos SASL via `github.com/colinmarc/hdfs/v2`) and streaming WebHDFS / HttpFS / Knox (`driver="webhdfs"`, `"swebhdfs"`, `"httpfs"` with `307` redirect handling, `io.Pipe` uploads, and Basic/SPNEGO auth).
  - Added the `<hdfs>` pipeline node (`list`, `stat`, `mkdir`, `get`, `put`, `move`, `delete`) with strict `workDir` confinement on local paths and retry support.
- **SQL-on-Hadoop Drivers & HDFS-Staged Bulk Loading (`hive_driver.go`, `registry.go`, `etl.go`, `config.go`, `executor.go`, `xsd/pipeline.xsd`)**:
  - Added pure-Go HiveServer2 `database/sql` drivers (`driver="hive"`, `"hive2"`, `"impala"`, `"sparksql"` via `github.com/beltran/gohive`) and **Trino** (`driver="trino"` via `github.com/trinodb/trino-go-client/trino`), plus a `"hadoop"` / `"warehouse"` connection pool workload preset.
  - Added `stage_store`, `stage_prefix`, and `stage_format` (`tsv`/`csv`) on `<sql_bulk>` / `ETLOptions` so `StreamETL` streams rows directly to HDFS in constant memory and executes `LOAD DATA INPATH` into Hive/Impala tables.
- **YARN & Apache Livy Job Submission (`hadoop_job.go`, `config.go`, `validator.go`, `executor.go`, `xsd/pipeline.xsd`)**:
  - Added `<hadoop_job>` (and aliases `<livy>`, `<yarn_job>`) for submitting and polling Apache Livy Spark batches and YARN ResourceManager applications with Basic/SPNEGO auth and automatic remote job cancellation (`DELETE /batches/{id}` or YARN `KILLED`) on run cancellation or timeout (see [`docs/hadoop.md`](docs/hadoop.md)).

---

# Release Notes - Flow Pipeline & ETL Engine (v1.4.7)

## Overview

Version **v1.4.7** extends the shared telemetry DDL in `tables.go` with database server tracking across all 5 supported SQL dialects (`sqlserver`, `postgres`, `mysql`, `sqlite`, `oracle`).

### What's New in v1.4.7
- **Database Server Telemetry Column (`tables.go`)**: Added the optional `db_server` column (`NVARCHAR(255)` / `VARCHAR(255)` / `VARCHAR2(255)` / `TEXT`) to both `pipeline_runs` and `pipeline_events` in `TableConfig.RenderDDL(dialect)` across all 5 dialects so `go-flowAPI`, `go-flow`, and `FlowUI` can record and display the database server/catalog (`<server>/<database>`, or `<src_server>-><tgt_server>` for cross-database `<sql_bulk>` operations).
- **100% Backwards-Compatible**: Existing databases without `db_server` continue to work without modification; dynamic column detection in `go-flow` and `go-flowAPI` automatically populates `db_server` when present.

---

# Release Notes - Flow Pipeline & ETL Engine (v1.4.5)

## Overview

Version **v1.4.5** introduces three major cross-ecosystem capabilities shared across **`flow`**, **`go-flow`** (CLI, `builder`, `db_importer`), and **`go-flowAPI`**:
1. **Per-Execution Sandboxed Working Directory Confinement (`workdir.go`)** for multi-tenant server isolation (`-data-dir`).
2. **Shared Database Schema & Table Name Configuration + DDL Generation (`tables.go`)** supporting both build-time `-ldflags` overrides and runtime JSON/YAML mapping files.
3. **Built-In Unix Kerberos (`krb5`) SQL Server Integrated Authentication (`krb5_auth.go`)** for Linux, FreeBSD, OpenBSD, and macOS hosts.

All additions are **100% backwards-compatible** with existing XML pipelines and Go API callers.

---

## 🌟 What's New in v1.4.5

### 1. Per-Execution Working Directory Confinement (`workdir.go`, `executor.go`, `registry.go`)
- Added `Registry.SetWorkDir(dir string)` / `WorkDir()` and `Executor.SetWorkDir(dir string)` / `WorkDir()` to support concurrent per-job sandboxed workspaces without mutating process-global working directories (`os.Chdir`).
- Added `ResolveConfinedPath(workDir, rawPath string) (string, error)` to resolve relative paths inside `workDir` while strictly rejecting `..` path traversal, symlink escapes, and external absolute paths (remaining a no-op pass-through when `workDir == ""`).
- Confined all file-based pipeline nodes (`<file_read>`, `<file_save>`, `<excel_read>`, `<excel_write>`, `<template>`, `<html_template>`, `<xml_xpath>`, `<json_path>`, `<yaml_path>`, and external `<script file_path="...">`) and local file-backed stores (`sqlite`, `bbolt`, `badger`) inside `workDir`.
- Configured script subprocesses (`pwsh`, `powershell`, `bash`, `sh`, `zsh`, `cmd`, `dotnet-script` / `.csx`) with `cmd.Dir = workDir` and `TMPDIR`, `TEMP`, `TMP`, and `FLOW_JOB_DIR` pointing to `workDir`.

### 2. Configurable Database Schema & Table Names + DDL Renderer (`tables.go`)
- Added package-level `var` defaults (`DefaultSchema` and all 12 `DefaultTable*` symbols) so custom enterprise builds can override database schema and table names at compile time via `-ldflags "-X github.com/etl-madness/flow.DefaultSchema=..."`.
- Added `TableConfig`, `DefaultTableConfig()`, `LoadTableConfigFile(path)`, and `ParseTableConfigBytes(data)` supporting JSON and YAML mapping files with strict SQL identifier validation (`^[A-Za-z_][A-Za-z0-9_]{0,127}$`).
- Added dialect-aware `TableConfig.Resolve(dialect, tableName)`, `BaseTableName`, `Map(dialect)`, and `RenderDDL(dialect)` generating complete `CREATE SCHEMA` / `CREATE TABLE` / `CREATE INDEX` DDL for `sqlserver`, `postgres`, `mysql`, `sqlite`, and `oracle`.

### 3. Built-In Unix Kerberos SQL Server Integrated Auth (`krb5_auth.go`)
- Imported `github.com/microsoft/go-mssqldb/integratedauth/krb5` and added `ConfigureUnixKerberosSQLServerAuth()` (registered automatically in `init()` on non-Windows platforms).
- Added `NormalizeKrb5Config`, `StripKrb5FilePrefix`, `ResolveKerberosPrincipalUser`, `QualifyKerberosServerSPN`, and `DefaultRealmFromKrb5Conf` so `sqlserver://...?integrated+security=true&authenticator=krb5` and `KRB5CCNAME=FILE:/...` work identically across `flow`, `go-flow`, `db_importer`, and `go-flowAPI` on Linux, FreeBSD, OpenBSD, and macOS.
- The default Unix provider (`smart_unix`) routes `DOMAIN\user` + password to NTLM, returns `(nil, nil)` for bare `user:password` SQL logins (such as `sa`) so `go-mssqldb` uses standard SQL Server Authentication without attempting a Kerberos AS-REQ, and uses Kerberos (`krb5`) for integrated/ccache/keytab connections (or whenever `authenticator=krb5` is explicitly specified).

### 4. Test Coverage
- Added `workdir_test.go`, `tables_test.go`, and `krb5_auth_test.go` covering path confinement, concurrent executors, JSON/YAML table configs, SQL injection rejection, live SQLite DDL execution, and Kerberos config normalization and auth selection (**90.7%** statement coverage in `github.com/etl-madness/flow`).

---

# Release Notes - Flow Pipeline & ETL Engine (v1.4.1)

## Overview

Version **v1.4.1** delivers a comprehensive set of SQL connection pool, streaming ETL (`<sql_bulk>`), row-scanning (`<foreach>`, `<sql>`, `<excel_write>`, `<kv_bulk>`), HTTP transport pooling (`<http_client>`), variable interpolation (`{{VarName}}`), template compilation (`<template>`, `<html_template>`), and observability (`runtimeIdentity()`) performance optimizations. These improvements eliminate hot-loop memory allocations, mutex contention, redundant template parsing, per-request TCP/TLS handshakes, and synchronous DNS latency while maintaining full backwards compatibility with existing XML pipelines and Go API callers.

---

## 🌟 What's New in v1.4.1

### 1. Immediate High-Impact Fixes (Zero-Allocation Hot Paths, HTTP Pooling & Observability)
- **Row-Scan Buffer Hoisting & 1D Batch Arena (`StreamETL`, `<foreach>`, `<sql>`, `<excel_write>`, `<kv_bulk>`)**:
  - Hoisted `vals` (`[]interface{}`) and `scans`/`valPtrs` (`[]interface{}`) outside `for rows.Next()` loops across `StreamETL`, `executeSQLQuery`, `executeForEachNode` (streaming and buffered modes), `executeExcelWriteNode`, `executeBadgerBulk`, `executeBoltBulk`, and `executeEtcdBulk` to eliminate per-row slice allocations and GC pressure.
  - Added a pre-allocated 1D contiguous batch backing slice (`rowArena`) in `StreamETL` with UTF-8 string conversion (`utf8.Valid`) and explicit binary `[]byte` cloning so reuse of `scans`/`vals` never aliases driver-owned byte buffers across rows.
- **Process-Level Caching & Bounded DNS Timeout in `runtimeIdentity()` (`observability.go`)**:
  - Cached the OS username and FQDN hostname once per process using `sync.Once` (`identityOnce`, `cachedUserName`, `cachedHostname`).
  - Bounded reverse/forward DNS resolution in `fqdnHostname()` with a `250ms` `context.WithTimeout` on `net.DefaultResolver`, eliminating multi-second synchronous DNS stalls at the start of every pipeline execution in restricted or offline environments.
- **Concurrency-Safe `http.Transport` Pooling & Keep-Alive Reuse (`http_client.go`)**:
  - Added a package-level `*http.Transport` cache (`httpTransportCache`, bounded at `maxCachedHTTPTransports = 64`) keyed by a comparable `httpTransportKey` covering all 18 transport, TLS, and proxy attributes.
  - Defaulted `MaxIdleConnsPerHost` to `10` when unset so `<http_client>` requests inside `<foreach>` or `<retry>` loops reuse persistent TCP/TLS keep-alive connections instead of performing a fresh handshake per iteration.
  - Added `CloseIdleHTTPConnections()` to explicitly close idle keep-alive sockets across all cached HTTP transports when needed.

### 2. Intermediate Engine Optimizations (Single-Pass Interpolation, Batch Registry Updates & Template Caching)
- **Single-Pass $O(N)$ Variable Interpolation (`executor.go`, `registry.go`)**:
  - Replaced $O(V \times N)$ `strings.ReplaceAll` loops over the variable map with a single-pass $O(N)$ `{{...}}` scanner in `Executor.interpolateVars` and `Registry.InterpolateVars` (~12.4x faster at 100 registered variables, 1 allocation per call).
  - Includes a zero-allocation fast path when no `{{` token is present, preserves unresolved placeholders (such as Go template `{{.Field}}` expressions), and resolves the innermost `{{VarName}}` when nested inside triple braces (`{{{VarName}}}`).
- **Batch Variable Mutation (`Registry.SetVars` & `Registry.SetRowVars`) (`registry.go`, `executor.go`)**:
  - Added `Registry.SetVars(map[string]interface{})` for atomic multi-variable updates under a single write lock.
  - Added `Registry.SetRowVars(cols, lowerCols, upperCols []string, vals []interface{}, loopIndex int)` and pre-computed lowercase/uppercase column names once before `<foreach>` row loops, reducing `3 * N_cols + 1` mutex lock/unlock cycles per row down to `1`.
- **Bounded Compiled Template Caching (`executor.go`)**:
  - Added concurrency-safe, content-keyed caches (`templateCacheKey{name, content}`, bounded at `maxCachedTemplates = 256`) for `text/template` (`getOrParseTextTemplate`) and `html/template` (`getOrParseHTMLTemplate`) on `Executor`, eliminating repeated `template.New().Parse()` overhead in `<template>`, `<html_template>`, and `<http_client>` nodes.

### 3. SQL Connection Pool Tuning, `<sql_bulk>` Batching & Read-Lock Dispatch
- **Workload-Aware Database Pool Profiles & `conn_max_idle_time_seconds` (`config.go`, `registry.go`, `xsd/pipeline.xsd`)**:
  - Added `ConnMaxIdleTime` (`conn_max_idle_time_seconds` / `conn_max_idle_time`) to `DatabaseConfig`, `ParseXMLConfig`, and `DatabaseType` in `xsd/pipeline.xsd`.
  - Implemented `resolveDatabasePoolSettings` and `applyDatabasePoolSettings` in `registry.go`, automatically applying sensible defaults for `workload="oltp"`, `workload="bulk"`, `workload="analytics"`, and `workload="batch"` whenever individual pool attributes are not explicitly specified in XML.
- **Dialect-Aware `<sql_bulk>` Parameter Limits, `strings.Builder` & Prepared Statement Reuse (`etl.go`)**:
  - Raised dialect-specific parameter limits (`maxParametersForDriver`) from the flat `2,100` cap to `65,535` for PostgreSQL/MySQL, `32,767` for Oracle, and `32,766` for SQLite (`2,100` fallback for other drivers; native `mssql.CopyIn` TDS bulk protocol remains used for SQL Server).
  - Replaced `strings.Join` slice allocations with pre-sized `strings.Builder` in `buildMultiRowInsertSQL` (`80.6%` memory reduction and `61.4%` fewer allocations in `BenchmarkStreamETL`).
  - Added lazy prepared statement reuse (`fullBatchStmt`) across full-sized batches in `StreamETL`, preparing the multi-row `INSERT` once and reusing it for all subsequent full batches while falling back to direct `ExecContext` for a smaller trailing remainder batch.
- **Single Read-Lock Active Target Resolution (`executor.go`)**:
  - Converted `Executor.txMu` from `sync.Mutex` to `sync.RWMutex` and consolidated active transaction and pinned session connection lookups into `getActiveTarget(dbName string) (*sql.Tx, *sql.Conn)`, acquiring a single `RLock` across concurrent `<parallel>` branches.

---

## 🔄 Functional Behavior & Backwards Compatibility

Version **v1.4.1** is **100% backwards-compatible** with existing XML pipeline definitions and Go APIs. No existing XML attributes or exported Go symbols were removed or had their signatures broken.

Callers should be aware of the following minor behavioral nuances introduced by these optimizations:

1. **Single-Pass (Non-Recursive) Variable Interpolation (`{{VarName}}`)**:
   - `interpolateVars` and `Registry.InterpolateVars` now scan the input string once from left to right rather than iterating over the variable map with `strings.ReplaceAll` in non-deterministic Go map iteration order.
   - **Impact**: Interpolation is now deterministic and strictly single-pass. If variable `A`'s value literally contains the text `{{B}}`, it is emitted verbatim as `{{B}}` rather than sometimes expanding `{{B}}` depending on map iteration order. Unresolved tokens (such as Go template `{{.Field}}` syntax) and triple-brace wrappers (`{{{VarName}}}`) continue to work identically.
2. **Pooled HTTP Transports & Persistent Keep-Alive Connections**:
   - `<http_client>` nodes with identical transport, TLS, and proxy settings now share a pooled `*http.Transport` (with `MaxIdleConnsPerHost` defaulting to `10` when omitted) rather than creating an unpooled transport per call.
   - **Impact**: Idle TCP/TLS sockets remain open in the standard library's connection pool across requests for reuse. Long-lived processes that dynamically connect to dozens of transient hosts and wish to forcibly release idle sockets can call `flow.CloseIdleHTTPConnections()`.
3. **Process-Cached Runtime Identity (`runtimeIdentity()`)**:
   - `runtimeIdentity()` now resolves the OS user and FQDN hostname once per process (`sync.Once`) with a `250ms` DNS lookup timeout instead of querying the OS and DNS resolver on every `ExecutePipeline` invocation.
   - **Impact**: If the machine's hostname or DNS PTR record changes while a long-lived daemon process is already running, telemetry will continue reporting the hostname resolved at startup.
4. **Workload-Aware Pool Defaults & Larger Multi-Row `<sql_bulk>` Batches**:
   - Specifying `workload="bulk"`, `"analytics"`, `"batch"`, or `"oltp"` on `<database>` now populates unconfigured pool parameters (`max_open_conns`, `max_idle_conns`, `conn_max_lifetime_seconds`, `conn_max_idle_time_seconds`) with workload-specific defaults. Explicit XML attributes always take precedence over workload defaults.
   - Non-MSSQL `<sql_bulk>` targets (`postgres`, `mysql`, `oracle`, `sqlite`) now allow larger multi-row `INSERT` batches up to their respective driver parameter limits (`65,535`, `32,767`, `32,766`) when `batch_size` permits, instead of splitting every batch at `2,100` parameters.

---

## 📄 Updated Markdown Documents in v1.4.1

The following markdown documentation files were updated in **v1.4.1**:

1. [`README.md`](README.md) — Updated Key Features overview, `<database>` pool configuration examples, and added the v1.4.1 engine performance highlights (zero-allocation row scanning, dialect-aware `<sql_bulk>`, HTTP keep-alive pooling, $O(N)$ interpolation, and template caching).
2. [`docs/database.md`](docs/database.md) — Documented `conn_max_idle_time_seconds` (and alias `conn_max_idle_time`), workload-aware pool tuning profiles (`oltp`, `bulk`, `analytics`, `batch`), and pool sizing best practices.
3. [`docs/sql_sql_bulk.md`](docs/sql_sql_bulk.md) — Documented dialect-aware `<sql_bulk>` parameter limits (`65,535` for PostgreSQL/MySQL, `32,767` for Oracle, `32,766` for SQLite, native `CopyIn` for MSSQL), prepared statement reuse across full batches, and 1D batch arena memory behavior.
4. [`docs/variables.md`](docs/variables.md) — Documented single-pass $O(N)$ `{{VarName}}` variable interpolation semantics, `Registry.SetVars` / `Registry.SetRowVars` batch updates in `<foreach>`, and compiled template caching in `<template>` and `<html_template>`.
5. [`docs/http_client.md`](docs/http_client.md) — Documented automatic `*http.Transport` pooling (`httpTransportKey`), the default `max_idle_conns_per_host="10"` keep-alive behavior, and `flow.CloseIdleHTTPConnections()`.
6. [`release_notes.md`](release_notes.md) — Added the **v1.4.1** release notes, compatibility guide, updated documentation list, and component change matrix.

---

### 📋 v1.4.1 Component Change Matrix

| Component | Node Type / Function | Change Description | File |
| :--- | :--- | :--- | :--- |
| **ETL Engine** | `StreamETL` / `buildMultiRowInsertSQL` / `maxParametersForDriver` | Hoisted `scans`/`vals` buffers, 1D `rowArena` slice, dialect-aware parameter limits (`65535`/`32767`/`32766`/`2100`), `strings.Builder` SQL generation, and `fullBatchStmt` prepared statement reuse | `etl.go` |
| **Core Engine** | `executeSQLQuery` / `executeForEachNode` / `executeExcelWriteNode` / `execute*Bulk` | Hoisted `vals` and `valPtrs` outside `rows.Next()` loops; pre-computed column casing and single-lock `SetRowVars` in `<foreach>` | `executor.go` |
| **Core Engine** | `interpolateVars` / `Registry.InterpolateVars` | Single-pass $O(N)$ `{{VarName}}` scanner with fast-path return when no `{{` is present | `executor.go`, `registry.go` |
| **Core Engine** | `getOrParseTextTemplate` / `getOrParseHTMLTemplate` | Bounded (`256` max) content-keyed compiled `text/template` and `html/template` caches | `executor.go` |
| **Core Engine** | `getActiveTarget` (`txMu` `sync.RWMutex`) | Single `RLock` lookup for active `*sql.Tx` and pinned `*sql.Conn` across concurrent branches | `executor.go` |
| **Registry** | `SetVars` / `SetRowVars` / `resolveDatabasePoolSettings` | Batch variable mutation under a single lock and workload-aware SQL connection pool tuning (`oltp`, `bulk`, `analytics`, `batch`) | `registry.go` |
| **Configuration & XSD** | `DatabaseConfig` / `ParseXMLConfig` / `DatabaseType` | Added `ConnMaxIdleTime` (`conn_max_idle_time_seconds` / `conn_max_idle_time`) attribute support | `config.go`, `xsd/pipeline.xsd` |
| **HTTP Client** | `buildHTTPClient` / `getOrCreateHTTPTransport` / `CloseIdleHTTPConnections` | Concurrency-safe `*http.Transport` cache (`64` max) keyed by `httpTransportKey` with `MaxIdleConnsPerHost` defaulting to `10` | `http_client.go` |
| **Observability** | `runtimeIdentity` / `fqdnHostname` | `sync.Once` process-level identity caching and `250ms` bounded DNS lookup timeout | `observability.go` |
| **Tests & Benchmarks** | `BenchmarkInterpolateVars` / `BenchmarkStreamETL` / v1.4.1 unit tests | Added unit tests and benchmarks verifying all v1.4.1 performance and functional guarantees | `etl_test.go` |

---

# Release Notes - Flow Pipeline & ETL Engine (v1.3.6)

## Overview

Version **v1.3.6** introduces **Session Connection Pinning** on `<group>` (`session="true"` with aliases `pin_connection`, `pin_conn`, and `sticky`), enabling separate `<sql>`, `<sql_bulk>`, `<foreach>`, `<excel_write>`, `<kv_bulk>`, and nested `<group transaction="true">` nodes to share a dedicated physical database connection (`*sql.Conn`) and persist session-scoped temporary tables (such as `#Temp` in SQL Server, `CREATE TEMP TABLE` in PostgreSQL/SQLite, and `CREATE TEMPORARY TABLE` in MySQL) without holding long-lived transaction locks across the entire workflow. It also expands `<group>` attribute support (`name` and `val` aliases), updates `xsd/pipeline.xsd` and `ValidateAST`, and adds comprehensive documentation for all supported `<group>` options.

---

## 🌟 What's New in v1.3.6

- **Session-Pinned `<group>` (`session="true"`) for Temporary Table Persistence**:
  - Acquires and pins a dedicated `*sql.Conn` from the database pool (`db.Conn(ctx)`) for the duration of the `<group>` block (or reuses an ancestor's pinned connection when nested on the same database) and automatically returns it to the pool on group exit.
  - Supports attribute aliases `session="true"`, `pin_connection="true"`, `pin_conn="true"`, and `sticky="true"`.
  - Routes all child `<sql>`, `<sql_bulk>`, `<foreach>`, `<excel_write>`, and `<kv_bulk>` queries/DML for the target database through the pinned `*sql.Conn`, allowing individual steps to auto-commit immediately while preserving session-scoped temporary tables (`#Temp`, `TEMP TABLE`) and session settings (`SET NOCOUNT ON`, `SET LOCAL`, etc.).
- **Nested Atomic Transactions Inside Pinned Sessions**:
  - When a `<group transaction="true" db="...">` is nested inside (or combined on the same node with) a `<group session="true" db="...">`, the transaction is started directly on the pinned `*sql.Conn` (`conn.BeginTx(ctx, nil)`) rather than checking out a separate connection from `*sql.DB`.
  - Enables multi-step ETL workflows to create and bulk-load `#Temp` tables outside a transaction, and then wrap only the final publish/merge steps in an atomic transaction that still has full visibility into the session's `#Temp` tables.
- **Single-Connection Cursor Buffering in `StreamETL` & `<foreach>`**:
  - Extended `ETLOptions` and `StreamETL` in `etl.go` (including `flushMSSQLBatch`) to accept pinned connections (`SrcConn`, `DstConn`) and active transactions (`SrcTx`, `DstTx`).
  - Automatically buffers source rows and closes the source `*sql.Rows` cursor before executing destination batch writes when `src_db` and `dst_db` share the same pinned `*sql.Conn` or `*sql.Tx`, preventing single-connection mutex contention in `database/sql`.
  - Updated `<foreach>` (`executeForEachNode`) to automatically buffer driver query rows when an active transaction or pinned session connection is present on the driver database, releasing the connection before child nodes execute queries on that same session.
- **Expanded `<group>` Attribute Aliases, XSD Schema & AST Validation**:
  - Added `name` (alias for `id`) and `val` (alias for `equals`) attribute support on `<group>` in `config.go`.
  - Updated `GroupType` in `xsd/pipeline.xsd` with `session`, `pin_connection`, `pin_conn`, `sticky`, and `name` attributes.
  - Updated `ValidateAST` in `validator.go` to enforce `db` / `database` presence and database registration for `session="true"` groups.
- **Documentation for Supported `<group>` Options**:
  - Added comprehensive `<group>` documentation covering all attributes, aliases, and execution modes in `docs/groups.md`, `docs/summary_of_available_components.md`, and `docs/transactions.md`.

### 📋 v1.3.6 Component Change Matrix

| Component | Node Type / Function | Change Description | File |
| :--- | :--- | :--- | :--- |
| **Core Engine** | `<group session="true">` | Pinned `*sql.Conn` stack (`activeConns`), connection lifecycle, and nested transaction binding (`activeConn.BeginTx`) | `executor.go` |
| **Core Engine** | `querySQLContext` / `execSQLContext` | Unified SQL routing prioritizing `activeTxs` → `activeConns` → `*sql.DB` pool across `<sql>`, `<foreach>`, `<excel_write>`, and `<kv_bulk>` | `executor.go` |
| **ETL Engine** | `StreamETL` / `flushMSSQLBatch` | Support for `SrcConn`, `DstConn`, `SrcTx`, `DstTx` and automatic cursor buffering on shared single-connection ETL | `etl.go`, `executor.go` |
| **XML Parser** | `parseNodeElement` (`group`) | Parsed `session`, `pin_connection`, `pin_conn`, `sticky`, `name`, and `val` attributes | `config.go` |
| **AST Validator** | `ValidateAST` (`NodeGroup`) | Validated required `db` attribute and registered database lookup when `session="true"` | `validator.go` |
| **XSD Schema** | `GroupType` | Added `session`, `pin_connection`, `pin_conn`, `sticky`, and `name` attributes | `xsd/pipeline.xsd` |
| **Documentation** | Guides & Reference | Added `<group>` reference guide and updated component and transaction docs | `docs/groups.md`, `docs/summary_of_available_components.md`, `docs/transactions.md` |

---

# Release Notes - Flow Pipeline & ETL Engine (v1.3.5)

## Overview

Version **v1.3.5** introduces **flowcrypto**, bringing built-in cryptographic support for Flow pipelines and ETL workflows.

---

## 🌟 What's New in v1.3.5

- **flowcrypto Support**:
  - Added built-in flowcrypto capabilities for secure hashing, encryption, and related cryptographic operations in Flow pipelines.

---

# Release Notes - Flow Pipeline & ETL Engine (v1.3.4)

## Overview

Version **v1.3.4** introduces embedded **Lua** scripting (`<script language="lua">`) powered by a pure-Go Lua VM (`gopher-lua`), external script file sourcing via `file_path` (with `file` and `path` aliases), first-class `<![CDATA[...]]>` block support across all script sources, and aligned XSD schema (`xsd/pipeline.xsd`) and AST validation rules.

---

## 🌟 What's New in v1.3.4

- **Embedded Lua Scripting (`<script language="lua">`)**:
  - Executes Lua scripts in-process using the pure-Go `github.com/yuin/gopher-lua` VM with full `context.Context` cancellation and timeout propagation.
  - Exposes a global `vars` bridge table (`vars.Get`, `vars.GetString`, `vars.GetInt`, `vars.GetNumber`, `vars.GetFloat`, `vars.GetBool`, `vars.GetAll`, and `vars.Set`) for reading and mutating pipeline variables directly from Lua (supporting both `vars.Func(...)` and `vars:Func(...)` call styles).
  - Captures Lua `print(...)` output directly into `ScriptResult.ResultsString`, `LAST_OUTPUT`, and `output_var`, while also supporting `{{Variable}}` placeholder interpolation.
- **External Script File Sourcing (`file_path`, `file`, `path`)**:
  - `<script>` nodes can now load their executable code from external files via `file_path` (or aliases `file` and `path`).
  - File paths support dynamic `{{Variable}}` interpolation and automatic character encoding detection (UTF-8, UTF-8 BOM, UTF-16 LE, and UTF-16 BE via `DecodeTextBytes`).
- **First-Class `<![CDATA[...]]>` Support**:
  - Inline `<script>` bodies wrapped in `<![CDATA[ ... ]]>` are cleanly unwrapped so scripts containing `<`, `>`, and `&` require no XML escaping, with defensive stripping of literal `<![CDATA[...]]>` wrappers across inline XML, `file_path` files, and `var`-sourced scripts.
- **XSD Schema & AST Validator Updates**:
  - Updated `xsd/pipeline.xsd` (`ScriptType`) to include `<xs:enumeration value="lua" />` and optional `file_path`, `file`, and `path` attributes.
  - Updated `ValidateAST` in `validator.go` to allow `<script>` nodes with an empty inline body when `file_path` is provided.
- **Numeric Variable Conversion Hardening**:
  - Enhanced `Registry.GetVarInt` and `Registry.GetVarFloat` in `registry.go` to convert seamlessly across `int`, `int64`, `float32`, `float64`, and `string` values.

### 📋 v1.3.4 Component Change Matrix

| Component | Node Type / Function | Change Description | File |
| :--- | :--- | :--- | :--- |
| **Core Engine** | `<script language="lua">` | Embedded Gopher-Lua VM with `vars` host table and `print` capture | `executor.go` |
| **Core Engine** | `<script file_path="...">` | External script loading with `{{Var}}` interpolation and UTF-8/UTF-16 decoding | `config.go`, `executor.go` |
| **XML Parser** | `parseNodeElement` / `stripCDATAWrapper` | Added `lua`, `file_path`/`file`/`path` attributes, and CDATA unwrapping | `config.go` |
| **AST Validator** | `ValidateAST` (`NodeScript`) | Validated `<script>` nodes sourced via `file_path` | `validator.go` |
| **Registry** | `GetVarInt` / `GetVarFloat` | Cross-numeric type conversion (`int`, `int64`, `float32`, `float64`, `string`) | `registry.go` |
| **XSD Schema** | `ScriptType` | Added `lua` enumeration and `file_path`, `file`, `path` attributes | `xsd/pipeline.xsd` |
| **Documentation** | Guides & Reference | Added Lua, CDATA, and `file_path` examples and attribute tables | `README.md`, `docs/execution.md`, `docs/summary_of_available_components.md` |

---

# Release Notes - Flow Pipeline & ETL Engine (v1.2.31)

## Overview

This release delivers major architectural hardening, critical bug fixes, database/session lifecycle improvements, security enhancements, and high-scale performance optimizations across the **Flow** data pipeline orchestration and ETL engine.

---

## 🌟 Key Highlights

- **60M+ Row Hybrid ForEach Processing**: `<foreach>` loops now default to $O(1)$ constant-memory streaming (`rows.Next()`) capable of processing 60 million+ records with zero memory pressure. An opt-in in-memory buffer mode (`buffer="true"` or `mode="buffer"`, safety capped at 100,000 rows) is available to release database locks and cursors early for smaller iteration sets.
- **Thread-Safe Transaction Stack & Dialect-Aware Savepoints**: Replaced raw transaction pointers with a thread-safe, mutex-protected transaction stack (`activeTxs`). Added full support for nested transaction groups on the same database via dialect-aware savepoints: ANSI `SAVEPOINT` / `ROLLBACK TO SAVEPOINT` / `RELEASE SAVEPOINT` for PostgreSQL, SQLite, and MySQL; T-SQL `SAVE TRANSACTION` / `ROLLBACK TRANSACTION` (with automatic release omission) for Microsoft SQL Server; and Oracle `SAVEPOINT`, completely eliminating single-writer deadlocks.
- **Fail-Fast Parallel Worker Cancellation**: Multi-threaded `<parallel>` blocks now derive worker contexts using `context.WithCancel`. If any worker encounters an unrecoverable failure, sibling workers and queued jobs are cancelled immediately, releasing CPU, memory, and database connections.
- **Atomic Database Initialization Rollback**: `InitDatabasesWithContext` guarantees that if any database fails to initialize during batch startup, all connections opened during that batch are closed and evicted immediately, preventing orphaned connection pools and lingering file locks.
- **Full AST Semantic Validation**: Expanded `ValidateAST` to validate required attributes and enforce duplicate ID prevention across all 9 previously unhandled node types: `file_save`, `file_read`, `excel_read`, `excel_write`, `template`, `html_template`, `xml_xpath`, `json_path`, and `yaml_path`.
- **Binary Data Integrity in ETL**: `StreamETL` now verifies UTF-8 validity before casting byte arrays to strings. Arbitrary binary data (BLOBs, compressed payloads, encrypted content) is preserved verbatim without corruption.

---

## 🛡️ Security Fixes & Hardening

### 1. HTTP Client Isolation & Resource Limits
- **Transport State Isolation**: Switched from sharing global `http.DefaultTransport` pointers to `http.DefaultTransport.Clone()`. Custom TLS configs, proxies, and connection timeouts on individual `<http_client>` nodes can no longer leak into or mutate global client state.
- **Enforced Safety Timeouts**: Configured a default 30-second timeout when `<http_client>` omits explicit `timeout` attributes, preventing indefinite hangs on unresponsive external endpoints.
- **Response Read Capping (DoS Prevention)**: Wrapped HTTP response bodies in `io.LimitReader(resp.Body, 50*1024*1024)`, enforcing a 50 MB response size cap to defend against out-of-memory denial-of-service attacks from malicious or oversized upstream responses.
- **Socket & File Descriptor Leaks**: Explicitly closed response bodies immediately after buffered reads rather than relying on delayed GC finalization.

### 2. SQL DML Query Classification
- **Token-Aware Query Parser (`isDMLQuery`)**: Replaced fragile substring matching with a robust, token-aware classifier. Strips line comments (`--`), block comments (`/* ... */`), and XML `<![CDATA[...]]>` tags.
- **Elimination of False DML Matches**: Queries selecting columns such as `deleted_at`, `is_deleted`, `update_count`, or `insert_ts` are no longer misclassified as DML statements.
- **Row-Returning Statement Preservation**: Statements containing `RETURNING` or `OUTPUT` clauses are correctly dispatched to `QueryContext` to ensure generated identifiers and row counts are captured.

### 3. Registry & Sensitive State Protection
- **Bounded Redis Ping**: Health checks against Redis during registration now execute under scoped context timeouts rather than un-cancelable background contexts.
- **Directory Path Validation**: Explicitly verifies errors during directory creation in BoltDB (`os.MkdirAll`) to avoid silent write failures.

---

## 🐛 Bug Fixes & Stability Improvements

### Core Execution Engine
- **Shadowed C# Script Runner**: Removed a duplicate/shadowed execution branch in `executor.go` where `.csx` and `dotnet-script` were mistakenly routed to the Yaegi Go interpreter instead of the host .NET script engine.
- **Excel Reading Without Headers**: Fixed an issue in `executeExcelReadNode` where setting `header="false"` resulted in missing or malformed JSON keys. The engine now automatically generates normalized column keys (`col1`, `col2`, ...).
- **Excel Writing Transaction Resolution**: Fixed `executeExcelWriteNode` to look up active transaction handles from `activeTxs` before falling back to `registry.GetDB`, ensuring uncommitted rows inside a transaction group can be exported.
- **Excel Cursor Resource Cleanup**: Explicitly closed SQL row cursors prior to workbook serialization to avoid connection hogging during large file writes.
- **Key-Value Store Write Batching**:
  - `executeBadgerBulk`: Added periodic batch flushing (`wb.Flush()`) every `batchSize` records (default: 1000) to prevent unbounded RAM consumption.
  - `executeEtcdBulk`: Batched mutations into transactional commits (`etcdClient.Txn`) with graceful fallback to individual puts if transactions are unsupported on target proxy gateways.

### Concurrency & Memory
- **Concurrent Map Access Panic**: Updated `Registry.Snapshot()` to clone underlying database reference map containers, preventing concurrent read/write panics when parallel workers query the registry.
- **Semaphore Dispatch Deadlock**: Fixed a subtle Go channel trap in `executeParallelNode` where context cancellation could deadlock workers waiting on channel receive operations. Applied labeled loop breaking (`break Loop`) on context cancellation.

---

## 📋 Node & Component Change Matrix

| Component | Node Type / Function | Change Description | File |
| :--- | :--- | :--- | :--- |
| **AST Validator** | `ValidateAST` | Added semantic validation & duplicate ID checks for 9 omitted node kinds | `validator.go` |
| **AST Validator** | `<group>` / `<excel_write>` | Enforced validation checks for required database name and registration | `validator.go` |
| **HTTP Client** | `<http_client>` | Cloned transport, 30s default timeout, 50MB response cap | `http_client.go`, `executor.go` |
| **Registry** | `InitDatabasesWithContext` | Context-aware initialization with atomic rollback on partial failure | `registry.go` |
| **Registry** | `Snapshot` | Deep copy of database map containers for thread isolation | `registry.go` |
| **ETL Engine** | `StreamETL` | Validated UTF-8 before string conversion; preserved raw byte arrays | `etl.go` |
| **Core Engine** | `<foreach>` | Hybrid streaming ($O(1)$ memory, 60M+ scale) and buffer mode (`buffer="true"`) | `config.go`, `executor.go` |
| **Core Engine** | `<group>` | Thread-safe transaction stack with dialect-aware savepoint support (MSSQL `SAVE TRANSACTION`, ANSI `SAVEPOINT`) | `executor.go` |
| **Core Engine** | `<parallel>` | Fail-fast sibling cancellation and deadlock-free semaphore acquisition | `executor.go` |
| **Core Engine** | `<sql>` | Token-based `isDMLQuery` classifier; fixed `deleted_at` column handling | `executor.go` |
| **Core Engine** | `<excel_read>` | Added synthetic column key generation for headerless sheets | `executor.go` |
| **Core Engine** | `<excel_write>` | Transaction handle reuse and prompt cursor closure | `executor.go` |
| **Core Engine** | `<kv_bulk>` | Batch flushes for Badger and transactional batching for Etcd | `executor.go` |
| **XSD Schema** | `xsd/pipeline.xsd` | Added `timeout` and `tx` to `<group>`; `buffer`, `mode`, `stream` to `<foreach>`; `timeout` to `<sql>` & `<sql_bulk>`; `database` to `<excel_write>`; and `<html_template>` element alias | `xsd/pipeline.xsd`, `schema.go` |

---

## 🧪 Verification & Regression Testing

All changes have been validated through targeted test suites and full repository test runs:

- **Targeted Suite (`executor_test.go`)**:
  - `TestDMLClassification`: Verified comment stripping, column name isolation (`deleted_at`), and DML token checks.
  - `TestSQLExecutionDoesNotDropDeletedAtColumns`: Verified query result set parsing with `deleted_at` columns.
  - `TestForEachHybridStreamingAndBuffering`: Verified both streaming and buffered modes across datasets.
  - `TestNestedTransactions`: Verified nested transaction groups with dialect-aware savepoint commits and rollbacks.
  - `TestSavepointDialectSQL`: Verified dialect-accurate SQL generation across SQL Server (`SAVE/ROLLBACK TRANSACTION`), PostgreSQL, SQLite, MySQL, and Oracle.
  - `TestExcelReadWithoutHeader`: Verified headerless spreadsheet reading with synthetic column keys.
  - `TestASTValidationOmittedNodes`: Verified validation catches missing attributes across all newly covered node kinds.
  - `TestParallelFailFastCancellation`: Verified that worker errors cancel sibling goroutines immediately.
  - `TestDatabaseInitWithContextRollback`: Verified connection handle cleanup on partial startup failure.
  - `TestXSDAlignedNodeAttributes`: Verified parsing and configuration of newly aligned attributes and tags.
- **Race Detector**:
  - Executed `go test -race ./...` with 0 data races, 0 deadlocks, and clean passes across all packages.
