# Release Notes

## Release Notes (v1.6.0) - Flow Rebrand & `flowcore v1.6.1`

- Rebranded this application and repository from **`go-flow`** to **`Flow`** (`github.com/etl-madness/flow`) for the CLI, Visual Builder, `crypto_tool`, `db_importer`, and associated documentation and packaging.
- Upgraded the execution core to **`github.com/etl-madness/flowcore v1.6.1`**. The core package that was previously named `flow` is now named `flowcore`; import paths and source references have been migrated from `github.com/etl-madness/flow` types to `github.com/etl-madness/flowcore`.
- Updated the product metadata to version **`v1.6.0`** with the title **Flow command line with builtin UI**.
- Preserved the existing `go-flow v1.4.2` dependency during the rebranding transition while adopting the new `flowcore v1.6.1` module for the current execution engine.
- Updated tests and workspace imports for the `flow` / `flowcore` package split, including CLI purge behavior and node identity coverage.

## Release Notes (v1.4.2) - XSD `http`/`https` `XMLSchema-instance` Compatibility & `flow v1.5.4` C# `.NET` Isolation

- Aligned with **`github.com/etl-madness/flow v1.5.4`**, adding per-job `<workDir>/.dotnet_home` isolation, unwritable `HOME` fallback, non-interactive `.NET` CLI defaults (`DOTNET_SKIP_FIRST_TIME_EXPERIENCE=1`, `DOTNET_NOLOGO=1`, `DOTNET_CLI_TELEMETRY_OPTOUT=1`), and `.dotnet/tools` / `/opt/dotnet-tools` lookup for `<script language="csx">` / `dotnet-script`.
- Added `<xs:anyAttribute namespace="https://www.w3.org/2001/XMLSchema-instance" processContents="skip" />` to `<pipeline>` in `xsd/pipeline.xsd` and `<flow_cli_options>` in `xsd/options.xsd` (with `xmllint` validation tests in `v150_variables_test.go`), allowing pipelines and CLI options files to validate against either `http://` or `https://` for both `xmlns:xsi` and `xsi:noNamespaceSchemaLocation`.

## Release Notes (v1.4.1) - Kafka Read Options (`flow v1.5.3`) & Windows MSI Packaging

- Upgraded **`github.com/etl-madness/flow` to `v1.5.3`**, adding `<kafka operation="read">` support for non-committing reads (`commit_offsets="false"`, both with a consumer `group` and groupless direct partition reads) and clean empty-poll timeouts (`idle_timeout`).
- Updated Visual Builder `<kafka>` catalog fields (`commit_offsets`, `idle_timeout`), XML export attribute ordering, canvas node quick-guide button, attribute/value presets, and interactive `⚡ Use Example` snippet auto-fill.
- Synced `xsd/pipeline.xsd` with `flow v1.5.3` and updated Mermaid `<kafka>` diagram labels to surface `commit_offsets: false` and `idle_timeout`.
- Updated `docs/kafka.md`, the embedded Builder Handbook (`builder/tmpl/docs_kafka.md`), offline Handbook (`docs/index.html`, `docs/docs_bundle.js`), `docs/guides/SUMMARY_OF_AVAILABLE_OPTIONS.md`, and `flow-pipeline(5)` manual page.
- Added current-user Windows MSI packaging alongside the existing machine MSI, with separate WinGet scope entries and per-user PATH integration.
- Resolved Windows MSI packaging versions consistently from explicit input, `VERSION`, or Git tags, and normalized accidentally quoted single `-X` PowerShell linker assignments.

## Release Notes (v1.4.0) - Kafka Integration (`flow v1.5.2`)

- Upgraded and integrated `github.com/etl-madness/flow v1.5.2`, including native `<kafka operation="read|write">` AST execution.
- Added Kafka node registration and telemetry identity, Mermaid rendering, builder catalog/import/export support, and upstream v1.5.2 XSD definitions.
- Added variable round-trip, Kafka-to-SQL, SQL-to-Kafka, nested-container, and XSD validation coverage.
- Documented registry-based secrets, database read/write requirements, and non-atomic Kafka/SQL behavior.

## Release Notes (v1.3.0) - `flow v1.5.0` Schema & Canonical Variable Attributes (`input_variable`, `output_variable`)

### Overview

Version `1.3.0` upgrades `flow` (CLI, Visual Builder, `crypto_tool`, and `db_importer`) to **`github.com/etl-madness/flow v1.5.0`** and aligns the bundled schema, Visual Builder, diagram/XSLT generators, examples, and documentation with the breaking **v1.5.0** `input_variable` / `output_variable` XML contract:

1. **Bundled XSD & Runtime Upgrade (`go.mod`, `xsd/pipeline.xsd`)**:
   - Upgraded `github.com/etl-madness/flow` to `v1.5.0` and synced `xsd/pipeline.xsd` with the canonical v1.5.0 schema.
   - Replaced legacy variable attributes (`var`, `variable`, `if_var` → `input_variable`; `output_var`, `out_var`, `fail_var`, and output-only `var` on `<template>`, `<html_template>`, `<file_read>`, `<excel_read>`, `<http_client>` → `output_variable`), while preserving specialized HTTP and Hadoop attributes (`status_code_var`, `status_code_variable`, `status_var`, `status_variable`, `job_id_var`, `app_id_var`).

2. **Visual Builder Catalog, Importer & XML Generator (`builder/catalog.go`, `builder/xml_importer.go`, `builder/xml_generator.go`, `builder/html_content.go`, `builder/tmpl/`)**:
   - Updated all 25 Visual Builder catalog components (`Fields` and `DefaultXML`) to emit XSD-valid `flow v1.5.0` attributes (`input_variable`, `output_variable`, `status_code_var`, `path`/`xpath`, `uri`).
   - Added automatic legacy variable attribute normalization in `ImportPipelineFromBytes` / `ImportPipelineFromXML` so importing older pipeline drafts upgrades legacy variable attributes into canonical `input_variable` / `output_variable` attributes upon export.
   - Updated Visual Builder modal attribute presets, node card badges, and interactive documentation snippet parsers in `builder/html_content.go` and `builder/tmpl/index.html`.

3. **Mermaid Diagrams, XSLT Autodoc, Examples & Documentation (`mermaid.go`, `autodoc/*.xslt`, `examples/`, `docs/`, `packaging/man/man5/flow-pipeline.5`)**:
   - Updated `DiagramNode` in `mermaid.go` and XSLT templates in `autodoc/autodoc_html.xslt` and `autodoc/autodoc_md.xslt` to inspect `input_variable` on `<if>`, `<foreach>`, `<loop>`, and `<while>`.
   - Migrated all 30 example and repository XML files (`examples/*.xml`, `db_importer/*.xml`), component guides (`docs/*.md`, `builder/tmpl/docs_*.md`, `docs/docs_bundle.js`), and `flow-pipeline(5)` manual page to the v1.5.0 attribute specification.

---

## Release Notes (v1.2.6) - Database Server Telemetry & Cross-DB `sql_bulk` Tracking

### Overview

Version `1.2.6` upgrades `flow` to **`github.com/etl-madness/flow v1.4.7`** and adds database server/catalog capture (`db_server`) to `pipeline_runs` and `pipeline_events` telemetry:

