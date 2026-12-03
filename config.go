// Package flow provides a high-performance, modular, and embeddable data pipeline
// orchestration and stream ETL library for Go. It allows developers to programmatically
// load, validate, and execute complex pipeline AST nodes (such as loops, parallel batches,
// and dynamic SQL/Go scripts) from XML configuration files.
package flow

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html/charset"
)

// VariableConfig represents an individual environment variable loaded from XML.
type VariableConfig struct {
	Name  string // Name of the variable
	Type  string // Type of the variable (e.g. string, int, bool, float)
	Value string // Value of the variable as a raw string
}

// DatabaseConfig represents a database connection setup defined in the XML.
type DatabaseConfig struct {
	Name             string        // Unique identifier for the database
	Driver           string        // Database driver name (e.g. postgres, mysql, sqlite)
	ConnectionString string        // Driver-specific connection string
	MaxOpenConns     int           // Maximum concurrent open connections in the pool
	MaxIdleConns     int           // Maximum idle connections to retain in the pool
	ConnMaxLifetime  time.Duration // Maximum lifetime of a connection before it is recycled
	ConnMaxIdleTime  time.Duration // Maximum amount of time a connection may be idle before being closed
	Workload         string        // Optional workload profile for tuning defaults (e.g. oltp, bulk, analytics, batch)
}

// RetryPolicy configures node-level retry and backoff behavior on transient failures.
type RetryPolicy struct {
	Retries       int    `xml:"retries,attr"`
	RetryDelay    string `xml:"retry_delay,attr"`
	RetryBackoff  string `xml:"retry_backoff,attr"`   // "fixed", "linear", "exponential" (default)
	RetryMaxDelay string `xml:"retry_max_delay,attr"`
	RetryOn       string `xml:"retry_on,attr"`        // comma-separated ErrorClass values
}

func applyRetryAttr(p *RetryPolicy, attrName, attrVal string) bool {
	switch attrName {
	case "retries":
		if n, err := strconv.Atoi(strings.TrimSpace(attrVal)); err == nil && n >= 0 {
			p.Retries = n
		}
		return true
	case "retry_delay":
		p.RetryDelay = attrVal
		return true
	case "retry_backoff":
		p.RetryBackoff = strings.ToLower(strings.TrimSpace(attrVal))
		return true
	case "retry_max_delay":
		p.RetryMaxDelay = attrVal
		return true
	case "retry_on":
		p.RetryOn = attrVal
		return true
	default:
		return false
	}
}

// ScriptItem represents an executable script payload (such as Go, Lua, Shell, or .NET script) with metadata.
type ScriptItem struct {
	ID               string // Unique identifier of the script
	Language         string // Language identifier (e.g. go, lua, shell, pwsh)
	DBName           string // Target database identifier for SQL queries
	TargetDB         string // Destination database identifier for streaming ETL
	TargetTable      string // Destination table name for streaming ETL
	BatchSize        int    // Maximum rows loaded per batch
	FilePath         string // Path to an external script file to load and execute
	VarName          string // Input environment variable to pull script code from dynamically
	OutputVar        string // Environment variable to store the command's outputs or logs into
	Code             string // Inner script text/payload
	Tablock          bool   // Acquire table lock for minimal logging on SQL Server
	CheckConstraints bool   // Evaluate constraints during MSSQL bulk insert
	FireTriggers     bool   // Execute target table triggers during MSSQL bulk insert
	KeepNulls        bool   // Preserve explicit NULL values during MSSQL bulk insert
	RetryPolicy
}
type SQLElement struct {
	ID        string // Unique identifier of the script
	DBName    string // Target database identifier for SQL queries
	VarName   string // Input environment variable to pull script code from dynamically
	OutputVar string // Environment variable to store the command's outputs or logs into
	Code      string // Inner script text/payload
	Timeout   string // Optional execution timeout duration (e.g. 30s, 45m)
	RetryPolicy
}
type SQLBulkElement struct {
	ID               string // Unique identifier of the script
	DBName           string // Target database identifier for SQL queries
	TargetDB         string // Destination database identifier for streaming ETL
	TargetTable      string // Destination table name for streaming ETL
	BatchSize        int    // Maximum rows loaded per batch
	VarName          string // Input environment variable to pull script code from dynamically
	OutputVar        string // Environment variable to store the command's outputs or logs into
	Code             string // Inner script text/payload
	Tablock          bool   // Acquire table lock for minimal logging on SQL Server
	CheckConstraints bool   // Evaluate constraints during MSSQL bulk insert
	FireTriggers     bool   // Execute target table triggers during MSSQL bulk insert
	KeepNulls        bool   // Preserve explicit NULL values during MSSQL bulk insert
	Timeout          string // Optional execution timeout duration (e.g. 10m, 1h)
	StageStore       string // Optional registered HDFS/WebHDFS store for Hive/Impala staged bulk loads
	StagePrefix      string // Optional HDFS staging directory prefix (default "/tmp/flow_stage")
	StageFormat      string // Optional staging file format: "tsv" (default) or "csv"
	RetryPolicy
}

// NodeKind represents the structural type of a PipelineNode.
type NodeKind int

const (
	// NodeScript represents a leaf script execution step.
	NodeScript NodeKind = iota
	// NodeGroup represents a simple sequence container of nodes.
	NodeGroup
	// NodeIf represents a conditional branching sequence.
	NodeIf
	// NodeForEach represents an iterative driver loop.
	NodeForEach
	// NodeParallel represents a concurrent block container.
	NodeParallel
	// NodeWhile represents a condition-controlled iteration loop.
	NodeWhile
	// NodeHTTPClient represents an HTTP client execution step.
	NodeHTTPClient // Added NodeHTTPClient enum
	// NodeTemplate represents a template inclusion step.
	NodeTemplate     // New enum item
	NodeHtmlTemplate // New enum item for HTML template inclusion step
	// NodeFileSave represents a file save operation step.
	NodeFileSave // New enum item for file save operation
	// NodeFileRead represents a file read operation step.
	NodeFileRead   // New enum item for file read operation
	NodeExcelRead  // New enum item for Excel read operation
	NodeExcelWrite // New enum item for Excel write operation
	NodeXMLXPath   // New enum item for XML XPath extraction
	NodeJSONPath   // New enum item for JSON path extraction
	NodeYAMLPath   // New enum item for YAML path extraction
	NodeSQL        // New enum item for standard SQL execution
	NodeSQLBulk    // New enum item for bulk SQL execution
	NodeAssert     // New enum item for assert operation
	NodeKV         // New enum item for key-value store operations
	NodeKVBulk     // New enum item for bulk key-value store operations
	NodeLock       // Distributed mutual-exclusion lock container
	NodeHDFS       // HDFS / WebHDFS distributed filesystem operation
	NodeHadoopJob  // YARN / Apache Livy Hadoop job submission node
)

