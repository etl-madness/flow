package builder

// ComponentField defines an attribute or field configuration for a component.
type ComponentField struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	Type        string   `json:"type"` // text, textarea, select, bool, int
	Mandatory   bool     `json:"mandatory"`
	Default     string   `json:"default"`
	Description string   `json:"description"`
	Options     []string `json:"options,omitempty"`
}

// ComponentMeta defines the metadata, allowed attributes, default template, and documentation for a component.
type ComponentMeta struct {
	Type        string           `json:"type"`
	Tag         string           `json:"tag"`
	Name        string           `json:"name"`
	Category    string           `json:"category"`
	Description string           `json:"description"`
	Section     string           `json:"section"` // variables, databases, preflight, flow, or any
	HasContent  bool             `json:"has_content"`
	ContentHelp string           `json:"content_help,omitempty"`
	Fields      []ComponentField `json:"fields"`
	DefaultXML  string           `json:"default_xml"`
}

// ComponentCatalog provides the full list of supported components.
type ComponentCatalog struct {
	Components []ComponentMeta
	Categories []string
}

func retryPolicyFields() []ComponentField {
	return []ComponentField{
		{Name: "retries", Label: "Retries", Type: "int", Mandatory: false, Default: "0", Description: "Number of retry attempts on transient failures"},
		{Name: "retry_delay", Label: "Retry Delay", Type: "text", Mandatory: false, Default: "500ms", Description: "Initial backoff delay between retries (e.g. 500ms, 2s, 10s)"},
		{Name: "retry_backoff", Label: "Retry Backoff", Type: "select", Mandatory: false, Default: "exponential", Options: []string{"exponential", "linear", "fixed"}, Description: "Backoff strategy: exponential (default), linear, or fixed"},
		{Name: "retry_max_delay", Label: "Retry Max Delay", Type: "text", Mandatory: false, Description: "Maximum cap on backoff delay (e.g. 30s, 2m)"},
		{Name: "retry_on", Label: "Retry On Error Classes", Type: "text", Mandatory: false, Description: "Comma-separated ErrorClass values to retry (e.g. database,http,filesystem)"},
	}
}

