package flowcore

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	mssql "github.com/microsoft/go-mssqldb"
)

// ETLOptions encapsulates batching and engine-specific performance tuning flags.
type ETLOptions struct {
	BatchSize        int                                                      // Number of rows per batch flush
	Tablock          bool                                                     // Acquire table lock for minimal logging on SQL Server
	CheckConstraints bool                                                     // Enforce target constraints during MSSQL bulk insert
	FireTriggers     bool                                                     // Execute target table triggers during MSSQL bulk insert
	KeepNulls        bool                                                     // Preserve explicit NULL values during MSSQL bulk insert
	SrcConn          *sql.Conn                                                // Optional pinned source connection (session scope)
	DstConn          *sql.Conn                                                // Optional pinned destination connection (session scope)
	SrcTx            *sql.Tx                                                  // Optional active source transaction
	DstTx            *sql.Tx                                                  // Optional active destination transaction
	StageStore       string                                                   // Optional registered HDFS/WebHDFS store for Hive/Impala staged bulk loading
	StagePrefix      string                                                   // Optional HDFS staging directory prefix (default "/tmp/flow_stage")
	StageFormat      string                                                   // Optional staging file format: "tsv" (default) or "csv"
	ProgressInterval time.Duration                                            // Interval between ProgressCallback invocations (default 2s)
	ProgressCallback func(rowsRead, rowsWritten int64, elapsed time.Duration) // Optional live progress callback
}

func isHiveDriver(driver string) bool {
	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "hive", "hive2", "impala", "sparksql":
		return true
	default:
		return false
	}
}

// formatPlaceholder formats query placeholders based on the destination database driver syntax.
func formatPlaceholder(driver string, paramIdx int) string {
	switch strings.ToLower(driver) {
	case "postgres", "postgresql", "pgx", "pq":
		return "$" + strconv.Itoa(paramIdx)
	case "mysql", "mariadb", "sqlite", "sqlite3", "hive", "hive2", "impala", "sparksql", "trino":
		return "?"
	case "oracle", "godror", "go-ora":
		return ":" + strconv.Itoa(paramIdx)
	case "sqlserver", "mssql":
		fallthrough
	default:
		return "@p" + strconv.Itoa(paramIdx)
	}
}

// maxParametersForDriver returns the maximum number of bind parameters supported per statement
// by the target database driver.
func maxParametersForDriver(driver string) int {
	switch strings.ToLower(driver) {
	case "postgres", "postgresql", "pgx", "pq", "mysql", "mariadb":
		return 65535
	case "sqlite", "sqlite3":
		return 32766
	case "oracle", "godror", "go-ora":
		return 32767
	case "hive", "hive2", "impala", "sparksql", "trino":
		return 1000
	case "sqlserver", "mssql":
		fallthrough
	default:
		return 2100
	}
}

// quoteIdent quotes a single SQL identifier according to the target database dialect.
func quoteIdent(driver, ident string) string {
	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "sqlserver", "mssql", "azuresql", "azuread":
		return "[" + strings.ReplaceAll(ident, "]", "]]") + "]"
	case "mysql", "mariadb", "hive", "hive2", "impala", "sparksql":
		return "`" + strings.ReplaceAll(ident, "`", "``") + "`"
	default:
		// ANSI SQL: postgres, postgresql, pgx, pq, oracle, sqlite, sqlite3, trino
		return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
	}
}

// quoteTableRef quotes each dot-separated segment of a SQL table reference.
func quoteTableRef(driver, tableRef string) string {
	parts := strings.Split(strings.TrimSpace(tableRef), ".")
	for i, p := range parts {
		parts[i] = quoteIdent(driver, p)
	}
	return strings.Join(parts, ".")
}