// PipelineNode is an AST node in the pipeline execution tree.
type PipelineNode struct {
	Kind          NodeKind             // Struct/flow type of the node
	MaxThreads    int                  // Concurrency limit (only used for NodeParallel)
	MaxIterations int                  // Infinite loop safety limit (only used for NodeWhile)
	Script        *ScriptItem          // Leaf script item payload (only used for NodeScript)
	HTTPClient    *HTTPClientElement   // Added HTTP payload
	GroupID       string               // Structural/group name or ID
	IfVar         string               // Condition driver variable name
	IfEquals      string               // Expected variable value to match
	ForEachScript *ScriptItem          // Iterator driver script config (only used for NodeForEach)
	Children      []PipelineNode       // List of sequential child execution steps
	ElseNodes     []PipelineNode       // Else branching steps (only used for NodeIf)
	Transaction   bool                 // Start transaction for this group
	Session       bool                 // Pin a single database connection (*sql.Conn) for this group
	DBName        string               // Database name for the transaction
	Timeout       string               // Optional transaction/node timeout
	Buffer        bool                 // Opt-in in-memory buffering for NodeForEach
	Template      *TemplateElement     // New payload field for template inclusion step
	FileSave      *FileSaveElement     // New payload field for file save operation
	FileRead      *FileReadElement     // New payload field for file read operation
	ExcelRead     *ExcelReadElement    // New payload field for Excel read operation
	ExcelWrite    *ExcelWriteElement   // New payload field for Excel write operation
	XmlXPath      *XmlXPathElement     // New payload field for XML XPath extraction
	JsonPath      *JsonPathElement     // New payload field for JSON path extraction
	HtmlTemplate  *HtmlTemplateElement // New payload field for HTML template inclusion step
	YamlPath      *YamlPathElement     // New payload field for YAML path extraction
	Assert        *AssertElement       // New enum item for assert operation
	SQL           *SQLElement          // New payload field for standard SQL execution
	SQLBulk       *SQLBulkElement      // New payload field for bulk SQL execution
	KV            *KVElement           // New payload field for key-value store operations
	KVBulk        *KVBulkElement       // New payload field for bulk key-value store operations
	Lock          *LockElement         // Distributed lock container payload
	HDFS          *HDFSElement         // HDFS / WebHDFS operation payload
	HadoopJob     *HadoopJobElement    // YARN / Apache Livy job payload
}

// HDFSElement represents an <hdfs> filesystem step (list, get, put, mkdir, delete, move, stat).
type HDFSElement struct {
	ID         string
	DBName     string
	Op         string // "list", "get", "put", "mkdir", "delete", "move", "stat"
	RemotePath string
	DestPath   string // Destination path for "move"/"rename"
	LocalPath  string // Local file path for "get"/"put" (confined by workDir)
	Overwrite  bool
	Recursive  bool
	OutputVar  string
	Timeout    string
	RetryPolicy
}

// HadoopJobElement represents a <hadoop_job> YARN ResourceManager or Apache Livy job submission step.
type HadoopJobElement struct {
	ID           string
	Engine       string // "livy" (default) or "yarn"
	URL          string // Base Livy or YARN ResourceManager URL
	Auth         string // "none", "basic", "kerberos" / "spnego"
	User         string
	Password     string
	SPN          string
	Keytab       string
	CCache       string
	Principal    string
	Realm        string
	Krb5Conf     string
	TLSInsecure  bool
	File         string // Application jar / pyFile (Livy)
	ClassName    string // Main class name (Livy)
	Args         string // JSON array or comma-separated args (Livy)
	Conf         string // JSON object of Spark/YARN conf properties
	Queue        string // YARN queue name
	JobName      string // Application / batch name
	Payload      string // Optional raw JSON body (inline chardata) overriding structured fields
	Wait         bool   // Poll until terminal state (default true)
	PollInterval string // Poll interval (default 3s)
	Timeout      string // Overall wait timeout (default 30m)
	OutputVar    string
	JobIDVar     string
	RetryPolicy
}

// LockElement represents a <lock> mutual-exclusion container node.
type LockElement struct {
	ID       string
	DBName   string
	Key      string
	Timeout  string
	TTL      string
	Children []PipelineNode
}
type KVElement struct {
	ID        string `xml:"id,attr"`
	DBName    string `xml:"db,attr"`
	Bucket    string `xml:"bucket,attr"`
	Op        string `xml:"op,attr"` // "get", "put", "delete", "scan"
	Key       string `xml:"key,attr"`
	Value     string `xml:"value,attr"`
	VarName   string `xml:"var,attr"`
	OutputVar string `xml:"output_var,attr"`
	Code      string `xml:",chardata"`
	RetryPolicy
}

type KVBulkElement struct {
	ID           string `xml:"id,attr"`
	DBName       string `xml:"db,attr"`        // Source DB
	TargetDB     string `xml:"target_db,attr"` // Target DB
	Bucket       string `xml:"bucket,attr"`    // Source bucket
	TargetBucket string `xml:"target_bucket,attr"`
	TargetTable  string `xml:"target_table,attr"` // For KV to SQL bulk export
	BatchSize    int    `xml:"batch_size,attr"`
	VarName      string `xml:"var,attr"`
	OutputVar    string `xml:"output_var,attr"`
	Code         string `xml:",chardata"`
	RetryPolicy
}
type AssertElement struct {
	ID           string         `xml:"id,attr"`
	Var          string         `xml:"var,attr"`
	Equals       string         `xml:"equals,attr"`
	Value        string         `xml:"value,attr"`
	Operator     string         `xml:"operator,attr"`
	Message      string         `xml:"message,attr"`
	OnFailure    string         `xml:"on_failure,attr"` // "halt", "warn", "continue", "set_var"
	FailVar      string         `xml:"fail_var,attr"`
	FailVal      string         `xml:"fail_val,attr"`
	Description  string         `xml:"description,attr"`
	FailureNodes []PipelineNode // Nodes inside <on_failure> block
}
type YamlPathElement struct {
	ID        string `xml:"id,attr"`
	File      string `xml:"file,attr"`
	Var       string `xml:"var,attr"`
	Path      string `xml:"path,attr"`
	YAMLPath  string `xml:"yamlpath,attr"`
	Content   string `xml:",chardata"` // Captures inner element body text
	Mode      string `xml:"mode,attr"` // "value", "json", "json_array", "yaml"
	OutputVar string `xml:"output_var,attr"`
	OutVar    string `xml:"out_var,attr"`
}
type JsonPathElement struct {
	ID        string `xml:"id,attr"`
	File      string `xml:"file,attr"`
	Var       string `xml:"var,attr"`
	Path      string `xml:"path,attr"`
	JSONPath  string `xml:"jsonpath,attr"`
	Content   string `xml:",chardata"` // Captures inner element body text
	Mode      string `xml:"mode,attr"` // "value", "json", "json_array"
	OutputVar string `xml:"output_var,attr"`
	OutVar    string `xml:"out_var,attr"`
}
type XmlXPathElement struct {
	ID        string `xml:"id,attr"`
	File      string `xml:"file,attr"`
	Var       string `xml:"var,attr"`
	XPath     string `xml:"xpath,attr"`
	Content   string `xml:",chardata"` // Captures inner element body text
	Mode      string `xml:"mode,attr"` // "text", "xml", "json_array"
	OutputVar string `xml:"output_var,attr"`
	OutVar    string `xml:"out_var,attr"`
}

