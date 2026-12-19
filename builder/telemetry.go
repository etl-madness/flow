package builder

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/etl-madness/flowcore"
)

const (
	TablePipelineEvents = "pipeline_events"
	TablePipelineRuns   = "pipeline_runs"
)

var (
	activePipelineRunsTable   = flowcore.DefaultTableConfig().PipelineRuns
	activePipelineEventsTable = flowcore.DefaultTableConfig().PipelineEvents
	telemetryMu               sync.RWMutex

	ErrTableNotFound = errors.New("telemetry table not found in database")
)

// SetTelemetryTables configures the active table names for pipeline runs and events.
func SetTelemetryTables(runsTable, eventsTable string) {
	telemetryMu.Lock()
	defer telemetryMu.Unlock()
	if strings.TrimSpace(runsTable) != "" {
		activePipelineRunsTable = strings.TrimSpace(runsTable)
	}
	if strings.TrimSpace(eventsTable) != "" {
		activePipelineEventsTable = strings.TrimSpace(eventsTable)
	}
}

// GetTelemetryTables returns the active table names for pipeline runs and events.
func GetTelemetryTables() (string, string) {
	telemetryMu.RLock()
	defer telemetryMu.RUnlock()
	return activePipelineRunsTable, activePipelineEventsTable
}

// PipelineRunRecord mirrors the schema of pipeline_runs for log inspection.
type PipelineRunRecord struct {
	RunID            string     `json:"run_id"`
	FilePath         string     `json:"file_path"`
	ConfigPath       string     `json:"config_path"`
	Status           string     `json:"status"`
	StartedAt        *time.Time `json:"started_at"`
	FinishedAt       *time.Time `json:"finished_at"`
	DurationMs       int64      `json:"duration_ms"`
	TaskCount        int        `json:"task_count"`
	UserName         string     `json:"user_name"`
	OSUserName       string     `json:"os_user_name,omitempty"`
	DatabaseUserName string     `json:"database_user_name,omitempty"`
	DBUserName       string     `json:"db_user_name,omitempty"`
	SPID             int64      `json:"spid,omitempty"`
	SSPID            int64      `json:"sspid,omitempty"`
	ApplicationName  string     `json:"application_name,omitempty"`
	Hostname         string     `json:"hostname"`
	OptionsPath      string     `json:"options_path"`
	ErrorClass       string     `json:"error_class"`
	ErrorMessage     string     `json:"error_message"`
}

// PipelineEventRecord mirrors the schema of pipeline_events for event inspection.
type PipelineEventRecord struct {
	ID               int64      `json:"id,omitempty"`
	RunID            string     `json:"run_id"`
	ExecutionID      string     `json:"execution_id"`
	SequenceNum      int64      `json:"sequence_num"`
	OccurredAt       *time.Time `json:"occurred_at"`
	EventType        string     `json:"event_type"`
	NodeKind         string     `json:"node_kind"`
	NodeID           string     `json:"node_id"`
	Status           string     `json:"status"`
	UserName         string     `json:"user_name"`
	OSUserName       string     `json:"os_user_name,omitempty"`
	DatabaseUserName string     `json:"database_user_name,omitempty"`
	DBUserName       string     `json:"db_user_name,omitempty"`
	SPID             any        `json:"spid,omitempty"`
	SSPID            any        `json:"sspid,omitempty"`
	ApplicationName  string     `json:"application_name,omitempty"`
	Hostname         string     `json:"hostname"`
	OptionsPath      string     `json:"options_path"`
	ErrorMessage     string     `json:"error_message"`
	RowsRead         int64      `json:"rows_read"`
	RowsWritten      int64      `json:"rows_written"`
	RowsAffected     int64      `json:"rows_affected"`
	NodeOutput       string     `json:"node_output,omitempty"`
}

// isTableNotFoundError detects standard database errors when a table does not exist.
func isTableNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "no such table") ||
		strings.Contains(msg, "does not exist") ||
		strings.Contains(msg, "doesn't exist") ||
		strings.Contains(msg, "invalid object name") ||
		strings.Contains(msg, "table or view does not exist")
}