// buildMultiRowInsertSQL constructs a parameterized multi-row INSERT statement using a
// pre-sized strings.Builder without intermediate slice allocations.
func buildMultiRowInsertSQL(driver, targetTable, colList string, numCols, numRows int) string {
	lowerDriver := strings.ToLower(driver)
	var b strings.Builder
	b.Grow(len(targetTable) + len(colList) + 25 + numRows*(numCols*5+3))
	b.WriteString("INSERT INTO ")
	b.WriteString(targetTable)
	b.WriteString(" (")
	b.WriteString(colList)
	b.WriteString(") VALUES ")

	paramIdx := 1
	for r := 0; r < numRows; r++ {
		if r > 0 {
			b.WriteString(", ")
		}
		b.WriteByte('(')
		for c := 0; c < numCols; c++ {
			if c > 0 {
				b.WriteString(", ")
			}
			switch lowerDriver {
			case "postgres", "postgresql", "pgx", "pq":
				b.WriteByte('$')
				b.WriteString(strconv.Itoa(paramIdx))
			case "mysql", "mariadb", "sqlite", "sqlite3", "hive", "hive2", "impala", "sparksql", "trino":
				b.WriteByte('?')
			case "oracle", "godror", "go-ora":
				b.WriteByte(':')
				b.WriteString(strconv.Itoa(paramIdx))
			default:
				b.WriteString("@p")
				b.WriteString(strconv.Itoa(paramIdx))
			}
			paramIdx++
		}
		b.WriteByte(')')
	}
	return b.String()
}

// flushMSSQLBatch performs a native TDS bulk stream copy into MSSQL with configured BulkOptions.
func flushMSSQLBatch(ctx context.Context, dstDB *sql.DB, targetTable string, cols []string, batchRows [][]interface{}, opts ETLOptions) error {
	if len(batchRows) == 0 {
		return nil
	}

	var tx *sql.Tx
	var err error
	ownsTx := false

	if opts.DstTx != nil {
		tx = opts.DstTx
	} else if opts.DstConn != nil {
		tx, err = opts.DstConn.BeginTx(ctx, nil)
		ownsTx = true
	} else {
		tx, err = dstDB.BeginTx(ctx, nil)
		ownsTx = true
	}
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	if ownsTx {
		defer tx.Rollback()
	}

	bulkOpts := mssql.BulkOptions{
		Tablock:          opts.Tablock,
		RowsPerBatch:     len(batchRows),
		CheckConstraints: opts.CheckConstraints,
		FireTriggers:     opts.FireTriggers,
		KeepNulls:        opts.KeepNulls,
	}

	bulkStmt := mssql.CopyIn(targetTable, bulkOpts, cols...)
	stmt, err := tx.PrepareContext(ctx, bulkStmt)
	if err != nil {
		return fmt.Errorf("failed to prepare bulk insert: %w", err)
	}
	defer stmt.Close()

	for _, row := range batchRows {
		if _, err := stmt.ExecContext(ctx, row...); err != nil {
			return fmt.Errorf("bulk copy row execution error: %w", err)
		}
	}

	// Finalize bulk copy stream
	if _, err := stmt.ExecContext(ctx); err != nil {
		return fmt.Errorf("failed to finalize bulk insert: %w", err)
	}

	if ownsTx {
		return tx.Commit()
	}
	return nil
}