func (x *XmlXPathElement) GetOutputVar() string {
	if x.OutputVar != "" {
		return x.OutputVar
	}
	return x.OutVar
}

type TemplateElement struct {
	ID        string `xml:"id,attr"`
	Name      string `xml:"name,attr"`
	File      string `xml:"file,attr"`
	Engine    string `xml:"engine,attr"`
	OutputVar string `xml:"output_var,attr"`
	Var       string `xml:"var,attr"`
	Mode      string `xml:"mode,attr"` // "text", "summary"
	Content   string `xml:",chardata"`
}
type HtmlTemplateElement struct {
	ID        string `xml:"id,attr"`
	Name      string `xml:"name,attr"`
	File      string `xml:"file,attr"`
	Engine    string `xml:"engine,attr"`
	OutputVar string `xml:"output_var,attr"`
	Var       string `xml:"var,attr"`
	Mode      string `xml:"mode,attr"` // "text", "summary"
	Content   string `xml:",chardata"`
}
type FileSaveElement struct {
	ID       string `xml:"id,attr"`
	File     string `xml:"file,attr"`
	Path     string `xml:"path,attr"`
	Filename string `xml:"filename,attr"`
	Var      string `xml:"var,attr"`
	Variable string `xml:"variable,attr"`
	Append   *bool  `xml:"append,attr"`
	Content  string `xml:",chardata"`
}
type FileReadElement struct {
	ID             string `xml:"id,attr"`
	File           string `xml:"file,attr"`
	Path           string `xml:"path,attr"`
	Filename       string `xml:"filename,attr"`
	Var            string `xml:"var,attr"`
	Variable       string `xml:"variable,attr"`
	OutputVar      string `xml:"output_var,attr"`
	OutputVariable string `xml:"output_variable,attr"`
	OutVar         string `xml:"out_var,attr"`
}
type ExcelReadElement struct {
	ID        string `xml:"id,attr"`
	File      string `xml:"file,attr"`
	Sheet     string `xml:"sheet,attr"`
	Header    *bool  `xml:"header,attr"`
	Var       string `xml:"var,attr"`
	OutputVar string `xml:"output_var,attr"`
}
type ExcelWriteElement struct {
	ID     string `xml:"id,attr"`
	File   string `xml:"file,attr"`
	Sheet  string `xml:"sheet,attr"`
	DBName string `xml:"db,attr"`
	Var    string `xml:"var,attr"`
	Query  string `xml:",chardata"`
}

func (f *FileSaveElement) GetFilePath() string {
	if f.File != "" {
		return f.File
	}
	if f.Path != "" {
		return f.Path
	}
	return f.Filename
}

func (f *FileSaveElement) GetInputVar() string {
	if f.Var != "" {
		return f.Var
	}
	return f.Variable
}

func (t *TemplateElement) GetOutputVar() string {
	if t.OutputVar != "" {
		return t.OutputVar
	}
	return t.Var
}
func (t *HtmlTemplateElement) GetOutputVar() string {
	if t.OutputVar != "" {
		return t.OutputVar
	}
	return t.Var
}

// stripCDATAWrapper removes literal <![CDATA[ ... ]]> wrappers if present.
func stripCDATAWrapper(s string) string {
	trimmed := strings.TrimSpace(s)
	if len(trimmed) >= 12 && strings.EqualFold(trimmed[:9], "<![CDATA[") && strings.HasSuffix(trimmed, "]]>") {
		return strings.TrimSpace(trimmed[9 : len(trimmed)-3])
	}
	return s
}
func (e *ExcelReadElement) GetOutputVar() string {
	if e.OutputVar != "" {
		return e.OutputVar
	}
	return e.Var
}

// ValidateXSD invokes 'xmllint' to validate the XML file against the given XSD schema.
func ValidateXSD(xmlPath string, xsdPath string) error {
	if _, err := os.Stat(xsdPath); os.IsNotExist(err) {
		return fmt.Errorf("XSD schema file not found at path: %s", xsdPath)
	}

	if _, err := exec.LookPath("xmllint"); err != nil {
		return fmt.Errorf("'xmllint' executable not found in PATH. Please install libxml2-utils / xmllint to enable XSD validation")
	}

	xmlData, err := os.ReadFile(xmlPath)
	if err != nil {
		return fmt.Errorf("XML file not found at path: %s", xmlPath)
	}

	normalized := NormalizeXMLBytes(xmlData)

	cmd := exec.Command("xmllint", "--schema", xsdPath, "--noout", "-")
	cmd.Stdin = bytes.NewReader(normalized)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errStr := strings.TrimSpace(stderr.String())
		if errStr == "" {
			errStr = err.Error()
		}
		errStr = strings.ReplaceAll(errStr, "-: ", fmt.Sprintf("%s: ", xmlPath))
		return fmt.Errorf("XSD Schema Validation Failure:\n%s", errStr)
	}

	return nil
}

func normalizeXMLAttributeName(name string) string {
	return strings.NewReplacer("-", "_", ".", "_").Replace(strings.ToLower(name))
}

// PipelineConfig encapsulates the complete parsed AST structure.