func parseFlexibleTime(val any) *time.Time {
	if val == nil {
		return nil
	}
	switch v := val.(type) {
	case time.Time:
		t := v.UTC()
		return &t
	case *time.Time:
		if v == nil {
			return nil
		}
		t := v.UTC()
		return &t
	case []byte:
		return parseTimeString(string(v))
	case string:
		return parseTimeString(v)
	default:
		return nil
	}
}

func parseTimeString(s string) *time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	formats := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999 -0700 MST",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05.999999",
		"2006-01-02 15:04:05.999",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			utc := t.UTC()
			return &utc
		}
	}
	return nil
}

// validateBuilderTableName ensures a telemetry table name is a safe SQL identifier
// (<table> or <schema>.<table>) containing only ASCII letters, digits, and underscores.
func validateBuilderTableName(table string) error {
	parts := strings.Split(strings.TrimSpace(table), ".")
	if len(parts) < 1 || len(parts) > 2 {
		return fmt.Errorf("invalid telemetry table name %q", table)
	}
	for _, p := range parts {
		if len(p) == 0 || len(p) > 128 {
			return fmt.Errorf("invalid telemetry table name %q", table)
		}
		for i := 0; i < len(p); i++ {
			ch := p[i]
			isAlpha := (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
			isDigit := ch >= '0' && ch <= '9'
			if !(isAlpha || (i > 0 && isDigit)) {
				return fmt.Errorf("invalid telemetry table name %q", table)
			}
		}
	}
	return nil
}

// QueryPipelineRuns retrieves pipeline execution runs from the selected database.
// resolveBuilderTableName preserves explicit schema prefixes (e.g. "etl.pipeline_runs"),
// qualifies unqualified names on SQL Server using flowcore.DefaultTableConfig().SchemaPrefix(),
// and strips schema prefixes on SQLite.
func resolveBuilderTableName(driver, table string) string {
	d := strings.ToLower(strings.TrimSpace(driver))
	t := strings.TrimSpace(table)
	switch d {
	case "sqlite", "sqlite3":
		return flowcore.BaseTableName(t)
	case "mysql", "mariadb":
		if strings.HasPrefix(strings.ToLower(t), "dbo.") {
			return t[4:]
		}
		return t
	case "sqlserver", "mssql", "azuresql":
		if !strings.Contains(t, ".") {
			return flowcore.DefaultTableConfig().SchemaPrefix() + t
		}
		return t
	default:
		return t
	}
}

func QueryPipelineRuns(ctx context.Context, db *sql.DB, driver string, runsTable string, search string, status string, limit int) ([]PipelineRunRecord, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	if runsTable == "" {
		runsTable = TablePipelineRuns
	}

	targetTable := resolveBuilderTableName(driver, runsTable)
	if err := validateBuilderTableName(targetTable); err != nil {
		return nil, err
	}

	whereParts := []string{"1=1"}
	var args []any
	paramIndex := 1

	replacePlaceholders := func(clause string) string {
		var b strings.Builder
		for i := 0; i < len(clause); i++ {
			if clause[i] == '?' {
				switch driver {
				case "postgres":
					fmt.Fprintf(&b, "$%d", paramIndex)
				case "sqlserver":
					fmt.Fprintf(&b, "@p%d", paramIndex)
				case "oracle":
					fmt.Fprintf(&b, ":%d", paramIndex)
				default:
					b.WriteByte('?')
				}
				paramIndex++
			} else {
				b.WriteByte(clause[i])
			}
		}
		return b.String()
	}

	addFilter := func(clause string, filterArgs ...any) {
		converted := replacePlaceholders(clause)
		whereParts = append(whereParts, converted)
		args = append(args, filterArgs...)
	}

	if status = strings.TrimSpace(status); status != "" && !strings.EqualFold(status, "all") {
		addFilter("LOWER(status) = LOWER(?)", status)
	}

	if search = strings.TrimSpace(search); search != "" {
		pattern := "%" + search + "%"
		var hasAppName bool
		colsCheckRows, colsErr := db.QueryContext(ctx, fmt.Sprintf("SELECT * FROM %s WHERE 1=0", targetTable))
		if colsErr == nil {
			if cNames, cErr := colsCheckRows.Columns(); cErr == nil {
				for _, c := range cNames {
					if strings.EqualFold(c, "application_name") || strings.EqualFold(c, "app_name") {
						hasAppName = true
						break
					}
				}
			}
			_ = colsCheckRows.Close()
		}

		if hasAppName {
			addFilter("(run_id LIKE ? OR file_path LIKE ? OR config_path LIKE ? OR user_name LIKE ? OR hostname LIKE ? OR application_name LIKE ? OR error_class LIKE ? OR error_message LIKE ?)",
				pattern, pattern, pattern, pattern, pattern, pattern, pattern, pattern)
		} else {
			addFilter("(run_id LIKE ? OR file_path LIKE ? OR config_path LIKE ? OR user_name LIKE ? OR hostname LIKE ? OR error_class LIKE ? OR error_message LIKE ?)",
				pattern, pattern, pattern, pattern, pattern, pattern, pattern)
		}
	}

	whereClause := strings.Join(whereParts, " AND ")
	var query string
	switch driver {
	case "sqlserver":
		query = fmt.Sprintf("SELECT TOP (%d) * FROM %s WHERE %s ORDER BY started_at DESC", limit, targetTable, whereClause)
	case "oracle":
		query = fmt.Sprintf("SELECT * FROM %s WHERE %s ORDER BY started_at DESC FETCH FIRST %d ROWS ONLY", targetTable, whereClause, limit)
	default:
		// postgres, mysql, sqlite
		query = fmt.Sprintf("SELECT * FROM %s WHERE %s ORDER BY started_at DESC LIMIT %d", targetTable, whereClause, limit)
	}

	rows, err := db.QueryContext(ctx, query, args...) // #nosec G701 -- targetTable validated via validateBuilderTableName; limit is bounded int; all filters are parameterized
	if err != nil {
		if isTableNotFoundError(err) {
			return nil, ErrTableNotFound
		}
		// If oracle fails on FETCH FIRST, try without FETCH FIRST and cap in memory
		if driver == "oracle" {
			fallbackQuery := fmt.Sprintf("SELECT * FROM %s WHERE %s ORDER BY started_at DESC", targetTable, whereClause) // #nosec G201 -- targetTable validated via validateBuilderTableName; whereClause uses static templates and bound args
			fallbackRows, fallbackErr := db.QueryContext(ctx, fallbackQuery, args...)                                    // #nosec G701 -- targetTable validated via validateBuilderTableName; whereClause uses static templates and bound args
			if fallbackErr != nil {
				return nil, fallbackErr
			}
			rows = fallbackRows
		} else {
			return nil, err
		}
	}
	defer rows.Close()

	colNames, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed retrieving columns for runs: %w", err)
	}

	var runs []PipelineRunRecord
	for rows.Next() {
		var (
			rec          PipelineRunRecord
			runID        sql.NullString
			filePath     sql.NullString
			configPath   sql.NullString
			statusVal    sql.NullString
			startedRaw   any
			finishedRaw  any
			durationMs   sql.NullInt64
			taskCount    sql.NullInt64
			userName     sql.NullString
			osUserName   sql.NullString
			dbUserName   sql.NullString
			spidVal      sql.NullInt64
			sspidVal     sql.NullInt64
			appNameVal   sql.NullString
			hostname     sql.NullString
			optionsPath  sql.NullString
			errorClass   sql.NullString
			errorMessage sql.NullString
			discard      any
		)

		dest := make([]any, len(colNames))
		for i, c := range colNames {
			switch strings.ToLower(c) {
			case "run_id":
				dest[i] = &runID
			case "file_path":
				dest[i] = &filePath
			case "config_path":
				dest[i] = &configPath
			case "status":
				dest[i] = &statusVal
			case "started_at":
				dest[i] = &startedRaw
			case "finished_at":
				dest[i] = &finishedRaw
			case "duration_ms":
				dest[i] = &durationMs
			case "task_count":
				dest[i] = &taskCount
			case "user_name":
				dest[i] = &userName
			case "os_user_name":
				dest[i] = &osUserName
			case "db_user_name", "database_user_name":
				dest[i] = &dbUserName
			case "spid":
				dest[i] = &spidVal
			case "sspid":
				dest[i] = &sspidVal
			case "application_name", "app_name":
				dest[i] = &appNameVal
			case "hostname":
				dest[i] = &hostname
			case "options_path":
				dest[i] = &optionsPath
			case "error_class":
				dest[i] = &errorClass
			case "error_message":
				dest[i] = &errorMessage
			default:
				dest[i] = &discard
			}
		}

		if err := rows.Scan(dest...); err != nil {
			return nil, fmt.Errorf("failed scanning pipeline run row: %w", err)
		}

		rec.RunID = runID.String
		rec.FilePath = filePath.String
		rec.ConfigPath = configPath.String
		rec.Status = statusVal.String
		rec.StartedAt = parseFlexibleTime(startedRaw)
		rec.FinishedAt = parseFlexibleTime(finishedRaw)
		rec.DurationMs = durationMs.Int64
		rec.TaskCount = int(taskCount.Int64)
		rec.UserName = userName.String
		rec.OSUserName = osUserName.String
		if rec.OSUserName == "" {
			rec.OSUserName = rec.UserName
		}
		if rec.UserName == "" {
			rec.UserName = rec.OSUserName
		}
		rec.DBUserName = dbUserName.String
		rec.DatabaseUserName = dbUserName.String
		if sspidVal.Valid && sspidVal.Int64 != 0 {
			rec.SSPID = sspidVal.Int64
		} else {
			rec.SSPID = spidVal.Int64
		}
		if spidVal.Valid && spidVal.Int64 != 0 {
			rec.SPID = spidVal.Int64
		} else {
			rec.SPID = rec.SSPID
		}
		rec.ApplicationName = appNameVal.String
		rec.Hostname = hostname.String
		rec.OptionsPath = optionsPath.String
		rec.ErrorClass = errorClass.String
		rec.ErrorMessage = errorMessage.String

		runs = append(runs, rec)
		if len(runs) >= limit {
			break
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return runs, nil
}

func parseSPIDValue(raw any) any {
	if raw == nil {
		return nil
	}
	switch v := raw.(type) {
	case int64:
		if v == 0 {
			return nil
		}
		return v
	case int:
		if v == 0 {
			return nil
		}
		return int64(v)
	case int32:
		if v == 0 {
			return nil
		}
		return int64(v)
	case []byte:
		str := strings.TrimSpace(string(v))
		if str == "" {
			return nil
		}
		if n, err := strconv.ParseInt(str, 10, 64); err == nil {
			if n == 0 {
				return nil
			}
			return n
		}
		return str
	case string:
		str := strings.TrimSpace(v)
		if str == "" {
			return nil
		}
		if n, err := strconv.ParseInt(str, 10, 64); err == nil {
			if n == 0 {
				return nil
			}
			return n
		}
		return str
	default:
		str := strings.TrimSpace(fmt.Sprintf("%v", raw))
		if str == "" || str == "<nil>" {
			return nil
		}
		if n, err := strconv.ParseInt(str, 10, 64); err == nil {
			if n == 0 {
				return nil
			}
			return n
		}
		return str
	}
}

// QueryPipelineEvents retrieves step-level telemetry events for a given run_id.
func QueryPipelineEvents(ctx context.Context, db *sql.DB, driver string, eventsTable, runID string) ([]PipelineEventRecord, error) {
	if eventsTable == "" {
		eventsTable = TablePipelineEvents
	}

	targetTable := resolveBuilderTableName(driver, eventsTable)
	if err := validateBuilderTableName(targetTable); err != nil {
		return nil, err
	}

	placeholder := "?"
	switch driver {
	case "postgres":
		placeholder = "$1"
	case "sqlserver":
		placeholder = "@p1"
	case "oracle":
		placeholder = ":1"
	}

	query := fmt.Sprintf("SELECT * FROM %s WHERE run_id = %s ORDER BY sequence_num ASC", targetTable, placeholder) // #nosec G201 -- targetTable validated via validateBuilderTableName; placeholder is dialect-selected constant

	rows, err := db.QueryContext(ctx, query, runID)
	if err != nil {
		if isTableNotFoundError(err) {
			return nil, ErrTableNotFound
		}
		return nil, err
	}
	defer rows.Close()

	colNames, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed retrieving columns for events: %w", err)
	}

	var events []PipelineEventRecord
	for rows.Next() {
		var (
			rec          PipelineEventRecord
			idVal        sql.NullInt64
			runIDVal     sql.NullString
			execID       sql.NullString
			seqNum       sql.NullInt64
			occurredRaw  any
			eventType    sql.NullString
			nodeKind     sql.NullString
			nodeID       sql.NullString
			statusVal    sql.NullString
			userName     sql.NullString
			osUserName   sql.NullString
			dbUserName   sql.NullString
			spidRaw      any
			sspidRaw     any
			appNameVal   sql.NullString
			hostname     sql.NullString
			optionsPath  sql.NullString
			errorMessage sql.NullString
			rowsRead     sql.NullInt64
			rowsWritten  sql.NullInt64
			rowsAffected sql.NullInt64
			nodeOutput   sql.NullString
			discard      any
		)

		dest := make([]any, len(colNames))
		for i, c := range colNames {
			switch strings.ToLower(c) {
			case "id":
				dest[i] = &idVal
			case "run_id":
				dest[i] = &runIDVal
			case "execution_id":
				dest[i] = &execID
			case "sequence_num":
				dest[i] = &seqNum
			case "occurred_at":
				dest[i] = &occurredRaw
			case "event_type":
				dest[i] = &eventType
			case "node_kind":
				dest[i] = &nodeKind
			case "node_id":
				dest[i] = &nodeID
			case "status":
				dest[i] = &statusVal
			case "user_name":
				dest[i] = &userName
			case "os_user_name":
				dest[i] = &osUserName
			case "db_user_name", "database_user_name":
				dest[i] = &dbUserName
			case "spid":
				dest[i] = &spidRaw
			case "sspid":
				dest[i] = &sspidRaw
			case "application_name", "app_name":
				dest[i] = &appNameVal
			case "hostname":
				dest[i] = &hostname
			case "options_path":
				dest[i] = &optionsPath
			case "error_message":
				dest[i] = &errorMessage
			case "rows_read":
				dest[i] = &rowsRead
			case "rows_written":
				dest[i] = &rowsWritten
			case "rows_affected":
				dest[i] = &rowsAffected
			case "node_output":
				dest[i] = &nodeOutput
			default:
				dest[i] = &discard
			}
		}

		if err := rows.Scan(dest...); err != nil {
			return nil, fmt.Errorf("failed scanning pipeline event row: %w", err)
		}

		rec.ID = idVal.Int64
		rec.RunID = runIDVal.String
		rec.ExecutionID = execID.String
		rec.SequenceNum = seqNum.Int64
		rec.OccurredAt = parseFlexibleTime(occurredRaw)
		rec.EventType = eventType.String
		rec.NodeKind = nodeKind.String
		rec.NodeID = nodeID.String
		rec.Status = statusVal.String
		rec.UserName = userName.String
		rec.OSUserName = osUserName.String
		if rec.OSUserName == "" {
			rec.OSUserName = rec.UserName
		}
		if rec.UserName == "" {
			rec.UserName = rec.OSUserName
		}
		rec.DBUserName = dbUserName.String
		rec.DatabaseUserName = dbUserName.String
		rec.SSPID = parseSPIDValue(sspidRaw)
		rec.SPID = parseSPIDValue(spidRaw)
		if rec.SPID == nil && rec.SSPID != nil {
			rec.SPID = rec.SSPID
		}
		if rec.SSPID == nil && rec.SPID != nil {
			rec.SSPID = rec.SPID
		}
		rec.ApplicationName = appNameVal.String
		rec.Hostname = hostname.String
		rec.OptionsPath = optionsPath.String
		rec.ErrorMessage = errorMessage.String
		rec.RowsRead = rowsRead.Int64
		rec.RowsWritten = rowsWritten.Int64
		rec.RowsAffected = rowsAffected.Int64
		rec.NodeOutput = nodeOutput.String

		events = append(events, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}
