package main

import (
	"context"
	"database/sql"
	_ "embed"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"encoding/json"

	"github.com/etl-madness/flowcore"
	"github.com/etl-madness/flow/builder"
	"github.com/etl-madness/flowcore/flowcrypto"
	"github.com/traefik/yaegi/interp"
)

//go:embed product_version.json
var productVersionJSON []byte

type productMetadata struct {
	Version     string `json:"version"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

var currentProductMetadata = loadProductMetadata()

func loadProductMetadata() productMetadata {
	var metadata productMetadata
	if err := json.Unmarshal(productVersionJSON, &metadata); err != nil {
		panic(fmt.Errorf("parse embedded product_version.json: %w", err))
	}

	metadata.Version = strings.TrimSpace(metadata.Version)
	metadata.Version = strings.TrimPrefix(strings.TrimPrefix(metadata.Version, "v"), "V")
	metadata.Title = strings.TrimSpace(metadata.Title)
	metadata.Description = strings.TrimSpace(metadata.Description)
	if metadata.Version == "" {
		panic("product_version.json: version is required")
	}
	if metadata.Title == "" {
		panic("product_version.json: title is required")
	}
	if metadata.Description == "" {
		panic("product_version.json: description is required")
	}

	return metadata
}

var (
	// Active database schema and table configuration (defaults from github.com/etl-madness/flow,
	// overridable at build time via -ldflags or at runtime via -tables-config / FLOW_TABLES_CONFIG).
	activeTableConfig = flowcore.DefaultTableConfig()
	pipeline_events   = activeTableConfig.Qualify(activeTableConfig.PipelineEvents)
	pipeline_runs     = activeTableConfig.Qualify(activeTableConfig.PipelineRuns)
)

func applyFlowTableConfig(cfg flowcore.TableConfig) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	activeTableConfig = cfg
	pipeline_events = cfg.Qualify(cfg.PipelineEvents)
	pipeline_runs = cfg.Qualify(cfg.PipelineRuns)
	builder.SetTelemetryTables(pipeline_runs, pipeline_events)
	return nil
}

func runtimeIdentity() (string, string) {
	userName := ""
	if currentUser, err := user.Current(); err == nil && currentUser != nil {
		userName = currentUser.Username
	}
	if userName == "" {
		userName = os.Getenv("USER")
	}
	if userName == "" {
		userName = os.Getenv("USERNAME")
	}

	hostname := fqdnHostname()
	if hostname == "" {
		hostname = os.Getenv("HOSTNAME")
	}
	if hostname == "" {
		hostname = os.Getenv("COMPUTERNAME")
	}
	return userName, hostname
}

func configureExecutorOptionsPath(executor *flowcore.Executor, source string) {
	if executor == nil || strings.TrimSpace(source) == "" {
		return
	}
	executor.SetOptionsPath(source)
}

func fqdnHostname() string {
	hostname, err := os.Hostname()
	if err != nil || hostname == "" {
		return ""
	}
	if strings.Contains(hostname, ".") {
		return strings.TrimSuffix(hostname, ".")
	}
	if hostnames, err := net.LookupCNAME(hostname); err == nil && hostnames != "" {
		return strings.TrimSuffix(hostnames, ".")
	}
	if ip, err := net.LookupIP(hostname); err == nil && len(ip) > 0 {
		for _, value := range ip {
			if names, err := net.LookupAddr(value.String()); err == nil && len(names) > 0 {
				return strings.TrimSuffix(names[0], ".")
			}
		}
	}
	return strings.TrimSuffix(hostname, ".")
}

func resolveSecureKey(cliKey string) string {
	return resolveSecureKeyWithFile(cliKey, "")
}

func resolveSecureKeyWithFile(cliKey, keyFilePath string) string {
	if strings.TrimSpace(cliKey) != "" {
		return strings.TrimSpace(cliKey)
	}
	if strings.TrimSpace(keyFilePath) != "" {
		data, err := os.ReadFile(strings.TrimSpace(keyFilePath))
		if err == nil {
			return strings.TrimSpace(string(data))
		}
		log.Printf("[WARNING] Failed reading key file %s: %v", keyFilePath, err)
	}
	if envKey := strings.TrimSpace(os.Getenv("FLOW_SECURE_KEY")); envKey != "" {
		return envKey
	}
	if envKey := strings.TrimSpace(os.Getenv("SECURE_KEY")); envKey != "" {
		return envKey
	}
	return ""
}

func importExportDriver(dsn string) (string, string) {
	driver := "sqlserver"
	cleanDSN := dsn
	if strings.HasPrefix(dsn, "sql://") || strings.HasPrefix(dsn, "db://") {
		raw := strings.TrimPrefix(strings.TrimPrefix(dsn, "sql://"), "db://")
		parts := strings.SplitN(raw, "@", 2)
		if len(parts) == 2 {
			driver = strings.ToLower(strings.TrimSpace(parts[0]))
			cleanDSN = parts[1]
		}
	} else if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		driver = "postgres"
	} else if strings.HasPrefix(dsn, "mysql://") {
		driver = "mysql"
	}
	return driver, cleanDSN
}

func exportFromDatabase(dsn, itemType, name string) (string, error) {
	driver, cleanDSN := importExportDriver(dsn)
	db, err := sql.Open(driver, cleanDSN)
	if err != nil {
		return "", fmt.Errorf("failed connecting to database: %w", err)
	}
	defer db.Close()

	var table, col string
	switch strings.ToLower(strings.TrimSpace(itemType)) {
	case "options":
		table, col = activeTableConfig.Resolve(driver, activeTableConfig.OptionsContent), "OptionsXML"
	case "config":
		table, col = activeTableConfig.Resolve(driver, activeTableConfig.ConfigContent), "ConfigXML"
	case "pipeline", "":
		table, col = activeTableConfig.Resolve(driver, activeTableConfig.PipelineContent), "PipelineXML"
	default:
		return "", fmt.Errorf("unsupported item type %q: expected pipeline, options, or config", itemType)
	}

	query := fmt.Sprintf("SELECT %s FROM %s WHERE Name = @p1", col, table) // #nosec G201 -- col is a constant and table is validated by activeTableConfig
	if driver == "postgres" {
		query = fmt.Sprintf("SELECT %s FROM %s WHERE Name = $1", col, table)
	} else if driver == "mysql" || driver == "sqlite" {
		query = fmt.Sprintf("SELECT %s FROM %s WHERE Name = ?", col, table)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var content string
	err = db.QueryRowContext(ctx, query, name).Scan(&content)
	if err != nil {
		return "", fmt.Errorf("failed querying %s for %q: %w", table, name, err)
	}
	return content, nil
}

func importToDatabase(dsn, itemType, name, desc, content string) error {
	driver, cleanDSN := importExportDriver(dsn)
	db, err := sql.Open(driver, cleanDSN)
	if err != nil {
		return fmt.Errorf("failed connecting to database: %w", err)
	}
	defer db.Close()

	var table, col string
	switch strings.ToLower(strings.TrimSpace(itemType)) {
	case "options":
		table, col = activeTableConfig.Resolve(driver, activeTableConfig.OptionsContent), "OptionsXML"
	case "config":
		table, col = activeTableConfig.Resolve(driver, activeTableConfig.ConfigContent), "ConfigXML"
	default:
		table, col = activeTableConfig.Resolve(driver, activeTableConfig.PipelineContent), "PipelineXML"
	}

	var query string
	switch driver {
	case "sqlserver":
		query = fmt.Sprintf(`
			MERGE INTO %s AS target
			USING (SELECT @p1 AS Name) AS source
			ON (target.Name = source.Name)
			WHEN MATCHED THEN
				UPDATE SET Description = @p2, %s = @p3
			WHEN NOT MATCHED THEN
				INSERT (Name, Description, %s) VALUES (@p1, @p2, @p3);
		`, table, col, col)
	case "postgres":
		query = fmt.Sprintf(`
			INSERT INTO %s (Name, Description, %s) VALUES ($1, $2, $3)
			ON CONFLICT (Name) DO UPDATE SET Description = EXCLUDED.Description, %s = EXCLUDED.%s;
		`, table, col, col, col)
	case "mysql":
		query = fmt.Sprintf(`
			INSERT INTO %s (Name, Description, %s) VALUES (?, ?, ?)
			ON DUPLICATE KEY UPDATE Description = VALUES(Description), %s = VALUES(%s);
		`, table, col, col, col)
	case "sqlite":
		query = fmt.Sprintf(`
			INSERT INTO %s (Name, Description, %s) VALUES (?, ?, ?)
			ON CONFLICT(Name) DO UPDATE SET Description = excluded.Description, %s = excluded.%s;
		`, table, col, col, col)
	default:
		return fmt.Errorf("unsupported database driver %q for import; supported drivers are sqlserver, postgres, mysql, sqlite", driver)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_, err = db.ExecContext(ctx, query, name, desc, content)
	return err
}

func outputSystemError(msg string) {
	outputJSON(&[]flowcore.ScriptResult{{
		ScriptID:      "system",
		ReturnCode:    1,
		ResultsString: msg,
	}})
}

type runSummaryParams struct {
	RunID        string
	FilePath     string
	ConfigPath   string
	OptionsPath  string
	Status       string
	StartedAt    time.Time
	FinishedAt   time.Time
	TaskCount    int
	UserName     string
	Hostname     string
	ErrorClass   string
	ErrorMessage string
	Debug        bool
}

func recordRunSummaryToDB(ctx context.Context, logDB *sql.DB, driverType string, dbSink *DatabaseSink, p runSummaryParams) error {
	if logDB == nil {
		return nil
	}
	runID := p.RunID
	if runID == "" && dbSink != nil {
		runID, _, _, _ = dbSink.RunDetails()
		if runID == "" {
			runID = dbSink.RunID()
		}
	}
	if runID == "" {
		runID = generateRunID()
	}

	userName, hostname := p.UserName, p.Hostname
	if userName == "" || hostname == "" {
		rtUser, rtHost := runtimeIdentity()
		if userName == "" {
			userName = rtUser
		}
		if hostname == "" {
			hostname = rtHost
		}
	}

	var dbSPID int64
	var dbUser, appName, dbServer string
	if dbSink != nil {
		dbSPID, dbUser, appName = dbSink.SessionIdentity()
		dbServer = dbSink.DBServer()
	}

	finishedAt := p.FinishedAt
	if finishedAt.IsZero() {
		finishedAt = time.Now().UTC()
	}

	summary := RunSummaryRecord{
		RunID:            runID,
		FilePath:         resourceSourceLabel(p.FilePath),
		ConfigPath:       resourceSourceLabel(p.ConfigPath),
		Status:           p.Status,
		StartedAt:        p.StartedAt,
		FinishedAt:       finishedAt,
		Duration:         finishedAt.Sub(p.StartedAt),
		TaskCount:        p.TaskCount,
		UserName:         userName,
		OSUserName:       userName,
		DatabaseUserName: dbUser,
		DBUserName:       dbUser,
		DBServer:         dbServer,
		SPID:             dbSPID,
		ApplicationName:  appName,
		Hostname:         hostname,
		OptionsPath:      p.OptionsPath,
		ErrorClass:       p.ErrorClass,
		ErrorMessage:     p.ErrorMessage,
	}
	return LogRunSummaryToDB(ctx, logDB, driverType, summary, p.Debug)
}

func main() {
	if code := runCLI(); code != 0 {
		os.Exit(code)
	}
}

func runCLI() int {
	versionFlag := flag.Bool("version", false, "Show the current version of the CLI")
	builderFlag := flag.Bool("builder", false, "Start the local HTMX pipeline builder web server")
	builderPort := flag.Int("builder-port", 0, "Port for the builder web server (default 0 for dynamic ephemeral port)")
	builderDb := flag.String("builder-db", "flow_builder.db", "SQLite database file path for the visual builder")
	purgeDb := flag.Bool("purge-db", false, "Purge all data from the SQLite visual builder database and exit")
	importFile := flag.String("import-file", "", "Import a pipeline, options, or config XML file into SQLite builder database or external DB")
	importName := flag.String("import-name", "", "Custom name for imported item (used with -import-file)")
	importType := flag.String("import-type", "pipeline", "Item type for -import-file: pipeline, options, or config")
	exportFile := flag.String("export-file", "", "Path to export a pipeline, options, or config file")
	exportName := flag.String("export-name", "", "Name of the pipeline, options, or config to export")
	exportType := flag.String("export-type", "pipeline", "Type of item to export: pipeline, options, or config")
	dbDsn := flag.String("dsn", "", "Optional external database DSN for import/export directly to external DB")
	encryptedFlag := flag.Bool("encrypted", false, "Indicates that config, options, or script content is encrypted and must be decrypted, or encrypts exports")
	secureKeyFlag := flag.String("secure-key", "", "Key or passphrase for decryption/encryption (falls back to FLOW_SECURE_KEY or SECURE_KEY env var)")
	keyFileFlag := flag.String("key-file", "", "Path to file containing key/passphrase for encryption/decryption (avoids exposing key in process listings)")
	verifySigFlag := flag.Bool("verify-signature", false, "Verify digital signature before decrypting or executing pipeline")
	pubKeyFlag := flag.String("public-key", "", "Public key file path for digital signature verification (RSA, ECDSA, Ed25519)")
	certFlag := flag.String("cert", "", "X.509 certificate file path for digital signature verification")
	caCertFlag := flag.String("ca-cert", "", "CA certificate file path for signature verification chain")
	keyringFlag := flag.String("keyring", "", "OpenPGP public keyring file path for signature verification")
	sigFileFlag := flag.String("signature", "", "Detached digital signature file path")

	optionsPath := flag.String("options", "", "Path to XML file containing CLI option defaults")
	filePath := flag.String("file", "scripts.xml", "Path to XML file containing scripts and databases")
	format := flag.String("format", "csv", "Output format (json,jsonpretty, text, or markdown, csv)")
	xsdPath := flag.String("xsd", "", "Path to XSD file for schema validation (optional)")
	configPath := flag.String("config", "", "Optional path to CONFIG.xml file containing variable overrides")
	validateOnly := flag.Bool("validate", false, "Validate XML schema and structure without executing pipeline")
	preflight := flag.Bool("preflight", false, "Execute preflight validation nodes only without running main pipeline flow")
	varOverrides := flag.String("vars", "", "Comma-separated key=value overrides (e.g. -vars \"TargetTable=override_table,Threshold=500\")")
	debug := flag.Bool("debug", false, "Enable console logging")
	goPath := flag.String("gopath", os.Getenv("GOPATH"), "GOPATH directory for interpreter package imports")
	xsltPath := flag.String("xslt", "", "Path to custom XSLT stylesheet (optional)")
	outFile := flag.String("out", "", "Path to output file for transformed XML (optional)")
	nodeOutputFlag := flag.Bool("node-output", false, "Log node execution output to node_output column in database pipeline_events table")
	tablesConfigFlag := flag.String("tables-config", "", "Optional path to JSON/YAML database schema & table name mapping file (or FLOW_TABLES_CONFIG)")
	printDDLFlag := flag.String("print-ddl", "", "Print CREATE TABLE DDL for the given dialect (sqlserver, postgres, mysql, sqlite, oracle) using the active table configuration, then exit")
	flag.Parse()

	tablesConfigPath := strings.TrimSpace(*tablesConfigFlag)
	if tablesConfigPath == "" {
		tablesConfigPath = strings.TrimSpace(os.Getenv("FLOW_TABLES_CONFIG"))
	}
	if tablesConfigPath != "" {
		tblCfg, err := flowcore.LoadTableConfigFile(tablesConfigPath)
		if err != nil {
			log.Printf("Error loading -tables-config %q: %v", tablesConfigPath, err) // #nosec G706 -- %q escapes control characters and newlines
			return 1
		}
		if err := applyFlowTableConfig(tblCfg); err != nil {
			log.Printf("Invalid table configuration: %v", err)
			return 1
		}
	}
	if strings.TrimSpace(*printDDLFlag) != "" {
		ddl, err := activeTableConfig.RenderDDL(*printDDLFlag)
		if err != nil {
			log.Printf("Error generating DDL for %q: %v", *printDDLFlag, err)
			return 1
		}
		fmt.Print(ddl)
		return 0
	}

	cliSetFlags := make(map[string]bool)
	flag.Visit(func(f *flag.Flag) {
		cliSetFlags[f.Name] = true
	})

	var effectiveKey string
	if cliSetFlags["secure-key"] {
		log.Println("[WARNING] Passing encryption keys via the -secure-key CLI flag may expose secrets in system process listings. Consider using the FLOW_SECURE_KEY environment variable or -key-file instead.")
		effectiveKey = *secureKeyFlag
	} else {
		effectiveKey = resolveSecureKeyWithFile("", *keyFileFlag)
	}

	secOpts := SecurityOptions{
		Encrypted:       *encryptedFlag,
		SecureKey:       effectiveKey,
		VerifySignature: *verifySigFlag,
		PublicKeyPath:   *pubKeyFlag,
		CertPath:        *certFlag,
		CACertPath:      *caCertFlag,
		KeyringPath:     *keyringFlag,
		SignaturePath:   *sigFileFlag,
	}

	if *versionFlag {
		fmt.Printf("%s version %s\n%s\n", currentProductMetadata.Title, currentProductMetadata.Version, currentProductMetadata.Description)
		return 0
	}
	// Apply XML load file options if specified
	if *optionsPath != "" {
		optSecOpts := secOpts
		optSecOpts.SignaturePath = "" // Explicit -signature flag applies to pipeline file
		if err := applyXMLOptionsVerified(*optionsPath, optSecOpts); err != nil {
			outputSystemError(fmt.Sprintf("Error applying load XML: %v", err))
			return 1
		}
		// Refresh key and security options according to CLI > XML > Environment precedence
		if !cliSetFlags["secure-key"] {
			if strings.TrimSpace(*secureKeyFlag) != "" {
				effectiveKey = strings.TrimSpace(*secureKeyFlag)
			} else {
				effectiveKey = resolveSecureKey("")
			}
		} else {
			effectiveKey = *secureKeyFlag
		}
		secOpts.Encrypted = *encryptedFlag
		secOpts.SecureKey = effectiveKey
		secOpts.VerifySignature = *verifySigFlag
		secOpts.PublicKeyPath = *pubKeyFlag
		secOpts.CertPath = *certFlag
		secOpts.CACertPath = *caCertFlag
		secOpts.KeyringPath = *keyringFlag
		secOpts.SignaturePath = *sigFileFlag
	}

	// Allow environment variable override for builder port if not explicitly set on CLI
	if !cliSetFlags["builder-port"] {
		if envPort := os.Getenv("FLOW_BUILDER_PORT"); envPort != "" {
			if p, err := strconv.Atoi(envPort); err == nil && p >= 0 {
				*builderPort = p
			}
		} else if envPort := os.Getenv("PORT"); envPort != "" {
			if p, err := strconv.Atoi(envPort); err == nil && p >= 0 {
				*builderPort = p
			}
		}
	}

	// Handle -purge-db flag: wipes all data from the SQLite visual builder database
	if *purgeDb {
		storage, err := builder.NewStorage(*builderDb)
		if err != nil {
			log.Printf("Failed to open builder database %s: %v", *builderDb, err)
			return 1
		}
		defer storage.Close()

		defaultScript, err := storage.PurgeDatabase()
		if err != nil {
			log.Printf("Failed to purge database: %v", err)
			return 1
		}
		fmt.Printf("Database %s successfully purged. Re-initialized default pipeline %q (ID: %d).\n", *builderDb, defaultScript.Name, defaultScript.ID)
		return 0
	}

	// Handle -export-file flag: exports a pipeline, options, or config
	if *exportFile != "" {
		if *exportName == "" {
			log.Printf("Error: -export-name must be specified when using -export-file")
			return 1
		}

		var rawContent string
		var err error

		if *dbDsn != "" {
			rawContent, err = exportFromDatabase(*dbDsn, *exportType, *exportName)
			if err != nil {
				log.Printf("Export from database failed: %v", err)
				return 1
			}
		} else {
			storage, err := builder.NewStorage(*builderDb)
			if err != nil {
				log.Printf("Failed to open builder database %s: %v", *builderDb, err)
				return 1
			}
			defer storage.Close()

			switch strings.ToLower(strings.TrimSpace(*exportType)) {
			case "options":
				rawContent, err = storage.GetOptionsFile(*exportName)
			case "config":
				rawContent, err = storage.GetConfigFile(*exportName)
			case "pipeline", "":
				rawContent, err = storage.ExportPipelineXML(*exportName)
			default:
				log.Printf("Unsupported -export-type: %q (expected pipeline, options, or config)", *exportType)
				return 1
			}
			if err != nil {
				log.Printf("Failed exporting %s %q from %s: %v", *exportType, *exportName, *builderDb, err)
				return 1
			}
		}

		var finalBytes []byte
		if *encryptedFlag {
			if effectiveKey == "" {
				log.Printf("Error: -encrypted was specified for export, but no key was provided. Specify -secure-key or set FLOW_SECURE_KEY.")
				return 1
			}
			armored, err := flowcrypto.EncryptArmored([]byte(rawContent), effectiveKey)
			if err != nil {
				log.Printf("Failed encrypting exported content: %v", err)
				return 1
			}
			finalBytes = []byte(armored)
		} else {
			finalBytes = []byte(rawContent)
		}

		if *exportFile == "-" {
			_, err = os.Stdout.Write(finalBytes)
		} else {
			err = os.WriteFile(*exportFile, finalBytes, 0600)
			if err == nil {
				fmt.Printf("Successfully exported %s %q to %s (encrypted: %t).\n", *exportType, *exportName, *exportFile, *encryptedFlag)
			}
		}
		if err != nil {
			log.Printf("Failed writing export file %s: %v", *exportFile, err)
			return 1
		}
		return 0
	}

	// Handle -import-file flag: imports a pipeline, options, or config XML file into SQLite or external DB
	if *importFile != "" {
		importSecOpts := secOpts
		importSecOpts.SignaturePath = "" // Explicit -signature flag applies to pipeline file
		// Do not require source input to be encrypted; auto-detection will still decrypt if it is encrypted
		importSecOpts.Encrypted = false
		plainData, verRes, err := LoadResourceVerified(context.Background(), *importFile, importSecOpts)
		if err != nil {
			log.Printf("Failed loading import file %s: %v", *importFile, err)
			return 1
		}
		if verRes != nil && verRes.Valid && *debug {
			log.Printf("Import file digital signature verified: %s via %s (signer: %s)", verRes.Format, verRes.Algorithm, verRes.SignerInfo)
		}

		targetName := strings.TrimSpace(*importName)
		if targetName == "" {
			targetName = strings.TrimSuffix(filepath.Base(*importFile), filepath.Ext(*importFile))
		}

		if *dbDsn != "" {
			contentToStore := string(plainData)
			if *encryptedFlag {
				if effectiveKey == "" {
					log.Printf("Error: -encrypted was specified for database import, but no key was provided. Specify -secure-key or set FLOW_SECURE_KEY.")
					return 1
				}
				contentToStore, err = flowcrypto.EncryptArmored(plainData, effectiveKey)
				if err != nil {
					log.Printf("Failed encrypting for database import: %v", err)
					return 1
				}
			}
			err = importToDatabase(*dbDsn, *importType, targetName, "Imported via flow", contentToStore)
			if err != nil {
				log.Printf("Failed importing into database: %v", err)
				return 1
			}
			fmt.Printf("Successfully imported %s %q into database from %s (encrypted: %t).\n", *importType, targetName, *importFile, *encryptedFlag)
			if !*builderFlag {
				return 0
			}
		} else {
			storage, err := builder.NewStorage(*builderDb)
			if err != nil {
				log.Printf("Failed to open builder database %s: %v", *builderDb, err)
				return 1
			}
			defer storage.Close()

			switch strings.ToLower(strings.TrimSpace(*importType)) {
			case "options":
				if err := storage.SaveOptionsFile(targetName, string(plainData)); err != nil {
					log.Printf("Failed saving options file %q: %v", targetName, err)
					return 1
				}
				fmt.Printf("Successfully imported options file %q from %s into %s.\n", targetName, *importFile, *builderDb)
			case "config":
				if err := storage.SaveConfigFile(targetName, string(plainData)); err != nil {
					log.Printf("Failed saving config file %q: %v", targetName, err)
					return 1
				}
				fmt.Printf("Successfully imported config file %q from %s into %s.\n", targetName, *importFile, *builderDb)
			case "pipeline", "":
				script, err := builder.ImportPipelineFromBytes(plainData, targetName, *importName, *importFile, storage)
				if err != nil {
					log.Printf("Failed to import %s: %v", *importFile, err)
					return 1
				}
				fmt.Printf("Successfully imported pipeline %q (ID: %d) from %s into %s.\n", script.Name, script.ID, *importFile, *builderDb)
			default:
				log.Printf("Unsupported -import-type: %q (expected pipeline, options, or config)", *importType)
				return 1
			}

			if !*builderFlag {
				return 0
			}
		}
	}

	// Handle -builder flag: starts the interactive web UI
	if *builderFlag {
		builder.SetTelemetryTables(pipeline_runs, pipeline_events)
		if err := builder.StartServer(*builderPort, *builderDb); err != nil {
			log.Printf("Failed to start builder: %v", err)
			return 1
		}
		return 0
	}

	// 1. Optional XSD Validation Pass (runs xmllint if -xsd flag is provided)
	if *xsdPath != "" {
		if err := flowcore.ValidateXSD(*filePath, *xsdPath); err != nil {
			outputSystemError(err.Error())
			return 1
		}
	}

	// 2. Load and Parse XML File
	ctx := context.Background()
	fileBytes, verRes, err := LoadResourceVerified(ctx, *filePath, secOpts)
	if err != nil {
		outputSystemError(fmt.Sprintf("Error reading script file: %v", err))
		return 1
	}
	if verRes != nil && verRes.Valid && *debug {
		log.Printf("Digital signature verified successfully: %s via %s (signer: %s)", verRes.Format, verRes.Algorithm, verRes.SignerInfo)
	}

	if *xsltPath != "" {
		xsltBytes, err := os.ReadFile(*xsltPath)
		if err != nil {
			outputSystemError(fmt.Sprintf("Error reading XSLT file: %v", err))
			return 1
		}

		// Generate diagram prior to running XSLT transformation
		diagram, err := generateMermaid(fileBytes)
		if err != nil {
			outputSystemError(fmt.Sprintf("Mermaid generation error: %v", err))
			return 1
		}

		fileBytes, err = ProcessXSLT(fileBytes, xsltBytes, diagram, filePath)
		if err != nil {
			outputSystemError(fmt.Sprintf("XSLT processing error: %v", err))
			return 1
		}
		if *outFile != "" {
			_ = os.WriteFile(*outFile, fileBytes, 0600)
		}
		return 0
	}

	cfg, err := flowcore.ParseXMLConfig(fileBytes)
	if err != nil {
		outputSystemError(fmt.Sprintf("XML parsing error in script file: %v", err))
		return 1
	}

	varConfigs := cfg.Variables
	dbConfigs := cfg.Databases
	preflightNodes := cfg.PreflightNodes
	flowNodes := cfg.FlowNodes

	if *configPath != "" {
		cfgSecOpts := secOpts
		cfgSecOpts.SignaturePath = "" // Explicit -signature flag applies to pipeline file
		configBytes, cfgVerRes, err := LoadResourceVerified(ctx, *configPath, cfgSecOpts)
		if err != nil {
			outputSystemError(fmt.Sprintf("Error reading config override file: %v", err))
			return 1
		}
		if cfgVerRes != nil && cfgVerRes.Valid && *debug {
			log.Printf("Config digital signature verified: %s via %s (signer: %s)", cfgVerRes.Format, cfgVerRes.Algorithm, cfgVerRes.SignerInfo)
		}

		overrideCfg, err := flowcore.ParseXMLConfig(configBytes)
		if err != nil {
			outputSystemError(fmt.Sprintf("XML parsing error in config file: %v", err))
			return 1
		}

		varConfigs = append(varConfigs, overrideCfg.Variables...)
		dbConfigs = append(dbConfigs, overrideCfg.Databases...)
		preflightNodes = append(preflightNodes, overrideCfg.PreflightNodes...)
		flowNodes = append(flowNodes, overrideCfg.FlowNodes...)
	}

	// 3. Semantic AST Validation Pass
	if err := flowcore.ValidateAST(preflightNodes, flowNodes, dbConfigs); err != nil {
		outputSystemError(err.Error())
		return 1
	}

	if *validateOnly {
		outputJSON(&[]flowcore.ScriptResult{{
			ScriptID:      "system",
			ReturnCode:    0,
			ResultsString: "XML pipeline schema (XSD) and AST structure are valid.",
		}})
		return 0
	}

	// Select execution target node slice
	nodes := flowNodes
	if *preflight {
		nodes = preflightNodes
	}

	// 4. Initialize State and Execute Pipeline
	start := time.Now().UTC()
	fmt.Println("Pipeline Start Time:", start.Format("2006-01-02 15:04:05.000 UTC"))
	registry := flowcore.NewRegistry()

	if err := registry.InitVariables(varConfigs); err != nil {
		outputSystemError(err.Error())
		return 1
	}

	applyVariableOverrides(registry, *varOverrides)

	if err := registry.InitDatabases(dbConfigs); err != nil {
		outputSystemError(err.Error())
		return 1
	}
	defer registry.CloseDatabases()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 2)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	executor := flowcore.NewExecutor(registry)
	configureExecutorOptionsPath(executor, resourceSourceLabel(*optionsPath))
	executor.SetVerbose(*debug)
	executor.SetGoPath(*goPath)
	executor.SetInterpHook(func(opts *interp.Options) {
		opts.Unrestricted = false
	})

	// =========================================================================
	// DYNAMIC EVENT SINK ASSEMBLY & DATABASE CONNECTION
	// =========================================================================
	var sinks []flowcore.EventSink
	var logDB *sql.DB
	var driverType string
	var dbSink *DatabaseSink

	// Search dbConfigs in reverse order so -config database overrides take precedence
	var selectedLogDBCfg *flowcore.DatabaseConfig
	for i := len(dbConfigs) - 1; i >= 0; i-- {
		if dbConfigs[i].Name == "log_db" {
			selectedLogDBCfg = &dbConfigs[i]
			break
		}
	}

	if selectedLogDBCfg != nil {
		driverName := selectedLogDBCfg.Driver

		// Expand {{log_db_cs}} using merged variables from XML, -config, and -vars
		expandedDSN := resolveConnectionString(selectedLogDBCfg.ConnectionString, varConfigs, *varOverrides)

		if driverName == "" {
			driverName = detectDriverFromDSN(expandedDSN)
		}

		if *debug {
			log.Printf("Connecting to log_db with resolved DSN: %s", expandedDSN)
		}

		db, err := sql.Open(driverName, expandedDSN)
		if err != nil {
			log.Printf("Warning: failed to open log_db connection: %v", err)
		} else if err := db.PingContext(ctx); err != nil {
			log.Printf("Warning: failed to ping log_db: %v", err)
			_ = db.Close()
		} else {
			logDB = db
			driverType = detectDriverType(logDB)
			if driverType == "unknown" && driverName != "" {
				driverType = driverName
			}

			if *debug && logDB != nil {
				var currentDB string
				if err := logDB.QueryRowContext(ctx, "SELECT DB_NAME()").Scan(&currentDB); err == nil {
					log.Printf("Connected to 'log_db' [%s] with driver dialect: %s", currentDB, driverType)
				} else {
					log.Printf("Connected to 'log_db' with driver dialect: %s", driverType)
				}
			}

			dbSink = NewDatabaseSink(logDB, driverType)
			dbSink.debug = *debug
			dbSink.SetLogNodeOutput(*nodeOutputFlag)
			dbSink.SetRegistry(registry)
			dbSink.RegisterNodes(flowNodes)
			if len(preflightNodes) > 0 {
				dbSink.RegisterNodes(preflightNodes)
			}
			if *debug {
				spid, user, appName := dbSink.SessionIdentity()
				if spid != 0 || user != "" || appName != "" {
					log.Printf("Session identity for 'log_db': SPID=%d, db_user=%s, app_name=%s", spid, user, appName)
				}
			}
			sinks = append(sinks, dbSink)
			defer logDB.Close()
		}
	}

	// Attach console streaming sink if output format is stream
	if strings.ToLower(*format) == "stream" {
		fmt.Println("\n\nutc_runtime,run_id,execution_id,sequence,type,kind,id,status,user_name,hostname,options_path,error,row_counts_read,row_counts_written,row_counts_affected")
		sinks = append(sinks, &TextSink{Writer: os.Stdout})
	}

	// Register single or fan-out multi-sink
	if len(sinks) == 1 {
		executor.SetEventSink(sinks[0])
	} else if len(sinks) > 1 {
		executor.SetEventSink(&MultiSink{Sinks: sinks})
	}
	// =========================================================================

	var cancelOnce sync.Once
	var isCanceling atomic.Bool
	doneChan := make(chan struct{})
	defer close(doneChan)

	handleCancel := func() {
		cancelOnce.Do(func() {
			cancel()
			fmt.Fprintln(os.Stderr, "\n[Control-C] Pipeline execution canceled by user. Cleaning up...")

			// Make a quick attempt to log canceled into pipeline_run
			if logDB != nil {
				logCtx, logCancel := context.WithTimeout(context.Background(), 3*time.Second)
				err := recordRunSummaryToDB(logCtx, logDB, driverType, dbSink, runSummaryParams{
					FilePath:     *filePath,
					ConfigPath:   *configPath,
					OptionsPath:  *optionsPath,
					Status:       "canceled",
					StartedAt:    start,
					TaskCount:    len(nodes),
					ErrorClass:   "canceled",
					ErrorMessage: "Pipeline execution interrupted by user (Control-C)",
					Debug:        *debug,
				})
				if err != nil && *debug {
					log.Printf("Failed to log canceled run summary to database: %v", err)
				}
				logCancel()
			}

			// Cleanly close all database connections
			registry.CloseDatabases()
			if logDB != nil {
				_ = logDB.Close()
			}

			os.Exit(1)
		})
	}

	go func() {
		for {
			select {
			case <-sigChan:
				if isCanceling.Swap(true) {
					fmt.Fprintln(os.Stderr, "\n[Control-C] Forcing immediate exit...")
					os.Exit(1)
				}
				handleCancel()
			case <-doneChan:
				return
			}
		}
	}()

	if strings.ToLower(*format) == "stream" {
		var results flowcore.RunResult
		var execErr error
		if dbSink != nil && dbSink.LogNodeOutput() {
			scriptResults, err := executor.Execute(ctx, nodes)
			execErr = err
			if ctx.Err() != nil {
				handleCancel()
				return 1
			}
			if recErr := dbSink.RecordNodeOutputs(ctx, scriptResults); recErr != nil && *debug {
				log.Printf("Failed to record node outputs to database: %v", recErr)
			}
			runID, statusStr, errClassStr, errMsgStr := dbSink.RunDetails()
			if statusStr == "" {
				if execErr != nil {
					statusStr = string(flowcore.RunStatusFailed)
				} else {
					statusStr = string(flowcore.RunStatusSucceeded)
				}
			}
			userName, hostname := runtimeIdentity()
			results = flowcore.RunResult{
				RunID:        runID,
				Status:       flowcore.RunStatus(statusStr),
				StartedAt:    start,
				FinishedAt:   time.Now().UTC(),
				UserName:     userName,
				Hostname:     hostname,
				OptionsPath:  resourceSourceLabel(*optionsPath),
				ErrorClass:   flowcore.ErrorClass(errClassStr),
				ErrorMessage: errMsgStr,
				Nodes:        make([]flowcore.NodeResult, len(nodes)),
			}
		} else {
			results, execErr = executor.ExecuteRun(ctx, nodes)
			if ctx.Err() != nil {
				handleCancel()
				return 1
			}
		}

		if err := recordRunSummaryToDB(ctx, logDB, driverType, dbSink, runSummaryParams{
			RunID:        results.RunID,
			FilePath:     *filePath,
			ConfigPath:   *configPath,
			OptionsPath:  results.OptionsPath,
			Status:       string(results.Status),
			StartedAt:    results.StartedAt,
			FinishedAt:   results.FinishedAt,
			TaskCount:    len(results.Nodes),
			UserName:     results.UserName,
			Hostname:     results.Hostname,
			ErrorClass:   string(results.ErrorClass),
			ErrorMessage: results.ErrorMessage,
			Debug:        *debug,
		}); err != nil {
			log.Printf("Failed to log run summary to database: %v", err)
		}

		if execErr != nil {
			log.Printf("run %s finished with %s: %s", results.RunID, results.ErrorClass, results.ErrorMessage)
			return 1
		}

		outputStreamSummary(results, filePath, configPath)

	} else {
		results, execErr := executor.Execute(ctx, nodes)
		if ctx.Err() != nil {
			handleCancel()
			return 1
		}

		if dbSink != nil && dbSink.LogNodeOutput() {
			if err := dbSink.RecordNodeOutputs(ctx, results); err != nil && *debug {
				log.Printf("Failed to record node outputs to database: %v", err)
			}
		}

		// Record run summary if log_db connection exists
		if logDB != nil {
			runID, status, errClass, errMsg := "", "succeeded", "", ""
			if dbSink != nil {
				runID, status, errClass, errMsg = dbSink.RunDetails()
			}
			if execErr != nil {
				if status == "" || status == "succeeded" {
					status = "failed"
				}
				if errClass == "" {
					errClass = "ExecutionError"
				}
				if errMsg == "" {
					errMsg = execErr.Error()
				}
			}
			if status == "" {
				status = "succeeded"
			}
			if err := recordRunSummaryToDB(ctx, logDB, driverType, dbSink, runSummaryParams{
				RunID:        runID,
				FilePath:     *filePath,
				ConfigPath:   *configPath,
				OptionsPath:  *optionsPath,
				Status:       status,
				StartedAt:    start,
				TaskCount:    len(nodes),
				ErrorClass:   errClass,
				ErrorMessage: errMsg,
				Debug:        *debug,
			}); err != nil {
				log.Printf("Failed to log run summary to database: %v", err)
			}
		}

		if execErr != nil {
			return 1
		}

		switch strings.ToLower(*format) {
		case "markdown", "md", "table":
			outputMarkdownTable(&results)
		case "text":
			outputText(&results)
		case "json":
			outputRawJSON(&results)
		case "jsonpretty", "prettyjson":
			outputJSON(&results)
		case "csv":
			outputCSV(&results)
		default:
			outputText(&results)
		}
	}

	end := time.Now().UTC()
	duration := end.Sub(start)

	fmt.Println("Pipeline End Time:  ", end.Format("2006-01-02 15:04:05.000 UTC"))
	fmt.Println("Pipeline Duration:  ", duration)
	return 0
}

// resolveConnectionString expands {{variable_name}} templates using XML variables and CLI overrides
// resolveConnectionString expands {{variable_name}} templates using merged variables
func resolveConnectionString(dsn string, varConfigs []flowcore.VariableConfig, varOverrides string) string {
	// Build a map of variable key -> value with correct precedence:
	// 1. Base XML variables (scripts.xml)
	// 2. Override XML variables (-config)
	// 3. CLI variable overrides (-vars)
	varsMap := make(map[string]string)

	for _, v := range varConfigs {
		varsMap[v.Name] = v.Value
	}

	if strings.TrimSpace(varOverrides) != "" {
		pairs := strings.Split(varOverrides, ",")
		for _, pair := range pairs {
			parts := strings.SplitN(strings.TrimSpace(pair), "=", 2)
			if len(parts) == 2 {
				varsMap[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
			}
		}
	}

	resolved := dsn

	// Perform iterative replacement (handles nested variable references)
	for i := 0; i < 3; i++ {
		changed := false
		for k, v := range varsMap {
			placeholder := fmt.Sprintf("{{%s}}", k)
			if strings.Contains(resolved, placeholder) {
				resolved = strings.ReplaceAll(resolved, placeholder, v)
				changed = true
			}
		}
		if !changed {
			break
		}
	}

	return resolved
}