func isLikelyUTF8XML(data []byte) bool {
	for i := 0; i < len(data) && i < 64; i++ {
		if data[i] == 0 {
			return false
		}
	}
	return true
}

// ParseXMLConfig parses XML pipeline config definitions into separate Preflight and Flow ASTs.
func ParseXMLConfig(xmlData []byte) (PipelineConfig, error) {
	normalized := NormalizeXMLBytes(xmlData)
	decoder := xml.NewDecoder(bytes.NewReader(normalized))
	decoder.CharsetReader = func(charsetLabel string, input io.Reader) (io.Reader, error) {
		data, err := io.ReadAll(input)
		if err != nil {
			return nil, err
		}
		if isLikelyUTF8XML(data) {
			if charsetLabel == "" || strings.EqualFold(charsetLabel, "UTF-8") {
				return bytes.NewReader(data), nil
			}
			if strings.HasPrefix(strings.ToLower(charsetLabel), "utf-16") || strings.HasPrefix(strings.ToLower(charsetLabel), "utf-32") {
				return bytes.NewReader(data), nil
			}
		}
		reader, err := charset.NewReaderLabel(strings.ToLower(charsetLabel), bytes.NewReader(data))
		if err == nil {
			return reader, nil
		}
		if isLikelyUTF8XML(data) {
			return bytes.NewReader(data), nil
		}
		return nil, err
	}
	var cfg PipelineConfig
	scriptIndex := 1

	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			return cfg, nil
		}
		if err != nil {
			return cfg, err
		}

		if se, ok := tok.(xml.StartElement); ok {
			elemName := strings.ToLower(se.Name.Local)
			if elemName == "variable" {
				var vCfg VariableConfig
				for _, attr := range se.Attr {
					if strings.EqualFold(attr.Name.Local, "name") {
						vCfg.Name = attr.Value
					} else if strings.EqualFold(attr.Name.Local, "type") {
						vCfg.Type = strings.ToLower(attr.Value)
					} else if strings.EqualFold(attr.Name.Local, "value") {
						vCfg.Value = attr.Value
					}
				}
				if vCfg.Name != "" {
					cfg.Variables = append(cfg.Variables, vCfg)
				}
			} else if elemName == "database" {
				var dbCfg DatabaseConfig
				for _, attr := range se.Attr {
					normalizedName := normalizeXMLAttributeName(attr.Name.Local)
					switch normalizedName {
					case "name":
						dbCfg.Name = attr.Value
					case "driver", "type":
						dbCfg.Driver = strings.ToLower(attr.Value)
					case "connection_string":
						dbCfg.ConnectionString = attr.Value
					case "max_open_conns":
						if val, err := strconv.Atoi(attr.Value); err == nil && val > 0 {
							dbCfg.MaxOpenConns = val
						}
					case "max_idle_conns":
						if val, err := strconv.Atoi(attr.Value); err == nil && val > 0 {
							dbCfg.MaxIdleConns = val
						}
					case "conn_max_lifetime_seconds":
						if dur, err := time.ParseDuration(attr.Value); err == nil && dur > 0 {
							dbCfg.ConnMaxLifetime = dur
						} else if val, err := strconv.Atoi(attr.Value); err == nil && val > 0 {
							dbCfg.ConnMaxLifetime = time.Duration(val) * time.Second
						}
					case "conn_max_idle_time_seconds", "conn_max_idle_time":
						if dur, err := time.ParseDuration(attr.Value); err == nil && dur > 0 {
							dbCfg.ConnMaxIdleTime = dur
						} else if val, err := strconv.Atoi(attr.Value); err == nil && val > 0 {
							dbCfg.ConnMaxIdleTime = time.Duration(val) * time.Second
						}
					case "workload":
						dbCfg.Workload = attr.Value
					}
				}
				if dbCfg.Driver == "" {
					dbCfg.Driver = "sqlserver"
				}
				if dbCfg.Name != "" && dbCfg.ConnectionString != "" {
					cfg.Databases = append(cfg.Databases, dbCfg)
				}
			} else if elemName == "preflight" {
				// Parse child nodes inside <preflight> into PreflightNodes
				pNodes, err := parseChildrenUntil(decoder, "preflight", &scriptIndex)
				if err != nil {
					return cfg, err
				}
				cfg.PreflightNodes = append(cfg.PreflightNodes, pNodes...)
			} else if elemName == "flow" || elemName == "scripts" || elemName == "config" || elemName == "variables" || elemName == "databases" || elemName == "pipeline" {
				continue
			} else {
				node, err := parseNodeElement(decoder, se, &scriptIndex)
				if err != nil {
					return cfg, err
				}
				if node != nil {
					cfg.FlowNodes = append(cfg.FlowNodes, *node)
				}
			}
		}
	}

	return cfg, nil
}