1. **Database Server Identity Capture (`formating.go`, `main.go`)**:
   - Added `FetchDatabaseSessionIdentityWithServer` across all 5 supported engines (`SERVERPROPERTY('ServerName')` + `DB_NAME()` on SQL Server/Azure SQL, `inet_server_addr` + `current_database()` on PostgreSQL, `@@hostname` + `DATABASE()` on MySQL/MariaDB, `SERVER_HOST` + `DB_NAME` on Oracle, and `PRAGMA database_list` on SQLite).
   - Populates `db_server` on `pipeline_runs` (recording the logging database server) and per-step `pipeline_events` (recording the active node's database server, or `source->target` for cross-database `<sql_bulk>` transfers alongside `source->target` SPIDs).
   - Fully backwards-compatible with existing databases that do not yet have a `db_server` column.

---

## Release Notes (v1.2.4) - Configurable Database Schema & Table Names, DDL Generator & Unix Kerberos (`authenticator=krb5`)

### Overview

Version `1.2.4` upgrades `flow` (CLI, Visual Builder, and `db_importer`) to **`github.com/etl-madness/flow v1.4.6`**, adding build-time and runtime database schema/table name overrides, dynamic DDL generation, and built-in Unix Kerberos SQL Server integrated authentication:

1. **Configurable Database Schema & Table Names (`main.go`, `formating.go`, `resource_loader.go`, `builder/telemetry.go`, `db_importer/mssql_importer.go`)**:
   - Added `-tables-config <path>` CLI flag and `FLOW_TABLES_CONFIG` environment variable support across `flow` and `db_importer` to override the database schema and/or any shared artifact (`pipeline_content`, `options_content`, `config_content`) and telemetry (`pipeline_runs`, `pipeline_events`) table names using a JSON or YAML mapping file.
   - Added build-time override support via Go linker flags (`-ldflags="-X github.com/etl-madness/flow.DefaultSchema=..."`) across `flow`, `builder`, and `db_importer` without editing source files.
   - Replaced hardcoded `dbo.` table prefixes in `main.go`, `formating.go`, `builder/telemetry.go`, and `db_importer/mssql_importer.go` with dialect-aware `flow.TableConfig` resolution, and updated `defaultSQLResourceColumn` in `resource_loader.go` to recognize custom-named artifact tables.

2. **Dynamic DDL Generation (`-print-ddl <dialect>`)**:
   - Added `-print-ddl <dialect>` (`sqlserver`, `postgres`, `mysql`, `sqlite`, `oracle`) to `flow` to render ready-to-run `CREATE SCHEMA` / `CREATE TABLE` / `CREATE INDEX` SQL matching the active build-time or `-tables-config` schema and table names.

3. **Built-In Unix Kerberos SQL Server Integrated Authentication (`authenticator=krb5`)**:
   - Inherits automatic Unix Kerberos (`krb5`) registration and normalization from `github.com/etl-madness/flow v1.4.5` (`ConfigureUnixKerberosSQLServerAuth`), enabling `sqlserver://...?integrated+security=true&authenticator=krb5` across Linux, FreeBSD, OpenBSD, and macOS for pipeline `<database>` connections, `log_db` telemetry, `-import-file`/`-export`, and `db_importer`.
   - Automatically strips MIT Kerberos `FILE:` prefixes from `KRB5CCNAME` / `KRB5_KTNAME` and qualifies unqualified `MSSQLSvc` SPNs using `AD_REALM` or `/etc/krb5.conf`.

4. **Documentation (`docs/database_connection_strings.md`)**:
   - Documented `authenticator=krb5`, `krb5-credcachefile`, `krb5-keytabfile`, `krb5-configfile`, `krb5-realm`, and `ServerSPN` parameters along with end-to-end Linux/FreeBSD/OpenBSD/macOS `kinit`, XML `<database>`, CLI, and `db_importer` examples.

---

## Release Notes (v1.2.2) - Parameterized SQL Resource URIs, Multi-Platform Packaging & Quality Hardening

### Overview

Version `1.2.2` hardens database-backed `sql://` and `db://` resource loading against SQL injection, introduces native cross-platform OS packaging and system manuals, consolidates cryptographic verification onto `flowcore/flowcrypto`, and expands automated test coverage across the repository:

1. **Parameterized SQL Resource URI Lookups (`resource_loader.go` — Security Hardening)**:
   - Replaced raw `#<SQL_QUERY>` execution in `loadFromDatabase` with structured URL-query-style lookup fragments matching `flowAPI v1.3.2`:
     ```text
     sql://<driver>@<dsn>#table=<schema.table>[&column=<xml_col>][&key_col=<col>&key=<val> | &name=<val> | &id=<val>]
     ```
   - Validates every SQL identifier (`schema`, `table`, `column`/`col`, `key_col`) against `^[A-Za-z_][A-Za-z0-9_]{0,127}$` and reconstructs identifier tokens strictly from a compile-time constant ASCII alphabet so zero user-tainted bytes enter SQL text.
   - Automatically defaults `column` for standard repository tables (`flow_pipeline_content` → `PipelineXML`, `flow_options_content` → `OptionsXML`, `flow_config_content` → `ConfigXML`) and supports concise `&name=<val>` (`WHERE Name = <param>`) and `&id=<val>` (`WHERE ID = <param>`) shorthands.
   - Binds all filter values exclusively via dialect-specific query parameters (`@p1` for SQL Server/Azure SQL, `$1` for PostgreSQL, `:1` for Oracle, `?` for MySQL/SQLite) while preserving credential masking in error messages.

2. **Cross-Platform Native Packaging & Manuals (`packaging/`, `README.md`)**:
   - Added packaging build scripts, manifests, and installation instructions across Debian/Ubuntu (`.deb`), RHEL/Fedora/SUSE (`.rpm`), Arch Linux (`.pkg.tar.zst`), macOS (`.pkg`), FreeBSD (`.pkg`), and Windows (`.msi`, `.zip`, and WinGet manifests).
   - Added Unix `man` pages (`flow(1)`, `crypto_tool(1)`, `db_importer(1)`, `flow-pipeline(5)`) and GNU Texinfo documentation (`flow.texi` / `flow.info`).

3. **`flowcore/flowcrypto` Consolidation**:
   - Removed the legacy in-tree `pkg/flowcrypto` duplicate in favor of the canonical `github.com/etl-madness/flowcore/flowcrypto` package across `flow`, `crypto_tool`, `db_importer`, and tests.

4. **Builder, Documentation & Test Coverage Enhancements**:
   - Added Mermaid diagram sanitization (`docs/sanitize_mermaid.js`), sticky `<group>` canvas UX improvements, and redacted credential hygiene across offline documentation bundles.
   - Expanded automated test coverage (`81%+`) across CLI flags/workflows, Builder endpoints & canvas rendering, `crypto_tool` OpenSSL/PGP workflows, `db_importer` encoding, and `bqBilling`.

---

## Release Notes (v1.1.27) - `flowcrypto` Package Relocation

### Overview

Version 1.1.27 moves `flowcrypto` under the Flow package.

---

## Release Notes (v1.1.26) - Opt-In Node Output Database Logging (`-node-output` & `pipeline_events.node_output`)

### Overview

Version 1.1.26 introduces opt-in database logging for per-node execution output (`node_output`) across the CLI, `<cli_options>` XML configuration, and Visual Builder:
1. **Opt-In CLI Flag & Options XML Support**: Added `-node-output` (CLI flag) and `<node-output>` (`<cli_options>` XML element, validated by `xsd/options.xsd`), defaulting to `false` so existing pipelines and telemetry databases remain unaffected unless explicitly enabled.
2. **Targeted `node.finished` Event Logging**: When `-node-output` is enabled alongside a logging database (`log_db`) and the `pipeline_events` table contains a `node_output` column, `DatabaseSink` populates `node_output` exclusively on `'node.finished'` event rows, leaving lifecycle (`run.started`, `run.finished`) and `node.started` events as `NULL`.
3. **Automatic Credential Redaction**: Prior to persisting node execution output (`ScriptResult.ResultsString`), `redactNodeOutput` automatically masks sensitive key-value patterns (`password`, `pwd`, `token`, `secret`, and `authorization`) with `[REDACTED]`.
4. **Visual Builder Runner Option & Observability Inspector**: Added the **Log Node Output (`node_output`)** checkbox (unchecked by default) in the Builder Runner tab, passed `-node-output` during streaming execution (`builder/server.go`), scanned `node_output` in `QueryPipelineEvents` (`builder/telemetry.go`), and added a dedicated **Node Output (`node_output`)** viewer inside the Observability Event Detail modal.
5. **Cross-Dialect Schema Auto-Detection & Documentation**: Updated `docs/guides/DATABASE_LOGGING_CONFIGURATION.md` and `docs/guides/COMPLETE_CLI_OPTIONS_AND_ARGUMENTS.md` with `node_output` DDL definitions (`TEXT`, `LONGTEXT`, `NVARCHAR(MAX)`, `CLOB`) across PostgreSQL, MySQL/MariaDB, SQLite, Microsoft SQL Server, and Oracle, and added multi-dialect parameterized `UPDATE` support (`?`, `$1`, `@p1`, `:1`).

---

### Included Changes

#### 1. CLI & Options XML Configuration (`main.go`, `xsd/options.xsd`)
- **CLI Flag Registration**:
  - Added `-node-output` boolean flag (default `false`) in `main.go`.
  - Follows standard precedence: CLI flag overrides `<cli_options><node-output>`, which overrides default `false`.
- **XML Schema Update**:
  - Added `<xs:element name="node-output" type="xs:boolean" minOccurs="0" maxOccurs="1"/>` to `CliOptionsType` in `xsd/options.xsd`.
- **Execution Mode Support**:
  - Supported across all output formats (`text`, `json`, `csv`, and `stream`) whenever `log_db` is configured.

#### 2. Database Sink & Credential Redaction (`formating.go`)
- **Schema Auto-Detection**:
  - Added `"node_output"` to `knownEventCols` and automatic column presence detection (`hasNodeOutputCol`) in `DatabaseSink.detectColumns`.
  - Gracefully skips updates without error if `pipeline_events` does not include the `node_output` column.
- **`node.finished` Matching & Multi-Dialect Updates**:
  - Tracks emitted `node.finished` events during pipeline execution and correlates them with `[]flow.ScriptResult` via `matchNodeOutputs` (matching by `ScriptID` against `NodeID`, `NodePath`, and leaf path segment, with positional fallback).
  - Generates dialect-specific parameterized `UPDATE` statements via `buildUpdateNodeFinishedOutputQuery` for PostgreSQL (`$1..$4`), SQL Server (`@p1..@p4` with `dbo.` prefix), Oracle (`:1..:4`), and MySQL/SQLite (`?`).
- **Sensitive Value Redaction & Safety Truncation**:
  - Added `redactNodeOutput` (`(?i)(password|pwd|token|secret|authorization)\s*([=:])\s*([^\s,;]+)`) to scrub secrets before writing `node_output` to the database.
  - Added `truncateNodeOutput` to cap oversized node outputs at 64 KB (`maxNodeOutputBytes = 65536`, or the narrower database column length detected via `ColumnType.Length()`) on a valid UTF-8 rune boundary with `\n...[TRUNCATED]`.

#### 3. Visual Builder & Telemetry Integration (`builder/`)
- **Runner Tab Control (`builder/tmpl/index.html`, `builder/html_content.go`)**:
  - Added `#runner-node-output` checkbox (unchecked by default) in the Runner configuration bar and appended `&node_output=true` to `/api/execute/stream` when checked.
- **Server Execution Handler (`builder/server.go`)**:
  - Updated `handleExecuteStream` to parse the `node_output` query parameter (`true` / `1`) and append `-node-output` to the `flow` CLI invocation.
- **Telemetry API & Event Detail Modal (`builder/telemetry.go`, `builder/tmpl/index.html`)**:
  - Added `NodeOutput string` (`json:"node_output,omitempty"`) to `PipelineEventRecord` and scanned `node_output` in `QueryPipelineEvents`.
  - Added `#event-detail-output-box` to `#event-detail-modal` to display captured node output when inspecting `node.finished` events in the Observability tab.

#### 4. Documentation & Testing
- **Observability & CLI Guides**:
  - Updated `docs/guides/DATABASE_LOGGING_CONFIGURATION.md` with `node_output` column specifications, multi-dialect `CREATE TABLE pipeline_events` DDL scripts, and an Opt-In Node Output Logging section.
  - Updated `docs/guides/COMPLETE_CLI_OPTIONS_AND_ARGUMENTS.md` with `-node-output` flag documentation, behavior notes, and `<cli_options>` XML examples.
- **Unit Tests (`formating_test.go`)**:
  - Added `TestDatabaseSink_LogNodeOutput` verifying default-off behavior, `node.finished`-only updates, credential redaction, and dialect placeholder formatting across PostgreSQL, SQL Server, Oracle, MySQL, and SQLite.

---

## Release Notes (v1.1.25) - Dynamic Connection SPID, DB User & Application Name Logging Across [pipeline_events] and [pipeline_runs]

### Overview

Version 1.1.25 introduces fine-grained, connection-level database telemetry segregation between `[pipeline_runs]` and `[pipeline_events]`:
1. **Segregated Connection Auditing**: When database logging is configured, the overall execution summary in `[pipeline_runs]` records the SPID, database username, and application name of the `log_db` connection, while each individual step event in `[pipeline_events]` captures the SPID, database username, and application name of the *actual* database connection executing that specific step.
2. **Cross-Database `<sql_bulk>` Concatenation**: When `<sql_bulk>` steps transfer data across differing source and target database connections, `[pipeline_events]` records concatenated identities in `source->target` format (e.g. `source_spid->target_spid`, `source_app->target_app`, and `source_user->target_user`). Same-database bulk transfers record the direct connection identity without concatenation.
3. **AST Node Target Mapping & Dynamic Variable Resolution**: `DatabaseSink` now recursively traverses the pipeline AST (including nested blocks within `<group>`, `<loop>`, `<while>`, `<parallel>`, etc.) to associate node paths (`sql[0]`, `sql_bulk[1]`) and node IDs with their target database connections, dynamically resolving parameterized database names (e.g. `{{TARGET_DB}}`) via the pipeline registry.
4. **Resilient Lifecycle & Non-Database Fallback**: Non-database steps (such as `<script>`, `<file>`, `<template>`) and pipeline lifecycle events (`run.started`, `run.finished`) gracefully fall back to the `log_db` session identity (`SPID`, `db_user_name`, and `application_name`).
5. **Schema Modernization & Transparent Backward Compatibility**:
   - Updated DDL across PostgreSQL, MySQL, SQLite, Microsoft SQL Server, and Oracle in `docs/DATABASE_LOGGING_CONFIGURATION.md` to define `pipeline_events.spid` as `VARCHAR(256)` / `TEXT` to accommodate concatenated transfer identifiers.
   - Built automatic column type detection (`isNumericSPID`) into `DatabaseSink` so existing tables with legacy `BIGINT` columns automatically fall back to numeric `source_spid`, preventing insert errors.
   - Updated `PipelineEventRecord.SPID` in `builder/telemetry.go` to support both numeric and concatenated string SPIDs with flexible scanner parsing (`parseSPIDValue`).
6. **Comprehensive Automated Test Suite**: Added end-to-end tests in `formating_test.go` and `builder/builder_test.go` covering individual connection logging, cross-database bulk transfer concatenation, same-database operations, legacy numeric column fallback, and `pipeline_runs` summary isolation.

---

### Included Changes

#### 1. Connection-Level Telemetry Segregation (`[pipeline_runs]` vs `[pipeline_events]`)
- **`[pipeline_runs]` Summary Auditing**:
  - `LogRunSummaryToDB` records the session identity (`SPID`, `db_user_name`, and `application_name`) of the logging database (`log_db`).
  - Ensures pipeline run summaries clearly indicate the process identity that stored the audit record.
- **`[pipeline_events]` Step Auditing**:
  - `DatabaseSink.Emit` dynamically resolves the specific connection identity for the individual node executing that event.
  - Distinct database targets (e.g. `source_db` vs `target_db`) log their own respective SPID, database user, and application name per event.

#### 2. Cross-Database `<sql_bulk>` Concatenation
- **Format Delimiter**:
  - Uses the `'->'` delimiter without whitespace: `'source_spid->target_spid'`, `'source_app->target_app'`, and `'source_user->target_user'`.
- **Single-Database Bulk Transfers**:
  - When `<sql_bulk>` operates within the same database (`source_db == target_db`), identities are logged cleanly without concatenation.

#### 3. AST Node Target Registration & Registry Resolution
- **AST Traverser (`RegisterNodes`)**:
  - Recursively maps all pipeline elements (`<sql>`, `<sql_bulk>`, `<group>`, `<loop>`, `<while>`, `<parallel>`, etc.) by deterministic execution path (`sql[0]`, `sql_bulk[1]`, `group[0]/sql[0]`) and node ID.
  - Integrated into `main.go` for runtime pipeline nodes and preflight validation checks.
- **Dynamic Variable Interpolation (`resolveDBName`)**:
  - Inspects connection names using the pipeline variable registry (`{{VAR}}`) to accurately identify database targets configured at runtime.

#### 4. Schema Modernization & Backward Compatibility
- **DDL Updates (`docs/DATABASE_LOGGING_CONFIGURATION.md`)**:
  - Updated `pipeline_events.spid` column definitions across all supported database engines:
    - PostgreSQL: `spid VARCHAR(256)`
    - MySQL: `spid VARCHAR(256)`
    - SQLite: `spid TEXT`
    - Microsoft SQL Server: `spid VARCHAR(256)`
    - Oracle: `spid VARCHAR2(256)`
- **Runtime Dialect & Column Affinity Inspection**:
  - `DatabaseSink.detectColumns` probes the `pipeline_events` schema via `ColumnTypes()`. If `spid` is detected as a numeric type (`BIGINT`, `INT`, `NUMBER`), cross-database transfers automatically bind the numeric `source_spid` integer to prevent database conversion errors.
- **Telemetry Record Flexibility (`builder/telemetry.go`)**:
  - Updated `PipelineEventRecord.SPID` and `SSPID` to `any`.
  - Added `parseSPIDValue` to cleanly parse integer SPIDs as `int64` and concatenated transfer identifiers as strings.

#### 5. Verification & Testing
- **New Unit Tests**:
  - `TestDatabaseSink_IndividualConnectionLogging`: Verifies distinct SPIDs, usernames, and application names for `source_db`, `target_db`, and `log_db` fallback in `pipeline_events`, as well as `log_db` session preservation in `pipeline_runs`.
  - `TestDatabaseSink_SQLBulkCrossDatabaseConcatenation`: Verifies `'111->222'` SPID, `'src_app->tgt_app'`, and `'src_user->tgt_user'` concatenation for cross-database bulk operations, and non-concatenated values for same-database transfers.
  - `TestDatabaseSink_NumericSPIDFallback`: Verifies safe numeric fallback on legacy `BIGINT` columns.
  - `TestPipelineEventRecord_ConcatenatedSPID`: Verifies telemetry queries and JSON serialization for concatenated SPID values.
- **Full Test Suite Passing**:
  - All tests passing across root, `builder`, `crypto_tool`, `db_importer`, and `pkg/flowcrypto`.

---

## Release Notes (v1.1.24) - Interactive Builder Node Tooltips, In-App Documentation Modals, Dynamic Mermaid Diagrams & Azure SQL Authentication

### Overview

Version 1.1.24 introduces extensive developer experience, visualization, and cloud database connectivity improvements across Flow and Flow Builder:
1. **Interactive Node Tooltips & Documentation Modals**: Added interactive help buttons (`?`) and contextual documentation tooltips across almost all node cards in the palette and canvas nodes in Flow Builder. Developers can now access full node specifications, attribute tables, XML examples, and architectural guidance without leaving the Builder canvas.
2. **Dedicated Documentation REST Endpoints**: Implemented `/api/docs/component`, `/api/docs/connection-strings`, `/api/docs/http-client`, and component-specific endpoints with multi-tier fallback resolution (local disk candidates, working directory, and embedded binary assets via `embed.FS`).
3. **Dynamic Mermaid Diagram Rendering**: Integrated modern Mermaid.js (`mermaid@11` ESM) with automatic DOM re-scanning (`runMermaidIn`) to render live, interactive flowcharts and architecture diagrams within documentation modals and tooltips.
4. **Azure SQL & Active Directory (Entra ID) Authentication**: Added native Azure Active Directory / Entra ID token-based and MFA authentication support for Microsoft SQL Server via `github.com/microsoft/go-mssqldb/azuread`, with automatic driver resolution (`azuresql`) for `fedauth=` and `activedirectory` connection strings.
5. **Comprehensive Component Documentation Suite**: Authored and standardized 24+ dedicated markdown reference guides in `docs/` and `builder/tmpl/` covering core pipeline operations (`assert`, `excel_read`, `excel_write`, `file_read`, `file_save`, `foreach`, `group`, `http_client`, `if_then_else`, `json_path`, `kv`, `parallel`, `preflight`, `script`, `sql`, `sql_bulk`, `template`, `template_html`, `variable`, `while`, `xml_path`, `yaml_path`, and `database_connection_strings`).
6. **Developer Guides & Canonical Reference Reorganization**: Added dedicated guides for Builder tooltips, execution lifecycles, observability, themes, and standardized canonical reference filenames (`COMPLETE_CLI_OPTIONS_AND_ARGUMENTS.md`, `DATABASE_LOGGING_CONFIGURATION.md`, `FLOW_WITH_REMOTE_FILE_SOURCE.md`, `SUMMARY_OF_AVAILABLE_OPTIONS.md`, `USING_DESCRIPTIONS.md`).

---

### Included Changes

#### 1. Interactive Node Tooltips & Contextual Documentation Modals
- **Builder Canvas & Palette Help Triggers**:
  - Added dedicated help buttons (`?`) to palette node cards (`builder/tmpl/partials/node_card.html`) and canvas step nodes (`builder/tmpl/partials/canvas_nodes.html`).
  - Clicking any node help icon opens a responsive contextual modal displaying the component's markdown documentation, XML schema attributes, examples, and Mermaid flow diagrams.
- **Node Catalog Metadata Integration**:
  - Enriched `builder/catalog.go` node definitions with `DocTopic`, `Description`, and documentation routing metadata for 24+ component types (`assert`, `file_read`, `file_save`, `excel_read`, `excel_write`, `sql`, `sql_bulk`, `http_client`, `script`, `variable`, `template`, `template_html`, `group`, `foreach`, `parallel`, `while`, `if_then_else`, `json_path`, `yaml_path`, `xml_path`, `kv`, `preflight`, etc.).
- **Asynchronous Markdown Loading & Modal Management**:
  - Added modal rendering, caching, and clean DOM injection logic in `builder/tmpl/index.html` and pre-rendered `builder/html_content.go`.
  - Added keyboard shortcut support (`Escape` to dismiss) and backdrop click dismissal.

#### 2. Dedicated Documentation Endpoints & Resilient Fallback Chain
- **RESTful Component Documentation Endpoints**:
  - Registered `/api/docs/component?topic=<name>` and component-specific routes in `builder/server.go`:
    - `/api/docs/connection-strings`
    - `/api/docs/http-client`
    - `/api/docs/assert`, `/api/docs/file-read`, `/api/docs/file-save`
    - `/api/docs/excel-read`, `/api/docs/excel-write`
    - `/api/docs/json-path`, `/api/docs/yaml-path`, `/api/docs/xml-path`
    - `/api/docs/kv`, `/api/docs/script`, `/api/docs/sql`, `/api/docs/sql-bulk`
    - `/api/docs/template`, `/api/docs/template-html`, `/api/docs/variable`
    - `/api/docs/group`, `/api/docs/preflight`, `/api/docs/foreach`, `/api/docs/parallel`, `/api/docs/while`, `/api/docs/if-then-else`
- **Multi-Tier Asset Resolution (`serveDocFile`)**:
  - Priority 1: Reads live markdown files from the local filesystem (`docs/`, `../../docs/`, `builder/tmpl/`, or relative to the running binary executable).
  - Priority 2: Falls back seamlessly to Go embedded `embed.FS` (`tmpl/docs_*.md`), guaranteeing full documentation availability even in self-contained single-binary distributions with no external file assets.
  - Returns structured JSON payloads containing filename, resolved source path, and raw markdown content.

#### 3. Dynamic Mermaid Diagram Rendering in Tooltips
- **Mermaid ESM Integration**:
  - Imported Mermaid.js 11 (`mermaid.esm.min.mjs`) with dark theme configuration (`theme: 'dark'`, `securityLevel: 'loose'`).
  - Added markdown pre-processing that converts ```mermaid code blocks into `<pre class="mermaid">` tags.
- **Dynamic Asynchronous Rendering**:
  - Implemented `runMermaidIn(container)` to trigger Mermaid diagram rendering upon modal load and tab switching, resolving previous rendering issues where Mermaid diagrams inside dynamically opened modals failed to parse or render.

#### 4. Azure SQL & Active Directory (Entra ID) Authentication
- **Driver Integration (`github.com/microsoft/go-mssqldb/azuread`)**:
  - Registered Microsoft Azure AD driver in `resource_loader.go`.
  - Added dependency management in `go.mod` and `go.sum` for Azure Identity SDK and MSAL (`github.com/Azure/azure-sdk-for-go/sdk/azidentity`, `azcore`, MSAL).
- **Automatic DSN & Driver Detection**:
  - Enhanced `detectDriverFromDSN` in `formating.go`: detects `fedauth=` and `activedirectory` parameters in connection strings and maps the driver to `azuresql`.
  - Updated `detectDriverType` in `formating.go`: handles `azuread` driver packages as `sqlserver`.
  - Updated `loadFromDatabase` in `resource_loader.go`: automatically routes Azure AD connection strings through the `azuresql` driver for secure SQL URI script/draft loading.

#### 5. Component Documentation Suite & Architecture Guides
- **Modular Component Documentation (`docs/` & `builder/tmpl/`)**:
  - Added dedicated, comprehensive guides with XML syntax, attribute tables, validation rules, and examples for:
    - `assert.md` (`docs_assert.md`): Step assertions, comparisons, and custom failure messages.
    - `database_connection_strings.md` (`docs_connection_strings.md`): Multi-dialect connection guide covering Azure SQL, SQL Server, PostgreSQL, MySQL, Oracle, and SQLite.
    - `database_transactions.md`: Transaction scopes, isolation levels, and rollback behavior.
    - `excel_read.md` & `excel_write.md`: Reading and writing Excel workbooks (`.xlsx`), worksheet targeting, cell ranges, and headers.
    - `file_read.md` & `file_save.md`: File system I/O, encodings, appending, and buffered reads.
    - `foreach.md` & `while.md`: Looping constructs, item variables, batching, and termination conditions.
    - `group.md` & `parallel.md`: Logical grouping, sequential execution blocks, and concurrent parallel branch execution.
    - `http_client.md`: REST API requests, headers, payload bodies, timeouts, and authentication.
    - `if_then_else.md`: Conditional branching and predicate expressions.
    - `json_path.md`, `yaml_path.md`, `xml_path.md`: Structured path extraction, parsing, and query filters.
    - `kv.md`: Key-value storage and bulk operations.
    - `preflight.md`: Pre-execution validation checks and environmental sanity checks.
    - `script.md`: Embedded multi-language script execution (`go`, `python`, `powershell`, `bash`, `cmd`, `javascript`).
    - `sql.md` & `sql_bulk.md`: Relational queries, parameter binding, multi-row streaming, and bulk inserts.
    - `template.md` & `template_html.md`: Go text/template and html/template rendering with context injection.
    - `variable.md`: Variable assignments, scope boundaries, and dynamic evaluations.
- **Developer & Architecture Guides**:
  - `docs/development_builder_modal_tooltips_guide.md`: Comprehensive guide for creating, updating, and testing Builder tooltips and documentation modals.
  - `docs/development_execution_guide.md`: Core pipeline execution lifecycle and flow control architecture.
  - `docs/development_observability_usage.md`: Observability, logging sinks, and database audit telemetry.
  - `docs/development_themes_guide.md`: Builder theme styling and custom CSS tokens.
- **Canonical Filename Standardization**:
  - Renamed legacy documentation files to clear uppercase canonical titles:
    - `docs/COMPLETE_CLI_OPTIONS_AND_ARGUMENTS.md` (formerly `cli_arguments.md`)
    - `docs/DATABASE_LOGGING_CONFIGURATION.md` (formerly `db_logging_setup.md`)
    - `docs/FLOW_WITH_REMOTE_FILE_SOURCE.md` (formerly `flow_command_source_examples.md`)
    - `docs/SUMMARY_OF_AVAILABLE_OPTIONS.md` (formerly `pipeline_components.md`)
    - `docs/USING_DESCRIPTIONS.md` (formerly `descriptions.md`)

#### 6. Automated Testing & Verification
- **Builder Documentation & Tooltip Test Suite**:
  - Added 671 lines of unit tests in `builder/builder_test.go`:
    - `TestDocsEndpoints`: Verifies 200 OK and valid JSON responses for all component documentation routes.
    - `TestDocsFallbackToEmbedded`: Verifies proper fallback to embedded template assets when filesystem documents are inaccessible.
    - `TestCatalogDocsMapping`: Validates catalog completeness and ensures every registered component links to valid documentation topics.
    - `TestTooltipHtmlEscaping`: Verifies HTML entity escaping to prevent cross-site scripting (XSS) in tooltip modals.
    - `TestMermaidHooksInTemplates`: Validates Mermaid initialization, container query selectors, and rendering hooks across `tmpl/index.html` and `html_content.go`.
- **Azure SQL Connection & Driver Resolution Tests**:
  - Verified driver detection logic in `formating_test.go` covering `azuresql`, `sqlserver`, `postgres`, `mysql`, `oracle`, and `sqlite`.
- Full test suite passing across all packages (`github.com/etl-madness/flow`, `builder`, `crypto_tool`, `db_importer`, `pkg/flowcrypto`).

---

## Release Notes (v1.1.23) - Database Session Auditing, Combined Signatures & Encryption, CLI Reference & Builder UX Enhancements

### Overview

Version 1.1.23 delivers key observability, cryptographic, operational, and user experience enhancements across Flow:
1. **Database Session Auditing & Identity Tracking**: Pipeline events (`PipelineEventRecord`) and run summaries (`PipelineRunRecord`, `RunSummaryRecord`) now capture and persist the database process / session ID (`SPID` or engine equivalent) and authenticated `database_user_name` alongside the operating system user (`os_user_name`) across Microsoft SQL Server, PostgreSQL, MySQL, Oracle, and SQLite.
2. **Combined Encryption & Digital Signatures Architecture**: Comprehensive architecture and reference workflows for combining AES-256-GCM authenticated encryption with multi-standard digital signatures into single files via Sign-then-Encrypt, Encrypt-then-Sign, and unified envelopes, featuring Windows Digital Certificate (PowerShell / PKCS#7 / X.509) examples in `docs/COMBINED_ENCRYPTION_AND_SIGNATURES.md`.
3. **Comprehensive CLI Reference Guide**: Detailed documentation published in `docs/cli_arguments.md` covering all command-line arguments, environment variables, exit codes, and examples for `flow.exe`, `crypto_tool`, and `db_importer`.
4. **Builder Execution Output Format Selector**: Added an on-demand format selector (`text`, `json`, `csv`, `xml`, `mermaid`) to the Builder pipeline execution modal when running without a pre-loaded options file.
5. **Builder File Browser Error Recovery**: Hardened directory navigation in the Builder file browser to detect inaccessible/permission-denied folders and automatically revert to the last known good directory instead of failing into an empty or broken state.
6. **Builder Database Connection Test Highlights**: Updated the database settings tab in the Builder UI so that database driver badges turn emerald green on successful connection test and persist status across page reloads via `localStorage`.
7. **Builder Telemetry & Step Event Modal Upgrades**: Enhanced the Step Event Detail modal in the Builder UI to surface OS User, Authenticated Database User, and SPID / Session ID, backed by resilient dynamic column discovery in telemetry queries.
8. **Multi-Dialect DDL Schemas & Documentation**: Updated table creation scripts in `docs/db_logging_setup.md` for PostgreSQL, MySQL, SQLite, Microsoft SQL Server, and Oracle to include `os_user_name`, `db_user_name`, and `spid`, with transparent backward compatibility for legacy schemas.

---

### Included Changes

#### 1. Database Session Auditing & Identity Tracking (`spid`, `db_user_name`, `os_user_name`)
- **Telemetry Record Expansion**:
  - Added `SPID int64`, `DatabaseUserName string`, `DBUserName string`, and `OSUserName string` to `PipelineEventRecord` and `PipelineRunRecord` in `builder/telemetry.go`.
  - Added matching fields to `RunSummaryRecord` in `formating.go`.
  - Maintained backward compatibility by preserving `user_name` in all models and database outputs.
- **Dialect Session Identity Resolution (`FetchDatabaseSessionIdentity`)**:
  - Dynamically inspects the connection and resolves session metadata upon initialization:
    - **Microsoft SQL Server (`sqlserver`)**: `SELECT @@SPID, SYSTEM_USER`
    - **PostgreSQL (`postgres`)**: `SELECT pg_backend_pid(), CURRENT_USER`
    - **MySQL (`mysql`)**: `SELECT CONNECTION_ID(), CURRENT_USER()`
    - **Oracle (`oracle`)**: `SELECT TO_NUMBER(SYS_CONTEXT('USERENV', 'SID')), SYS_CONTEXT('USERENV', 'SESSION_USER') FROM DUAL`
    - **SQLite (`sqlite`)**: Host process PID `int64(os.Getpid())` and OS username (or `"sqlite"`).
- **Dynamic Schema Discovery & Backward Compatibility**:
  - `DatabaseSink` and `LogRunSummaryToDB` execute column detection probes (`SELECT * FROM <table> WHERE 1=0`) to identify table columns at runtime.
  - If a table was created with an older schema missing `spid`, `db_user_name`, or `os_user_name`, queries insert cleanly without errors. When the columns exist, they are automatically populated.
- **Dynamic Column Telemetry Queries**:
  - Refactored `QueryPipelineEvents` and `QueryPipelineRuns` in `builder/telemetry.go` to use `rows.Columns()` for dynamic scanning, eliminating scan errors or panics regardless of whether legacy or upgraded schemas are in use.
- **Runtime Engine Integration**:
  - In `main.go`, attached session identity logging under `-debug` and wired `dbSPID` and `dbUser` into both streaming execution and standard batch execution flows.

#### 2. Combined Encryption & Digital Signatures (`docs/COMBINED_ENCRYPTION_AND_SIGNATURES.md`)
- **Multi-Layer Cryptographic Architectural Guidance**:
  - Documented workflows for bundling AES-256-GCM symmetric encryption with asymmetric digital signatures into a single deployable artifact:
    - **Sign-then-Encrypt (Confidential Signature)**: Payload is signed first into a `FLOWSIGNED:v1:...` envelope, then encrypted into `FLOWENC:v1:...`. Guarantees payload confidentiality, sender authenticity, and hides signer identity from external observers.
    - **Encrypt-then-Sign (Publicly Verifiable Ciphertext)**: Payload is encrypted first into `FLOWENC:v1:...`, then signed into `FLOWSIGNED:v1:...`. Enables intermediate routers, CI/CD runners, or gateways to verify cryptographic integrity without possessing the decryption key.
    - **Unified Self-Contained Envelopes**: Combines payload and signature into a single file with zero secondary `.sig` / `.asc` / `.p7s` companion file dependencies.
- **Windows Digital Certificate Integration**:
  - Documented end-to-end Windows PowerShell workflows for exporting certificates from the Windows Certificate Store (`cert:\LocalMachine\My` or `cert:\CurrentUser\My`), creating test self-signed certificates with `New-SelfSignedCertificate`, exporting public keys with `Export-Certificate`, and signing/verifying with `crypto_tool` using sanitized, generic placeholders (no real passwords, paths, or keys).

#### 3. Comprehensive CLI Reference Guide (`docs/cli_arguments.md`)
- Published complete, structured CLI documentation covering all utilities:
  - **`flow.exe`**: Core pipeline execution flags (`-source`, `-options`, `-config`), execution variables (`-var key=value`), output formats (`-format`), debug/dry-run options, secure encryption flags (`-secure-key`, `-key-file`), digital signature verification flags (`-verify-signature`, `-cert`, `-ca-cert`, `-keyring`), draft repository import/export flags (`-import-file`, `-export-file`, `-dsn`), and Flow Builder server mode (`-builder`, `-port`).
  - **`crypto_tool`**: Complete flag reference for all actions (`encrypt`, `decrypt`, `gen-key`, `gen-keypair`, `sign`, `verify`), supported algorithms (AES-256-GCM, RSA, ECDSA, Ed25519, OpenPGP, PKCS#7), key file handling, and armor formatting (`-wrap`, `-binary`).
  - **`db_importer`**: SQL Server repository importer/exporter flags (`-server`, `-database`, `-table`, `-pipeline-name`, `-encrypted`, `-export`, `-key-file`).
  - Includes standard exit codes, environment variable precedence rules, and process table secret protection best practices.

#### 4. Flow Builder UI Enhancements & Fixes
- **On-Demand Execution Format Selection**:
  - Added an output format dropdown (`text`, `json`, `csv`, `xml`, `mermaid`) directly within the Builder pipeline execution modal.
  - Enabled when no options file is loaded, allowing developers to execute pipelines and observe immediate formatted results without authoring an XML options draft.
  - Passes format via SSE query parameters to `handleExecuteStream`.
- **File Browser Resilience & Last Known Good Directory Recovery**:
  - Fixed a UI issue where clicking the parent directory button (`..`) or navigating into an inaccessible/restricted directory caused a `failed to read directory` error that cleared the directory listing and stranded the user.
  - Implemented automatic state retention and error recovery: on navigation failure, the UI surfaces an alert banner and immediately restores the last known good directory path and listing.
- **Database Connection Test Status Indicator**:
  - Fixed the database settings tab in the Builder UI so that testing a database connection updates the driver badge highlight to emerald green (`border-emerald-700/60 bg-emerald-950/80 text-emerald-300`) upon success, or red upon failure.
  - Saved test statuses in `localStorage` under `flow_builder_db_test_statuses` so connection health state persists across tab switches and browser refreshes.
- **Step Event Detail Modal Upgrades**:
  - Updated the Builder Event Detail modal HTML in both `tmpl/index.html` and embedded `html_content.go` to display **OS User / Host**, **Database User**, and **SPID / Session**.
  - Updated `openEventDetailModal()` to populate `evt.os_user_name || evt.user_name`, `evt.db_user_name || evt.database_user_name`, and `evt.spid`.
- **Execution Logs SPID Field & Run Summary Integration**:
  - Surfaced the **SPID** column directly in the Builder Execution Logs **Pipeline Runs table** (`#log-runs-tbody`), rendering each run's database process ID in amber monospace text.
  - Added real-time SPID search filtering to `#log-runs-search`, allowing developers to search runs by database SPID/PID alongside run ID, script, host, and user.
  - Integrated **SPID** and **DB User** into the **Selected Active Run Summary Bar** (`#log-active-run-summary`), displaying session connection parameters alongside duration, status, and total row counts.
  - Added dedicated **SPID** column into the **Step Events table** (`#log-events-container`), showing session identity for individual pipeline execution steps.

#### 5. Multi-Database Logging DDL Updates (`docs/db_logging_setup.md`)
- Updated canonical DDL schemas for both `pipeline_runs` and `pipeline_events` across:
  - **PostgreSQL**: Added `os_user_name VARCHAR(256)`, `db_user_name VARCHAR(256)`, `spid BIGINT`.
  - **MySQL / MariaDB**: Added `os_user_name VARCHAR(256)`, `db_user_name VARCHAR(256)`, `spid BIGINT`.
  - **SQLite**: Added `os_user_name TEXT`, `db_user_name TEXT`, `spid INTEGER`.
  - **Microsoft SQL Server**: Added `os_user_name VARCHAR(256)`, `db_user_name VARCHAR(256)`, `spid BIGINT`.
  - **Oracle**: Added `os_user_name VARCHAR2(256)`, `db_user_name VARCHAR2(256)`, `spid NUMBER(19)`.
- Added an explanatory session auditing reference table detailing dialect resolution functions.

#### 6. Automated Testing & Verification
- Added unit tests in `formating_test.go`:
  - `TestFetchDatabaseSessionIdentity_SQLite`: Validates host PID and user retrieval.
  - `TestDatabaseSink_EmitsSPIDAndDBUser`: Verifies SPID, DB user, and OS user persistence.
  - `TestLogRunSummaryToDB_IncludesSPIDAndDBUser`: Validates run summary auditing fields.
  - `TestDatabaseSink_BackwardCompatibilityWithoutSPID`: Verifies flawless execution against legacy 15-column tables.
- Added tests in `builder/builder_test.go`:
  - `TestPipelineEventRecord_SPIDAndDBUser`: Verifies dynamic column scanning in `QueryPipelineEvents` and `QueryPipelineRuns`.
  - `TestPipelineEventModal_ContainsSPIDAndDBUser`: Verifies event detail modal field bindings.
  - `TestExecutionLogs_ContainsSPID`: Verifies SPID column headers, search filter, summary bar, and event table row bindings across both `tmpl/index.html` and embedded `html_content.go`.
- Ran full test suite across all packages (`github.com/etl-madness/flow`, `builder`, `crypto_tool`, `db_importer`, `pkg/flowcrypto`); all 100% passing.
- Rebuilt `flow.exe` binary.

---

## Release Notes (v1.1.22) - Cross-Platform Encryption, Digital Signatures & Crypto Tooling

### Overview

Version 1.1.22 introduces enterprise-grade security capabilities to Flow in pure Go with zero external runtime dependencies across **Windows**, **Linux**, **macOS**, and **FreeBSD**:
1. **Cross-Platform AES-256-GCM Encryption**: Authenticated symmetric encryption with PBKDF2 key derivation and text-safe armored envelopes (`FLOWENC:v1:...`) for protecting pipelines, options, and configs at rest and in database repositories.
2. **Multi-Standard Digital Signatures**: Complete cryptographic signing and verification supporting OpenSSL/PKI (RSA, ECDSA, Ed25519), PKCS#7 / CMS (`.p7s`), and OpenPGP/GPG (`.asc`, `.sig`) with a decoupled **Verify -> Decrypt -> Execute** security pipeline.
3. **Dedicated CLI Utility (`crypto_tool`)**: Standalone binary for encryption, decryption, key generation, keypair generation, self-signed X.509 certificates, and signature verification.
4. **Database & CLI Enhancements**: Native encrypted and signed pipeline loading from SQL URIs (`sql://...`), draft import/export (`-import-file`, `-export-file`, `-dsn`), and encrypted database importer (`db_importer`).

---

### Included Changes

#### 1. Native AES-256-GCM Encryption & Armored Envelope
- **Cryptographic Primitives**: AES-256 in Galois/Counter Mode (AEAD) with PBKDF2-HMAC-SHA256 (100,000 iterations) and 16-byte cryptographically secure random salts.
- **Text-Safe Armored Envelope**: `FLOWENC:v1:<base64(salt || nonce || ciphertext || auth_tag)>` prevents byte-encoding and Unicode corruption when storing encrypted content in SQL Server `NVARCHAR(MAX)` or SQLite `TEXT` columns.
- **Transparent Runtime Decryption**: `flow.exe` automatically detects `FLOWENC:v1:` payloads or decrypts on the fly using `-secure-key` or `FLOW_SECURE_KEY` / `SECURE_KEY` environment variables.
- **Tamper Proofing**: 128-bit authentication tag verification ensures any bit-flip or corrupted data is rejected before parsing or execution.

#### 2. Cross-Platform Digital Signatures
- **Multi-Standard Signature Support**:
  - **OpenSSL / PKI X.509**: RSA (PKCS#1v1.5 & PSS), ECDSA (P-256, P-384, P-521), Ed25519 PEM keys and X.509 certificates.
  - **PKCS#7 / CMS**: Detached signatures (`.p7s`) parsed and verified via pure Go ASN.1 and X.509 code signing verification.
  - **OpenPGP / GPG**: RFC 4880 ASCII-armored detached signatures (`.asc`, `.sig`) verified against public keyrings.
- **Unified Signature Envelopes**:
  - `FLOWSIG:v1:<format>:<base64-signature>`: Text-safe detached signature armor.
  - `FLOWSIGNED:v1:<format>:<base64-signature>:<base64-content>`: Self-contained signed package bundling payload and cryptographic proof.
- **Decoupled Security Pipeline**: Strict **Verify -> Decrypt -> Parse -> Execute** pipeline supports Sign-then-Encrypt, Encrypt-then-Sign, and Sign-Only workflows.
- **Companion Signature Auto-Detection**: Local file execution automatically checks for companion signature files (`<file>.sig`, `<file>.asc`, `<file>.p7s`).
- **Engine CLI Flags**: Added `-verify-signature`, `-public-key`, `-cert`, `-ca-cert`, `-keyring`, `-signature`.
- **Options Schema**: Added signature elements to `xsd/options.xsd` (`<verify-signature>`, `<public-key>`, `<cert>`, `<ca-cert>`, `<keyring>`, `<signature>`).

#### 3. Standalone CLI Utility (`crypto_tool`)
- Added standalone utility under `crypto_tool/` supporting actions:
  - `-action encrypt`: Encrypt files or stdin into `FLOWENC:v1:` armored format or raw binary (`-binary`).
  - `-action decrypt`: Decrypt armored or binary ciphertexts back to plaintext.
  - `-action gen-key`: Generate cryptographically secure 256-bit symmetric keys.
  - `-action gen-keypair`: Generate RSA (2048/4096-bit), ECDSA, Ed25519, or OpenPGP keypairs and optional self-signed X.509 code-signing certificates (`-out-cert`, `-cn`).
  - `-action sign`: Create OpenSSL, OpenPGP, or Windows PKCS#7 detached signatures or self-contained signed packages (`-wrap`).
  - `-action verify`: Verify detached signatures or extract content from `FLOWSIGNED:v1:` envelopes.

#### 4. Engine & Database Importer Enhancements
- **Draft Import & Export**: Added `-import-file`, `-import-name`, `-import-type`, `-export-file`, `-export-name`, `-export-type`, and optional `-dsn` flags to `flow.exe` for managing pipeline, options, and config items in SQLite builder storage or external databases.
- **Enhanced `db_importer`**: Added `-encrypted`, `-secure-key`, and `-export` options to import and export encrypted content directly to/from SQL Server repositories (`dbo.flow_pipeline_content`, `dbo.flow_options_content`, `dbo.flow_config_content`).

#### 5. OpenPGP Modernization (`gopenpgp/v2`)
- **Migrated to `github.com/ProtonMail/gopenpgp/v2`**: Replaced the deprecated `golang.org/x/crypto/openpgp` package across `pkg/flowcrypto` with Proton's actively maintained OpenPGP v2 library.
- **Enhanced OpenPGP Tests**: Added test coverage verifying passphrase-locked OpenPGP private key unlocking, wrong passphrase rejection, and detached signature tamper rejection.

#### 6. Comprehensive Security Hardening & Vulnerability Remediation
- **Process Table Secret Protection**: Added `-key-file` flag across `flow.exe` and `crypto_tool` to read passphrases directly from disk without exposing secrets in OS process tables (`ps aux`, Windows Task Manager). A security warning is emitted to `stderr` whenever plaintext keys are supplied via CLI flags.
- **In-Memory Key Zeroization**: Added `ZeroBytes` in `pkg/flowcrypto` and `defer ZeroBytes(derivedKey)` in `EncryptBytes` / `DecryptBytes` to immediately scrub derived AES keys from memory upon cipher initialization.
- **PKCS#7 Trust Anchor Enforcement**: Required explicit trust anchors (`-cert` or `-ca-cert`) when verifying PKCS#7 / CMS signatures, rejecting unauthenticated self-signed embedded certificates.
- **Constant-Time Verification**: Replaced variable-time digest comparison in PKCS#7 with `crypto/subtle.ConstantTimeCompare` to eliminate timing side-channel attacks.
- **Cloud Metadata SSRF Protection**: Hardened `resource_loader.go` by blocking cloud instance metadata endpoints (`169.254.169.254`, `metadata.google.internal`, `instance-data`) and IPv4/IPv6 link-local addresses.
- **Bounded Resource Ingestion**: Capped HTTP resource fetches at 50MB using `io.LimitReader` to prevent denial-of-service memory exhaustion.
- **Credential Masking in Errors**: Masked passwords and authentication credentials across ODBC, ADO.NET, and SQL Server key-value DSNs in database connection error reports.
- **XSLT SSRF & Resource DoS Prevention (SEC-13)**: Hardened custom URI resolver in `xslt_processing.go` to block requests to cloud instance metadata and link-local addresses, and capped HTTP payloads at 50MB with `io.LimitReader`.
- **XSLT Local Filesystem Sandboxing (SEC-14)**: Restricted `file://` and local path resolution within XSLT stylesheets strictly to the working directory, rejecting directory traversal attempts (`../`).
- **Builder Import Prefix Traversal Fix (SEC-15)**: Replaced naive string prefix matching with strict canonical boundary validation (`s.sanitizePath`) in `handleImportScript`.
- **Builder SSE Referer Validation & Execution Sandboxing (SEC-16)**: Added case-insensitive `Referer` origin validation when `Origin` is omitted on SSE execution streams, and enforced strict path sandboxing (`s.sanitizeExecutionPath`) for `file`, `config`, and `options` parameters.
- **Database Importer `-key-file` Support (SEC-17)**: Added `-key-file` flag to `db_importer/mssql_importer.go` along with process table exposure warnings on `-secure-key`.
- **Memory Scrubbing Compiler Optimization Guard (SEC-18)**: Added `runtime.KeepAlive(b)` to `flowcrypto.ZeroBytes` to prevent dead store elimination (DSE) by Go SSA compiler optimizations.
- **Export File Permissions Hardening (SEC-19)**: Enforced `0600` permissions (owner read/write only) on exported configuration and pipeline files in `main.go` and `db_importer/mssql_importer.go`.
- **Builder Static Asset Handler Sandboxing (SEC-20)**: Replaced unscoped directory file server `http.FileServer(http.Dir("."))` on `/flow-mascot.jpg` with a targeted `http.ServeFile` handler.

#### 7. Documentation
- Created [`docs/ENCRYPTION.md`](docs/ENCRYPTION.md): Architecture guide for AES-256-GCM encryption, envelope formats, database integration, and key resolution.
- Created [`docs/SIGNATURES.md`](docs/SIGNATURES.md): Comprehensive guide for cross-platform digital signatures, standards, key generation, and usage.
- Created [`docs/security_order_and_options.md`](docs/security_order_and_options.md) and [`SECURITY_ORDER_AND_OPTIONS.md`](SECURITY_ORDER_AND_OPTIONS.md): Exhaustive order of operations and options reference guide.
- Created [`crypto_tool/README.md`](crypto_tool/README.md): Complete CLI reference for `crypto_tool`.
- Updated [`README.md`](README.md), [`docs/database.md`](docs/database.md), and [`docs/README_DATABASE_XML.md`](docs/README_DATABASE_XML.md).

---

## Release Notes (v1.1.20) - DSN and URI source tracking for observability password masking

### Overview

Masks passwords in DSN and URI sources for improved observability and security.

---
## Release Notes (v1.1.19) - DSN and URI source tracking for observability

### Overview

This release fixes `options_path` and related source metadata when the pipeline is configured with remote or database-backed sources instead of a local filesystem path.

### Included changes

- Preserved the original DSN/URI string when `-options`, `-config`, and pipeline source paths are supplied as SQL or HTTP references.
- Centralized source detection in the shared resource loader so file paths, database URIs, and HTTP URLs are handled consistently.
- Updated run summary and event metadata to store the actual source label used at runtime, which keeps observability accurate for DB-backed option files.
- Added regression coverage validating DSN-style option sources populate the execution metadata correctly.

---

## Release Notes (v1.1.18) - Initial Overview

### Overview

This release focuses on storing XML content in the database efficiently.
Include in this release:

- Ability to import XML files into the database using the new DB importer tool.
- Support for importing pipeline, options, and config XML files separately into the database.
- Allows for Options files to be stored in the database and reference both flat-file and database-stored XML content.
- Maintains ability to store and retrieve XML content in flat files.

Import updates include the new DB importer tool and enhanced support for XML content management in the database, and is located under db_importer. This tool allows users to seamlessly import XML files into the database, manage their content efficiently, and maintain compatibility with existing flat-file storage. It also handles quote issues by importing files directly as raw content into the database.

See db_importer/README_DB_IMPORTER.md for detailed usage instructions.

## Release Notes (v1.1.17) - Resizable Live XML Preview & Offline XSLT Schema Resolution

### Overview

This release introduces an adjustable, resizable Live XML Preview panel in the Flow Visual Builder with layout persistence, and hardens the XSLT 3.0 transformation engine with automatic in-memory resolution for pipeline schemas (`pipeline.xsd`) and configurable remote URI resolution.

---

### 1. Resizable Live XML Preview Panel

- **Draggable Splitter Handle:**
  - Added a dedicated splitter divider (`#xml-preview-resizer`) between the workflow canvas and the Live XML Preview panel.
  - Interactive styling with `cursor: col-resize`, cyan accent highlighting on hover/active states, and a centered visual grab pill indicator.
  - Seamless mouse and touch drag listeners with dynamic boundaries (`min-width: 200px` and responsive max-width preserving palette and canvas space).
  - Displays a live pixel width badge during active resizing.

- **Persistent Layout Memory (`localStorage`):**
  - Saves user-adjusted panel width in `localStorage` under `flow_builder_preview_width`.
  - Automatically restores custom width on page refresh or tab switching.

- **One-Click Reset & Quick Collapse:**
  - **Double-Click or Reset Button (`⟲`):** Instantly resets the panel to standard default width (`384px`).
  - **Quick Collapse / Expand (`▶` / `◀`):** Minimizes the preview panel into a compact 42px vertical bar to maximize canvas space, saving collapse state in `localStorage` (`flow_builder_preview_collapsed`).

- **Template & Runtime Synchronization:**
  - Synchronized across the HTML template ([`builder/tmpl/index.html`](builder/tmpl/index.html)) and the embedded Go string constant ([`builder/html_content.go`](builder/html_content.go)).

- **Automated Test Coverage:**
  - Added unit test `TestXMLPreviewAdjustablePanel` in [`builder/builder_test.go`](builder/builder_test.go) verifying splitter markup, reset/collapse controls, localStorage keys, and rendered HTML responses.

---

### 2. XSLT 3.0 Processing & Embedded Schema Resolution

- **Embedded Schema Interception (`pipeline.xsd`):**
  - Resolved transformation error (`nested-schema load denied by default-deny policy: no HTTPClient or URIResolver configured`) when processing XML pipelines containing `xsi:noNamespaceSchemaLocation` or `xsi:schemaLocation` pointing to `https://raw.githubusercontent.com/etl-madness/flow/main/xsd/pipeline.xsd`.
  - Configured custom `defaultURIResolver` conforming to both `xslt3.URIResolver` and `xpath3.URIResolver`.
  - Automatically intercepts references to `pipeline.xsd` and resolves them immediately in-memory via `flow.GetSchemaXSD()`, providing zero-latency, offline documentation generation (`-xslt`).

- **Remote & Local URI Fallback:**
  - Safely falls back to remote HTTP/HTTPS queries via a configured HTTP client with timeout.
  - Resolves local `file://` URIs and filesystem paths.

- **Automated Test Coverage:**
  - Added unit test `TestProcessXSLTWithSchemaLocation` in [`mermaid_test.go`](mermaid_test.go) verifying end-to-end transformation of pipeline XML referencing remote schemas.

---

## Release Notes (v1.1.17) - Flow Visual Builder Security & Port Management

### Overview

This release introduces critical single-user security hardening, dynamic port management, CodeQL security remediations (Reflected XSS), and automated test suites for the Flow Visual Builder (`-builder`). It prevents unauthorized local or network access to the host machine's filesystem and pipeline execution APIs, protects against cross-site scripting and MIME-confusion attacks, and enables flexible port allocation with dynamic ephemeral ports by default.

---

## 1. Flow Builder Single-User Security Hardening

- **Strict Loopback Binding (`127.0.0.1`):**
  - Updated the builder web server to bind exclusively to `127.0.0.1` (loopback only) instead of `0.0.0.0`.
  - Blocks connections originating across local area networks, Wi-Fi networks, or external network adapters.

- **Ephemeral Cryptographic Auth Token:**
  - A cryptographically secure 256-bit (32-byte) random hexadecimal token (`crypto/rand`) is automatically generated at server startup.
  - The local browser is opened directly to `http://127.0.0.1:<port>/?token=<token>`.

- **Session Cookie Authentication & URL Sanitization:**
  - On the first request with `?token=...`, the server verifies the token in constant-time (`crypto/subtle.ConstantTimeCompare`) to defend against timing attacks.
  - Generates a secure session identifier stored in an in-memory session registry and sets an `HttpOnly`, `SameSite=Strict` cookie (`flow_builder_session`).
  - Automatically detects HTTPS / reverse proxies via `r.TLS != nil` or `X-Forwarded-Proto: https` to set `Secure: true` dynamically, while safely leaving it `false` on standard `http://127.0.0.1` to avoid browser cookie rejection.
  - Automatically redirects to clean `/` to strip the token from the browser's address bar and history.
  - All subsequent page loads, HTMX AJAX calls, and EventSource SSE execution streams authenticate transparently via the session cookie.

- **Programmatic API Authentication:**
  - Supports `Authorization: Bearer <token>` headers for automated tools or headless API clients.

- **Unauthorized Access Defense:**
  - Unauthenticated requests lacking a valid session cookie or token are rejected with `401 Unauthorized`.
  - Returns structured JSON for API endpoints (`/api/*` or `Accept: application/json`) and a styled authentication entry page for web browsers.

---

## 2. Port Override & Dynamic Ephemeral Port Allocation

- **Default Dynamic Ephemeral Port (`port 0`):**
  - Changed the default value of `-builder-port` from `8080` to `0`.
  - When port `0` is passed (or no port flag is specified), the operating system dynamically allocates an available loopback port via `net.Listen("tcp", "127.0.0.1:0")`.
  - Completely eliminates port collision issues when multiple instances run or when port `8080` is in use by another service.

- **Dynamic Listener Port Resolution:**
  - Server extracts the actual allocated port from the TCP listener (`listener.Addr().(*net.TCPAddr).Port`).
  - Logs and launches the browser to the exact assigned port (e.g., `http://127.0.0.1:52134/?token=...`).

- **Multi-Tier Port Configuration Hierarchy:**
  1. **CLI Flag (`-builder-port <port>`):** Highest precedence, explicitly overrides all other settings.
  2. **Options XML File (`-options <file>`):** Moved `applyXMLOptions` execution prior to builder startup in `main.go`, allowing `<builder-port value="..."/>` to configure the builder port.
  3. **Environment Variables (`FLOW_BUILDER_PORT` / `PORT`):** Evaluated when `-builder-port` is not explicitly set on the CLI.
  4. **Default (`0`):** Automatically selects an available ephemeral loopback port.

---

## 3. CodeQL Reflected XSS Remediation & Defensive Security Headers

- **Reflected Cross-Site Scripting (XSS) Remediation:**
  - Resolved CodeQL alert for Reflected Cross-Site Scripting (`go/reflected-xss`).
  - In `handleSaveFile` (`/api/save_file`), eliminated raw string byte writing (`w.Write([]byte(fmt.Sprintf(...)))`) which echoed unescaped user-supplied filenames back into HTTP responses.
  - Replaced with explicit `Content-Type: application/json` headers and structured JSON serialization via `json.NewEncoder(w).Encode(...)`.
  - Neutralized internal file write errors returned to the client to avoid reflecting raw filesystem paths.

- **Defensive Error Handling in Path Resolution (`sanitizePath`):**
  - Updated `sanitizePath` to return generic access-denial errors (`"access denied: requested path is outside the working directory"`) rather than interpolating untrusted input paths into error strings.

- **Global HTTP Security Headers Middleware:**
  - Wrapped `Server.Handler()` with a defensive security middleware that applies essential security headers to every response:
    - `X-Content-Type-Options: nosniff`: Enforces strict MIME typing and prevents browsers from sniffing non-HTML API responses as executable HTML.
    - `X-Frame-Options: DENY`: Defends against clickjacking by disallowing framing of the application.

- **Frontend Client Synchronization:**
  - Updated `saveToFileOnDisk()` in both [`builder/tmpl/index.html`](builder/tmpl/index.html) and embedded [`builder/html_content.go`](builder/html_content.go) to parse the structured JSON payload (`r.json()`) and display status messages.

---

## 4. Automated Testing & Documentation

- **Test Suite (`builder/auth_test.go`):**
  - `TestBuilderAuth_RejectUnauthorized`: Asserts 401 Unauthorized for unauthenticated browser visits (HTML error card) and API calls (JSON error).
  - `TestBuilderAuth_QueryTokenAndSessionCookie`: Tests the `?token=` parameter exchange, verifies `HttpOnly` session cookie issuance, asserts `Secure: false` on plain HTTP and `Secure: true` when `X-Forwarded-Proto: https`, tests clean 303 redirection, and validates that cookie-authenticated subsequent requests succeed.
  - `TestBuilderAuth_BearerToken`: Validates `Authorization: Bearer <token>` header on protected API endpoints.
  - `TestBuilderAuth_InvalidTokenAndFakeCookie`: Tests rejection of invalid query tokens and forged session cookies.
  - `TestBuilderAuth_PortOverrideAndDynamicPort`: Validates that binding to port `0` dynamically assigns a valid ephemeral port and updates the server instance state.
  - `TestBuilderSecurity_HeadersAndSaveFileJSON`: Asserts that global security headers (`nosniff`, `DENY`) are emitted on responses, `/api/save_file` returns structured JSON rather than echoing raw input, and directory path errors do not reflect unsanitized traversal strings.

- **Documentation Updates:**
  - [`README.md`](README.md): Updated builder launch command, feature summary, and CLI reference table with default port `0`.
  - [`docs/AUTOMATION_ETL_SUMMARY.md`](docs/AUTOMATION_ETL_SUMMARY.md): Updated visual builder CLI flag table.
  - [`docs/BUSINESS_SUMMARY.md`](docs/BUSINESS_SUMMARY.md): Updated architecture summary to reflect dynamic ephemeral port allocation and single-user security model.
