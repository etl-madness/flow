
# Flow: Modern, Lightweight ETL & Workflow Orchestration Engine (v1.3.0)

**Flow** is a single-binary, high-performance ETL execution engine and workflow orchestrator built in Go. Designed as a modern alternative to bloated legacy ETL tools (e.g., SSIS) and complex code-heavy orchestrators (e.g., Apache Airflow), Flow combines declarative XML pipelines, an embedded visual HTMX web builder, native cross-database execution, automated compliance telemetry, and built-in cryptographic security (AES-256-GCM encryption & multi-standard digital signatures).

Whether you are looking to streamline database batch jobs, replace fragile shell/Python scripts, or enforce strict audit logging across heterogeneous databases, Flow delivers zero-dependency pipeline execution with enterprise-grade reliability.

**Online Documentation:** [https://etl-madness.github.io/flow-docs/](https://etl-madness.github.io/flow-docs/)

---

## Why Flow?

| Feature | Legacy ETL (SSIS, Informatica) | Code-Based Orchestrators (Airflow, Dagster) | **Flow Engine** |
| --- | --- | --- | --- |
| **Footprint & Dependencies** | Massive server footprint, complex runtimes | Heavy Python environments, Celery/Redis setups | **Single Go binary with zero external runtime dependencies**. |
| **Authoring Experience** | Heavy desktop GUIs, proprietary XML | Python code base, steep learning curve | **Embedded Web UI (`-builder`) or Git-friendly declarative XML**. |
| **Database Abstraction** | Manual connector setups per DB | Requires platform-specific Python operators | **Native dialect abstraction (Postgres, SQL Server, Oracle, MySQL, SQLite, K/V)**. |
| **Audit & Row Telemetry** | Fragmented server logs, custom logging jobs | Requires custom XComs/hooks for metrics | **Automatic step-level audit tables (`pipeline_events`, `pipeline_runs`) with row counts**. |
| **Security & Integrity** | Proprietary package protection, OS-bound credentials | Rely on third-party secrets managers or external container signers | **Native AES-256-GCM encryption & multi-standard digital signatures (OpenSSL, PKCS#7/CMS, OpenPGP) with zero OS dependencies**. |
| **Documentation** | Hand-maintained Wiki docs (frequently stale) | Code-as-docs (hard for non-coders) | **Auto-generated Mermaid.js visual flowcharts & XSLT transformation**. |

---

## Core Capabilities

### 1. Visual Web UI & Git-Friendly Declarative Pipelines

* **Embedded HTMX Builder:** Launch an interactive local web interface using `-builder` (dynamically assigned ephemeral port or configurable via `-builder-port`) backed by `flow_builder.db` to visually design and manage workflows.


* **Clean XML Schema:** Store pipeline configurations in XML for standard version control, code reviews, and automated CI/CD deployment.


* **Hierarchical Overrides:** Merge base pipeline files with environment-specific overrides (`-config`) and runtime CLI key-value pairs (`-vars "Table=orders,BatchSize=5000"`).


* **Pre-Baked CLI Profiles:** Pre-populate CLI flags from XML option files using `-options` without overriding command-line arguments.



### 2. Multi-Engine & Cross-Dialect Database Support

* **Relational & Key-Value Stores:** Connect to PostgreSQL, Microsoft SQL Server, MySQL, SQLite, Oracle, and Key-Value stores out of the box.


* **Dynamic Parameter Translation:** Automatically translates SQL query placeholders across database dialects (`$1` for Postgres, `@p1` for MSSQL, `:1` for Oracle, `?` for MySQL/SQLite/KV).


* **Automated Connection Expansion:** Dynamically resolves connection string variables (e.g., `{{log_db_cs}}`) across base XML, overrides, and CLI arguments up to 3 levels deep.



### 3. Advanced Orchestration Primitives

* **Parallel Execution (`<parallel>`):** Run concurrent data tasks across multiple worker threads and join them automatically.


* **Conditional Logic (`<if>`):** Route pipeline execution dynamically based on variables or condition strings (`<then>` / `<else>`).


* **Iterative Loops (`<foreach>`, `<loop>`, `<while>`):** Iterate over row results or dataset criteria to execute child tasks repeatedly.

* **Kafka Integration (`<kafka>`):** Execute bounded Kafka reads and writes with variable payloads or database-backed SQL data. Secrets come from the variable/registry and Kafka/SQL transactions are not atomic.


* **Preflight Execution (`<preflight>`):** Run diagnostic tasks (e.g., source file availability, target table truncations) before triggering main data flows.



### 4. Built-in Audit Telemetry & Observability

* **`pipeline_runs` Table:** Records run IDs, status (`succeeded`/`failed`), duration in milliseconds, task count, error classes, and error messages.


* **`pipeline_events` Table:** Tracks step-by-step sequence numbers, timestamps, node IDs, execution status, and precise row counts (`rows_read`, `rows_written`, `rows_affected`).


* **Multi-Sink Fanout:** Stream logs concurrently to stdout (`TextSink`) and audit databases (`DatabaseSink`) using `MultiSink`.



### 5. Self-Documenting Pipelines

* **Mermaid.js Diagram Generation:** Automatically parses pipeline structures into `flowchart TD` diagrams illustrating variable boxes, database schemas, parallel joins, and loop branches.


* **XSLT 3.0 Processing Engine:** Features an integrated stylesheet transformer (`helium`/`xslt3`) to embed generated diagrams and metadata directly into custom documentation or HTML reports.



### 6. Cross-Platform Encryption & Secure Resource Storage

* **Native AES-256-GCM with PBKDF2:** Protect sensitive pipelines, connection strings, and option files at rest using authenticated symmetric encryption across Windows, Linux, macOS, and FreeBSD with zero external dependencies.

* **Database & Storage Encryption:** Store encrypted pipelines, options, and configs directly in SQL Server tables (`dbo.flow_pipeline_content`, `dbo.flow_options_content`, `dbo.flow_config_content`) or SQLite visual builder drafts.

* **Automated Decryption & Key Precedence:** `flow.exe` auto-detects `FLOWENC:v1:` payloads or decrypts on the fly using `-secure-key` or `FLOW_SECURE_KEY` environment variables before parsing and execution.

* **Dedicated Tooling (`crypto_tool` & `db_importer`):** Includes a standalone CLI tool for key generation and file encryption/decryption, plus an enhanced SQL Server importer with encrypted import/export support. See [docs/ENCRYPTION.md](docs/ENCRYPTION.md).

### 7. Cross-Platform Digital Signatures & Integrity Verification

* **Pure Go Multi-Standard Engine:** Verify digital signatures natively across Windows, Linux, macOS, and FreeBSD with zero external tools or OS dependencies.

* **Supported Standards:**
  * **OpenSSL / PKI X.509:** RSA (PKCS#1v1.5 & PSS), ECDSA, Ed25519 PEM keys and X.509 certificates.
  * **PKCS#7 / CMS:** Detached signatures (`.p7s`) verified via pure Go ASN.1 and X.509 parsers.
  * **GPG / OpenPGP:** ASCII-armored detached signatures (`.asc`, `.sig`) and keyrings powered by `gopenpgp/v2`.

* **Unified Envelopes & Companion Files:** Supports self-contained `FLOWSIGNED:v1:...` packages, `FLOWSIG:v1:...` text envelopes, and auto-detecting companion signature files (`.sig`, `.asc`, `.p7s`).

* **Decoupled Verification Lifecycle:** Strict **Verify -> Decrypt -> Parse -> Execute** pipeline prevents tampered resources from executing. Full documentation in [docs/SIGNATURES.md](docs/SIGNATURES.md) and [docs/security_order_and_options.md](docs/security_order_and_options.md).



---

## Quick Start

### 1. Launch the Visual Builder UI

Start the interactive HTMX web builder to create or inspect pipeline jobs visually:

```bash
flow -builder -builder-port 8080

```

### 2. Validate a Pipeline Configuration

Validate XML structural schemas (XSD) and AST node integrity without executing data operations:

```bash
flow -file production_etl.xml -validate

```

### 3. Execute Preflight Checks Only

Run pre-flight validation nodes to verify prerequisites:

```bash
flow -file production_etl.xml -preflight

```

### 4. Run Pipeline with Runtime Overrides & Telemetry

Execute a pipeline with custom variable overrides, an environment override config, and stream live execution telemetry:

```bash
flow -file pipelines/daily_etl.xml \
     -config config/prod.xml \
     -vars "BatchID=20260907,TargetSchema=dw_staging" \
     -format stream \
     -debug

```

### 5. Run an Encrypted Pipeline

Execute a pipeline that has been encrypted with AES-256-GCM using `-encrypted` and `-secure-key` (or the `FLOW_SECURE_KEY` environment variable):

```bash
flow -file pipelines/daily_etl.xml.enc \
     -encrypted \
     -secure-key "MySecretPassphrase123!" \
     -format stream
```

For database-backed encrypted execution and offline encryption tooling, see [docs/ENCRYPTION.md](docs/ENCRYPTION.md) and [crypto_tool/README.md](crypto_tool/README.md).

---

## OS Packaging & Installation (Unix `/opt/flow` & Windows WinGet)

Build scripts, package manifests, `man` pages, GNU `info` documentation, WiX `.msi` definitions, and WinGet manifests are located in [packaging/](packaging/README.md).

All packages compile `go-flow` as `flow` (`flow.exe` on Windows) alongside `crypto_tool` and `db_importer` (`CGO_ENABLED=0`), use non-colliding package identifiers (**`go-flow`** on Unix, **`ETLMadness.GoFlow`** on WinGet), install into isolated directories so existing commands are never overwritten, and include **no background service**:

| Target Platform | Package Format | Build Script | Install Command | Uninstall Command |
| --- | --- | --- | --- | --- |
| **Debian / Ubuntu** | `.deb` | `sh ./packaging/scripts/build-deb.sh [amd64\|arm64]` | `sudo apt install ./packaging/dist/go-flow_*.deb` | `sudo apt purge go-flow` |
| **RHEL / Fedora / Rocky / Alma** | `.rpm` | `sh ./packaging/scripts/build-rpm.sh [amd64\|arm64]` | `sudo dnf install ./packaging/dist/go-flow-*.rpm` | `sudo dnf remove go-flow` |
| **SUSE / openSUSE** | `.rpm` | `sh ./packaging/scripts/build-rpm.sh [amd64\|arm64]` | `sudo zypper --no-gpg-checks install ./packaging/dist/go-flow-*.rpm` | `sudo zypper remove go-flow` |
| **Arch Linux / Manjaro** | `.pkg.tar.zst` | `sh ./packaging/scripts/build-arch.sh [amd64\|arm64]` | `sudo pacman -U ./packaging/dist/go-flow-*.pkg.tar.zst` | `sudo pacman -Rns go-flow` |
| **macOS** | `.pkg` | `sh ./packaging/scripts/build-macos-pkg.sh [arm64\|amd64\|universal]` | `sudo installer -pkg ./packaging/dist/go-flow-*.pkg -target /` | See [macOS uninstall](packaging/README.md#5-macos-pkg) |
| **FreeBSD** | `.pkg` | `sh ./packaging/scripts/build-freebsd-pkg.sh [amd64\|arm64]` | `sudo pkg add ./packaging/dist/go-flow-*.pkg` | `sudo pkg delete go-flow` |
| **OpenBSD** | `.tgz` | `sh ./packaging/scripts/build-openbsd-pkg.sh [amd64\|arm64]` | `doas pkg_add -D unsigned ./packaging/dist/openbsd-amd64/go-flow-*.tgz` | `doas pkg_delete go-flow` |
| **Windows (WinGet)** | `.zip` / `.msi` + YAML | `.\packaging\scripts\Build-Windows.ps1 -Format all` | `winget install --id ETLMadness.GoFlow` *(or `--manifest <dir>`)* | `winget uninstall --id ETLMadness.GoFlow` |
| **Windows (Standalone MSI)** | Machine and current-user `.msi` | `.\packaging\scripts\Build-Windows.ps1 -Format msi` | `msiexec /i .\packaging\dist\go-flow-*-windows-amd64.msi /qn` *(machine; requires admin)* or `msiexec /i .\packaging\dist\go-flow-*-windows-amd64-user.msi /qn` *(current user)* | Run `msiexec /x` with the matching MSI file |
| **Windows (Portable ZIP)** | `.zip` | `.\packaging\scripts\Build-Windows.ps1 -Format zip` | `Expand-Archive .\packaging\dist\go-flow-*-windows-amd64.zip -DestinationPath C:\Tools\Flow` | Remove extracted folder |

To automatically build native package(s) for the current Unix host into `packaging/dist/`:

```sh
sh ./packaging/scripts/build-all.sh host
```

### Installed Layout & Documentation

* **Unix (`/opt/flow`):** Binaries in `/opt/flow/bin/{flow,crypto_tool,db_importer}`, manuals & schemas in `/opt/flow/share/{man,info,xsd}`, with `PATH`/`MANPATH`/`INFOPATH` appended via `/etc/profile.d/go-flow.sh` (Linux & OpenBSD), `/private/etc/paths.d/go-flow` & `/private/etc/manpaths.d/go-flow` (macOS), or `/usr/local/etc/profile.d/go-flow.sh` & `/usr/local/etc/man.d/go-flow.conf` (FreeBSD). Run `man flow`, `man crypto_tool`, `man db_importer`, `man 5 flow-pipeline`, or `info flow`.
* **Windows (`.msi` & WinGet `.zip`):** Machine-scope `.msi` installs into `C:\Program Files\ETL Madness\Flow\` and appends `bin\` to the end of machine `PATH`; current-user `.msi` installs into `%LOCALAPPDATA%\Programs\ETL Madness\Flow\` and appends `bin\` to the current user's `PATH`. Portable `.zip` installs into `%LOCALAPPDATA%\Microsoft\WinGet\Packages\ETLMadness.GoFlow_...` and links `flow`, `crypto_tool`, and `db_importer` via WinGet Links without admin privileges.

See [packaging/README.md](packaging/README.md#installing--uninstalling-packages-by-os--format) and [packaging/winget/README.md](packaging/winget/README.md) for step-by-step installation, shell `PATH` activation, upgrade/uninstall commands, WiX setup, and code-signing configuration.

---

## Pipeline Structure Example (`scripts.xml`)

```xml
<pipeline>
    <!-- Pipeline Variables -->
    <variables>
        <variable name="TargetTable" type="string" value="stg_customer_orders" />
        <variable name="BatchSize" type="int" value="10000" />
    </variables>

    <!-- Registered Database Connections -->
    <databases>
        <database name="source_db" connection_string="postgres://user:pass@localhost:5432/crm" driver="postgres" />
        <database name="target_db" connection_string="server=localhost;database=DW;user id=sa;password=pass;" driver="sqlserver" />
        <database name="log_db" connection_string="{{log_db_cs}}" />
    </databases>

    <!-- Preflight Sanitization Checks -->
    <preflight>
        <sql id="chk_staging_ready">
            SELECT 1 FROM sys.tables WHERE name = 'stg_customer_orders';
        </sql>
    </preflight>

    <!-- Main Execution Flow -->
    <flow>
        <!-- Parallel Data Loading -->
        <parallel id="parallel_ingest">
            <script id="load_customers" language="sql" target_db="target_db">
                SELECT customer_id, email, updated_at FROM customers;
            </script>
            <script id="load_orders" language="sql" target_db="target_db">
                SELECT order_id, customer_id, total_amount FROM orders;
            </script>
        </parallel>

        <!-- Conditional Execution -->
        <if input_variable="BatchSize" equals="10000">
            <then>
                <sql_bulk id="bulk_insert_dw" target_db="target_db">
                    INSERT INTO dw.fact_orders SELECT * FROM stg_customer_orders;
                </sql_bulk>
            </then>
            <else>
                <script id="log_small_batch" language="go">
                    println("Processing small batch mode...")
                </script>
            </else>
        </if>
    </flow>
</pipeline>

```

---

## Command Line Interface Reference

| Parameter | Type | Default | Description |
| --- | --- | --- | --- |
| `-builder` | `bool` | `false` | Starts the embedded HTMX pipeline builder web server. |
| `-builder-port` | `int` | `0` | Specifies the port for the builder web server (default `0` for dynamic ephemeral port). |
| `-builder-db` | `string` | `flow_builder.db` | SQLite database file path for the visual builder. |
| `-purge-db` | `bool` | `false` | Purges all data from the SQLite visual builder database and exits. |
| `-file` | `string` | `scripts.xml` | Path (or `sql://...` URI) to the XML file containing scripts, variables, and databases. |
| `-config` | `string` | `""` | Optional path (or `sql://...` URI) to an override XML config file (variables, databases). |
| `-options` | `string` | `""` | Optional path (or `sql://...` URI) to XML file containing pre-configured default CLI option parameters. |
| `-encrypted` | `bool` | `false` | Indicates config, options, or script content retrieved from source/database is encrypted, or encrypts exports. |
| `-key-file` | `string` | `""` | Path to file containing decryption key/passphrase (preferred over CLI flag to prevent process table exposure). |
| `-secure-key` | `string` | `""` | Key or passphrase for decryption/encryption (CLI warning logged; prefer `-key-file` or `FLOW_SECURE_KEY`). |
| `-verify-signature` | `bool` | `false` | Enforce digital signature verification before decrypting or running pipeline. |
| `-public-key` | `string` | `""` | Public key file path (PEM or OpenPGP) for digital signature verification. |
| `-cert` | `string` | `""` | X.509 certificate file path (PEM or DER) for digital signature verification. |
| `-ca-cert` | `string` | `""` | Root CA certificate file path for certificate chain validation. |
| `-keyring` | `string` | `""` | OpenPGP armored public keyring file path for signature verification. |
| `-signature` | `string` | `""` | Detached digital signature file path (auto-checks `<in>.sig`, `<in>.asc`, `<in>.p7s` if omitted). |
| `-import-file` | `string` | `""` | Imports a pipeline, options, or config XML file into SQLite builder database or external DB. |
| `-import-name` | `string` | `""` | Custom name for imported item (used with `-import-file`). |
| `-import-type` | `string` | `pipeline` | Item type for `-import-file`: `pipeline`, `options`, or `config`. |
| `-export-file` | `string` | `""` | Path to export a pipeline, options, or config file (use `-` for stdout). |
| `-export-name` | `string` | `""` | Name of the pipeline, options, or config to export. |
| `-export-type` | `string` | `pipeline` | Type of item to export: `pipeline`, `options`, or `config`. |
| `-dsn` | `string` | `""` | Optional external database connection string for import/export directly to external DB. |
| `-vars` | `string` | `""` | Comma-separated runtime overrides (e.g., `-vars "Table=foo,Limit=100"`). |
| `-validate` | `bool` | `false` | Performs XSD schema and AST validation checks without running the job. |
| `-preflight` | `bool` | `false` | Executes preflight validation nodes only. |
| `-format` | `string` | `csv` | Result output format: `json`, `jsonpretty`, `text`, `markdown`, `csv`, `stream`. |
| `-xsd` | `string` | `""` | Optional XSD schema file path for XML structure validation. |
| `-xslt` | `string` | `""` | Optional XSLT stylesheet path for pipeline XML transformation. |
| `-out` | `string` | `""` | Output file path for transformed XML when using XSLT. |
| `-node-output` | `bool` | `false` | Persists redacted per-node output (`ResultsString`) to `pipeline_events.node_output` when `log_db` is configured. |
| `-debug` | `bool` | `false` | Enables verbose console logging. |
| `-gopath` | `string` | `$GOPATH` | GOPATH directory for dynamic Go interpreter imports. |

---

## Operational Audit Database Schemas

Note: database specific schema definitions and SQL dialects may vary. Detailed instructions for various database engines can be found in the following documentation (./docs/db_logging_setup.md).
When a `log_db` database entry is provided in the configuration, Flow automatically creates connection pools and writes telemetry to two main tables:

### 1. `pipeline_runs` (Run-Level Execution Summary)

Stores executive-level status and runtime metrics per job invocation:

```sql
CREATE TABLE pipeline_runs (
    run_id        VARCHAR(64) PRIMARY KEY,
    file_path     VARCHAR(255),
    config_path   VARCHAR(255),
    status        VARCHAR(32),   -- 'succeeded', 'failed'
    started_at    TIMESTAMP,
    finished_at   TIMESTAMP,
    duration_ms   BIGINT,
    task_count    INT,
    user_name     VARCHAR(256),
    hostname      VARCHAR(256),
    options_path  VARCHAR(2048),
    error_class   VARCHAR(64),
    error_message TEXT
);

```

### 2. `pipeline_events` (Step-Level Audit & Data Lineage)

Tracks step-level state transitions and row counts for every task node executed in the workflow:

```sql
CREATE TABLE pipeline_events (
    run_id        VARCHAR(64),
    execution_id  VARCHAR(64),
    sequence_num  INT,
    occurred_at   TIMESTAMP,
    event_type    VARCHAR(64),
    node_kind     VARCHAR(32),   -- 'script', 'sql', 'parallel', 'if', etc.
    node_id       VARCHAR(64),
    status        VARCHAR(32),   -- 'started', 'completed', 'failed'
    user_name     VARCHAR(256),
    hostname      VARCHAR(256),
    options_path  VARCHAR(2048),
    error_message TEXT,
    rows_read     BIGINT,
    rows_written  BIGINT,
    rows_affected BIGINT
);

```