func parseNodeElement(decoder *xml.Decoder, se xml.StartElement, scriptIndex *int) (*PipelineNode, error) {
	elemName := strings.ToLower(se.Name.Local)

	switch elemName {
	// In config.go -> parseNodeElement switch elemName
	case "kv":
		var elem KVElement
		for _, attr := range se.Attr {
			switch strings.ToLower(attr.Name.Local) {
			case "id":
				elem.ID = attr.Value
			case "db", "database":
				elem.DBName = attr.Value
			case "bucket":
				elem.Bucket = attr.Value
			case "op", "operation":
				elem.Op = strings.ToLower(attr.Value)
			case "key":
				elem.Key = attr.Value
			case "value", "val":
				elem.Value = attr.Value
			case "var", "variable":
				elem.VarName = attr.Value
			case "output_var", "out_var", "output_variable":
				elem.OutputVar = attr.Value
			default:
				applyRetryAttr(&elem.RetryPolicy, strings.ToLower(attr.Name.Local), attr.Value)
			}
		}
		if elem.ID == "" {
			elem.ID = fmt.Sprintf("kv_%d", *scriptIndex)
			(*scriptIndex)++
		}
		var content string
		if err := decoder.DecodeElement(&content, &se); err == nil {
			elem.Code = strings.TrimSpace(content)
		}
		return &PipelineNode{Kind: NodeKV, KV: &elem}, nil

	case "kv_bulk":
		var elem KVBulkElement
		for _, attr := range se.Attr {
			switch strings.ToLower(attr.Name.Local) {
			case "id":
				elem.ID = attr.Value
			case "db", "database":
				elem.DBName = attr.Value
			case "target_db", "target_database":
				elem.TargetDB = attr.Value
			case "bucket":
				elem.Bucket = attr.Value
			case "target_bucket":
				elem.TargetBucket = attr.Value
			case "target_table":
				elem.TargetTable = attr.Value
			case "batch_size":
				if b, err := strconv.Atoi(attr.Value); err == nil {
					elem.BatchSize = b
				}
			case "var", "variable":
				elem.VarName = attr.Value
			case "output_var", "out_var":
				elem.OutputVar = attr.Value
			default:
				applyRetryAttr(&elem.RetryPolicy, strings.ToLower(attr.Name.Local), attr.Value)
			}
		}
		if elem.ID == "" {
			elem.ID = fmt.Sprintf("kv_bulk_%d", *scriptIndex)
			(*scriptIndex)++
		}
		var content string
		if err := decoder.DecodeElement(&content, &se); err == nil {
			elem.Code = strings.TrimSpace(content)
		}
		return &PipelineNode{Kind: NodeKVBulk, KVBulk: &elem}, nil

	case "assert":
		var elem AssertElement
		for _, attr := range se.Attr {
			switch strings.ToLower(attr.Name.Local) {
			case "id":
				elem.ID = attr.Value
			case "var":
				elem.Var = attr.Value
			case "equals":
				elem.Equals = attr.Value
			case "value":
				elem.Value = attr.Value
			case "operator":
				elem.Operator = attr.Value
			case "message":
				elem.Message = attr.Value
			case "on_failure":
				elem.OnFailure = attr.Value
			case "fail_var":
				elem.FailVar = attr.Value
			case "fail_val":
				elem.FailVal = attr.Value
			case "description":
				elem.Description = attr.Value
			}
		}
		if elem.ID == "" {
			elem.ID = fmt.Sprintf("assert_%d", *scriptIndex)
			(*scriptIndex)++
		}

		// Parse inner tags (such as <on_failure>)
		for {
			tok, err := decoder.Token()
			if err == io.EOF || err != nil {
				break
			}

			if end, ok := tok.(xml.EndElement); ok && strings.EqualFold(end.Name.Local, "assert") {
				break
			}

			if start, ok := tok.(xml.StartElement); ok {
				if strings.EqualFold(start.Name.Local, "on_failure") {
					nodes, err := parseChildrenUntil(decoder, "on_failure", scriptIndex)
					if err != nil {
						return nil, err
					}
					elem.FailureNodes = nodes
				}
			}
		}

		return &PipelineNode{Kind: NodeAssert, Assert: &elem}, nil
	case "sql":
		s := SQLElement{}
		for _, attr := range se.Attr {
			switch strings.ToLower(attr.Name.Local) {
			case "id":
				s.ID = attr.Value
			case "db", "database":
				s.DBName = attr.Value
			case "var", "variable":
				s.VarName = attr.Value
			case "output_var", "out_var", "output_variable":
				s.OutputVar = attr.Value
			case "timeout":
				s.Timeout = attr.Value
			default:
				applyRetryAttr(&s.RetryPolicy, strings.ToLower(attr.Name.Local), attr.Value)
			}
		}
		if s.ID == "" {
			s.ID = fmt.Sprintf("sql_%d", *scriptIndex)
			(*scriptIndex)++
		}
		var content string
		if err := decoder.DecodeElement(&content, &se); err != nil {
			return nil, err
		}
		s.Code = strings.TrimSpace(content)
		return &PipelineNode{Kind: NodeSQL, SQL: &s}, nil

	case "sql_bulk":
		s := SQLBulkElement{Tablock: true}
		for _, attr := range se.Attr {
			switch strings.ToLower(attr.Name.Local) {
			case "id":
				s.ID = attr.Value
			case "db", "database":
				s.DBName = attr.Value
			case "target_db", "target_database":
				s.TargetDB = attr.Value
			case "target_table":
				s.TargetTable = attr.Value
			case "batch_size":
				if b, err := strconv.Atoi(attr.Value); err == nil {
					s.BatchSize = b
				}
			case "var", "variable":
				s.VarName = attr.Value
			case "output_var", "out_var", "output_variable":
				s.OutputVar = attr.Value
			case "tablock":
				if b, err := strconv.ParseBool(attr.Value); err == nil {
					s.Tablock = b
				}
			case "check_constraints":
				if b, err := strconv.ParseBool(attr.Value); err == nil {
					s.CheckConstraints = b
				}
			case "fire_triggers":
				if b, err := strconv.ParseBool(attr.Value); err == nil {
					s.FireTriggers = b
				}
			case "keep_nulls":
				if b, err := strconv.ParseBool(attr.Value); err == nil {
					s.KeepNulls = b
				}
			case "timeout":
				s.Timeout = attr.Value
			case "stage_store":
				s.StageStore = attr.Value
			case "stage_prefix":
				s.StagePrefix = attr.Value
			case "stage_format":
				s.StageFormat = strings.ToLower(strings.TrimSpace(attr.Value))
			default:
				applyRetryAttr(&s.RetryPolicy, strings.ToLower(attr.Name.Local), attr.Value)
			}
		}
		if s.ID == "" {
			s.ID = fmt.Sprintf("sql_bulk_%d", *scriptIndex)
			(*scriptIndex)++
		}
		var content string
		if err := decoder.DecodeElement(&content, &se); err != nil {
			return nil, err
		}
		s.Code = strings.TrimSpace(content)
		return &PipelineNode{Kind: NodeSQLBulk, SQLBulk: &s}, nil
	case "yaml_path":
		var elem YamlPathElement
		if err := decoder.DecodeElement(&elem, &se); err != nil {
			return nil, err
		}
		if elem.ID == "" {
			elem.ID = fmt.Sprintf("yaml_path_%d", *scriptIndex)
			(*scriptIndex)++
		}
		return &PipelineNode{Kind: NodeYAMLPath, YamlPath: &elem}, nil
	case "json_path":
		var elem JsonPathElement
		if err := decoder.DecodeElement(&elem, &se); err != nil {
			return nil, err
		}
		if elem.ID == "" {
			elem.ID = fmt.Sprintf("json_path_%d", *scriptIndex)
			(*scriptIndex)++
		}
		return &PipelineNode{Kind: NodeJSONPath, JsonPath: &elem}, nil
	case "xml_xpath":
		var elem XmlXPathElement
		if err := decoder.DecodeElement(&elem, &se); err != nil {
			return nil, err
		}
		return &PipelineNode{Kind: NodeXMLXPath, XmlXPath: &elem}, nil
	case "excel_read":
		var elem ExcelReadElement
		if err := decoder.DecodeElement(&elem, &se); err != nil {
			return nil, err
		}
		if elem.ID == "" {
			elem.ID = fmt.Sprintf("excel_read_%d", *scriptIndex)
			(*scriptIndex)++
		}
		return &PipelineNode{Kind: NodeExcelRead, ExcelRead: &elem}, nil

	case "excel_write":
		var elem ExcelWriteElement
		if err := decoder.DecodeElement(&elem, &se); err != nil {
			return nil, err
		}
		if elem.ID == "" {
			elem.ID = fmt.Sprintf("excel_write_%d", *scriptIndex)
			(*scriptIndex)++
		}
		return &PipelineNode{Kind: NodeExcelWrite, ExcelWrite: &elem}, nil
	case "file_save":
		var elem FileSaveElement
		if err := decoder.DecodeElement(&elem, &se); err != nil {
			return nil, err
		}
		if elem.ID == "" {
			elem.ID = fmt.Sprintf("file_save_%d", *scriptIndex)
			(*scriptIndex)++
		}
		return &PipelineNode{
			Kind:     NodeFileSave,
			FileSave: &elem,
		}, nil
	case "file_read":
		var elem FileReadElement
		if err := decoder.DecodeElement(&elem, &se); err != nil {
			return nil, err
		}
		if elem.ID == "" {
			elem.ID = fmt.Sprintf("file_read_%d", *scriptIndex)
			(*scriptIndex)++
		}
		return &PipelineNode{
			Kind:     NodeFileRead,
			FileRead: &elem,
		}, nil
	case "template_html", "html_template":
		var elem HtmlTemplateElement
		if err := decoder.DecodeElement(&elem, &se); err != nil {
			return nil, err
		}
		if elem.ID == "" {
			elem.ID = fmt.Sprintf("template_html_%d", *scriptIndex)
			(*scriptIndex)++
		}
		return &PipelineNode{
			Kind:         NodeHtmlTemplate,
			HtmlTemplate: &elem,
		}, nil
	case "template":
		var elem TemplateElement
		if err := decoder.DecodeElement(&elem, &se); err != nil {
			return nil, err
		}
		if elem.ID == "" {
			elem.ID = fmt.Sprintf("template_%d", *scriptIndex)
			(*scriptIndex)++
		}
		return &PipelineNode{
			Kind:     NodeTemplate,
			Template: &elem,
		}, nil
	case "http_client":
		var elem HTTPClientElement
		if err := decoder.DecodeElement(&elem, &se); err != nil {
			return nil, err
		}
		if elem.ID == "" {
			elem.ID = fmt.Sprintf("http_%d", *scriptIndex)
			(*scriptIndex)++
		}
		return &PipelineNode{
			Kind:       NodeHTTPClient,
			HTTPClient: &elem,
		}, nil
	case "script":
		lang, scriptID, filePath, varName, outputVar := "", "", "", "", ""
		var retryPolicy RetryPolicy

		for _, attr := range se.Attr {
			attrName := strings.ToLower(attr.Name.Local)
			switch attrName {
			case "language", "lang":
				lang = strings.ToLower(attr.Value)
			case "id":
				scriptID = attr.Value
			case "file_path", "file-path", "filepath", "file", "path":
				filePath = attr.Value
			case "variable", "var":
				varName = attr.Value
			case "output_var", "output_variable", "out_var":
				outputVar = attr.Value
			default:
				applyRetryAttr(&retryPolicy, attrName, attr.Value)
			}
		}

		if lang == "go" || lang == "lua" || lang == "shell" || lang == "cmd" ||
			lang == "powershell" || lang == "pwsh" || lang == "bash" ||
			lang == "git-bash" || lang == "gitbash" || lang == "zsh" ||
			lang == "ksh" || lang == "csh" || lang == "tcsh" || lang == "dash" ||
			lang == "fish" || lang == "sh" || lang == "dotnet-script" || lang == "csx" {
			if scriptID == "" {
				scriptID = fmt.Sprintf("script_%d", *scriptIndex)
				(*scriptIndex)++
			}
			var content string
			if err := decoder.DecodeElement(&content, &se); err != nil {
				return nil, err
			}
			return &PipelineNode{
				Kind: NodeScript,
				Script: &ScriptItem{
					ID:          scriptID,
					Language:    lang,
					FilePath:    filePath,
					VarName:     varName,
					OutputVar:   outputVar,
					Code:        strings.TrimSpace(stripCDATAWrapper(content)),
					RetryPolicy: retryPolicy,
				},
			}, nil
		}

	case "group":
		var groupID, ifVar, ifEquals, condition, dbName, timeout string
		var transaction, session bool
		for _, attr := range se.Attr {
			attrName := strings.ToLower(attr.Name.Local)
			switch attrName {
			case "id", "name":
				groupID = attr.Value
			case "if_var", "var":
				ifVar = attr.Value
			case "if_val", "if_equals", "equals", "value", "val":
				ifEquals = attr.Value
			case "condition", "cond":
				condition = attr.Value
			case "transaction", "tx":
				if b, err := strconv.ParseBool(attr.Value); err == nil {
					transaction = b
				}
			case "session", "pin_connection", "pin_conn", "sticky":
				if b, err := strconv.ParseBool(attr.Value); err == nil {
					session = b
				}
			case "db", "database":
				dbName = attr.Value
			case "timeout":
				timeout = attr.Value
			}
		}
		if condition != "" && ifVar == "" {
			ifVar = condition
		}

		children, err := parseChildrenUntil(decoder, "group", scriptIndex)
		if err != nil {
			return nil, err
		}

		return &PipelineNode{
			Kind:        NodeGroup,
			GroupID:     groupID,
			IfVar:       ifVar,
			IfEquals:    ifEquals,
			Children:    children,
			Transaction: transaction,
			Session:     session,
			DBName:      dbName,
			Timeout:     timeout,
		}, nil

	case "parallel":
		maxThreads := 0
		for _, attr := range se.Attr {
			attrName := strings.ToLower(attr.Name.Local)
			if attrName == "max_threads" || attrName == "threads" || attrName == "concurrency" {
				if t, err := strconv.Atoi(attr.Value); err == nil {
					maxThreads = t
				}
			}
		}

		children, err := parseChildrenUntil(decoder, "parallel", scriptIndex)
		if err != nil {
			return nil, err
		}

		return &PipelineNode{
			Kind:       NodeParallel,
			MaxThreads: maxThreads,
			Children:   children,
		}, nil

	case "if":
		var ifVar, ifEquals, condition string
		for _, attr := range se.Attr {
			attrName := strings.ToLower(attr.Name.Local)
			switch attrName {
			case "var", "if_var":
				ifVar = attr.Value
			case "equals", "val", "value", "if_val", "if_equals":
				ifEquals = attr.Value
			case "condition", "cond":
				condition = attr.Value
			}
		}
		if condition != "" && ifVar == "" {
			ifVar = condition
		}

		thenNodes, elseNodes, err := parseIfChildren(decoder, scriptIndex)
		if err != nil {
			return nil, err
		}

		return &PipelineNode{
			Kind:      NodeIf,
			IfVar:     ifVar,
			IfEquals:  ifEquals,
			Children:  thenNodes,
			ElseNodes: elseNodes,
		}, nil

	case "foreach", "loop":
		var foreachID, lang, dbName, varName string
		var buffer bool
		for _, attr := range se.Attr {
			attrName := strings.ToLower(attr.Name.Local)
			switch attrName {
			case "id":
				foreachID = attr.Value
			case "language", "lang":
				lang = strings.ToLower(attr.Value)
			case "db", "database":
				dbName = attr.Value
			case "variable", "var":
				varName = attr.Value
			case "buffer":
				if b, err := strconv.ParseBool(attr.Value); err == nil {
					buffer = b
				}
			case "mode":
				if strings.ToLower(attr.Value) == "buffer" {
					buffer = true
				}
			}
		}

		if lang == "" {
			lang = "sql"
		}
		if foreachID == "" {
			foreachID = fmt.Sprintf("foreach_%d", *scriptIndex)
			(*scriptIndex)++
		}

		driverCode, children, err := parseForEachBody(decoder, elemName, scriptIndex)
		if err != nil {
			return nil, err
		}
		driverScript := &ScriptItem{
			ID:       fmt.Sprintf("%s_driver", foreachID),
			Language: lang,
			DBName:   dbName,
			VarName:  varName,
			Code:     driverCode,
		}

		return &PipelineNode{
			Kind:          NodeForEach,
			GroupID:       foreachID,
			ForEachScript: driverScript,
			Children:      children,
			Buffer:        buffer,
		}, nil

	case "while":
		var whileID, ifVar, ifEquals, condition string
		maxIterations := 1000

		for _, attr := range se.Attr {
			attrName := strings.ToLower(attr.Name.Local)
			switch attrName {
			case "id":
				whileID = attr.Value
			case "var", "if_var":
				ifVar = attr.Value
			case "equals", "val", "value", "if_val", "if_equals":
				ifEquals = attr.Value
			case "condition", "cond":
				condition = attr.Value
			case "max_iterations", "max_loops":
				if m, err := strconv.Atoi(attr.Value); err == nil && m > 0 {
					maxIterations = m
				}
			}
		}

		if condition != "" && ifVar == "" {
			ifVar = condition
		}

		if whileID == "" {
			whileID = fmt.Sprintf("while_%d", *scriptIndex)
			(*scriptIndex)++
		}

		children, err := parseChildrenUntil(decoder, "while", scriptIndex)
		if err != nil {
			return nil, err
		}

		return &PipelineNode{
			Kind:          NodeWhile,
			GroupID:       whileID,
			IfVar:         ifVar,
			IfEquals:      ifEquals,
			MaxIterations: maxIterations,
			Children:      children,
		}, nil

	case "lock":
		var elem LockElement
		for _, attr := range se.Attr {
			switch strings.ToLower(attr.Name.Local) {
			case "id", "name":
				elem.ID = attr.Value
			case "db", "database":
				elem.DBName = attr.Value
			case "key":
				elem.Key = attr.Value
			case "timeout":
				elem.Timeout = attr.Value
			case "ttl":
				elem.TTL = attr.Value
			}
		}
		if elem.ID == "" {
			elem.ID = fmt.Sprintf("lock_%d", *scriptIndex)
			(*scriptIndex)++
		}
		children, err := parseChildrenUntil(decoder, "lock", scriptIndex)
		if err != nil {
			return nil, err
		}
		elem.Children = children
		return &PipelineNode{
			Kind:    NodeLock,
			GroupID: elem.ID,
			Lock:    &elem,
		}, nil

	case "hdfs":
		elem := HDFSElement{Overwrite: true}
		for _, attr := range se.Attr {
			attrName := strings.ToLower(attr.Name.Local)
			switch attrName {
			case "id":
				elem.ID = attr.Value
			case "db", "database", "store":
				elem.DBName = attr.Value
			case "op", "operation":
				elem.Op = strings.ToLower(strings.TrimSpace(attr.Value))
			case "remote_path", "path":
				elem.RemotePath = attr.Value
			case "dest_path", "destination", "to":
				elem.DestPath = attr.Value
			case "local_path", "local_file", "file":
				elem.LocalPath = attr.Value
			case "overwrite":
				if b, err := strconv.ParseBool(attr.Value); err == nil {
					elem.Overwrite = b
				}
			case "recursive":
				if b, err := strconv.ParseBool(attr.Value); err == nil {
					elem.Recursive = b
				}
			case "output_var", "out_var", "output_variable":
				elem.OutputVar = attr.Value
			case "timeout":
				elem.Timeout = attr.Value
			default:
				applyRetryAttr(&elem.RetryPolicy, attrName, attr.Value)
			}
		}
		if elem.ID == "" {
			elem.ID = fmt.Sprintf("hdfs_%d", *scriptIndex)
			(*scriptIndex)++
		}
		var content string
		_ = decoder.DecodeElement(&content, &se)
		return &PipelineNode{Kind: NodeHDFS, HDFS: &elem}, nil

	case "hadoop_job", "livy", "yarn_job":
		elem := HadoopJobElement{Engine: "livy", Wait: true}
		if elemName == "yarn_job" {
			elem.Engine = "yarn"
		}
		for _, attr := range se.Attr {
			attrName := strings.ToLower(attr.Name.Local)
			switch attrName {
			case "id":
				elem.ID = attr.Value
			case "engine", "mode":
				elem.Engine = strings.ToLower(strings.TrimSpace(attr.Value))
			case "url", "uri", "endpoint":
				elem.URL = attr.Value
			case "auth":
				elem.Auth = strings.ToLower(strings.TrimSpace(attr.Value))
			case "user", "username":
				elem.User = attr.Value
			case "password", "pass":
				elem.Password = attr.Value
			case "spn":
				elem.SPN = attr.Value
			case "keytab":
				elem.Keytab = attr.Value
			case "ccache":
				elem.CCache = attr.Value
			case "principal":
				elem.Principal = attr.Value
			case "realm":
				elem.Realm = attr.Value
			case "krb5_conf":
				elem.Krb5Conf = attr.Value
			case "tls_insecure_skip_verify":
				if b, err := strconv.ParseBool(attr.Value); err == nil {
					elem.TLSInsecure = b
				}
			case "file":
				elem.File = attr.Value
			case "class_name", "classname":
				elem.ClassName = attr.Value
			case "args":
				elem.Args = attr.Value
			case "conf":
				elem.Conf = attr.Value
			case "queue":
				elem.Queue = attr.Value
			case "name", "job_name":
				elem.JobName = attr.Value
			case "wait":
				if b, err := strconv.ParseBool(attr.Value); err == nil {
					elem.Wait = b
				}
			case "poll_interval":
				elem.PollInterval = attr.Value
			case "timeout":
				elem.Timeout = attr.Value
			case "output_var", "out_var":
				elem.OutputVar = attr.Value
			case "job_id_var", "app_id_var":
				elem.JobIDVar = attr.Value
			default:
				applyRetryAttr(&elem.RetryPolicy, attrName, attr.Value)
			}
		}
		if elem.ID == "" {
			elem.ID = fmt.Sprintf("hadoop_job_%d", *scriptIndex)
			(*scriptIndex)++
		}
		var content string
		if err := decoder.DecodeElement(&content, &se); err == nil {
			elem.Payload = strings.TrimSpace(stripCDATAWrapper(content))
		}
		return &PipelineNode{Kind: NodeHadoopJob, HadoopJob: &elem}, nil
	}

	return nil, nil
}