// StreamETL streams query results line-by-line from a source database into a target database table.
func StreamETL(ctx context.Context, r *Registry, srcDBName, queryStr, dstDBName, targetTable string, opts ETLOptions) (int64, error) {
	targetTable = strings.TrimSpace(targetTable)
	if err := ValidateSQLTableRef("target_table", targetTable); err != nil {
		return 0, fmt.Errorf("invalid target table: %w", err)
	}

	batchSize := opts.BatchSize
	if batchSize <= 0 {
		batchSize = 10000
	}

	queryStr = r.InterpolateVars(queryStr)

	srcHandle, err := r.GetDBHandle(srcDBName)
	if err != nil {
		return 0, fmt.Errorf("source db error: %w", err)
	}
	srcDB := srcHandle.Conn

	dstHandle, err := r.GetDBHandle(dstDBName)
	if err != nil {
		return 0, fmt.Errorf("destination db error: %w", err)
	}
	dstDB := dstHandle.Conn
	dstDriver := dstHandle.Driver

	var rows *sql.Rows
	if opts.SrcTx != nil {
		rows, err = opts.SrcTx.QueryContext(ctx, queryStr)
	} else if opts.SrcConn != nil {
		rows, err = opts.SrcConn.QueryContext(ctx, queryStr)
	} else {
		rows, err = srcDB.QueryContext(ctx, queryStr)
	}
	if err != nil {
		return 0, fmt.Errorf("source query error: %w", err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return 0, fmt.Errorf("failed to retrieve columns: %w", err)
	}

	numCols := len(cols)
	if numCols == 0 {
		return 0, fmt.Errorf("query returned 0 columns")
	}

	if isHiveDriver(dstDriver) && strings.TrimSpace(opts.StageStore) != "" {
		return streamToHiveViaHDFS(ctx, r, rows, numCols, dstDB, dstDriver, targetTable, opts)
	}

	lowerDstDriver := strings.ToLower(dstDriver)
	isMSSQL := lowerDstDriver == "sqlserver" || lowerDstDriver == "mssql"

	var colList string
	var quotedTargetTable string
	if !isMSSQL {
		quotedCols := make([]string, len(cols))
		for i, c := range cols {
			quotedCols[i] = quoteIdent(dstDriver, c)
		}
		colList = strings.Join(quotedCols, ", ")
		quotedTargetTable = quoteTableRef(dstDriver, targetTable)
	}

	// Enforce dialect-aware parameter limit for non-MSSQL multi-row INSERT statements
	if !isMSSQL {
		maxParams := maxParametersForDriver(dstDriver)
		maxBatchRows := maxParams / numCols
		if maxBatchRows <= 0 {
			maxBatchRows = 1
		}
		if batchSize > maxBatchRows {
			batchSize = maxBatchRows
		}
	}

	var totalInserted int64 = 0
	startTime := time.Now()
	progressInterval := opts.ProgressInterval
	if progressInterval <= 0 {
		progressInterval = 2 * time.Second
	}
	lastReport := startTime.Add(-progressInterval)
	batchRows := make([][]interface{}, 0, batchSize)
	rowArena := make([]interface{}, batchSize*numCols)
	scans := make([]interface{}, numCols)
	var valueArgs []interface{}
	var fullBatchSQL string
	var fullBatchStmt *sql.Stmt
	defer func() {
		if fullBatchStmt != nil {
			_ = fullBatchStmt.Close()
		}
	}()

	if !isMSSQL {
		valueArgs = make([]interface{}, 0, batchSize*numCols)
	}

	flushBatch := func() error {
		nRows := len(batchRows)
		if nRows == 0 {
			return nil
		}

		if isMSSQL {
			if err := flushMSSQLBatch(ctx, dstDB, targetTable, cols, batchRows, opts); err != nil {
				return fmt.Errorf("batch bulk copy error on table '%s': %w", targetTable, err)
			}
		} else {
			valueArgs = valueArgs[:0]
			for _, row := range batchRows {
				valueArgs = append(valueArgs, row...)
			}

			var execErr error
			if nRows == batchSize {
				if fullBatchSQL == "" {
					fullBatchSQL = buildMultiRowInsertSQL(dstDriver, quotedTargetTable, colList, numCols, batchSize)
				}
				if fullBatchStmt == nil {
					if opts.DstTx != nil {
						fullBatchStmt, execErr = opts.DstTx.PrepareContext(ctx, fullBatchSQL)
					} else if opts.DstConn != nil {
						fullBatchStmt, execErr = opts.DstConn.PrepareContext(ctx, fullBatchSQL)
					} else {
						fullBatchStmt, execErr = dstDB.PrepareContext(ctx, fullBatchSQL)
					}
				}
				if execErr == nil && fullBatchStmt != nil {
					_, execErr = fullBatchStmt.ExecContext(ctx, valueArgs...)
				} else {
					// Fallback to direct execution if driver does not support PrepareContext
					execErr = nil
					if opts.DstTx != nil {
						_, execErr = opts.DstTx.ExecContext(ctx, fullBatchSQL, valueArgs...)
					} else if opts.DstConn != nil {
						_, execErr = opts.DstConn.ExecContext(ctx, fullBatchSQL, valueArgs...)
					} else {
						_, execErr = dstDB.ExecContext(ctx, fullBatchSQL, valueArgs...)
					}
				}
			} else {
				insertSQL := buildMultiRowInsertSQL(dstDriver, quotedTargetTable, colList, numCols, nRows)
				if opts.DstTx != nil {
					_, execErr = opts.DstTx.ExecContext(ctx, insertSQL, valueArgs...)
				} else if opts.DstConn != nil {
					_, execErr = opts.DstConn.ExecContext(ctx, insertSQL, valueArgs...)
				} else {
					_, execErr = dstDB.ExecContext(ctx, insertSQL, valueArgs...)
				}
			}
			if execErr != nil {
				return fmt.Errorf("batch insert error on table '%s': %w", targetTable, execErr)
			}
		}

		totalInserted += int64(nRows)
		if opts.ProgressCallback != nil && time.Since(lastReport) >= progressInterval {
			now := time.Now()
			opts.ProgressCallback(totalInserted, totalInserted, now.Sub(startTime))
			lastReport = now
		}
		for i := 0; i < nRows*numCols; i++ {
			rowArena[i] = nil
		}
		batchRows = batchRows[:0]
		return nil
	}

	// When source and destination share the same single pinned connection or transaction,
	// rows must be fully read and closed before executing destination inserts on that same connection.
	sameSingleConn := srcDBName == dstDBName && (opts.SrcTx != nil || opts.DstTx != nil || opts.SrcConn != nil || opts.DstConn != nil)
	var bufferedRows [][]interface{}
	var bufferedVals []interface{}
	if sameSingleConn {
		bufferedVals = make([]interface{}, numCols)
		for i := range scans {
			scans[i] = &bufferedVals[i]
		}
	}

	for rows.Next() {
		select {
		case <-ctx.Done():
			return totalInserted, ctx.Err()
		default:
		}

		if sameSingleConn {
			if err := rows.Scan(scans...); err != nil {
				return totalInserted, fmt.Errorf("row scan error: %w", err)
			}
			rowCopy := make([]interface{}, numCols)
			for i, v := range bufferedVals {
				if b, ok := v.([]byte); ok {
					if utf8.Valid(b) {
						rowCopy[i] = string(b)
					} else {
						cloned := make([]byte, len(b))
						copy(cloned, b)
						rowCopy[i] = cloned
					}
				} else {
					rowCopy[i] = v
				}
				bufferedVals[i] = nil
			}
			bufferedRows = append(bufferedRows, rowCopy)
		} else {
			rowIdx := len(batchRows)
			rowSlice := rowArena[rowIdx*numCols : (rowIdx+1)*numCols]
			for i := 0; i < numCols; i++ {
				scans[i] = &rowSlice[i]
			}
			if err := rows.Scan(scans...); err != nil {
				return totalInserted, fmt.Errorf("row scan error: %w", err)
			}
			for i, v := range rowSlice {
				if b, ok := v.([]byte); ok {
					if utf8.Valid(b) {
						rowSlice[i] = string(b)
					} else {
						cloned := make([]byte, len(b))
						copy(cloned, b)
						rowSlice[i] = cloned
					}
				}
			}
			batchRows = append(batchRows, rowSlice)
			if len(batchRows) >= batchSize {
				if err := flushBatch(); err != nil {
					return totalInserted, err
				}
			}
		}
	}

	if err := rows.Err(); err != nil {
		return totalInserted, fmt.Errorf("rows iteration error: %w", err)
	}
	_ = rows.Close()

	if sameSingleConn {
		for _, r := range bufferedRows {
			batchRows = append(batchRows, r)
			if len(batchRows) >= batchSize {
				if err := flushBatch(); err != nil {
					return totalInserted, err
				}
			}
		}
	}
	if err := flushBatch(); err != nil {
		return totalInserted, err
	}

	return totalInserted, nil
}

// streamToHiveViaHDFS streams source rows directly into a temporary HDFS staging file
// in O(1) memory and executes LOAD DATA INPATH into the destination Hive/Impala table.
func streamToHiveViaHDFS(ctx context.Context, r *Registry, rows *sql.Rows, numCols int, dstDB *sql.DB, dstDriver, targetTable string, opts ETLOptions) (int64, error) {
	hdfsStore, err := r.GetHDFS(opts.StageStore)
	if err != nil {
		return 0, fmt.Errorf("hive stage store error: %w", err)
	}

	prefix := strings.TrimSpace(opts.StagePrefix)
	if prefix == "" {
		prefix = "/tmp/flow_stage"
	}
	format := strings.ToLower(strings.TrimSpace(opts.StageFormat))
	ext := ".tsv"
	if format == "csv" {
		ext = ".csv"
	}
	stagePath := path.Join(prefix, fmt.Sprintf("flow_stage_%s%s", newExecutionID(), ext))

	_ = hdfsStore.MkdirAll(ctx, prefix)

	wc, err := hdfsStore.OpenWriter(ctx, stagePath, true)
	if err != nil {
		return 0, fmt.Errorf("failed opening HDFS staging writer at %q: %w", stagePath, err)
	}
	cleanupStage := true
	defer func() {
		if cleanupStage {
			_ = hdfsStore.Remove(context.Background(), stagePath, false)
		}
	}()

	bw := bufio.NewWriterSize(wc, 64*1024)
	var csvWriter *csv.Writer
	if format == "csv" {
		csvWriter = csv.NewWriter(bw)
	}

	vals := make([]interface{}, numCols)
	scans := make([]interface{}, numCols)
	rowStrs := make([]string, numCols)
	for i := range vals {
		scans[i] = &vals[i]
	}

	var totalRows int64
	startTime := time.Now()
	progressInterval := opts.ProgressInterval
	if progressInterval <= 0 {
		progressInterval = 2 * time.Second
	}
	lastReport := startTime.Add(-progressInterval)

	for rows.Next() {
		select {
		case <-ctx.Done():
			_ = wc.Close()
			return totalRows, ctx.Err()
		default:
		}
		if err := rows.Scan(scans...); err != nil {
			_ = wc.Close()
			return totalRows, fmt.Errorf("row scan error: %w", err)
		}
		for i, v := range vals {
			if v == nil {
				if format == "csv" {
					rowStrs[i] = ""
				} else {
					rowStrs[i] = `\N`
				}
			} else if b, ok := v.([]byte); ok {
				rowStrs[i] = string(b)
			} else {
				rowStrs[i] = fmt.Sprintf("%v", v)
			}
			vals[i] = nil
		}

		if format == "csv" {
			if err := csvWriter.Write(rowStrs); err != nil {
				_ = wc.Close()
				return totalRows, fmt.Errorf("hdfs csv stage write error: %w", err)
			}
		} else {
			for i, cell := range rowStrs {
				if i > 0 {
					_ = bw.WriteByte('\t')
				}
				cell = strings.NewReplacer("\t", " ", "\n", " ", "\r", " ").Replace(cell)
				if _, err := bw.WriteString(cell); err != nil {
					_ = wc.Close()
					return totalRows, fmt.Errorf("hdfs tsv stage write error: %w", err)
				}
			}
			if err := bw.WriteByte('\n'); err != nil {
				_ = wc.Close()
				return totalRows, fmt.Errorf("hdfs tsv newline write error: %w", err)
			}
		}

		totalRows++
		if opts.ProgressCallback != nil && time.Since(lastReport) >= progressInterval {
			now := time.Now()
			opts.ProgressCallback(totalRows, totalRows, now.Sub(startTime))
			lastReport = now
		}
	}
	if err := rows.Err(); err != nil {
		_ = wc.Close()
		return totalRows, fmt.Errorf("rows iteration error: %w", err)
	}
	if csvWriter != nil {
		csvWriter.Flush()
		if err := csvWriter.Error(); err != nil {
			_ = wc.Close()
			return totalRows, fmt.Errorf("hdfs csv stage flush error: %w", err)
		}
	}
	if err := bw.Flush(); err != nil {
		_ = wc.Close()
		return totalRows, fmt.Errorf("hdfs stage buffer flush error: %w", err)
	}
	if err := wc.Close(); err != nil {
		return totalRows, fmt.Errorf("hdfs stage close error: %w", err)
	}

	if totalRows == 0 {
		return 0, nil
	}

	escapedPath := strings.ReplaceAll(stagePath, "'", "\\'")
	loadSQL := fmt.Sprintf("LOAD DATA INPATH '%s' INTO TABLE %s", escapedPath, quoteTableRef(dstDriver, targetTable))
	var execErr error
	if opts.DstTx != nil {
		_, execErr = opts.DstTx.ExecContext(ctx, loadSQL)
	} else if opts.DstConn != nil {
		_, execErr = opts.DstConn.ExecContext(ctx, loadSQL)
	} else {
		_, execErr = dstDB.ExecContext(ctx, loadSQL)
	}
	if execErr != nil {
		return 0, fmt.Errorf("hive LOAD DATA INPATH failed for table '%s': %w", targetTable, execErr)
	}
	cleanupStage = false
	return totalRows, nil
}