func hadoopJobFields(defaultEngine string, includeEngine bool) []ComponentField {
	fields := []ComponentField{
		{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID for logging and orchestration"},
	}
	if includeEngine {
		fields = append(fields, ComponentField{Name: "engine", Label: "Execution Engine", Type: "select", Mandatory: false, Default: defaultEngine, Options: []string{"livy", "yarn"}, Description: "Target REST API engine: livy (Spark batches) or yarn (ResourceManager)"})
	}
	fields = append(fields,
		ComponentField{Name: "url", Label: "Cluster Endpoint URL", Type: "text", Mandatory: true, Description: "Base Livy URL (e.g. https://livy.corp:8998) or YARN RM URL (http://rm.corp:8088)"},
		ComponentField{Name: "job_name", Label: "Job / Application Name", Type: "text", Mandatory: false, Description: "Display name for the batch or YARN application"},
		ComponentField{Name: "queue", Label: "YARN Queue", Type: "text", Mandatory: false, Description: "YARN scheduler queue name (e.g. etl_batch, production)"},
	)
	if defaultEngine != "yarn" {
		fields = append(fields,
			ComponentField{Name: "file", Label: "Application File (.jar / .py)", Type: "text", Mandatory: false, Description: "(Livy) Path to Spark JAR or PySpark script (e.g. hdfs:///apps/spark/etl.jar)"},
			ComponentField{Name: "class_name", Label: "Main Class Name", Type: "text", Mandatory: false, Description: "(Livy) Main class for Scala/Java JAR jobs (e.g. com.acme.DailyETL)"},
			ComponentField{Name: "args", Label: "Job Arguments", Type: "text", Mandatory: false, Description: `(Livy) JSON array (["2026-12-03","prod"]) or comma-separated arguments`},
			ComponentField{Name: "conf", Label: "Spark Conf JSON", Type: "text", Mandatory: false, Description: `(Livy) JSON object of Spark properties (e.g. {"spark.executor.memory":"4g"})`},
		)
	}
	fields = append(fields,
		ComponentField{Name: "auth", Label: "Authentication", Type: "select", Mandatory: false, Default: "none", Options: []string{"none", "basic", "spnego", "kerberos"}, Description: "Authentication mode: none, basic, or spnego/kerberos"},
		ComponentField{Name: "user", Label: "Username", Type: "text", Mandatory: false, Description: "Username for basic auth or Kerberos password login"},
		ComponentField{Name: "password", Label: "Password", Type: "text", Mandatory: false, Description: "Password for basic auth (supports {{Variables}})"},
		ComponentField{Name: "spn", Label: "Kerberos SPN", Type: "text", Mandatory: false, Description: "SPNEGO Service Principal Name (e.g. HTTP/livy.corp.local)"},
		ComponentField{Name: "keytab", Label: "Kerberos Keytab", Type: "text", Mandatory: false, Description: "Path to Kerberos keytab file (falls back to KRB5_KTNAME)"},
		ComponentField{Name: "ccache", Label: "Kerberos CCache", Type: "text", Mandatory: false, Description: "Path to Kerberos credential cache (falls back to KRB5CCNAME)"},
		ComponentField{Name: "principal", Label: "Kerberos Principal", Type: "text", Mandatory: false, Description: "Kerberos principal name (e.g. etl_svc)"},
		ComponentField{Name: "realm", Label: "Kerberos Realm", Type: "text", Mandatory: false, Description: "Kerberos realm (e.g. CORP.LOCAL)"},
		ComponentField{Name: "krb5_conf", Label: "krb5.conf Path", Type: "text", Mandatory: false, Description: "Path to krb5.conf (defaults to /etc/krb5.conf)"},
		ComponentField{Name: "tls_insecure_skip_verify", Label: "Skip TLS Verify", Type: "select", Mandatory: false, Default: "false", Options: []string{"false", "true"}, Description: "Skip TLS certificate verification for self-signed endpoints"},
		ComponentField{Name: "wait", Label: "Wait for Completion", Type: "select", Mandatory: false, Default: "true", Options: []string{"true", "false"}, Description: "Poll until terminal state (true) or return after submission (false)"},
		ComponentField{Name: "poll_interval", Label: "Poll Interval", Type: "text", Mandatory: false, Default: "3s", Description: "Polling frequency while waiting (e.g. 3s, 5s, 10s)"},
		ComponentField{Name: "timeout", Label: "Timeout Duration", Type: "text", Mandatory: false, Default: "30m", Description: "Overall deadline before automatically canceling/killing remote job"},
		ComponentField{Name: "job_id_var", Label: "Job ID Variable", Type: "text", Mandatory: false, Description: "Variable receiving the Livy batch ID or YARN application-id"},
		ComponentField{Name: "output_variable", Label: "Output Variable", Type: "text", Mandatory: false, Description: "Variable receiving the final status JSON response"},
		ComponentField{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Human-readable description of this Hadoop job step"},
	)
	return append(fields, retryPolicyFields()...)
}

func htmlTemplateFields() []ComponentField {
	return []ComponentField{
		{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID"},
		{Name: "output_variable", Label: "Output Variable", Type: "text", Mandatory: false, Description: "Variable name receiving rendered HTML output"},
		{Name: "file", Label: "Source / Output HTML File", Type: "text", Mandatory: false, Description: "External HTML template file path"},
		{Name: "name", Label: "Template Name", Type: "text", Mandatory: false, Description: "Optional template identifier during parsing"},
		{Name: "engine", Label: "Template Engine", Type: "select", Mandatory: false, Default: "html", Options: []string{"html", "text"}, Description: "Template engine type (defaults to html)"},
		{Name: "mode", Label: "Logging Mode", Type: "select", Mandatory: false, Default: "text", Options: []string{"text", "summary"}, Description: "Output logging mode: text or summary"},
		{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Human-readable description of this HTML template step"},
	}
}

func xmlPathFields(modeDescription string) []ComponentField {
	return []ComponentField{
		{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID for logging and orchestration"},
		{Name: "input_variable", Label: "Input XML Variable", Type: "text", Mandatory: false, Description: "Variable holding raw XML source (required if file is omitted)"},
		{Name: "xpath", Label: "XPath Query", Type: "text", Mandatory: true, Description: "XPath expression (e.g. //book/title/text())"},
		{Name: "output_variable", Label: "Output Variable", Type: "text", Mandatory: true, Description: "Variable receiving XPath evaluation results"},
		{Name: "mode", Label: "Output Mode", Type: "select", Mandatory: false, Default: "text", Options: []string{"text", "xml", "json_array"}, Description: modeDescription},
		{Name: "file", Label: "Source File Path", Type: "text", Mandatory: false, Description: "Optional path to XML file on disk instead of input_variable"},
		{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Step explanation displayed in logs and flowcharts"},
	}
}

// GetCatalog returns the full built-in component catalog for Flow.
func GetCatalog() *ComponentCatalog {
	components := []ComponentMeta{
		// 1. Pipeline Setup & Environment
		{
			Type:        "variable",
			Tag:         "variable",
			Name:        "Variable",
			Category:    "Pipeline Setup",
			Description: "Initializes a named pipeline variable with explicit type conversion and variable interpolation support.",
			Section:     "variables",
			HasContent:  false,
			Fields: []ComponentField{
				{Name: "id", Label: "Identifier", Type: "text", Mandatory: false, Description: "Optional unique identifier for the variable definition"},
				{Name: "name", Label: "Variable Name", Type: "text", Mandatory: true, Description: "Unique variable name accessed via {{Name}}"},
				{Name: "value", Label: "Value", Type: "text", Mandatory: true, Description: "Initial variable value"},
				{Name: "type", Label: "Data Type", Type: "select", Mandatory: false, Default: "string", Options: []string{"string", "int", "bool", "float", "datetime", "date"}},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Human-readable description of the variable"},
			},
			DefaultXML: `<variable name="TargetTable" value="processed_logs" type="string" description="Target table for ETL" />`,
		},
		{
			Type:        "database",
			Tag:         "database",
			Name:        "Database Connection",
			Category:    "Pipeline Setup",
			Description: "Defines a named database or storage connection pool (SQL, KV, HDFS/WebHDFS, Hive/Impala/SparkSQL, Trino).",
			Section:     "databases",
			HasContent:  false,
			Fields: []ComponentField{
				{Name: "name", Label: "Connection Name", Type: "text", Mandatory: true, Description: "Unique connection name referenced by db attribute"},
				{Name: "driver", Label: "Driver", Type: "select", Mandatory: true, Default: "sqlite", Options: []string{"sqlite", "sqlserver", "azuresql", "postgres", "mysql", "oracle", "bbolt", "badger", "redis", "etcd", "hdfs", "webhdfs", "swebhdfs", "httpfs", "hive", "hive2", "impala", "sparksql", "trino"}},
				{Name: "connection_string", Label: "Connection String / DSN", Type: "text", Mandatory: true, Description: "Driver-specific connection string or path. Supports {{Variables}}"},
				{Name: "workload", Label: "Workload Profile", Type: "select", Mandatory: false, Default: "", Options: []string{"", "oltp", "bulk", "analytics", "batch", "hadoop", "warehouse"}, Description: "Workload tuning profile for connection pool defaults (oltp, bulk, analytics, batch, hadoop, warehouse)"},
				{Name: "max_open_conns", Label: "Max Open Conns", Type: "int", Mandatory: false, Default: "25"},
				{Name: "max_idle_conns", Label: "Max Idle Conns", Type: "int", Mandatory: false, Default: "10"},
				{Name: "conn_max_lifetime_seconds", Label: "Max Lifetime (sec or duration)", Type: "text", Mandatory: false, Default: "300", Description: "Maximum duration a connection is recycled (e.g. 300 or 5m)"},
				{Name: "conn_max_idle_time_seconds", Label: "Max Idle Time (sec or duration)", Type: "text", Mandatory: false, Description: "Maximum duration an idle connection stays in pool"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Description of the database connection"},
			},
			DefaultXML: `<database name="local_sqlite" driver="sqlite" connection_string="./pipeline_data.db" />`,
		},
		{
			Type:        "preflight",
			Tag:         "preflight",
			Name:        "Preflight Container",
			Category:    "Pipeline Setup",
			Description: "A container for pre-execution quality gates, environment readiness checks, and assertions.",
			Section:     "preflight",
			HasContent:  false,
			Fields: []ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: false, Description: "Identifier for preflight group"},
			},
			DefaultXML: `<preflight></preflight>`,
		},

		// 2. Control Flow & Orchestration
		{
			Type:        "script",
			Tag:         "script",
			Name:        "Script Execution",
			Category:    "Control Flow",
			Description: "Executes dynamic code with cross-platform runtimes (zero-dependency embedded Go, Lua, PowerShell Core, Windows PowerShell, Bash, POSIX sh, Cmd, Git-Bash, Zsh, .NET Script).",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "Inline script code executed by the chosen interpreter runtime. Supports variable interpolation and host APIs.",
			Fields: append([]ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID for logging and telemetry"},
				{Name: "language", Label: "Script Language / Runtime", Type: "select", Mandatory: true, Default: "powershell", Options: []string{"powershell", "pwsh", "shell", "bash", "cmd", "go", "lua", "git-bash", "zsh", "dotnet-script", "csx"}, Description: "Target interpreter runtime (e.g. go, lua, pwsh, powershell, bash, sh)"},
				{Name: "file_path", Label: "Script File Path", Type: "text", Mandatory: false, Description: "Optional external script file path (alias file / path)"},
				{Name: "input_variable", Label: "Input Script Variable", Type: "text", Mandatory: false, Description: "Optional pipeline variable providing script code dynamically"},
				{Name: "output_variable", Label: "Output Variable", Type: "text", Mandatory: false, Description: "Variable name receiving script stdout/stderr output"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Human-readable explanation of script action"},
			}, retryPolicyFields()...),
			DefaultXML: `<script id="RunScript" language="powershell" output_variable="ScriptOutput">
Write-Host "Running pipeline script..."
</script>`,
		},
		{
			Type:        "group",
			Tag:         "group",
			Name:        "Execution Group",
			Category:    "Control Flow",
			Description: "Groups pipeline steps together with transaction boundaries, pinned DB sessions, and conditional execution.",
			Section:     "flow",
			HasContent:  false,
			Fields: []ComponentField{
				{Name: "id", Label: "Group ID", Type: "text", Mandatory: true, Description: "Unique group step identifier"},
				{Name: "transaction", Label: "Transactional", Type: "bool", Mandatory: false, Default: "false", Options: []string{"true", "false"}, Description: "Wraps child steps in an atomic database transaction with savepoint nesting"},
				{Name: "session", Label: "Pin Session", Type: "bool", Mandatory: false, Default: "false", Options: []string{"true", "false"}, Description: "Pins a single database session across child steps without opening a transaction"},
				{Name: "db", Label: "Database Connection", Type: "text", Mandatory: false, Description: "Database connection name for transaction group and savepoint scoping"},
				{Name: "timeout", Label: "Timeout Duration", Type: "text", Mandatory: false, Description: "Group or transaction execution deadline duration (e.g. 30s, 5m)"},
				{Name: "condition", Label: "Condition Expression", Type: "text", Mandatory: false, Description: "Inline boolean expression evaluated before execution (e.g. {{IsActive}} == true)"},
				{Name: "input_variable", Label: "Condition Variable", Type: "text", Mandatory: false, Description: "Pipeline variable name evaluated before executing child steps"},
				{Name: "equals", Label: "Expected Value", Type: "text", Mandatory: false, Description: "Expected variable value required for execution (alias if_equals)"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Description of the group block"},
			},
			DefaultXML: `<group id="TransformBatch" transaction="false"></group>`,
		},
		{
			Type:        "if",
			Tag:         "if",
			Name:        "Conditional Branch",
			Category:    "Control Flow",
			Description: "Evaluates an expression or variable equality to execute steps in <then> and <else> branches.",
			Section:     "flow",
			HasContent:  false,
			Fields: []ComponentField{
				{Name: "id", Label: "Condition ID", Type: "text", Mandatory: true, Description: "Unique step ID"},
				{Name: "input_variable", Label: "Input Variable", Type: "text", Mandatory: false, Description: "Variable name evaluated for branch execution"},
				{Name: "equals", Label: "Equals Value", Type: "text", Mandatory: false, Description: "Expected target value for truthy branch (aliases: val, value, if_val, if_equals)"},
				{Name: "condition", Label: "Condition Expression", Type: "text", Mandatory: false, Description: "Dynamic boolean or template expression (alias: cond)"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Description of the conditional logic"},
			},
			DefaultXML: `<if id="CheckStatus" input_variable="JobStatus" equals="COMPLETED">
    <then></then>
    <else></else>
</if>`,
		},
		{
			Type:        "foreach",
			Tag:         "foreach",
			Name:        "Foreach Loop",
			Category:    "Control Flow",
			Description: "Iterates over rows returned by a SQL query with constant-memory streaming or optional buffering.",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "SQL driver query that returns rows to iterate over (e.g. SELECT id, name FROM items).",
			Fields: []ComponentField{
				{Name: "id", Label: "Loop ID", Type: "text", Mandatory: true, Description: "Unique step ID"},
				{Name: "db", Label: "Database Connection", Type: "text", Mandatory: true, Description: "Database connection name executing driver query"},
				{Name: "stream", Label: "Streaming Mode", Type: "bool", Mandatory: false, Default: "true", Options: []string{"true", "false"}, Description: "Constant-memory streaming cursor mode (default true)"},
				{Name: "buffer", Label: "Buffer In-Memory", Type: "bool", Mandatory: false, Default: "false", Options: []string{"true", "false"}, Description: "Opt-in in-memory buffering to read rows upfront (capped at 100k) and release DB cursor early"},
				{Name: "mode", Label: "Execution Mode", Type: "select", Mandatory: false, Default: "stream", Options: []string{"stream", "buffer"}, Description: "Loop execution mode: 'stream' (default, O(1) RAM) or 'buffer'"},
				{Name: "input_variable", Label: "Input Query Variable", Type: "text", Mandatory: false, Description: "Optional variable containing the driver SQL query text"},
				{Name: "language", Label: "Driver Language", Type: "select", Mandatory: false, Default: "sql", Options: []string{"sql"}, Description: "Driver query language runtime (default sql)"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Description of the loop"},
			},
			DefaultXML: `<foreach id="ProcessRecords" db="local_sqlite" stream="true">
SELECT id, name FROM raw_items WHERE status = 'pending';
</foreach>`,
		},
		{
			Type:        "while",
			Tag:         "while",
			Name:        "While Loop",
			Category:    "Control Flow",
			Description: "Executes inner steps repeatedly while a condition expression or variable check remains true.",
			Section:     "flow",
			HasContent:  false,
			Fields: []ComponentField{
				{Name: "id", Label: "Loop ID", Type: "text", Mandatory: true, Description: "Unique step ID"},
				{Name: "condition", Label: "Condition Expression", Type: "text", Mandatory: false, Description: "Loop while this condition is true (alias cond)"},
				{Name: "input_variable", Label: "Input Variable", Type: "text", Mandatory: false, Description: "Variable name evaluated before each iteration (e.g. JobStatus)"},
				{Name: "equals", Label: "Equals Value", Type: "text", Mandatory: false, Description: "Loop while input_variable equals this value"},
				{Name: "max_iterations", Label: "Max Iterations", Type: "int", Mandatory: false, Default: "1000", Description: "Infinite loop guard ceiling (defaults to 1000)"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Description of the while loop"},
			},
			DefaultXML: `<while id="PollStatus" input_variable="JobStatus" equals="RUNNING" max_iterations="50"></while>`,
		},
		{
			Type:        "parallel",
			Tag:         "parallel",
			Name:        "Parallel Execution",
			Category:    "Control Flow",
			Description: "Executes child branches or tasks concurrently across multiple goroutines with synchronization.",
			Section:     "flow",
			HasContent:  false,
			Fields: []ComponentField{
				{Name: "max_threads", Label: "Max Threads", Type: "int", Mandatory: false, Default: "4", Description: "Max concurrent worker threads (aliases: threads, concurrency)"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Description of parallel block"},
			},
			DefaultXML: `<parallel max_threads="4"></parallel>`,
		},
		{
			Type:        "lock",
			Tag:         "lock",
			Name:        "Distributed Lock",
			Category:    "Control Flow",
			Description: "Mutual-exclusion container that acquires a distributed lock (Redis, etcd, Postgres, MSSQL, MySQL, SQLite/Oracle) before executing child steps.",
			Section:     "flow",
			HasContent:  false,
			Fields: []ComponentField{
				{Name: "id", Label: "Lock Step ID", Type: "text", Mandatory: true, Description: "Unique step ID for this lock block"},
				{Name: "db", Label: "Lock Store / Database", Type: "text", Mandatory: true, Description: "Connection name in <databases> backing the lock (Redis, etcd, Postgres, MSSQL, MySQL, SQLite, Oracle)"},
				{Name: "key", Label: "Lock Key", Type: "text", Mandatory: true, Description: "Logical resource lock key (supports {{Variables}}, e.g. etl:orders:{{RunDate}})"},
				{Name: "timeout", Label: "Acquire Timeout", Type: "text", Mandatory: false, Default: "30s", Description: "Maximum time to wait to acquire the lock before failing (e.g. 30s, 2m)"},
				{Name: "ttl", Label: "Lock Lease TTL", Type: "text", Mandatory: false, Default: "5m", Description: "Lease time-to-live for distributed lock expiration (e.g. 1m, 5m)"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Human-readable description of this lock scope"},
			},
			DefaultXML: `<lock id="ExclusiveLoadLock" db="lock_db" key="etl:daily_load" timeout="30s" ttl="5m"></lock>`,
		},

		// 3. Database & SQL Operations
		{
			Type:        "sql",
			Tag:         "sql",
			Name:        "SQL Query / Command",
			Category:    "Database & SQL",
			Description: "Executes a SQL statement or query with variable binding and optional result mapping.",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "Raw SQL query or DDL command. Variable interpolation e.g. {{TableName}} supported.",
			Fields: append([]ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID"},
				{Name: "db", Label: "Database Connection", Type: "text", Mandatory: true, Description: "Connection name declared in <databases>"},
				{Name: "input_variable", Label: "Input Query Variable", Type: "text", Mandatory: false, Description: "Optional variable providing SQL query text dynamically"},
				{Name: "output_variable", Label: "Output Variable", Type: "text", Mandatory: false, Description: "Variable name receiving query result or affected row count"},
				{Name: "timeout", Label: "Timeout Duration", Type: "text", Mandatory: false, Description: "Statement execution timeout duration (e.g. 30s, 45m)"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Human-readable description of this SQL step"},
			}, retryPolicyFields()...),
			DefaultXML: `<sql id="LoadSummary" db="local_sqlite" output_variable="RecordCount">
SELECT count(*) FROM raw_records;
</sql>`,
		},
		{
			Type:        "sql_bulk",
			Tag:         "sql_bulk",
			Name:        "SQL Bulk Insert / Copy",
			Category:    "Database & SQL",
			Description: "High-performance bulk stream copy of rows from a source SQL query directly into a destination table (including HDFS-staged Hive/Impala loads).",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "Source extraction SQL query that pipes rows directly into the destination table.",
			Fields: append([]ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID"},
				{Name: "db", Label: "Source Database", Type: "text", Mandatory: true, Description: "Source database connection handle declared in <databases>"},
				{Name: "target_table", Label: "Target Table", Type: "text", Mandatory: true, Description: "Destination table name receiving bulk inserts"},
				{Name: "target_db", Label: "Target Database", Type: "text", Mandatory: false, Description: "Destination database connection handle (defaults to source db)"},
				{Name: "batch_size", Label: "Batch Size", Type: "int", Mandatory: false, Default: "10000", Description: "Number of rows committed per network chunk"},
				{Name: "input_variable", Label: "Input Query Variable", Type: "text", Mandatory: false, Description: "Optional variable supplying source SQL query string"},
				{Name: "output_variable", Label: "Output Variable", Type: "text", Mandatory: false, Description: "Stores total number of rows streamed to destination"},
				{Name: "stage_store", Label: "HDFS Stage Store", Type: "text", Mandatory: false, Description: "Registered hdfs/webhdfs connection for HDFS-staged Hive/Impala LOAD DATA INPATH"},
				{Name: "stage_prefix", Label: "HDFS Stage Prefix", Type: "text", Mandatory: false, Default: "/tmp/flow_stage", Description: "HDFS directory prefix for temporary staged files"},
				{Name: "stage_format", Label: "HDFS Stage Format", Type: "select", Mandatory: false, Default: "tsv", Options: []string{"tsv", "csv"}, Description: "Delimited file format for HDFS staging (tsv or csv)"},
				{Name: "tablock", Label: "Table Lock (MSSQL)", Type: "bool", Mandatory: false, Default: "true", Options: []string{"true", "false"}, Description: "(SQL Server) Acquires table-level lock for minimal transaction logging"},
				{Name: "check_constraints", Label: "Check Constraints", Type: "bool", Mandatory: false, Default: "false", Options: []string{"true", "false"}, Description: "(SQL Server) Validates foreign keys/check constraints during bulk load"},
				{Name: "fire_triggers", Label: "Fire Triggers", Type: "bool", Mandatory: false, Default: "false", Options: []string{"true", "false"}, Description: "(SQL Server) Fires insert triggers on target table during bulk load"},
				{Name: "keep_nulls", Label: "Keep Nulls", Type: "bool", Mandatory: false, Default: "false", Options: []string{"true", "false"}, Description: "(SQL Server) Preserves incoming NULLs instead of applying default constraints"},
				{Name: "timeout", Label: "Timeout Duration", Type: "text", Mandatory: false, Description: "Bulk copy operation timeout duration (e.g. 10m, 1h)"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Human-readable description of bulk stream copy"},
			}, retryPolicyFields()...),
			DefaultXML: `<sql_bulk id="BulkInsertRecords" db="source_db" target_db="dest_db" target_table="customers" batch_size="10000" tablock="true" output_variable="RowsCopied">
SELECT id, name, email FROM raw_customers;
</sql_bulk>`,
		},

		// 4. Key-Value & Cache Operations
		{
			Type:        "kv",
			Tag:         "kv",
			Name:        "Key-Value Store",
			Category:    "Key-Value & Cache",
			Description: "Executes atomic key-value operations (get, put/set, delete/del, scan/list) against embedded (bbolt, BadgerDB) or remote (Redis, etcd) databases.",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "Optional inline DSL commands (e.g. SET mykey 'myval' or GET mykey). Overrides op/key/value attributes if provided.",
			Fields: append([]ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID for execution tracking"},
				{Name: "db", Label: "KV Connection", Type: "text", Mandatory: true, Description: "Database connection name configured with a KV driver (bbolt, badger, redis, etcd)"},
				{Name: "op", Label: "Operation", Type: "select", Mandatory: false, Default: "get", Options: []string{"get", "put", "delete", "scan"}, Description: "Atomic operation: 'get' (read), 'put' (write), 'delete' (remove), 'scan' (range list)"},
				{Name: "bucket", Label: "Bucket / Keyspace", Type: "text", Mandatory: false, Default: "default", Description: "Bucket name (bbolt/BadgerDB) or key prefix namespace (Redis/etcd)"},
				{Name: "key", Label: "Key", Type: "text", Mandatory: false, Description: "Target record key (supports {{VarName}})"},
				{Name: "value", Label: "Value", Type: "text", Mandatory: false, Description: "Value payload for write operations (supports JSON, strings, {{VarName}})"},
				{Name: "input_variable", Label: "Input DSL Variable", Type: "text", Mandatory: false, Description: "Optional variable containing dynamic command DSL text"},
				{Name: "output_variable", Label: "Output Variable", Type: "text", Mandatory: false, Description: "Variable name receiving retrieved value or execution output"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Human-readable description of this KV operation"},
			}, retryPolicyFields()...),
			DefaultXML: `<kv id="CacheToken" db="kv_store" op="put" bucket="auth" key="jwt" value="{{NewToken}}" />`,
		},
		{
			Type:        "kv_bulk",
			Tag:         "kv_bulk",
			Name:        "KV Bulk Operations",
			Category:    "Key-Value & Cache",
			Description: "Streams bulk SQL records into KV buckets or exports KV buckets into SQL tables.",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "Optional source SQL query when streaming from SQL into a KV store.",
			Fields: append([]ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID"},
				{Name: "db", Label: "Source Connection", Type: "text", Mandatory: true, Description: "Source SQL or KV connection handle"},
				{Name: "target_db", Label: "Target Connection", Type: "text", Mandatory: false, Description: "Destination KV or SQL connection handle"},
				{Name: "bucket", Label: "Source Bucket", Type: "text", Mandatory: false, Default: "default", Description: "Source bucket or key prefix"},
				{Name: "target_bucket", Label: "Target Bucket", Type: "text", Mandatory: false, Description: "Destination KV bucket or prefix"},
				{Name: "target_table", Label: "Target SQL Table", Type: "text", Mandatory: false, Description: "Destination SQL table for KV-to-SQL bulk export"},
				{Name: "batch_size", Label: "Batch Size", Type: "int", Mandatory: false, Default: "10000", Description: "Number of records committed per batch"},
				{Name: "input_variable", Label: "Input Query Variable", Type: "text", Mandatory: false, Description: "Variable containing source extraction SQL query string"},
				{Name: "output_variable", Label: "Output Variable", Type: "text", Mandatory: false, Description: "Variable receiving count of written records"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Description of the bulk KV step"},
			}, retryPolicyFields()...),
			DefaultXML: `<kv_bulk id="BulkCache" db="local_sqlite" target_db="kv_store" target_bucket="lookup" batch_size="1000" output_variable="CachedRows">
SELECT id, name FROM raw_items;
</kv_bulk>`,
		},

		// 5. Template & Transformation
		{
			Type:        "template",
			Tag:         "template",
			Name:        "Template Generator",
			Category:    "Template & Transform",
			Description: "Renders text, SQL queries, or configurations using Go text/template with custom pipeline helpers.",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "Template content. Access variables via {{.VarName}} and built-in functions.",
			Fields: []ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID"},
				{Name: "output_variable", Label: "Output Variable", Type: "text", Mandatory: false, Description: "Variable name receiving rendered string output"},
				{Name: "file", Label: "Source Template File", Type: "text", Mandatory: false, Description: "External template file path"},
				{Name: "name", Label: "Template Name", Type: "text", Mandatory: false, Description: "Optional template identifier during parsing"},
				{Name: "engine", Label: "Template Engine", Type: "select", Mandatory: false, Default: "text", Options: []string{"text", "html"}, Description: "Template engine (defaults to text)"},
				{Name: "mode", Label: "Logging Mode", Type: "select", Mandatory: false, Default: "text", Options: []string{"text", "summary"}, Description: "Output logging mode: text or summary"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Human-readable description of this template step"},
			},
			DefaultXML: `<template id="RenderConfig" output_variable="GeneratedReport">
Report Date: {{.Date}}
Total Records: {{.RecordCount}}
Status: {{.Status}}
</template>`,
		},
		{
			Type:        "template_html",
			Tag:         "template_html",
			Name:        "HTML Template",
			Category:    "Template & Transform",
			Description: "Safely renders contextual HTML templates with automatic escaping for reports and emails.",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "HTML template body with Go html/template syntax.",
			Fields:      htmlTemplateFields(),
			DefaultXML: `<template_html id="GenerateReportHTML" output_variable="ReportHTML">
<![CDATA[
<html>
<body>
    <h1>ETL Execution Report</h1>
    <p>Run Time: {{.Timestamp}}</p>
</body>
</html>
]]>
</template_html>`,
		},
		{
			Type:        "html_template",
			Tag:         "html_template",
			Name:        "HTML Template (Alias)",
			Category:    "Template & Transform",
			Description: "Safely renders contextual HTML templates with automatic escaping for reports and emails (alias for template_html).",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "HTML template body with Go html/template syntax.",
			Fields:      htmlTemplateFields(),
			DefaultXML: `<html_template id="GenerateReportHTML" output_variable="ReportHTML">
<![CDATA[
<html>
<body>
    <h1>ETL Execution Report</h1>
    <p>Run Time: {{.Timestamp}}</p>
</body>
</html>
]]>
</html_template>`,
		},

		// 6. File & Storage Operations
		{
			Type:        "file_read",
			Tag:         "file_read",
			Name:        "Read File",
			Category:    "File & Storage",
			Description: "Reads file contents from disk into a pipeline variable.",
			Section:     "flow",
			HasContent:  false,
			Fields: []ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID for logging and orchestration"},
				{Name: "path", Label: "File Path", Type: "text", Mandatory: true, Description: "Path to input file on disk (alias file, supports {{Variables}})"},
				{Name: "output_variable", Label: "Output Variable", Type: "text", Mandatory: true, Description: "Variable name receiving file contents"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Step explanation displayed in logs and flowcharts"},
			},
			DefaultXML: `<file_read id="ReadPayload" path="./data/input.json" output_variable="PayloadText" />`,
		},
		{
			Type:        "file_save",
			Tag:         "file_save",
			Name:        "Save File",
			Category:    "File & Storage",
			Description: "Writes variable text, bytes, or inline content to a file on disk.",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "Inline text payload to write if input_variable is not specified.",
			Fields: []ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID for logging and orchestration"},
				{Name: "path", Label: "File Path", Type: "text", Mandatory: true, Description: "Destination file path on disk (alias file, supports {{Variables}})"},
				{Name: "input_variable", Label: "Input Variable", Type: "text", Mandatory: false, Description: "Variable containing text payload to write"},
				{Name: "append", Label: "Append Mode", Type: "select", Mandatory: false, Default: "false", Options: []string{"false", "true"}, Description: "Appends to existing file when true; overwrites when false"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Step explanation displayed in logs and flowcharts"},
			},
			DefaultXML: `<file_save id="SaveOutput" path="./output/result.csv" input_variable="CsvContent" append="false" />`,
		},
		{
			Type:        "excel_read",
			Tag:         "excel_read",
			Name:        "Excel Read (.xlsx)",
			Category:    "File & Storage",
			Description: "Parses Excel worksheets into structured pipeline rows and variables.",
			Section:     "flow",
			HasContent:  false,
			Fields: []ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID for logging and orchestration"},
				{Name: "file", Label: "Excel File Path", Type: "text", Mandatory: true, Description: "Path to .xlsx file on disk (supports {{Variables}})"},
				{Name: "sheet", Label: "Sheet Name", Type: "text", Mandatory: false, Default: "Sheet1", Description: "Target worksheet name to read (defaults to first sheet)"},
				{Name: "header", Label: "Has Header Row", Type: "select", Mandatory: false, Default: "true", Options: []string{"true", "false"}, Description: "Whether first row contains column header keys for JSON objects"},
				{Name: "output_variable", Label: "Output Variable", Type: "text", Mandatory: true, Description: "Variable name receiving extracted rows as a JSON array string"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Step explanation displayed in logs and flowcharts"},
			},
			DefaultXML: `<excel_read id="ReadAccounts" file="./spreadsheets/Accounts.xlsx" sheet="Sheet1" header="true" output_variable="AccountList" />`,
		},
		{
			Type:        "excel_write",
			Tag:         "excel_write",
			Name:        "Excel Write (.xlsx)",
			Category:    "File & Storage",
			Description: "Exports SQL query results into styled multi-tab Excel spreadsheets.",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "SQL query to extract rows for the worksheet (e.g. SELECT * FROM customers).",
			Fields: []ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID for logging and orchestration"},
				{Name: "file", Label: "Target Excel File", Type: "text", Mandatory: true, Description: "Path to write destination .xlsx file"},
				{Name: "sheet", Label: "Sheet Name", Type: "text", Mandatory: false, Default: "Sheet1", Description: "Target worksheet name to write (defaults to Sheet1)"},
				{Name: "db", Label: "Database Connection", Type: "text", Mandatory: true, Description: "Database connection name executing source export query"},
				{Name: "input_variable", Label: "Input Query Variable", Type: "text", Mandatory: false, Description: "Optional variable containing the SQL query to execute"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Step explanation displayed in logs and flowcharts"},
			},
			DefaultXML: `<excel_write id="ExportSales" file="./reports/Sales.xlsx" sheet="Summary" db="local_sqlite">
SELECT date, product, revenue FROM sales_data;
</excel_write>`,
		},

		// 7. Structured Data Extraction
		{
			Type:        "json_path",
			Tag:         "json_path",
			Name:        "JSON Path Extraction",
			Category:    "Data Extraction",
			Description: "Queries JSON strings or documents using JSONPath expressions.",
			Section:     "flow",
			HasContent:  false,
			Fields: []ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID for logging and orchestration"},
				{Name: "input_variable", Label: "Input JSON Variable", Type: "text", Mandatory: false, Description: "Variable holding raw JSON string (required if file is omitted)"},
				{Name: "path", Label: "JSONPath Expression", Type: "text", Mandatory: true, Description: "JSONPath expression (alias jsonpath, e.g. $.items[*].id)"},
				{Name: "output_variable", Label: "Output Variable", Type: "text", Mandatory: true, Description: "Variable receiving extracted results"},
				{Name: "mode", Label: "Output Mode", Type: "select", Mandatory: false, Default: "value", Options: []string{"value", "json", "json_array"}, Description: "Output format: value (scalar/joined text), json (single object), json_array"},
				{Name: "file", Label: "Source File Path", Type: "text", Mandatory: false, Description: "Optional path to JSON file on disk instead of input_variable"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Step explanation displayed in logs and flowcharts"},
			},
			DefaultXML: `<json_path id="ExtractItems" input_variable="ApiResponse" path="$.items[*].id" output_variable="ItemIDs" mode="json_array" />`,
		},
		{
			Type:        "yaml_path",
			Tag:         "yaml_path",
			Name:        "YAML Path Extraction",
			Category:    "Data Extraction",
			Description: "Extracts scalar or complex structures from YAML strings and manifests.",
			Section:     "flow",
			HasContent:  false,
			Fields: []ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID for logging and orchestration"},
				{Name: "input_variable", Label: "Input YAML Variable", Type: "text", Mandatory: false, Description: "Variable holding raw YAML string (required if file is omitted)"},
				{Name: "path", Label: "Path Expression", Type: "text", Mandatory: true, Description: "YAML path expression (alias yamlpath, e.g. $.spec.replicas)"},
				{Name: "output_variable", Label: "Output Variable", Type: "text", Mandatory: true, Description: "Variable receiving path evaluation results"},
				{Name: "mode", Label: "Output Mode", Type: "select", Mandatory: false, Default: "value", Options: []string{"value", "json", "json_array", "yaml"}, Description: "Output format: value, json, json_array, yaml"},
				{Name: "file", Label: "Source File Path", Type: "text", Mandatory: false, Description: "Optional path to YAML file on disk instead of input_variable"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Step explanation displayed in logs and flowcharts"},
			},
			DefaultXML: `<yaml_path id="ExtractK8sConfig" input_variable="ManifestYaml" path="$.spec.replicas" output_variable="ReplicaCount" />`,
		},
		{
			Type:        "xml_xpath",
			Tag:         "xml_xpath",
			Name:        "XML XPath Extraction",
			Category:    "Data Extraction",
			Description: "Evaluates XPath expressions against XML documents.",
			Section:     "flow",
			HasContent:  false,
			Fields:      xmlPathFields("Output format: text (joined text), xml (raw tags), json_array"),
			DefaultXML:  `<xml_xpath id="ExtractTitles" input_variable="XmlCatalog" xpath="//book/title/text()" output_variable="BookTitles" mode="text" />`,
		},
		{
			Type:        "xml_path",
			Tag:         "xml_xpath",
			Name:        "XML Path Extraction",
			Category:    "Data Extraction",
			Description: "Evaluates XPath expressions against XML documents (alias for xml_xpath).",
			Section:     "flow",
			HasContent:  false,
			Fields:      xmlPathFields("Output format: text, xml, json_array"),
			DefaultXML:  `<xml_xpath id="ExtractTitles" input_variable="XmlCatalog" xpath="//book/title/text()" output_variable="BookTitles" mode="text" />`,
		},

		// 8. Quality Gates & Assertions
		{
			Type:        "assert",
			Tag:         "assert",
			Name:        "Assertion Check",
			Category:    "Quality & Validation",
			Description: "Enforces data quality rules and halts, warns, or sets a failure variable if a check fails.",
			Section:     "preflight",
			HasContent:  false,
			Fields: []ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID for logging and orchestration"},
				{Name: "input_variable", Label: "Input Variable to Evaluate", Type: "text", Mandatory: true, Description: "Variable name in pipeline registry to test (e.g. ENV, RECORD_COUNT)"},
				{Name: "equals", Label: "Expected Value", Type: "text", Mandatory: false, Description: "Expected comparison value (alias value)"},
				{Name: "operator", Label: "Comparison Operator", Type: "select", Mandatory: false, Default: "==", Options: []string{"==", "!=", ">", ">=", "<", "<=", "contains", "regex"}, Description: "Comparison operator (defaults to ==)"},
				{Name: "message", Label: "Failure Message", Type: "text", Mandatory: false, Description: "Custom error or warning message logged when assertion fails"},
				{Name: "on_failure", Label: "On Failure Action", Type: "select", Mandatory: false, Default: "halt", Options: []string{"halt", "warn", "continue", "set_var"}, Description: "halt stops execution; warn/continue logs warning and proceeds; set_var sets output_variable"},
				{Name: "output_variable", Label: "Failure Flag Variable", Type: "text", Mandatory: false, Description: "Optional variable name set when assertion fails"},
				{Name: "fail_val", Label: "Failure Flag Value", Type: "text", Mandatory: false, Default: "true", Description: "Value assigned to output_variable on failure (defaults to true)"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Step explanation displayed in logs and flowcharts"},
			},
			DefaultXML: `<assert id="CheckEnv" input_variable="ENV" equals="production" message="Pipeline must run in production!" on_failure="halt" />`,
		},

		// 9. Integration & Web Services
		{
			Type:        "http_client",
			Tag:         "http_client",
			Name:        "HTTP / REST Client",
			Category:    "Integration & Web",
			Description: "Executes HTTP GET/POST/PUT/DELETE requests with headers, TLS/proxy controls, and response variable capture.",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "Request body content (for POST/PUT). Supports JSON and variable interpolation.",
			Fields: append([]ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID for logging and orchestration"},
				{Name: "uri", Label: "Endpoint URI", Type: "text", Mandatory: true, Description: "Target endpoint URI (alias url, supports {{Variables}} & query params)"},
				{Name: "url", Label: "Endpoint URL (Alias)", Type: "text", Mandatory: false, Description: "Optional alias for uri"},
				{Name: "method", Label: "HTTP Method", Type: "select", Mandatory: true, Default: "GET", Options: []string{"GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS"}, Description: "HTTP request verb"},
				{Name: "headers", Label: "Request Headers", Type: "text", Mandatory: false, Description: `Custom headers: Header: Value, Header2: Value2`},
				{Name: "content_type", Label: "Content-Type", Type: "text", Mandatory: false, Description: "Shortcut for Content-Type header (e.g. application/json, text/xml)"},
				{Name: "data", Label: "Request Data", Type: "text", Mandatory: false, Description: "Optional inline payload attribute (overrides body)"},
				{Name: "output_variable", Label: "Response Variable", Type: "text", Mandatory: false, Description: "Variable name receiving the response body text"},
				{Name: "status_code_var", Label: "Status Code Variable", Type: "text", Mandatory: false, Description: "Variable name receiving integer HTTP status code (e.g. 200, 404)"},
				{Name: "timeout", Label: "Timeout Duration", Type: "text", Mandatory: false, Description: "Total request timeout duration (e.g. 10s, 30s, 2m)"},
				{Name: "proxy", Label: "HTTP Proxy URL", Type: "text", Mandatory: false, Description: "Proxy URL (e.g. http://proxy.internal:8080)"},
				{Name: "tls_insecure_skip_verify", Label: "Skip TLS Verify", Type: "select", Mandatory: false, Default: "false", Options: []string{"false", "true"}, Description: "Disable SSL/TLS certificate validation checks"},
				{Name: "follow_redirects", Label: "Follow Redirects", Type: "select", Mandatory: false, Default: "true", Options: []string{"true", "false"}, Description: "Follow HTTP 3xx redirect responses automatically"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Step explanation displayed in logs and flowcharts"},
			}, retryPolicyFields()...),
			DefaultXML: `<http_client id="FetchRemoteData" uri="https://api.example.com/data" method="GET" output_variable="ApiResponse" />`,
		},
		{
			Type:        "kafka",
			Tag:         "kafka",
			Name:        "Kafka Read / Write",
			Category:    "Integration & Web",
			Description: "Reads or writes bounded Kafka messages from variables or database-backed SQL data.",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "For database write operations, provide a SELECT query. Variable writes use input_variable and variable reads use output_variable.",
			Fields: append([]ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: false, Description: "Optional unique step ID"},
				{Name: "operation", Label: "Operation", Type: "select", Mandatory: true, Default: "write", Options: []string{"read", "write"}, Description: "Kafka read or write operation"},
				{Name: "brokers", Label: "Broker Addresses", Type: "text", Mandatory: true, Description: "Comma-separated Kafka broker addresses; supports {{Variables}}"},
				{Name: "topic", Label: "Topic", Type: "text", Mandatory: true, Description: "Kafka topic name; supports {{Variables}}"},
				{Name: "group", Label: "Consumer Group", Type: "text", Mandatory: false, Description: "Consumer group for reads (required when commit_offsets is true; optional when false)"},
				{Name: "start_offset", Label: "Start Offset", Type: "select", Mandatory: false, Default: "", Options: []string{"", "earliest", "latest"}, Description: "Consumer start offset (earliest or latest)"},
				{Name: "commit_offsets", Label: "Commit Offsets", Type: "select", Mandatory: false, Default: "", Options: []string{"", "true", "false"}, Description: "Read only: commit consumed offsets on success (default true; set false for non-committing peeks or groupless reads)"},
				{Name: "input_variable", Label: "Input Variable", Type: "text", Mandatory: false, Description: "Variable payload for variable-backed writes"},
				{Name: "output_variable", Label: "Output Variable", Type: "text", Mandatory: false, Description: "Variable receiving messages for variable-backed reads"},
				{Name: "db", Label: "Database Connection", Type: "text", Mandatory: false, Description: "Registered database for Kafka-to-SQL reads or SQL-to-Kafka writes"},
				{Name: "target_table", Label: "Target Table", Type: "text", Mandatory: false, Description: "Required pre-existing table for database-backed reads"},
				{Name: "timeout", Label: "Timeout", Type: "text", Mandatory: false, Description: "Overall operation timeout (default 30s; expiry fails the node)"},
				{Name: "idle_timeout", Label: "Idle Timeout", Type: "text", Mandatory: false, Description: "Read only: clean empty-poll wait duration (<= timeout, e.g. 500ms, 2s) returning 0 messages when empty"},
				{Name: "max_messages", Label: "Maximum Messages", Type: "int", Mandatory: false, Default: "0", Description: "Maximum messages for a bounded read"},
				{Name: "max_message_bytes", Label: "Maximum Message Bytes", Type: "int", Mandatory: false, Default: "0", Description: "Maximum size of each message"},
				{Name: "max_batch_bytes", Label: "Maximum Batch Bytes", Type: "int", Mandatory: false, Default: "0", Description: "Maximum batch size"},
				{Name: "tls", Label: "Enable TLS", Type: "bool", Mandatory: false, Default: "false", Options: []string{"true", "false"}, Description: "Enable TLS transport"},
				{Name: "tls_ca_file", Label: "TLS CA File", Type: "text", Mandatory: false, Description: "CA certificate file"},
				{Name: "tls_cert_file", Label: "TLS Certificate File", Type: "text", Mandatory: false, Description: "Client certificate file"},
				{Name: "tls_key_file", Label: "TLS Key File", Type: "text", Mandatory: false, Description: "Client key file"},
				{Name: "tls_server_name", Label: "TLS Server Name", Type: "text", Mandatory: false, Description: "TLS server name override"},
				{Name: "sasl_mechanism", Label: "SASL Mechanism", Type: "text", Mandatory: false, Description: "SASL mechanism"},
				{Name: "sasl_username", Label: "SASL Username", Type: "text", Mandatory: false, Description: "SASL username (secrets should come from the registry)"},
				{Name: "sasl_password", Label: "SASL Password", Type: "text", Mandatory: false, Description: "SASL password (secrets should come from the registry)"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Human-readable Kafka step description"},
			}, retryPolicyFields()...),
			DefaultXML: `<kafka id="PublishEvent" operation="write" brokers="{{KafkaBrokers}}" topic="events" input_variable="EventPayload" />`,
		},

		// 10. Hadoop & Big Data Ecosystem
		{
			Type:        "hdfs",
			Tag:         "hdfs",
			Name:        "HDFS / WebHDFS Operation",
			Category:    "Hadoop & Big Data",
			Description: "Performs pure-Go HDFS / WebHDFS / Apache Knox filesystem operations (list, stat, mkdir, get, put, move, delete) with Kerberos/SPNEGO support.",
			Section:     "flow",
			HasContent:  false,
			Fields: append([]ComponentField{
				{Name: "id", Label: "Step ID", Type: "text", Mandatory: true, Description: "Unique step ID for logging and orchestration"},
				{Name: "db", Label: "HDFS Store Connection", Type: "text", Mandatory: true, Description: "Connection name in <databases> with driver hdfs, webhdfs, swebhdfs, or httpfs"},
				{Name: "op", Label: "Operation", Type: "select", Mandatory: true, Default: "list", Options: []string{"list", "stat", "mkdir", "get", "put", "move", "delete"}, Description: "Filesystem operation: list, stat, mkdir, get (download), put (upload), move, delete"},
				{Name: "remote_path", Label: "Remote HDFS Path", Type: "text", Mandatory: true, Description: "Target HDFS path (supports {{Variables}}, e.g. /staging/{{RunDate}}/orders.csv)"},
				{Name: "local_path", Label: "Local File Path", Type: "text", Mandatory: false, Description: "Local file path for get/put operations (confined to workDir when enabled)"},
				{Name: "dest_path", Label: "Destination HDFS Path", Type: "text", Mandatory: false, Description: "Destination HDFS path for move/rename operations"},
				{Name: "overwrite", Label: "Overwrite Existing", Type: "select", Mandatory: false, Default: "false", Options: []string{"false", "true"}, Description: "Overwrite destination file on put/get/move"},
				{Name: "recursive", Label: "Recursive", Type: "select", Mandatory: false, Default: "false", Options: []string{"false", "true"}, Description: "Apply delete or mkdir recursively"},
				{Name: "output_variable", Label: "Output Variable", Type: "text", Mandatory: false, Description: "Variable receiving JSON listing, stat metadata, or bytes transferred"},
				{Name: "timeout", Label: "Timeout Duration", Type: "text", Mandatory: false, Description: "Operation timeout duration (e.g. 2m, 10m)"},
				{Name: "description", Label: "Description", Type: "text", Mandatory: false, Description: "Human-readable description of this HDFS step"},
			}, retryPolicyFields()...),
			DefaultXML: `<hdfs id="UploadToHDFS" db="hdfs_web" op="put" local_path="exports/orders.csv" remote_path="/staging/orders.csv" overwrite="true" output_variable="UPLOADED_BYTES" />`,
		},
		{
			Type:        "hadoop_job",
			Tag:         "hadoop_job",
			Name:        "Hadoop Job (Livy / YARN)",
			Category:    "Hadoop & Big Data",
			Description: "Submits, polls, and cancels batch workloads on Hadoop clusters via Apache Livy (Spark) or YARN ResourceManager REST API.",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "Optional raw JSON request body (overrides structured file/class_name/args/conf attributes). Supports {{Variables}}.",
			Fields:      hadoopJobFields("livy", true),
			DefaultXML:  `<hadoop_job id="SparkDailyJob" engine="livy" url="http://livy.internal:8998" file="hdfs:///apps/spark/etl.jar" class_name="com.acme.DailyETL" queue="etl_batch" wait="true" poll_interval="5s" timeout="45m" job_id_var="JOB_ID" output_variable="JOB_STATUS" />`,
		},
		{
			Type:        "livy",
			Tag:         "livy",
			Name:        "Apache Livy Spark Batch",
			Category:    "Hadoop & Big Data",
			Description: "Dedicated Apache Livy Spark batch submission node (alias for <hadoop_job engine=\"livy\">) for Scala/Java JAR and PySpark jobs.",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "Optional raw Livy /batches JSON body (for jars, pyFiles, driverMemory, numExecutors, etc.). Supports {{Variables}}.",
			Fields:      hadoopJobFields("livy", false),
			DefaultXML:  `<livy id="PySparkFeatures" url="https://livy.corp.local:8998" file="hdfs:///apps/pyspark/build_features.py" args='["--date","{{RunDate}}"]' queue="etl_batch" wait="true" poll_interval="5s" timeout="1h" job_id_var="LIVY_BATCH_ID" output_variable="LIVY_RESULT" />`,
		},
		{
			Type:        "yarn_job",
			Tag:         "yarn_job",
			Name:        "YARN Application Job",
			Category:    "Hadoop & Big Data",
			Description: "Dedicated YARN ResourceManager REST API submission node (alias for <hadoop_job engine=\"yarn\">) for MapReduce and custom YARN apps.",
			Section:     "flow",
			HasContent:  true,
			ContentHelp: "YARN application submission JSON payload (wrap in <![CDATA[ ... ]]>). application-id, queue, and application-name are auto-populated if omitted.",
			Fields:      hadoopJobFields("yarn", false),
			DefaultXML: `<yarn_job id="YarnCompaction" url="http://rm.internal:8088" queue="etl_batch" job_name="nightly_compaction" wait="true" poll_interval="5s" timeout="30m" job_id_var="YARN_APP_ID" output_variable="YARN_STATUS">
<![CDATA[
{
  "application-type": "MAPREDUCE",
  "resource": { "memory": 2048, "vCores": 2 },
  "am-container-spec": {
    "commands": { "command": "hadoop jar /opt/jobs/compact.jar /warehouse/raw /warehouse/compacted" }
  }
}
]]>
</yarn_job>`,
		},
	}

	categories := []string{
		"Pipeline Setup",
		"Control Flow",
		"Database & SQL",
		"Key-Value & Cache",
		"Hadoop & Big Data",
		"Template & Transform",
		"File & Storage",
		"Data Extraction",
		"Quality & Validation",
		"Integration & Web",
	}

	return &ComponentCatalog{
		Components: components,
		Categories: categories,
	}
}

// GetComponentByType finds a component in the catalog by its type key.
func (c *ComponentCatalog) GetComponentByType(nodeType string) *ComponentMeta {
	for i := range c.Components {
		if c.Components[i].Type == nodeType {
			return &c.Components[i]
		}
	}
	return nil
}