func parseForEachBody(decoder *xml.Decoder, closingTag string, scriptIndex *int) (string, []PipelineNode, error) {
	var nodes []PipelineNode
	var codeBuilder strings.Builder

	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			return "", nil, fmt.Errorf("unexpected EOF waiting for </%s>", closingTag)
		}
		if err != nil {
			return "", nil, err
		}

		switch t := tok.(type) {
		case xml.EndElement:
			if strings.EqualFold(t.Name.Local, closingTag) {
				return strings.TrimSpace(codeBuilder.String()), nodes, nil
			}
		case xml.CharData:
			codeBuilder.Write([]byte(t))
		case xml.StartElement:
			node, err := parseNodeElement(decoder, t, scriptIndex)
			if err != nil {
				return "", nil, err
			}
			if node != nil {
				nodes = append(nodes, *node)
			}
		}
	}
}

func parseChildrenUntil(decoder *xml.Decoder, closingTag string, scriptIndex *int) ([]PipelineNode, error) {
	var nodes []PipelineNode
	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			return nil, fmt.Errorf("unexpected EOF waiting for </%s>", closingTag)
		}
		if err != nil {
			return nil, err
		}

		switch t := tok.(type) {
		case xml.EndElement:
			if strings.EqualFold(t.Name.Local, closingTag) {
				return nodes, nil
			}
		case xml.StartElement:
			node, err := parseNodeElement(decoder, t, scriptIndex)
			if err != nil {
				return nil, err
			}
			if node != nil {
				nodes = append(nodes, *node)
			}
		}
	}
}

func parseIfChildren(decoder *xml.Decoder, scriptIndex *int) ([]PipelineNode, []PipelineNode, error) {
	var thenNodes []PipelineNode
	var elseNodes []PipelineNode

	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			return nil, nil, fmt.Errorf("unexpected EOF inside <if>")
		}
		if err != nil {
			return nil, nil, err
		}

		switch t := tok.(type) {
		case xml.EndElement:
			if strings.EqualFold(t.Name.Local, "if") {
				return thenNodes, elseNodes, nil
			}
		case xml.StartElement:
			elemName := strings.ToLower(t.Name.Local)
			if elemName == "then" {
				nodes, err := parseChildrenUntil(decoder, "then", scriptIndex)
				if err != nil {
					return nil, nil, err
				}
				thenNodes = append(thenNodes, nodes...)
			} else if elemName == "else" {
				nodes, err := parseChildrenUntil(decoder, "else", scriptIndex)
				if err != nil {
					return nil, nil, err
				}
				elseNodes = append(elseNodes, nodes...)
			} else {
				node, err := parseNodeElement(decoder, t, scriptIndex)
				if err != nil {
					return nil, nil, err
				}
				if node != nil {
					thenNodes = append(thenNodes, *node)
				}
			}
		}
	}
}
func (f *FileReadElement) GetFilePath() string {
	if f.File != "" {
		return f.File
	}
	if f.Path != "" {
		return f.Path
	}
	return f.Filename
}

func (f *FileReadElement) GetOutputVar() string {
	for _, v := range []string{f.Var, f.Variable, f.OutputVar, f.OutputVariable, f.OutVar} {
		if v != "" {
			return v
		}
	}
	return ""
}
func (x *XmlXPathElement) GetXPath() string {
	if x.XPath != "" {
		return x.XPath
	}
	return strings.TrimSpace(x.Content)
}
func (j *JsonPathElement) GetJSONPath() string {
	if j.Path != "" {
		return j.Path
	}
	if j.JSONPath != "" {
		return j.JSONPath
	}
	return strings.TrimSpace(j.Content)
}

func (j *JsonPathElement) GetOutputVar() string {
	if j.OutputVar != "" {
		return j.OutputVar
	}
	return j.OutVar
}
func (y *YamlPathElement) GetYAMLPath() string {
	if y.Path != "" {
		return y.Path
	}
	if y.YAMLPath != "" {
		return y.YAMLPath
	}
	return strings.TrimSpace(y.Content)
}

func (y *YamlPathElement) GetOutputVar() string {
	if y.OutputVar != "" {
		return y.OutputVar
	}
	return y.OutVar
}

// PipelineConfig encapsulates the complete parsed AST structure.
type PipelineConfig struct {
	Variables      []VariableConfig
	Databases      []DatabaseConfig
	PreflightNodes []PipelineNode
	FlowNodes      []PipelineNode
}

func (k *KVElement) GetOutputVar() string {
	if k.OutputVar != "" {
		return k.OutputVar
	}
	return k.VarName
}

func (kb *KVBulkElement) GetOutputVar() string {
	if kb.OutputVar != "" {
		return kb.OutputVar
	}
	return kb.VarName
}
