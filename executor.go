package flowcore

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	htmltemplate "html/template"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"text/template"
	"time"

	"github.com/antchfx/xmlquery"
	badger "github.com/dgraph-io/badger/v4"
	redis "github.com/redis/go-redis/v9"
	"github.com/spyzhov/ajson"
	"github.com/traefik/yaegi/interp"
	"github.com/traefik/yaegi/stdlib"
	"github.com/xuri/excelize/v2"
	lua "github.com/yuin/gopher-lua"
	goBolt "go.etcd.io/bbolt"
	clientv3 "go.etcd.io/etcd/client/v3"
	"gopkg.in/yaml.v3"
)

// ScriptResult represents the complete outcome of a single executed script or loop block.
type ScriptResult struct {
	ScriptID      string `json:"script_id"`          // Unique script identifier
	ReturnCode    any    `json:"return_code"`        // 0 on success, or error details on failure
	ResultsString string `json:"results_string"`     // Output logs, driver queries, or execution results
	Duration      string `json:"duration,omitempty"` // Cumulative execution time
}

// templateCacheKey uniquely identifies a parsed template by name and source content.
type templateCacheKey struct {
	name    string
	content string
}

const maxCachedTemplates = 256

// Executor orchestrates recursive pipeline AST node executions.
type Executor struct {
	registry        *Registry
	resultsMu       sync.Mutex
	sinksMu         sync.RWMutex
	eventSinks      []EventSink
	verbose         atomic.Bool
	goPath          string
	optionsPath     string
	workDir         string
	sandboxMode     bool
	sandboxExplicit bool
	txMu            sync.RWMutex
	activeTxs       map[string][]*sql.Tx   // Stack of active transactions per database
	activeConns     map[string][]*sql.Conn // Stack of pinned session connections per database
	runsMu          sync.RWMutex
	activeRuns      map[string]context.CancelFunc // Active in-flight runs keyed by RunID
	interpHook      func(*interp.Options)
	tmplMu          sync.RWMutex
	textTmplCache   map[templateCacheKey]*template.Template
	htmlTmplCache   map[templateCacheKey]*htmltemplate.Template
}

// NewExecutor creates and returns a new Executor configured with the provided Registry.
func NewExecutor(r *Registry) *Executor {
	wd := ""
	if r != nil {
		wd = r.WorkDir()
	}
	return &Executor{
		registry:      r,
		workDir:       wd,
		activeTxs:     make(map[string][]*sql.Tx),
		activeConns:   make(map[string][]*sql.Conn),
		activeRuns:    make(map[string]context.CancelFunc),
		textTmplCache: make(map[templateCacheKey]*template.Template),
		htmlTmplCache: make(map[templateCacheKey]*htmltemplate.Template),
	}
}

// SetWorkDir configures a per-execution confined working directory for all
// script subprocesses (cmd.Dir) and file-based pipeline nodes. When non-empty,
// all relative paths resolve inside dir and any attempt to escape dir fails.
func (e *Executor) SetWorkDir(dir string) {
	e.workDir = strings.TrimSpace(dir)
	if e.registry != nil {
		e.registry.SetWorkDir(e.workDir)
	}
}

// WorkDir returns the configured per-execution working directory, or empty string if unset.
func (e *Executor) WorkDir() string {
	return e.workDir
}

// SetSandboxMode explicitly enables or disables Yaegi Go script sandboxing.
// When not explicitly set, sandboxing defaults to enabled whenever workDir is non-empty.
func (e *Executor) SetSandboxMode(enabled bool) {
	e.sandboxMode = enabled
	e.sandboxExplicit = true
}

func (e *Executor) isSandboxEnabled() bool {
	if e.sandboxExplicit {
		return e.sandboxMode
	}
	return strings.TrimSpace(e.workDir) != ""
}

func buildConfinementSymbols(workDir string) interp.Exports {
	confined := make(interp.Exports, len(stdlib.Symbols))
	for pkg, syms := range stdlib.Symbols {
		switch pkg {
		case "os/exec/exec", "syscall/syscall", "unsafe/unsafe", "plugin/plugin", "runtime/debug/debug":
			continue
		}
		confined[pkg] = syms
	}

	if origOS, ok := confined["os/os"]; ok {
		osCopy := make(map[string]reflect.Value, len(origOS))
		for k, v := range origOS {
			osCopy[k] = v
		}

		osCopy["Open"] = reflect.ValueOf(func(name string) (*os.File, error) {
			resolved, err := ResolveConfinedPath(workDir, name)
			if err != nil {
				return nil, err
			}
			return os.Open(resolved)
		})
		osCopy["OpenFile"] = reflect.ValueOf(func(name string, flag int, perm os.FileMode) (*os.File, error) {
			resolved, err := ResolveConfinedPath(workDir, name)
			if err != nil {
				return nil, err
			}
			return os.OpenFile(resolved, flag, perm)
		})
		osCopy["ReadFile"] = reflect.ValueOf(func(name string) ([]byte, error) {
			resolved, err := ResolveConfinedPath(workDir, name)
			if err != nil {
				return nil, err
			}
			return os.ReadFile(resolved)
		})
		osCopy["WriteFile"] = reflect.ValueOf(func(name string, data []byte, perm os.FileMode) error {
			resolved, err := ResolveConfinedPath(workDir, name)
			if err != nil {
				return err
			}
			return os.WriteFile(resolved, data, perm)
		})
		osCopy["Create"] = reflect.ValueOf(func(name string) (*os.File, error) {
			resolved, err := ResolveConfinedPath(workDir, name)
			if err != nil {
				return nil, err
			}
			return os.Create(resolved)
		})
		osCopy["Remove"] = reflect.ValueOf(func(name string) error {
			resolved, err := ResolveConfinedPath(workDir, name)
			if err != nil {
				return err
			}
			return os.Remove(resolved)
		})
		osCopy["RemoveAll"] = reflect.ValueOf(func(path string) error {
			resolved, err := ResolveConfinedPath(workDir, path)
			if err != nil {
				return err
			}
			return os.RemoveAll(resolved)
		})
		osCopy["Mkdir"] = reflect.ValueOf(func(name string, perm os.FileMode) error {
			resolved, err := ResolveConfinedPath(workDir, name)
			if err != nil {
				return err
			}
			return os.Mkdir(resolved, perm)
		})
		osCopy["MkdirAll"] = reflect.ValueOf(func(path string, perm os.FileMode) error {
			resolved, err := ResolveConfinedPath(workDir, path)
			if err != nil {
				return err
			}
			return os.MkdirAll(resolved, perm)
		})
		osCopy["Stat"] = reflect.ValueOf(func(name string) (os.FileInfo, error) {
			resolved, err := ResolveConfinedPath(workDir, name)
			if err != nil {
				return nil, err
			}
			return os.Stat(resolved)
		})
		osCopy["Lstat"] = reflect.ValueOf(func(name string) (os.FileInfo, error) {
			resolved, err := ResolveConfinedPath(workDir, name)
			if err != nil {
				return nil, err
			}
			return os.Lstat(resolved)
		})
		osCopy["Rename"] = reflect.ValueOf(func(oldpath, newpath string) error {
			resolvedOld, err := ResolveConfinedPath(workDir, oldpath)
			if err != nil {
				return err
			}
			resolvedNew, err := ResolveConfinedPath(workDir, newpath)
			if err != nil {
				return err
			}
			return os.Rename(resolvedOld, resolvedNew)
		})

		confined["os/os"] = osCopy
	}

	return confined
}

func (e *Executor) resolvePath(rawPath string) (string, error) {
	return ResolveConfinedPath(e.workDir, rawPath)
}

func (e *Executor) getOrParseTextTemplate(name, content string) (*template.Template, error) {
	key := templateCacheKey{name: name, content: content}
	e.tmplMu.RLock()
	if tmpl, ok := e.textTmplCache[key]; ok {
		e.tmplMu.RUnlock()
		return tmpl, nil
	}
	e.tmplMu.RUnlock()

	tmpl, err := template.New(name).Option("missingkey=zero").Parse(content)
	if err != nil {
		return nil, err
	}

	e.tmplMu.Lock()
	if e.textTmplCache == nil || len(e.textTmplCache) >= maxCachedTemplates {
		e.textTmplCache = make(map[templateCacheKey]*template.Template)
	}
	e.textTmplCache[key] = tmpl
	e.tmplMu.Unlock()
	return tmpl, nil
}

func (e *Executor) getOrParseHTMLTemplate(name, content string) (*htmltemplate.Template, error) {
	key := templateCacheKey{name: name, content: content}
	e.tmplMu.RLock()
	if tmpl, ok := e.htmlTmplCache[key]; ok {
		e.tmplMu.RUnlock()
		return tmpl, nil
	}
	e.tmplMu.RUnlock()

	tmpl, err := htmltemplate.New(name).Option("missingkey=zero").Parse(content)
	if err != nil {
		return nil, err
	}

	e.tmplMu.Lock()
	if e.htmlTmplCache == nil || len(e.htmlTmplCache) >= maxCachedTemplates {
		e.htmlTmplCache = make(map[templateCacheKey]*htmltemplate.Template)
	}
	e.htmlTmplCache[key] = tmpl
	e.tmplMu.Unlock()
	return tmpl, nil
}
func (e *Executor) SetGoPath(goPath string) {
	e.goPath = goPath
}
func (e *Executor) SetInterpreterHook(hook func(*interp.Options)) {
	e.interpHook = hook
}
func (e *Executor) SetInterpHook(hook func(*interp.Options)) {
	e.interpHook = hook
}
func (e *Executor) SetEventSink(sink EventSink) {
	e.SetEventSinks(sink)
}
func (e *Executor) SetEventSinks(sinks ...EventSink) {
	e.sinksMu.Lock()
	defer e.sinksMu.Unlock()
	e.eventSinks = append([]EventSink(nil), sinks...)
}
func (e *Executor) AddEventSink(sink EventSink) {
	if sink == nil {
		return
	}
	e.sinksMu.Lock()
	defer e.sinksMu.Unlock()
	e.eventSinks = append(e.eventSinks, sink)
}
func (e *Executor) SetVerbose(verbose bool) {
	e.verbose.Store(verbose)
}

func (e *Executor) SetOptionsPath(path string) {
	e.optionsPath = path
}

func (e *Executor) getGoInterpreter(ctx context.Context, script ScriptItem, opts interp.Options) (*interp.Interpreter, error) {
	interpInstance := interp.New(opts)
	symbols := stdlib.Symbols
	if e.isSandboxEnabled() {
		symbols = buildConfinementSymbols(e.workDir)
	}
	if err := interpInstance.Use(symbols); err != nil {
		return nil, fmt.Errorf("failed to load stdlib symbols: %w", err)
	}

	dbExports := map[string]reflect.Value{
		"Get": reflect.ValueOf(e.registry.GetDB),
		"StreamETL": reflect.ValueOf(func(srcDB, query, dstDB, targetTable string, opts ETLOptions) (int64, error) {
			if opts.SrcTx == nil {
				opts.SrcTx = e.getActiveTx(srcDB)
			}
			if opts.DstTx == nil {
				opts.DstTx = e.getActiveTx(dstDB)
			}
			if opts.SrcConn == nil {
				opts.SrcConn = e.getActiveConn(srcDB)
			}
			if opts.DstConn == nil {
				opts.DstConn = e.getActiveConn(dstDB)
			}
			return StreamETL(ctx, e.registry, srcDB, query, dstDB, targetTable, opts) // Uses closure ctx
		}),
	}

	varsExports := map[string]reflect.Value{
		"Get":         reflect.ValueOf(e.registry.GetVar),
		"GetAll":      reflect.ValueOf(e.registry.CopyVariables),
		"GetString":   reflect.ValueOf(e.registry.GetVarString),
		"GetInt":      reflect.ValueOf(e.registry.GetVarInt),
		"GetBool":     reflect.ValueOf(e.registry.GetVarBool),
		"GetFloat":    reflect.ValueOf(e.registry.GetVarFloat),
		"GetTime":     reflect.ValueOf(e.registry.GetVarTime),
		"GetDateTime": reflect.ValueOf(e.registry.GetVarTime),
	}

	if err := interpInstance.Use(interp.Exports{
		"host/db":        dbExports,
		"host/vars":      varsExports,
		"host/db/db":     dbExports,
		"host/vars/vars": varsExports,
	}); err != nil {
		return nil, fmt.Errorf("failed to export packages: %w", err)
	}

	return interpInstance, nil
}

func (e *Executor) executeLuaScript(ctx context.Context, code string, outBuf *bytes.Buffer) error {
	L := lua.NewState()
	defer L.Close()
	L.SetContext(ctx)

	variables := e.registry.CopyVariables()
	interpolatedCode := interpolateVars(code, variables)

	// Redirect Lua global print(...) to outBuf
	L.SetGlobal("print", L.NewFunction(func(L *lua.LState) int {
		top := L.GetTop()
		for i := 1; i <= top; i++ {
			outBuf.WriteString(L.ToStringMeta(L.Get(i)).String())
			if i != top {
				outBuf.WriteString("\t")
			}
		}
		outBuf.WriteString("\n")
		return 0
	}))

	// Helper to support both vars.Func(k) and vars:Func(k)
	extractKeyArg := func(L *lua.LState) string {
		if L.GetTop() >= 2 {
			if _, ok := L.Get(1).(*lua.LTable); ok {
				return L.CheckString(2)
			}
		}
		return L.CheckString(1)
	}

	varsTable := L.NewTable()
	L.SetField(varsTable, "Get", L.NewFunction(func(L *lua.LState) int {
		key := extractKeyArg(L)
		val := e.registry.GetVar(key)
		L.Push(goValueToLua(L, val))
		return 1
	}))
	L.SetField(varsTable, "GetString", L.NewFunction(func(L *lua.LState) int {
		key := extractKeyArg(L)
		L.Push(lua.LString(e.registry.GetVarString(key)))
		return 1
	}))
	L.SetField(varsTable, "GetInt", L.NewFunction(func(L *lua.LState) int {
		key := extractKeyArg(L)
		L.Push(lua.LNumber(e.registry.GetVarInt(key)))
		return 1
	}))
	L.SetField(varsTable, "GetNumber", L.NewFunction(func(L *lua.LState) int {
		key := extractKeyArg(L)
		L.Push(lua.LNumber(e.registry.GetVarFloat(key)))
		return 1
	}))
	L.SetField(varsTable, "GetFloat", L.NewFunction(func(L *lua.LState) int {
		key := extractKeyArg(L)
		L.Push(lua.LNumber(e.registry.GetVarFloat(key)))
		return 1
	}))
	L.SetField(varsTable, "GetBool", L.NewFunction(func(L *lua.LState) int {
		key := extractKeyArg(L)
		L.Push(lua.LBool(e.registry.GetVarBool(key)))
		return 1
	}))
	L.SetField(varsTable, "GetAll", L.NewFunction(func(L *lua.LState) int {
		allVars := e.registry.CopyVariables()
		tbl := L.NewTable()
		for k, v := range allVars {
			L.SetField(tbl, k, goValueToLua(L, v))
		}
		L.Push(tbl)
		return 1
	}))
	L.SetField(varsTable, "Set", L.NewFunction(func(L *lua.LState) int {
		var key string
		var lval lua.LValue
		if L.GetTop() >= 3 {
			if _, ok := L.Get(1).(*lua.LTable); ok {
				key = L.CheckString(2)
				lval = L.Get(3)
			}
		}
		if key == "" {
			key = L.CheckString(1)
			lval = L.Get(2)
		}
		e.registry.SetVar(key, luaValueToGo(lval))
		return 0
	}))

	L.SetGlobal("vars", varsTable)

	return L.DoString(interpolatedCode)
}

func goValueToLua(L *lua.LState, val any) lua.LValue {
	if val == nil {
		return lua.LNil
	}
	switch v := val.(type) {
	case bool:
		return lua.LBool(v)
	case int:
		return lua.LNumber(v)
	case int8:
		return lua.LNumber(v)
	case int16:
		return lua.LNumber(v)
	case int32:
		return lua.LNumber(v)
	case int64:
		return lua.LNumber(v)
	case uint:
		return lua.LNumber(v)
	case uint8:
		return lua.LNumber(v)
	case uint16:
		return lua.LNumber(v)
	case uint32:
		return lua.LNumber(v)
	case uint64:
		return lua.LNumber(v)
	case float32:
		return lua.LNumber(v)
	case float64:
		return lua.LNumber(v)
	case string:
		return lua.LString(v)
	case []any:
		tbl := L.NewTable()
		for _, item := range v {
			tbl.Append(goValueToLua(L, item))
		}
		return tbl
	case map[string]any:
		tbl := L.NewTable()
		for k, item := range v {
			L.SetField(tbl, k, goValueToLua(L, item))
		}
		return tbl
	default:
		return lua.LString(fmt.Sprintf("%v", v))
	}
}

func luaValueToGo(lval lua.LValue) any {
	switch v := lval.(type) {
	case *lua.LNilType:
		return nil
	case lua.LBool:
		return bool(v)
	case lua.LNumber:
		f := float64(v)
		if f == float64(int64(f)) {
			return int(f)
		}
		return f
	case lua.LString:
		return string(v)
	case *lua.LTable:
		maxn := v.MaxN()
		if maxn > 0 {
			arr := make([]any, 0, maxn)
			for i := 1; i <= maxn; i++ {
				arr = append(arr, luaValueToGo(v.RawGetInt(i)))
			}
			return arr
		}
		m := make(map[string]any)
		v.ForEach(func(k, val lua.LValue) {
			m[k.String()] = luaValueToGo(val)
		})
		return m
	default:
		return lval.String()
	}
}

func (e *Executor) pushTx(dbName string, tx *sql.Tx) {
	e.txMu.Lock()
	defer e.txMu.Unlock()
	if e.activeTxs == nil {
		e.activeTxs = make(map[string][]*sql.Tx)
	}
	e.activeTxs[dbName] = append(e.activeTxs[dbName], tx)
}

func (e *Executor) popTx(dbName string) *sql.Tx {
	e.txMu.Lock()
	defer e.txMu.Unlock()
	stack := e.activeTxs[dbName]
	if len(stack) == 0 {
		return nil
	}
	top := stack[len(stack)-1]
	e.activeTxs[dbName] = stack[:len(stack)-1]
	if len(e.activeTxs[dbName]) == 0 {
		delete(e.activeTxs, dbName)
	}
	return top
}

// getActiveTx returns the active transaction for the specified database if one exists.
func (e *Executor) getActiveTx(dbName string) *sql.Tx {
	e.txMu.RLock()
	defer e.txMu.RUnlock()
	stack := e.activeTxs[dbName]
	if len(stack) == 0 {
		return nil
	}
	return stack[len(stack)-1]
}

func (e *Executor) pushConn(dbName string, conn *sql.Conn) {
	e.txMu.Lock()
	defer e.txMu.Unlock()
	if e.activeConns == nil {
		e.activeConns = make(map[string][]*sql.Conn)
	}
	e.activeConns[dbName] = append(e.activeConns[dbName], conn)
}

func (e *Executor) popConn(dbName string) *sql.Conn {
	e.txMu.Lock()
	defer e.txMu.Unlock()
	stack := e.activeConns[dbName]
	if len(stack) == 0 {
		return nil
	}
	top := stack[len(stack)-1]
	e.activeConns[dbName] = stack[:len(stack)-1]
	if len(e.activeConns[dbName]) == 0 {
		delete(e.activeConns, dbName)
	}
	return top
}

// getActiveConn returns the active pinned session connection for the specified database if one exists.
func (e *Executor) getActiveConn(dbName string) *sql.Conn {
	e.txMu.RLock()
	defer e.txMu.RUnlock()
	stack := e.activeConns[dbName]
	if len(stack) == 0 {
		return nil
	}
	return stack[len(stack)-1]
}

// getActiveTarget returns both the active transaction and pinned session connection for a database
// under a single RLock acquisition.
func (e *Executor) getActiveTarget(dbName string) (*sql.Tx, *sql.Conn) {
	e.txMu.RLock()
	var tx *sql.Tx
	if stack := e.activeTxs[dbName]; len(stack) > 0 {
		tx = stack[len(stack)-1]
	}
	var conn *sql.Conn
	if stack := e.activeConns[dbName]; len(stack) > 0 {
		conn = stack[len(stack)-1]
	}
	e.txMu.RUnlock()
	return tx, conn
}

// querySQLContext executes a SQL query using the active transaction, pinned session connection, or database pool.
func (e *Executor) querySQLContext(ctx context.Context, dbName string, queryStr string, args ...any) (*sql.Rows, error) {
	tx, conn := e.getActiveTarget(dbName)
	if tx != nil {
		return tx.QueryContext(ctx, queryStr, args...)
	}
	if conn != nil {
		return conn.QueryContext(ctx, queryStr, args...)
	}
	dbConn, err := e.registry.GetDB(dbName)
	if err != nil {
		return nil, err
	}
	return dbConn.QueryContext(ctx, queryStr, args...)
}

// execSQLContext executes a SQL statement using the active transaction, pinned session connection, or database pool.
func (e *Executor) execSQLContext(ctx context.Context, dbName string, queryStr string, args ...any) (sql.Result, error) {
	tx, conn := e.getActiveTarget(dbName)
	if tx != nil {
		return tx.ExecContext(ctx, queryStr, args...)
	}
	if conn != nil {
		return conn.ExecContext(ctx, queryStr, args...)
	}
	dbConn, err := e.registry.GetDB(dbName)
	if err != nil {
		return nil, err
	}
	return dbConn.ExecContext(ctx, queryStr, args...)
}

// Execute triggers sequential or parallel tree evaluation for a slice of PipelineNodes.
func (e *Executor) Execute(ctx context.Context, nodes []PipelineNode) ([]ScriptResult, error) {
	_, results, err := e.executeRun(ctx, nodes)
	return results, err
}

// ExecuteRun executes nodes and returns structured run and node lifecycle results.
func (e *Executor) ExecuteRun(ctx context.Context, nodes []PipelineNode) (RunResult, error) {
	run, _, err := e.executeRun(ctx, nodes)
	return run, err
}

// CancelRun cancels a specific in-flight run by RunID. Returns true if the run
// was active and canceled, or false if no active run matched runID.
func (e *Executor) CancelRun(runID string) bool {
	e.runsMu.RLock()
	cancel, ok := e.activeRuns[runID]
	e.runsMu.RUnlock()
	if !ok || cancel == nil {
		return false
	}
	cancel()
	return true
}

// ActiveRunIDs returns a snapshot of all currently active RunIDs on this Executor.
func (e *Executor) ActiveRunIDs() []string {
	e.runsMu.RLock()
	defer e.runsMu.RUnlock()
	ids := make([]string, 0, len(e.activeRuns))
	for id := range e.activeRuns {
		ids = append(ids, id)
	}
	return ids
}

func (e *Executor) executeRun(ctx context.Context, nodes []PipelineNode) (RunResult, []ScriptResult, error) {
	var results []ScriptResult
	e.sinksMu.RLock()
	sinks := append([]EventSink(nil), e.eventSinks...)
	e.sinksMu.RUnlock()
	collector := newRunCollector(sinks, e.optionsPath)

	runCtx, cancel := context.WithCancel(ctx)
	runID := collector.run.RunID
	e.runsMu.Lock()
	if e.activeRuns == nil {
		e.activeRuns = make(map[string]context.CancelFunc)
	}
	e.activeRuns[runID] = cancel
	e.runsMu.Unlock()
	defer func() {
		e.runsMu.Lock()
		delete(e.activeRuns, runID)
		e.runsMu.Unlock()
		cancel()
	}()

	collector.emit(runCtx, ExecutionEvent{Type: EventRunStarted, Status: RunStatusSucceeded, OptionsPath: e.optionsPath})
	runCtx = context.WithValue(runCtx, executionScopeKey{}, &executionScope{collector: collector})
	hasErr := e.executeNodes(runCtx, nodes, &results)
	run := collector.finish(runCtx, hasErr)
	if hasErr {
		return run, results, fmt.Errorf("pipeline execution encountered errors")
	}
	return run, results, nil
}

func (e *Executor) appendResult(results *[]ScriptResult, res ScriptResult) {
	e.resultsMu.Lock()
	defer e.resultsMu.Unlock()
	*results = append(*results, res)
}

func (e *Executor) evalCondition(varName string, expectedVal string) bool {
	varName = strings.TrimSpace(varName)
	expectedVal = strings.TrimSpace(expectedVal)

	if expectedVal == "" {
		if left, operator, right, ok := splitConditionExpression(varName); ok {
			leftValue, leftOK := e.resolveConditionVariable(left)
			rightValue, rightOK := e.resolveConditionOperand(right)
			if !leftOK || !rightOK {
				return false
			}

			leftText := strings.TrimSpace(fmt.Sprintf("%v", leftValue))
			rightText := strings.TrimSpace(fmt.Sprintf("%v", rightValue))
			switch operator {
			case "==":
				return strings.EqualFold(leftText, rightText)
			case "!=":
				return !strings.EqualFold(leftText, rightText)
			}

			leftNumber, leftErr := strconv.ParseFloat(leftText, 64)
			rightNumber, rightErr := strconv.ParseFloat(rightText, 64)
			if leftErr != nil || rightErr != nil {
				return false
			}
			switch operator {
			case ">=":
				return leftNumber >= rightNumber
			case "<=":
				return leftNumber <= rightNumber
			case ">":
				return leftNumber > rightNumber
			case "<":
				return leftNumber < rightNumber
			}
		}
	}

	val, ok := e.resolveConditionVariable(varName)
	if !ok {
		return false
	}

	if expectedVal != "" {
		expectedVal = strings.Trim(expectedVal, "'\"")
		actualStr := strings.TrimSpace(fmt.Sprintf("%v", val))
		return strings.EqualFold(actualStr, expectedVal)
	}

	switch v := val.(type) {
	case bool:
		return v
	case int:
		return v != 0
	case float64:
		return v != 0.0
	case string:
		s := strings.ToLower(strings.TrimSpace(v))
		return s == "true" || s == "1" || s == "yes" || s == "y"
	default:
		return false
	}
}

func splitConditionExpression(expression string) (left, operator, right string, ok bool) {
	for _, candidate := range []string{">=", "<=", "==", "!=", ">", "<"} {
		index := strings.Index(expression, candidate)
		if index < 0 {
			continue
		}
		left = strings.TrimSpace(expression[:index])
		right = strings.TrimSpace(expression[index+len(candidate):])
		if left == "" || right == "" {
			return "", "", "", false
		}
		return left, candidate, right, true
	}
	return "", "", "", false
}

func (e *Executor) resolveConditionVariable(operand string) (interface{}, bool) {
	operand = strings.TrimSpace(operand)
	if strings.HasPrefix(operand, "{{") && strings.HasSuffix(operand, "}}") {
		operand = strings.TrimSpace(operand[2 : len(operand)-2])
	}
	value := e.registry.GetVar(operand)
	return value, value != nil
}

func (e *Executor) resolveConditionOperand(operand string) (interface{}, bool) {
	operand = strings.TrimSpace(operand)
	if strings.HasPrefix(operand, "{{") && strings.HasSuffix(operand, "}}") {
		return e.resolveConditionVariable(operand)
	}
	return strings.Trim(operand, `"'`), true
}

func isSQLIdentStart(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_' || ch == '@'
}

func isSQLIdentPart(ch byte) bool {
	return isSQLIdentStart(ch) || (ch >= '0' && ch <= '9')
}

// scanFirstSQLStatement lexes a SQL string while skipping comments, string literals,
// and quoted identifiers, tracking parenthesis nesting depth so keywords inside
// literals, comments, or subqueries are not misclassified.
func scanFirstSQLStatement(query string) (firstKeyword string, hasResultSetClause bool) {
	effective, hasResult, hasMultiSelect := scanSQLStatement(query)
	return effective, hasResult || hasMultiSelect
}

func scanSQLStatement(query string) (effectiveKeyword string, hasResultSetClause bool, hasMultiStmtSelect bool) {
	q := strings.TrimSpace(query)
	if len(q) >= 12 && strings.EqualFold(q[:9], "<![CDATA[") && strings.HasSuffix(q, "]]>") {
		q = strings.TrimSpace(q[9 : len(q)-3])
	}

	n := len(q)
	i := 0
	depth := 0
	stmtIndex := 0
	stmtStart := true
	firstKeyword := ""
	withMainKeyword := ""

	for i < n {
		ch := q[i]

		// Skip whitespace
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			i++
			continue
		}

		// Skip -- single-line comments
		if ch == '-' && i+1 < n && q[i+1] == '-' {
			i += 2
			for i < n && q[i] != '\n' {
				i++
			}
			continue
		}

		// Skip /* ... */ block comments
		if ch == '/' && i+1 < n && q[i+1] == '*' {
			i += 2
			for i+1 < n && !(q[i] == '*' && q[i+1] == '/') {
				i++
			}
			if i+1 < n {
				i += 2
			} else {
				i = n
			}
			continue
		}

		// Skip single-quoted string literals ('...' with '' escape)
		if ch == '\'' {
			i++
			for i < n {
				if q[i] == '\'' {
					if i+1 < n && q[i+1] == '\'' {
						i += 2
						continue
					}
					i++
					break
				}
				i++
			}
			continue
		}

		// Skip double-quoted identifiers/literals ("..." with "" escape)
		if ch == '"' {
			i++
			for i < n {
				if q[i] == '"' {
					if i+1 < n && q[i+1] == '"' {
						i += 2
						continue
					}
					i++
					break
				}
				i++
			}
			continue
		}

		// Skip bracketed identifiers ([...] with ]] escape)
		if ch == '[' {
			i++
			for i < n {
				if q[i] == ']' {
					if i+1 < n && q[i+1] == ']' {
						i += 2
						continue
					}
					i++
					break
				}
				i++
			}
			continue
		}

		// Skip backticked identifiers (`...` with `` escape)
		if ch == '`' {
			i++
			for i < n {
				if q[i] == '`' {
					if i+1 < n && q[i+1] == '`' {
						i += 2
						continue
					}
					i++
					break
				}
				i++
			}
			continue
		}

		if ch == '(' {
			depth++
			i++
			continue
		}
		if ch == ')' {
			if depth > 0 {
				depth--
			}
			i++
			continue
		}
		if ch == ';' {
			if depth == 0 {
				stmtIndex++
				stmtStart = true
			}
			i++
			continue
		}

		if isSQLIdentStart(ch) {
			start := i
			i++
			for i < n && isSQLIdentPart(q[i]) {
				i++
			}
			word := strings.ToUpper(q[start:i])
			if depth == 0 {
				if stmtIndex == 0 {
					if stmtStart {
						firstKeyword = word
						stmtStart = false
					} else if firstKeyword == "WITH" && withMainKeyword == "" {
						switch word {
						case "SELECT", "INSERT", "UPDATE", "DELETE", "MERGE":
							withMainKeyword = word
						}
					}
				} else if stmtStart {
					stmtStart = false
					switch word {
					case "SELECT", "SHOW", "DESCRIBE", "DESC", "EXPLAIN", "PRAGMA":
						hasMultiStmtSelect = true
					}
				}

				if word == "RETURNING" || word == "OUTPUT" || word == "@@ROWCOUNT" {
					hasResultSetClause = true
				}
			}
			continue
		}

		i++
	}

	effectiveKeyword = firstKeyword
	if firstKeyword == "WITH" && withMainKeyword != "" {
		effectiveKeyword = withMainKeyword
	}
	return effectiveKeyword, hasResultSetClause, hasMultiStmtSelect
}

// isDMLQuery analyzes a query to determine if it is an INSERT/UPDATE/DELETE/MERGE/DDL statement
// without misclassifying queries with column names, comments, or string literals.
func isDMLQuery(queryStr string) bool {
	effectiveKeyword, hasResultSetClause, hasMultiStmtSelect := scanSQLStatement(queryStr)
	if effectiveKeyword == "" || hasResultSetClause || hasMultiStmtSelect {
		return false
	}
	switch effectiveKeyword {
	case "INSERT", "UPDATE", "DELETE", "MERGE", "CREATE", "ALTER", "DROP", "TRUNCATE":
		return true
	}
	return false
}

// savepointSQL returns the database-dialect specific SQL to create a savepoint.
// SQL Server uses 'SAVE TRANSACTION <name>', while ANSI databases (Postgres, SQLite, MySQL) use 'SAVEPOINT <name>'.
func savepointSQL(driver, spName string) string {
	d := strings.ToLower(driver)
	switch d {
	case "sqlserver", "mssql":
		return "SAVE TRANSACTION " + spName
	default:
		return "SAVEPOINT " + spName
	}
}

// rollbackSavepointSQL returns the database-dialect specific SQL to rollback to a savepoint.
// SQL Server uses 'ROLLBACK TRANSACTION <name>', while ANSI databases use 'ROLLBACK TO SAVEPOINT <name>'.
func rollbackSavepointSQL(driver, spName string) string {
	d := strings.ToLower(driver)
	switch d {
	case "sqlserver", "mssql":
		return "ROLLBACK TRANSACTION " + spName
	default:
		return "ROLLBACK TO SAVEPOINT " + spName
	}
}

// releaseSavepointSQL returns the database-dialect specific SQL to release a savepoint.
// SQL Server and Oracle do not support or require releasing savepoints; it returns empty string (no-op).
func releaseSavepointSQL(driver, spName string) string {
	d := strings.ToLower(driver)
	switch d {
	case "sqlserver", "mssql", "oracle", "ora", "godror":
		return ""
	default:
		return "RELEASE SAVEPOINT " + spName
	}
}

func (e *Executor) executeSQLQuery(ctx context.Context, dbName string, queryStr string) (resultsString string, rawOutput string, err error) {
	if dbName == "" {
		return "", "", fmt.Errorf("missing 'db' attribute on <sql> tag")
	}

	queryStr = e.registry.InterpolateVars(queryStr)
	_, hasReturning, _ := scanSQLStatement(queryStr)
	isDML := isDMLQuery(queryStr)
	// --- Execute DML statements with ExecContext ---
	if isDML {
		res, execErr := e.execSQLContext(ctx, dbName, queryStr)
		if execErr != nil {
			return "", "", execErr
		}

		rowsAffected, err := res.RowsAffected()
		if err != nil {
			rowsAffected = 0
		}

		logOutput := fmt.Sprintf("(%d row(s) affected)\n", rowsAffected)
		rawOutput = fmt.Sprintf("%d", rowsAffected)
		return logOutput, rawOutput, nil
	}
	rows, queryErr := e.querySQLContext(ctx, dbName, queryStr)
	if queryErr != nil {
		return "", "", queryErr
	}
	defer rows.Close()

	var dataBuf bytes.Buffer
	rowCount := 0
	var lastRowStrs []string
	var cols []string

	for {
		curCols, err := rows.Columns()
		if err == nil && len(curCols) > 0 {
			cols = curCols
			dataBuf.Reset()
			dataBuf.WriteString(strings.Join(cols, "\t") + "\n")
			rowCount = 0
			lastRowStrs = nil
		}

		vals := make([]interface{}, len(cols))
		valPtrs := make([]interface{}, len(cols))
		for i := range vals {
			valPtrs[i] = &vals[i]
		}

		for rows.Next() {
			rowCount++
			if err := rows.Scan(valPtrs...); err != nil {
				return dataBuf.String(), "", fmt.Errorf("row scan error: %w", err)
			}

			rowStrs := make([]string, len(cols))
			for i, v := range vals {
				if v == nil {
					rowStrs[i] = "NULL"
				} else if b, ok := v.([]byte); ok {
					rowStrs[i] = string(b)
				} else {
					rowStrs[i] = fmt.Sprintf("%v", v)
				}
				vals[i] = nil
			}
			lastRowStrs = rowStrs
			dataBuf.WriteString(strings.Join(rowStrs, "\t") + "\n")
		}

		if err := rows.Err(); err != nil {
			return dataBuf.String(), "", err
		}

		if !rows.NextResultSet() {
			break
		}
	}

	if rowCount == 1 && len(lastRowStrs) == 1 {
		rawOutput = strings.TrimSpace(lastRowStrs[0])
	} else {
		rawOutput = strings.TrimSpace(dataBuf.String())
	}

	var logBuf bytes.Buffer
	isRowCountResult := hasReturning || (len(cols) == 1 && strings.EqualFold(cols[0], "@@ROWCOUNT"))
	if isRowCountResult && rowCount == 1 {
		displayCount := rowCount
		if n, err := strconv.Atoi(rawOutput); err == nil {
			displayCount = n
		}
		logBuf.WriteString(fmt.Sprintf("\n(%d row(s) affected)\n", displayCount))
	} else {
		logBuf.WriteString(dataBuf.String())
		logBuf.WriteString(fmt.Sprintf("\n(%d row(s) returned)\n", rowCount))
	}

	return logBuf.String(), rawOutput, nil
}

func (e *Executor) scriptCode(code, varName string) string {
	if varName != "" {
		if val := e.registry.GetVar(varName); val != nil {
			strVal := strings.TrimSpace(fmt.Sprintf("%v", val))
			if strVal != "" && strVal != "<nil>" {
				return strVal
			}
		}
	}
	return code
}

func (e *Executor) appendSQLResult(results *[]ScriptResult, result ScriptResult, startTime time.Time, kind string) {
	result.Duration = time.Since(startTime).String()
	if e.verbose.Load() {
		if result.ReturnCode != nil && result.ReturnCode != 0 && result.ReturnCode != "0" {
			fmt.Printf("Finished execution of %s %q with error: %v (duration: %s)", kind, result.ScriptID, result.ReturnCode, result.Duration)
		} else {
			fmt.Printf("Finished execution of %s %q (duration: %s)", kind, result.ScriptID, result.Duration)
		}
	}
	e.appendResult(results, result)
}

func (e *Executor) executeSQLNode(ctx context.Context, elem SQLElement, results *[]ScriptResult) bool {
	if elem.Timeout != "" {
		if d, err := time.ParseDuration(elem.Timeout); err == nil && d > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, d)
			defer cancel()
		}
	}
	startTime := time.Now()
	if e.verbose.Load() {
		if elem.DBName != "" {
			fmt.Printf("Starting execution of sql %q on database %q", elem.ID, elem.DBName)
		} else {
			fmt.Printf("Starting execution of sql %q", elem.ID)
		}
	}
	codeToEval := e.scriptCode(elem.Code, elem.VarName)

	res := ScriptResult{ScriptID: elem.ID}

	appendWithDuration := func(r ScriptResult) {
		e.appendSQLResult(results, r, startTime, "sql")
	}

	logOutput, rawOutput, err := e.executeSQLQuery(ctx, elem.DBName, codeToEval)
	res.ResultsString = logOutput
	if err != nil {
		res.ReturnCode = err.Error()
		appendWithDuration(res)
		return true
	}
	res.ReturnCode = 0
	e.storeScriptOutput(elem.OutputVar, rawOutput)
	appendWithDuration(res)
	return false
}

func makeProgressCallback(ctx context.Context, nodeKind, nodeID string) func(rowsRead, rowsWritten int64, elapsed time.Duration) {
	scope := scopeFromContext(ctx)
	if scope == nil || scope.collector == nil {
		return nil
	}
	return func(rowsRead, rowsWritten int64, elapsed time.Duration) {
		var rowsPerSec float64
		if sec := elapsed.Seconds(); sec > 0 {
			rowsPerSec = float64(rowsWritten) / sec
		}
		scope.collector.emit(ctx, ExecutionEvent{
			Type:        EventNodeProgress,
			ExecutionID: scope.parentExecutionID,
			NodeID:      nodeID,
			NodeKind:    nodeKind,
			NodePath:    scope.path,
			RowCounts: RowCounts{
				Read:    rowsRead,
				Written: rowsWritten,
			},
			RowsPerSec: rowsPerSec,
			ElapsedMs:  elapsed.Milliseconds(),
		})
	}
}

func (e *Executor) executeSQLBulkNode(ctx context.Context, elem SQLBulkElement, results *[]ScriptResult) bool {
	if elem.Timeout != "" {
		if d, err := time.ParseDuration(elem.Timeout); err == nil && d > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, d)
			defer cancel()
		}
	}
	startTime := time.Now()
	if e.verbose.Load() {
		if elem.DBName != "" && elem.TargetTable != "" {
			fmt.Printf("Starting execution of sql_bulk %q on database %q and target table %q", elem.ID, elem.DBName, elem.TargetTable)
		} else if elem.DBName != "" {
			fmt.Printf("Starting execution of sql_bulk %q on database %q", elem.ID, elem.DBName)
		} else {
			fmt.Printf("Starting execution of sql_bulk %q", elem.ID)
		}
	}
	codeToEval := e.scriptCode(elem.Code, elem.VarName)

	res := ScriptResult{ScriptID: elem.ID}

	appendWithDuration := func(r ScriptResult) {
		e.appendSQLResult(results, r, startTime, "sql_bulk")
	}

	targetDB := elem.TargetDB
	if targetDB == "" {
		targetDB = elem.DBName
	}

	targetTable := e.registry.InterpolateVars(elem.TargetTable)
	targetDB = e.registry.InterpolateVars(targetDB)

	srcTx, srcConn := e.getActiveTarget(elem.DBName)
	dstTx, dstConn := e.getActiveTarget(targetDB)
	opts := ETLOptions{
		BatchSize:        elem.BatchSize,
		Tablock:          elem.Tablock,
		CheckConstraints: elem.CheckConstraints,
		FireTriggers:     elem.FireTriggers,
		KeepNulls:        elem.KeepNulls,
		SrcConn:          srcConn,
		DstConn:          dstConn,
		SrcTx:            srcTx,
		DstTx:            dstTx,
		StageStore:       e.registry.InterpolateVars(elem.StageStore),
		StagePrefix:      e.registry.InterpolateVars(elem.StagePrefix),
		StageFormat:      elem.StageFormat,
		ProgressCallback: makeProgressCallback(ctx, "sql_bulk", elem.ID),
	}

	copied, err := StreamETL(ctx, e.registry, elem.DBName, codeToEval, targetDB, targetTable, opts)
	if err != nil {
		res.ReturnCode = err.Error()
		appendWithDuration(res)
		return true
	}
	res.ReturnCode = 0
	res.ResultsString = fmt.Sprintf("Streamed %d row(s) directly to %s.%s", copied, targetDB, targetTable)
	e.storeScriptOutput(elem.OutputVar, fmt.Sprintf("%d", copied))
	appendWithDuration(res)
	return false
}

func (e *Executor) storeScriptOutput(outputVar string, output string) {
	e.registry.SetVar("LAST_OUTPUT", output)
	if outputVar != "" {
		e.registry.SetVar(outputVar, output)
	}
}
func (e *Executor) executeScriptNode(ctx context.Context, script ScriptItem, results *[]ScriptResult) bool {
	startTime := time.Now()
	if e.verbose.Load() {
		fmt.Printf("Starting execution of script %q", script.ID)
	}

	res := ScriptResult{ScriptID: script.ID}

	appendWithDuration := func(r ScriptResult) {
		duration := time.Since(startTime)
		r.Duration = duration.String()
		if e.verbose.Load() {
			if r.ReturnCode != nil && r.ReturnCode != 0 && r.ReturnCode != "0" {
				fmt.Printf("Finished execution of script %q with error: %v (duration: %s)", script.ID, r.ReturnCode, r.Duration)
			} else {
				fmt.Printf("Finished execution of script %q (duration: %s)", script.ID, r.Duration)
			}
		}
		e.appendResult(results, r)
	}

	codeToEval := script.Code

	if strings.TrimSpace(script.FilePath) != "" {
		variables := e.registry.CopyVariables()
		resolvedPath, pathErr := e.resolvePath(interpolateVars(script.FilePath, variables))
		if pathErr != nil {
			res.ReturnCode = fmt.Sprintf("invalid script file path '%s': %v", script.FilePath, pathErr)
			res.ResultsString = fmt.Sprintf("invalid script file path '%s': %v", script.FilePath, pathErr)
			appendWithDuration(res)
			return true
		}
		rawBytes, err := os.ReadFile(resolvedPath)
		if err != nil {
			res.ReturnCode = fmt.Sprintf("failed to read script file '%s': %v", resolvedPath, err)
			res.ResultsString = fmt.Sprintf("failed to read script file '%s': %v", resolvedPath, err)
			appendWithDuration(res)
			return true
		}
		codeToEval = DecodeTextBytes(rawBytes)
	}

	if script.VarName != "" {
		val := e.registry.GetVar(script.VarName)
		if val != nil {
			strVal := strings.TrimSpace(fmt.Sprintf("%v", val))
			if strVal != "" && strVal != "<nil>" {
				codeToEval = strVal
			}
		}
	}

	codeToEval = stripCDATAWrapper(codeToEval)

	if script.Language == "go" {
		var outBuf bytes.Buffer
		opts := interp.Options{
			GoPath: e.goPath,
			Stdout: &outBuf,
			Stderr: &outBuf,
		}
		if e.interpHook != nil {
			e.interpHook(&opts)
		}

		i, err := e.getGoInterpreter(ctx, script, opts)
		if err != nil {
			res.ReturnCode = 1
			res.ResultsString = err.Error()
			appendWithDuration(res)
			return true
		}

		_, err = i.Eval(codeToEval)
		if err != nil {
			res.ReturnCode = err.Error()
			res.ResultsString = outBuf.String()
			appendWithDuration(res)
			return true
		}

		res.ReturnCode = 0
		res.ResultsString = outBuf.String()
		e.storeScriptOutput(script.OutputVar, strings.TrimSpace(outBuf.String()))
		appendWithDuration(res)
	} else if script.Language == "lua" {
		var outBuf bytes.Buffer
		err := e.executeLuaScript(ctx, codeToEval, &outBuf)
		if err != nil {
			res.ReturnCode = err.Error()
			res.ResultsString = outBuf.String()
			appendWithDuration(res)
			return true
		}

		res.ReturnCode = 0
		res.ResultsString = outBuf.String()
		e.storeScriptOutput(script.OutputVar, strings.TrimSpace(outBuf.String()))
		appendWithDuration(res)
	} else if script.Language == "dotnet-script" || script.Language == "csx" {
		scriptDir := e.workDir
		if strings.TrimSpace(scriptDir) == "" {
			tmpScriptDir, dirErr := os.MkdirTemp("", "flow_csx_*")
			if dirErr != nil {
				res.ReturnCode = 1
				res.ResultsString = fmt.Sprintf("failed to create temp script directory: %v", dirErr)
				appendWithDuration(res)
				return true
			}
			defer os.RemoveAll(tmpScriptDir)
			scriptDir = tmpScriptDir
		}
		tmpFile, err := os.CreateTemp(scriptDir, "flow_script_*.csx")
		if err != nil {
			res.ReturnCode = 1
			res.ResultsString = fmt.Sprintf("failed to create temp file: %v", err)
			appendWithDuration(res)
			return true
		}
		tempPath := tmpFile.Name()
		defer os.Remove(tempPath)

		if _, err := tmpFile.WriteString(codeToEval); err != nil {
			tmpFile.Close()
			res.ReturnCode = 1
			res.ResultsString = fmt.Sprintf("failed to write script content: %v", err)
			appendWithDuration(res)
			return true
		}
		tmpFile.Close()

		variables := e.registry.CopyVariables()
		origEnv := os.Environ()
		envVars, cliHome, scriptCacheDir := prepareDotnetScriptEnv(origEnv, e.workDir)
		for name, val := range variables {
			envVars = setEnvVar(envVars, name, fmt.Sprintf("%v", val))
		}

		cmd := buildDotnetScriptCommand(ctx, origEnv, cliHome, scriptCacheDir, tempPath)
		if e.workDir != "" {
			cmd.Dir = e.workDir
		}
		cmd.Env = envVars

		outBytes, err := cmd.CombinedOutput()
		outStr := string(outBytes)

		if err != nil {
			res.ReturnCode = err.Error()
			res.ResultsString = outStr
			appendWithDuration(res)
			return true
		}

		res.ReturnCode = 0
		res.ResultsString = outStr
		e.storeScriptOutput(script.OutputVar, strings.TrimSpace(outStr))
		appendWithDuration(res)

	} else if isShellLanguage(script.Language) {
		variables := e.registry.CopyVariables()
		envVars := applyWorkDirEnv(os.Environ(), e.workDir)
		for name, val := range variables {
			envVars = append(envVars, fmt.Sprintf("%s=%v", name, val))
			// Still support simple {{Var}} templates if needed
			placeholder := fmt.Sprintf("{{%s}}", name)
			codeToEval = strings.ReplaceAll(codeToEval, placeholder, fmt.Sprintf("%v", val))
		}

		var cmd *exec.Cmd
		switch script.Language {
		case "pwsh":
			cmd = exec.CommandContext(ctx, "pwsh", "-NoProfile", "-NonInteractive", "-Command", codeToEval)
		case "powershell":
			cmd = exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", codeToEval)
		case "bash", "zsh", "ksh", "csh", "tcsh", "dash", "fish", "sh":
			cmd = exec.CommandContext(ctx, script.Language, "-c", codeToEval)
		case "git-bash", "gitbash":
			bashExec := "bash"
			if _, err := exec.LookPath("git-bash"); err == nil {
				bashExec = "git-bash"
			} else if _, err := exec.LookPath("bash"); err == nil {
				bashExec = "bash"
			} else if _, err := os.Stat(`C:\Program Files\Git\bin\bash.exe`); err == nil {
				bashExec = `C:\Program Files\Git\bin\bash.exe`
			}
			cmd = exec.CommandContext(ctx, bashExec, "-c", codeToEval)
		case "cmd":
			cmd = exec.CommandContext(ctx, "cmd", "/C", codeToEval)
		default: // "shell" fallback based on OS / environment
			if userShell := os.Getenv("SHELL"); userShell != "" {
				cmd = exec.CommandContext(ctx, userShell, "-c", codeToEval)
			} else {
				switch runtime.GOOS {
				case "windows":
					cmd = exec.CommandContext(ctx, "cmd", "/C", codeToEval)
				case "darwin": // macOS
					cmd = exec.CommandContext(ctx, "zsh", "-c", codeToEval)
				case "freebsd":
					cmd = exec.CommandContext(ctx, "sh", "-c", codeToEval)
				default: // linux, openbsd, netbsd
					cmd = exec.CommandContext(ctx, "sh", "-c", codeToEval)
				}
			}
		}
		if e.workDir != "" {
			cmd.Dir = e.workDir
		}
		cmd.Env = envVars

		outBytes, err := cmd.CombinedOutput()
		outStr := string(outBytes)

		if err != nil {
			res.ReturnCode = err.Error()
			res.ResultsString = outStr
			appendWithDuration(res)
			return true
		}

		res.ReturnCode = 0
		res.ResultsString = outStr
		e.storeScriptOutput(script.OutputVar, strings.TrimSpace(outStr))
		appendWithDuration(res)
	}

	return false
}
func (e *Executor) executeForEachNode(ctx context.Context, node PipelineNode, results *[]ScriptResult) bool {
	startTime := time.Now()
	script := node.ForEachScript
	if script == nil {
		return false
	}

	codeToEval := script.Code
	if script.VarName != "" {
		val := e.registry.GetVar(script.VarName)
		if val != nil {
			strVal := strings.TrimSpace(fmt.Sprintf("%v", val))
			if strVal != "" && strVal != "<nil>" {
				codeToEval = strVal
			}
		}
	}

	appendWithDuration := func(r ScriptResult) {
		r.Duration = time.Since(startTime).String()
		e.appendResult(results, r)
	}

	if script.Language == "sql" {
		codeToEval = e.registry.InterpolateVars(codeToEval)

		rows, queryErr := e.querySQLContext(ctx, script.DBName, codeToEval)
		if queryErr != nil {
			res := ScriptResult{ScriptID: script.ID, ReturnCode: queryErr.Error()}
			appendWithDuration(res)
			return true
		}
		defer rows.Close()

		cols, err := rows.Columns()
		if err != nil {
			res := ScriptResult{ScriptID: script.ID, ReturnCode: err.Error()}
			appendWithDuration(res)
			return true
		}

		lowerCols := make([]string, len(cols))
		upperCols := make([]string, len(cols))
		for i, col := range cols {
			lowerCols[i] = strings.ToLower(col)
			upperCols[i] = strings.ToUpper(col)
		}

		activeTx, activeConn := e.getActiveTarget(script.DBName)
		// Buffer rows when explicitly requested or when executing on a single pinned connection/transaction
		// so the driver cursor is closed before child steps execute queries on the same connection.
		if node.Buffer || activeTx != nil || activeConn != nil {
			// Opt-in buffer mode: loads small datasets into memory to release DB cursor early
			const maxBufferCap = 100000
			var bufferedRows [][]interface{}
			vals := make([]interface{}, len(cols))
			valPtrs := make([]interface{}, len(cols))
			for i := range vals {
				valPtrs[i] = &vals[i]
			}
			for rows.Next() {
				if ctx.Err() != nil {
					_ = rows.Close()
					res := ScriptResult{ScriptID: script.ID, ReturnCode: ctx.Err().Error()}
					appendWithDuration(res)
					return true
				}
				if err := rows.Scan(valPtrs...); err != nil {
					_ = rows.Close()
					res := ScriptResult{ScriptID: script.ID, ReturnCode: err.Error()}
					appendWithDuration(res)
					return true
				}
				rowVals := make([]interface{}, len(cols))
				for i, v := range vals {
					if v == nil {
						rowVals[i] = "NULL"
					} else if b, ok := v.([]byte); ok {
						rowVals[i] = string(b)
					} else {
						rowVals[i] = fmt.Sprintf("%v", v)
					}
					vals[i] = nil
				}
				bufferedRows = append(bufferedRows, rowVals)
				if len(bufferedRows) > maxBufferCap {
					_ = rows.Close()
					res := ScriptResult{
						ScriptID:   script.ID,
						ReturnCode: fmt.Sprintf("buffer mode cap exceeded (%d rows). Use default streaming for large datasets.", maxBufferCap),
					}
					appendWithDuration(res)
					return true
				}
			}
			if err := rows.Err(); err != nil {
				_ = rows.Close()
				res := ScriptResult{ScriptID: script.ID, ReturnCode: err.Error()}
				appendWithDuration(res)
				return true
			}
			_ = rows.Close()

			for loopIdx, rowVals := range bufferedRows {
				if ctx.Err() != nil {
					res := ScriptResult{ScriptID: script.ID, ReturnCode: ctx.Err().Error()}
					appendWithDuration(res)
					return true
				}
				e.registry.SetRowVars(cols, lowerCols, upperCols, rowVals, loopIdx)
				if hasErr := e.executeNodes(ctx, node.Children, results); hasErr {
					return true
				}
			}
			var msg string
			if node.Buffer {
				msg = fmt.Sprintf("foreach '%s' buffered loop driver executed %d iteration(s).", node.GroupID, len(bufferedRows))
			} else {
				msg = fmt.Sprintf("foreach '%s' loop driver returned %d row(s) and executed %d iteration(s).", node.GroupID, len(bufferedRows), len(bufferedRows))
			}
			summary := ScriptResult{
				ScriptID:      script.ID,
				ReturnCode:    0,
				ResultsString: msg,
			}
			appendWithDuration(summary)
			return false
		}

		// Streaming mode (default): constant O(1) memory, supports 60M+ rows
		loopIdx := 0
		vals := make([]interface{}, len(cols))
		valPtrs := make([]interface{}, len(cols))
		for i := range vals {
			valPtrs[i] = &vals[i]
		}
		for rows.Next() {
			select {
			case <-ctx.Done():
				_ = rows.Close()
				res := ScriptResult{ScriptID: script.ID, ReturnCode: ctx.Err().Error()}
				appendWithDuration(res)
				return true
			default:
			}

			if err := rows.Scan(valPtrs...); err != nil {
				_ = rows.Close()
				res := ScriptResult{ScriptID: script.ID, ReturnCode: err.Error()}
				appendWithDuration(res)
				return true
			}

			e.registry.SetRowVars(cols, lowerCols, upperCols, vals, loopIdx)
			for i := range vals {
				vals[i] = nil
			}

			if hasErr := e.executeNodes(ctx, node.Children, results); hasErr {
				_ = rows.Close()
				return true
			}

			loopIdx++
		}

		if err := rows.Err(); err != nil {
			_ = rows.Close()
			res := ScriptResult{ScriptID: script.ID, ReturnCode: err.Error()}
			appendWithDuration(res)
			return true
		}
		_ = rows.Close()

		summary := ScriptResult{
			ScriptID:   script.ID,
			ReturnCode: 0,
			ResultsString: fmt.Sprintf(
				"foreach '%s' loop driver returned %d row(s) and executed %d iteration(s).", node.GroupID, loopIdx, loopIdx),
		}
		appendWithDuration(summary)
	}
	return false
}

func (e *Executor) executeWhileNode(ctx context.Context, node PipelineNode, results *[]ScriptResult) bool {
	iterations := 0
	maxLimit := node.MaxIterations
	if maxLimit <= 0 {
		maxLimit = 1000
	}

	for e.evalCondition(node.IfVar, node.IfEquals) {
		select {
		case <-ctx.Done():
			res := ScriptResult{
				ScriptID:   node.GroupID,
				ReturnCode: ctx.Err().Error(),
			}
			e.appendResult(results, res)
			return true
		default:
		}

		if iterations >= maxLimit {
			res := ScriptResult{
				ScriptID:   node.GroupID,
				ReturnCode: fmt.Sprintf("Exceeded maximum iteration limit (%d)", maxLimit),
			}
			e.appendResult(results, res)
			return true
		}

		e.registry.SetVar("WHILE_INDEX", iterations)

		if hasErr := e.executeNodes(ctx, node.Children, results); hasErr {
			return true
		}

		iterations++
	}

	return false
}
func (e *Executor) executeParallelNode(ctx context.Context, node PipelineNode, results *[]ScriptResult) bool {
	maxThreads := node.MaxThreads
	if maxThreads <= 0 {
		maxThreads = 4
	}

	pCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	sem := make(chan struct{}, maxThreads)
	var wg sync.WaitGroup
	var hasErr atomic.Bool

	// Track worker registries to collect variables after execution
	workerRegistries := make([]*Registry, len(node.Children))

Loop:
	for i, child := range node.Children {
		if hasErr.Load() || pCtx.Err() != nil {
			break Loop
		}
		select {
		case <-pCtx.Done():
			break Loop
		case sem <- struct{}{}:
		}
		if hasErr.Load() || pCtx.Err() != nil {
			<-sem
			break Loop
		}
		wg.Add(1)

		// Create worker-isolated Executor with cloned variables
		workerReg := e.registry.Snapshot()
		workerRegistries[i] = workerReg

		// Inject worker-specific context variable
		workerReg.SetVar("_THREAD_ID", i)

		workerExec := &Executor{
			registry:        workerReg,
			goPath:          e.goPath,
			optionsPath:     e.optionsPath,
			workDir:         e.workDir,
			sandboxMode:     e.sandboxMode,
			sandboxExplicit: e.sandboxExplicit,
			interpHook:      e.interpHook,
			activeTxs:       make(map[string][]*sql.Tx),
			activeConns:     make(map[string][]*sql.Conn),
		}
		workerExec.verbose.Store(e.verbose.Load())
		e.sinksMu.RLock()
		workerExec.eventSinks = append([]EventSink(nil), e.eventSinks...)
		e.sinksMu.RUnlock()

		go func(childNode PipelineNode, exec *Executor) {
			defer wg.Done()
			defer func() { <-sem }()

			if hasErr.Load() || pCtx.Err() != nil {
				return
			}

			var localResults []ScriptResult
			childErr := exec.executeNodes(pCtx, []PipelineNode{childNode}, &localResults)

			e.resultsMu.Lock()
			*results = append(*results, localResults...)
			e.resultsMu.Unlock()

			if childErr {
				hasErr.Store(true)
				cancel()
			}
		}(child, workerExec)
	}

	wg.Wait()

	// Merge variables from worker threads back into the main pipeline registry using conflict resolution
	mutationCounts := make(map[string]int)
	for _, wReg := range workerRegistries {
		if wReg == nil {
			continue
		}
		wReg.varMu.RLock()
		for k := range wReg.dirtyVars {
			mutationCounts[k]++
		}
		wReg.varMu.RUnlock()
	}

	for i, wReg := range workerRegistries {
		if wReg == nil {
			continue
		}
		wReg.varMu.RLock()
		for k := range wReg.dirtyVars {
			val := wReg.varRegistry[k]
			if mutationCounts[k] > 1 {
				// Collision detected! Apply namespace
				scopedKey := fmt.Sprintf("WORKER_%d_%s", i, k)
				e.registry.SetVar(scopedKey, val)
			} else {
				// Safe merge
				e.registry.SetVar(k, val)
			}
		}
		wReg.varMu.RUnlock()
	}

	return hasErr.Load() || ctx.Err() != nil
}

func retryPolicyForNode(node PipelineNode) RetryPolicy {
	switch node.Kind {
	case NodeSQL:
		if node.SQL != nil {
			return node.SQL.RetryPolicy
		}
	case NodeSQLBulk:
		if node.SQLBulk != nil {
			return node.SQLBulk.RetryPolicy
		}
	case NodeHTTPClient:
		if node.HTTPClient != nil {
			return node.HTTPClient.RetryPolicy
		}
	case NodeScript:
		if node.Script != nil {
			return node.Script.RetryPolicy
		}
	case NodeKV:
		if node.KV != nil {
			return node.KV.RetryPolicy
		}
	case NodeKVBulk:
		if node.KVBulk != nil {
			return node.KVBulk.RetryPolicy
		}
	case NodeHDFS:
		if node.HDFS != nil {
			return node.HDFS.RetryPolicy
		}
	case NodeHadoopJob:
		if node.HadoopJob != nil {
			return node.HadoopJob.RetryPolicy
		}
	}
	return RetryPolicy{}
}

func isRetryableErrorClass(errClass ErrorClass, retryOn string) bool {
	switch errClass {
	case ErrorClassCanceled, ErrorClassValidation, ErrorClassConfiguration:
		return false
	}
	allowed := strings.TrimSpace(retryOn)
	if allowed == "" {
		allowed = "database,http,filesystem"
	}
	for _, token := range strings.Split(allowed, ",") {
		t := strings.ToLower(strings.TrimSpace(token))
		if t == "*" || t == "all" || t == string(errClass) {
			return true
		}
	}
	return false
}

func computeRetryDelay(policy RetryPolicy, attempt int) time.Duration {
	baseDelay := 500 * time.Millisecond
	if s := strings.TrimSpace(policy.RetryDelay); s != "" {
		if d, err := time.ParseDuration(s); err == nil && d >= 0 {
			baseDelay = d
		}
	}
	if baseDelay == 0 {
		return 0
	}

	var delay time.Duration
	switch strings.ToLower(strings.TrimSpace(policy.RetryBackoff)) {
	case "fixed":
		delay = baseDelay
	case "linear":
		delay = baseDelay * time.Duration(attempt)
	default: // exponential
		mult := 1 << (attempt - 1)
		if attempt > 10 {
			mult = 1 << 10
		}
		delay = baseDelay * time.Duration(mult)
	}

	if s := strings.TrimSpace(policy.RetryMaxDelay); s != "" {
		if maxD, err := time.ParseDuration(s); err == nil && maxD > 0 && delay > maxD {
			delay = maxD
		}
	}

	// Apply +/-20% jitter
	jitterFactor := 0.8 + rand.Float64()*0.4
	jittered := time.Duration(float64(delay) * jitterFactor)
	if jittered < 0 {
		jittered = 0
	}
	return jittered
}

func (e *Executor) executeHDFSNode(ctx context.Context, elem HDFSElement, results *[]ScriptResult) bool {
	if strings.TrimSpace(elem.Timeout) != "" {
		if d, err := time.ParseDuration(strings.TrimSpace(elem.Timeout)); err == nil && d > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, d)
			defer cancel()
		}
	}
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}
	appendRes := func(r ScriptResult) {
		r.Duration = time.Since(startTime).String()
		e.appendResult(results, r)
	}

	store, err := e.registry.GetHDFS(elem.DBName)
	if err != nil {
		res.ReturnCode = err.Error()
		appendRes(res)
		return true
	}

	remotePath := e.registry.InterpolateVars(elem.RemotePath)
	destPath := e.registry.InterpolateVars(elem.DestPath)
	localRaw := e.registry.InterpolateVars(elem.LocalPath)
	op := strings.ToLower(strings.TrimSpace(elem.Op))

	var output string
	switch op {
	case "list":
		entries, listErr := store.List(ctx, remotePath)
		if listErr != nil {
			res.ReturnCode = fmt.Sprintf("hdfs list failed: %v", listErr)
			appendRes(res)
			return true
		}
		b, _ := json.Marshal(entries)
		output = string(b)
		res.ResultsString = fmt.Sprintf("Listed %d item(s) at %s", len(entries), remotePath)

	case "stat":
		info, statErr := store.Stat(ctx, remotePath)
		if statErr != nil {
			res.ReturnCode = fmt.Sprintf("hdfs stat failed: %v", statErr)
			appendRes(res)
			return true
		}
		b, _ := json.Marshal(info)
		output = string(b)
		res.ResultsString = fmt.Sprintf("Stat %s (dir=%v, size=%d)", info.Path, info.IsDir, info.Size)

	case "mkdir":
		if mkErr := store.MkdirAll(ctx, remotePath); mkErr != nil {
			res.ReturnCode = fmt.Sprintf("hdfs mkdir failed: %v", mkErr)
			appendRes(res)
			return true
		}
		output = remotePath
		res.ResultsString = fmt.Sprintf("Created directory %s", remotePath)

	case "delete", "rm":
		if rmErr := store.Remove(ctx, remotePath, elem.Recursive); rmErr != nil {
			res.ReturnCode = fmt.Sprintf("hdfs delete failed: %v", rmErr)
			appendRes(res)
			return true
		}
		output = remotePath
		res.ResultsString = fmt.Sprintf("Deleted %s", remotePath)

	case "move", "rename", "mv":
		if mvErr := store.Rename(ctx, remotePath, destPath); mvErr != nil {
			res.ReturnCode = fmt.Sprintf("hdfs move failed: %v", mvErr)
			appendRes(res)
			return true
		}
		output = destPath
		res.ResultsString = fmt.Sprintf("Moved %s to %s", remotePath, destPath)

	case "get", "download":
		localPath, pathErr := e.resolvePath(localRaw)
		if pathErr != nil {
			res.ReturnCode = fmt.Sprintf("hdfs get invalid local_path: %v", pathErr)
			appendRes(res)
			return true
		}
		if dir := filepath.Dir(localPath); dir != "" && dir != "." {
			if mkErr := os.MkdirAll(dir, 0750); mkErr != nil {
				res.ReturnCode = fmt.Sprintf("hdfs get failed creating local dir: %v", mkErr)
				appendRes(res)
				return true
			}
		}
		rc, openErr := store.OpenReader(ctx, remotePath)
		if openErr != nil {
			res.ReturnCode = fmt.Sprintf("hdfs get open failed: %v", openErr)
			appendRes(res)
			return true
		}
		f, fErr := os.Create(localPath)
		if fErr != nil {
			_ = rc.Close()
			res.ReturnCode = fmt.Sprintf("hdfs get create local file failed: %v", fErr)
			appendRes(res)
			return true
		}
		written, cpErr := io.Copy(f, rc)
		closeRC := rc.Close()
		closeF := f.Close()
		if cpErr != nil {
			res.ReturnCode = fmt.Sprintf("hdfs get copy failed: %v", cpErr)
			appendRes(res)
			return true
		}
		if closeRC != nil {
			res.ReturnCode = fmt.Sprintf("hdfs get reader close failed: %v", closeRC)
			appendRes(res)
			return true
		}
		if closeF != nil {
			res.ReturnCode = fmt.Sprintf("hdfs get file close failed: %v", closeF)
			appendRes(res)
			return true
		}
		output = strconv.FormatInt(written, 10)
		res.ResultsString = fmt.Sprintf("Downloaded %d byte(s) from %s to %s", written, remotePath, localPath)

	case "put", "upload":
		localPath, pathErr := e.resolvePath(localRaw)
		if pathErr != nil {
			res.ReturnCode = fmt.Sprintf("hdfs put invalid local_path: %v", pathErr)
			appendRes(res)
			return true
		}
		f, fErr := os.Open(localPath)
		if fErr != nil {
			res.ReturnCode = fmt.Sprintf("hdfs put open local file failed: %v", fErr)
			appendRes(res)
			return true
		}
		wc, openErr := store.OpenWriter(ctx, remotePath, elem.Overwrite)
		if openErr != nil {
			_ = f.Close()
			res.ReturnCode = fmt.Sprintf("hdfs put open remote writer failed: %v", openErr)
			appendRes(res)
			return true
		}
		written, cpErr := io.Copy(wc, f)
		_ = f.Close()
		closeW := wc.Close()
		if cpErr != nil {
			res.ReturnCode = fmt.Sprintf("hdfs put copy failed: %v", cpErr)
			appendRes(res)
			return true
		}
		if closeW != nil {
			res.ReturnCode = fmt.Sprintf("hdfs put close failed: %v", closeW)
			appendRes(res)
			return true
		}
		output = strconv.FormatInt(written, 10)
		res.ResultsString = fmt.Sprintf("Uploaded %d byte(s) from %s to %s", written, localPath, remotePath)

	default:
		res.ReturnCode = fmt.Sprintf("unsupported hdfs op '%s'", op)
		appendRes(res)
		return true
	}

	res.ReturnCode = 0
	e.storeScriptOutput(elem.OutputVar, output)
	appendRes(res)
	return false
}

func (e *Executor) executeLockNode(ctx context.Context, elem LockElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	lockKey := e.registry.InterpolateVars(elem.Key)
	ttl := 30 * time.Second
	if strings.TrimSpace(elem.TTL) != "" {
		if d, err := time.ParseDuration(strings.TrimSpace(elem.TTL)); err == nil && d > 0 {
			ttl = d
		}
	}
	var timeout time.Duration
	if strings.TrimSpace(elem.Timeout) != "" {
		if d, err := time.ParseDuration(strings.TrimSpace(elem.Timeout)); err == nil && d > 0 {
			timeout = d
		}
	}

	deadline := time.Now().Add(timeout)
	var release func() error
	var err error
	for {
		release, err = e.registry.AcquireLock(ctx, elem.DBName, lockKey, ttl)
		if err == nil {
			break
		}
		if !errors.Is(err, ErrLockBusy) || timeout <= 0 || time.Now().After(deadline) {
			res := ScriptResult{
				ScriptID:   elem.ID,
				ReturnCode: fmt.Sprintf("failed to acquire lock '%s' on '%s': %v", lockKey, elem.DBName, err),
				Duration:   time.Since(startTime).String(),
			}
			e.appendResult(results, res)
			return true
		}
		wait := 50 * time.Millisecond
		if remaining := time.Until(deadline); remaining < wait {
			wait = remaining
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			res := ScriptResult{
				ScriptID:   elem.ID,
				ReturnCode: ctx.Err().Error(),
				Duration:   time.Since(startTime).String(),
			}
			e.appendResult(results, res)
			return true
		case <-timer.C:
		}
	}
	defer func() { _ = release() }()

	return e.executeNodes(ctx, elem.Children, results)
}

func (e *Executor) executeNodes(ctx context.Context, nodes []PipelineNode, results *[]ScriptResult) bool {
	for index, node := range nodes {
		select {
		case <-ctx.Done():
			return true
		default:
		}

		nodeCtx := ctx
		var executionID string
		if scope := scopeFromContext(ctx); scope != nil {
			nodeKind, nodeID := nodeIdentity(node)
			path := fmt.Sprintf("%s[%d]", nodeKind, index)
			if scope.path != "" {
				path = fmt.Sprintf("%s/%s", scope.path, path)
			}
			nodeCtx, executionID = scope.collector.startNode(ctx, scope.parentExecutionID, nodeID, nodeKind, path)
		}

		policy := retryPolicyForNode(node)
		var nodeResults []ScriptResult
		var hasErr bool

		for attempt := 1; ; attempt++ {
			nodeResults = nil
			hasErr = false

			switch node.Kind {
		case NodeKV:
			if node.KV != nil {
				hasErr = e.executeKVNode(nodeCtx, *node.KV, &nodeResults)
			}
		case NodeKVBulk:
			if node.KVBulk != nil {
				hasErr = e.executeKVBulkNode(nodeCtx, *node.KVBulk, &nodeResults)
			}
		case NodeAssert:
			if node.Assert != nil {
				hasErr = e.executeAssertNode(nodeCtx, *node.Assert, &nodeResults)
			}
		case NodeSQL:
			if node.SQL != nil {
				hasErr = e.executeSQLNode(nodeCtx, *node.SQL, &nodeResults)
			}
		case NodeSQLBulk:
			if node.SQLBulk != nil {
				hasErr = e.executeSQLBulkNode(nodeCtx, *node.SQLBulk, &nodeResults)
			}
		case NodeYAMLPath:
			hasErr = e.executeYAMLPathNode(nodeCtx, *node.YamlPath, &nodeResults)
		case NodeJSONPath:
			hasErr = e.executeJSONPathNode(nodeCtx, *node.JsonPath, &nodeResults)
		case NodeExcelRead:
			hasErr = e.executeExcelReadNode(nodeCtx, *node.ExcelRead, &nodeResults)
		case NodeExcelWrite:
			hasErr = e.executeExcelWriteNode(nodeCtx, *node.ExcelWrite, &nodeResults)
		case NodeFileRead:
			hasErr = e.executeFileReadNode(nodeCtx, *node.FileRead, &nodeResults)
		case NodeFileSave:
			hasErr = e.executeFileSaveNode(nodeCtx, *node.FileSave, &nodeResults)
		case NodeTemplate:
			hasErr = e.executeTemplateNode(nodeCtx, *node.Template, &nodeResults)
		case NodeHtmlTemplate:
			hasErr = e.executeHtmlTemplateNode(nodeCtx, *node.HtmlTemplate, &nodeResults)
		case NodeXMLXPath:
			hasErr = e.executeXMLXPathNode(nodeCtx, *node.XmlXPath, &nodeResults)
		case NodeHTTPClient:
			hasErr = e.executeHTTPClientNode(nodeCtx, *node.HTTPClient, &nodeResults)
		case NodeKafka:
			if node.Kafka != nil {
				hasErr = e.executeKafkaNode(nodeCtx, *node.Kafka, &nodeResults)
			} else {
				e.appendResult(&nodeResults, ScriptResult{ReturnCode: "kafka node is missing its configuration"})
				hasErr = true
			}
		case NodeScript:
			hasErr = e.executeScriptNode(nodeCtx, *node.Script, &nodeResults)

		case NodeGroup:
			if node.IfVar != "" {
				if !e.evalCondition(node.IfVar, node.IfEquals) {
					break
				}
			}
			groupCtx := nodeCtx
			if node.Timeout != "" && (node.Transaction || node.Session) {
				if d, dErr := time.ParseDuration(node.Timeout); dErr == nil && d > 0 {
					var groupCancel context.CancelFunc
					groupCtx, groupCancel = context.WithTimeout(nodeCtx, d)
					defer groupCancel()
				}
			}

			var sessionConn *sql.Conn
			var ownsSessionConn bool
			if node.Session {
				if node.DBName == "" {
					res := ScriptResult{
						ScriptID:   node.GroupID,
						ReturnCode: "session group is missing 'db' or 'database' attribute",
					}
					e.appendResult(&nodeResults, res)
					hasErr = true
					break
				}
				if existingConn := e.getActiveConn(node.DBName); existingConn != nil {
					sessionConn = existingConn
					ownsSessionConn = false
					e.pushConn(node.DBName, sessionConn)
				} else {
					dbHandle, err := e.registry.GetDBHandle(node.DBName)
					if err != nil {
						res := ScriptResult{
							ScriptID:   node.GroupID,
							ReturnCode: fmt.Sprintf("failed to get db connection for session: %v", err),
						}
						e.appendResult(&nodeResults, res)
						hasErr = true
						break
					}
					conn, err := dbHandle.Conn.Conn(groupCtx)
					if err != nil {
						res := ScriptResult{
							ScriptID:   node.GroupID,
							ReturnCode: fmt.Sprintf("failed to pin database session connection: %v", err),
						}
						e.appendResult(&nodeResults, res)
						hasErr = true
						break
					}
					sessionConn = conn
					ownsSessionConn = true
					e.pushConn(node.DBName, sessionConn)
				}
			}

			func() {
				if node.Session {
					defer func() {
						e.popConn(node.DBName)
						if ownsSessionConn && sessionConn != nil {
							_ = sessionConn.Close()
						}
					}()
				}

				if node.Transaction {
					if node.DBName == "" {
						res := ScriptResult{
							ScriptID:   node.GroupID,
							ReturnCode: "transaction group is missing 'db' or 'database' attribute",
						}
						e.appendResult(&nodeResults, res)
						hasErr = true
						return
					}
					dbHandle, err := e.registry.GetDBHandle(node.DBName)
					if err != nil {
						res := ScriptResult{
							ScriptID:   node.GroupID,
							ReturnCode: fmt.Sprintf("failed to get db connection for transaction: %v", err),
						}
						e.appendResult(&nodeResults, res)
						hasErr = true
						return
					}
					dbConn := dbHandle.Conn
					driver := dbHandle.Driver
					txCtx := groupCtx

					existingTx := e.getActiveTx(node.DBName)
					var isNestedOnSameDB bool
					var savepointName string
					var tx *sql.Tx

					if existingTx != nil {
						isNestedOnSameDB = true
						savepointName = fmt.Sprintf("sp_%d", time.Now().UnixNano())
						createSQL := savepointSQL(driver, savepointName)
						if _, spErr := existingTx.ExecContext(txCtx, createSQL); spErr != nil {
							savepointName = ""
						}
						e.pushTx(node.DBName, existingTx)
					} else {
						var err error
						if activeConn := e.getActiveConn(node.DBName); activeConn != nil {
							tx, err = activeConn.BeginTx(txCtx, nil)
						} else {
							tx, err = dbConn.BeginTx(txCtx, nil)
						}
						if err != nil {
							res := ScriptResult{
								ScriptID:   node.GroupID,
								ReturnCode: fmt.Sprintf("failed to begin transaction: %v", err),
							}
							e.appendResult(&nodeResults, res)
							hasErr = true
							return
						}
						e.pushTx(node.DBName, tx)
					}

					txCtx, callbackFrame := newTransactionFrame(txCtx, node.DBName)
					func() {
						committed := false
						defer callbackFrame.cleanup()
						defer func() {
							if !committed {
								if isNestedOnSameDB {
									if savepointName != "" {
										rollbackSQL := rollbackSavepointSQL(driver, savepointName)
										_, _ = existingTx.ExecContext(context.Background(), rollbackSQL)
									}
								} else if tx != nil {
									_ = tx.Rollback()
								}
								e.popTx(node.DBName)
							}
						}()

						hasErr = e.executeNodes(txCtx, node.Children, &nodeResults)
						if hasErr {
							return
						}

						if isNestedOnSameDB {
							if savepointName != "" {
								if relSQL := releaseSavepointSQL(driver, savepointName); relSQL != "" {
									_, _ = existingTx.ExecContext(txCtx, relSQL)
								}
							}
							if !callbackFrame.transfer() {
								e.appendResult(&nodeResults, ScriptResult{
									ScriptID: node.GroupID, ReturnCode: "failed to transfer transaction callbacks to parent transaction",
								})
								hasErr = true
								return
							}
							committed = true
							e.popTx(node.DBName)
						} else {
							if err := tx.Commit(); err != nil {
								res := ScriptResult{
									ScriptID:   node.GroupID,
									ReturnCode: fmt.Sprintf("failed to commit transaction: %v", err),
								}
								e.appendResult(&nodeResults, res)
								hasErr = true
								return
							}
							committed = true
							e.popTx(node.DBName)
							if err := callbackFrame.commit(txCtx); err != nil {
								e.appendResult(&nodeResults, ScriptResult{
									ScriptID: node.GroupID, ReturnCode: fmt.Sprintf("failed to commit transaction callbacks: %v", err),
								})
								hasErr = true
							}
						}
					}()
				} else {
					hasErr = e.executeNodes(groupCtx, node.Children, &nodeResults)
				}
			}()

			if hasErr {
				break
			}

		case NodeParallel:
			hasErr = e.executeParallelNode(nodeCtx, node, &nodeResults)

		case NodeIf:
			condPassed := e.evalCondition(node.IfVar, node.IfEquals)
			var target []PipelineNode
			if condPassed {
				target = node.Children
			} else {
				target = node.ElseNodes
			}
			hasErr = e.executeNodes(nodeCtx, target, &nodeResults)

		case NodeForEach:
			hasErr = e.executeForEachNode(nodeCtx, node, &nodeResults)

		case NodeWhile:
			hasErr = e.executeWhileNode(nodeCtx, node, &nodeResults)

		case NodeLock:
			if node.Lock != nil {
				hasErr = e.executeLockNode(nodeCtx, *node.Lock, &nodeResults)
			}

		case NodeHDFS:
			if node.HDFS != nil {
				hasErr = e.executeHDFSNode(nodeCtx, *node.HDFS, &nodeResults)
			}

		case NodeHadoopJob:
			if node.HadoopJob != nil {
				hasErr = e.executeHadoopJobNode(nodeCtx, *node.HadoopJob, &nodeResults)
			}
		}

			if !hasErr || policy.Retries <= 0 || attempt > policy.Retries || nodeCtx.Err() != nil {
				break
			}

			errMsg := scriptResultError(nodeResultFor(node, nodeResults))
			errClass := classifyErrorMessage(errMsg)
			if !isRetryableErrorClass(errClass, policy.RetryOn) {
				break
			}

			delay := computeRetryDelay(policy, attempt)
			if delay > 0 {
				timer := time.NewTimer(delay)
				select {
				case <-nodeCtx.Done():
					timer.Stop()
					goto finishNodeLoop
				case <-timer.C:
				}
			}

			if scope := scopeFromContext(ctx); scope != nil {
				scope.collector.recordAttemptRetry(nodeCtx, executionID, attempt+1, errClass, errMsg)
			}
		}

	finishNodeLoop:
		for _, result := range nodeResults {
			e.appendResult(results, result)
		}
		if scope := scopeFromContext(ctx); scope != nil {
			scope.collector.finishNode(nodeCtx, executionID, hasErr, nodeResultFor(node, nodeResults))
		}
		if hasErr {
			return true
		}
	}
	return false
}

// Place at the bottom of executor.go
func isShellLanguage(lang string) bool {
	switch lang {
	case "shell", "cmd", "powershell", "pwsh", "bash", "git-bash", "gitbash",
		"zsh", "ksh", "csh", "tcsh", "dash", "fish", "sh":
		return true
	default:
		return false
	}
}

var placeholderRegex = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_]+)\s*\}\}`)

func (e *Executor) executeHTTPClientNode(ctx context.Context, elem HTTPClientElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}

	if e.verbose.Load() {
		fmt.Printf("Starting execution of HTTP_CLIENT %q\n", elem.ID)
	}

	variables := e.registry.CopyVariables()

	// 1. Interpolate attribute placeholders
	elem.URI = interpolateVars(elem.URI, variables)
	elem.URL = interpolateVars(elem.URL, variables)
	elem.Headers = interpolateVars(elem.Headers, variables)
	elem.ContentType = interpolateVars(elem.ContentType, variables)

	// 2. Resolve POST/Request Payload (data attribute or element body text)
	rawBody := elem.Data
	if rawBody == "" {
		rawBody = strings.TrimSpace(elem.BodyContent)
	}

	if rawBody != "" {
		// Convert {{VarName}} to standard Go template {{.VarName}}
		templateText := placeholderRegex.ReplaceAllString(rawBody, "{{.$1}}")

		tmpl, err := e.getOrParseTextTemplate("http_body", templateText)
		if err == nil {
			var buf bytes.Buffer
			if err := tmpl.Execute(&buf, variables); err == nil {
				elem.Data = buf.String()
			} else {
				elem.Data = interpolateVars(rawBody, variables)
			}
		} else {
			elem.Data = interpolateVars(rawBody, variables)
		}
	}

	// 3. Construct HTTP Client and Request
	client, req, err := BuildClientAndRequest(elem)
	if err != nil {
		res.ReturnCode = err.Error()
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	// 4. Send Request
	resp, err := client.Do(req.WithContext(ctx))
	if err != nil {
		res.ReturnCode = err.Error()
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 50*1024*1024))
	_ = resp.Body.Close()
	if err != nil {
		res.ReturnCode = fmt.Sprintf("failed to read response body: %v", err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	bodyStr := string(bodyBytes)
	res.ReturnCode = 0
	res.ResultsString = fmt.Sprintf("HTTP %d - %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	res.Duration = time.Since(startTime).String()

	// 5. Store Output Variables
	e.storeScriptOutput(elem.GetOutputVariable(), strings.TrimSpace(bodyStr))
	if statusVar := elem.GetStatusCodeVariable(); statusVar != "" {
		e.registry.SetVar(statusVar, resp.StatusCode)
	}

	if e.verbose.Load() {
		fmt.Printf("Finished execution of HTTP_CLIENT %q (duration: %s)", elem.ID, res.Duration)
	}

	e.appendResult(results, res)
	return false
}

// interpolateVars performs single-pass O(N) replacement of {{VarName}} placeholders.
// Unknown {{...}} tokens (such as Go template tokens {{.Field}}) and surrounding braces
// (such as {{{VarName}}}) are preserved verbatim.
func interpolateVars(input string, variables map[string]interface{}) string {
	if input == "" || len(variables) == 0 {
		return input
	}
	firstOpen := strings.Index(input, "{{")
	if firstOpen == -1 {
		return input
	}

	var b strings.Builder
	b.Grow(len(input) + 32)
	cursor := 0
	openIdx := firstOpen

	for openIdx != -1 {
		closeRel := strings.Index(input[openIdx+2:], "}}")
		if closeRel == -1 {
			break
		}
		closeIdx := openIdx + 2 + closeRel

		// Advance past any extra leading '{' so '{{{' resolves the innermost '{{VarName}}'
		for openIdx+2 < closeIdx && input[openIdx+2] == '{' {
			openIdx++
		}

		varName := input[openIdx+2 : closeIdx]
		if val, ok := variables[varName]; ok {
			b.WriteString(input[cursor:openIdx])
			if s, isStr := val.(string); isStr {
				b.WriteString(s)
			} else {
				b.WriteString(fmt.Sprintf("%v", val))
			}
			cursor = closeIdx + 2
		} else {
			b.WriteString(input[cursor : closeIdx+2])
			cursor = closeIdx + 2
		}

		nextRel := strings.Index(input[cursor:], "{{")
		if nextRel == -1 {
			break
		}
		openIdx = cursor + nextRel
	}

	if cursor == 0 {
		return input
	}
	b.WriteString(input[cursor:])
	return b.String()
}
func (e *Executor) executeTemplateNode(ctx context.Context, elem TemplateElement, results *[]ScriptResult) bool {
	return e.executeRenderTemplateNode(elem, false, results)
}

func (e *Executor) executeHtmlTemplateNode(ctx context.Context, elem HtmlTemplateElement, results *[]ScriptResult) bool {
	return e.executeRenderTemplateNode(TemplateElement(elem), true, results)
}

func (e *Executor) executeRenderTemplateNode(elem TemplateElement, html bool, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}

	variables := e.registry.CopyVariables()
	var templateText string
	if elem.File != "" {
		rawFilePath := interpolateVars(elem.File, variables)
		filePath, pathErr := e.resolvePath(rawFilePath)
		if pathErr != nil {
			res.ReturnCode = fmt.Sprintf("invalid template file path %s: %v", rawFilePath, pathErr)
			res.Duration = time.Since(startTime).String()
			e.appendResult(results, res)
			return true
		}
		fileBytes, err := os.ReadFile(filePath)
		if err != nil {
			res.ReturnCode = fmt.Sprintf("failed to read template file %s: %v", filePath, err)
			res.Duration = time.Since(startTime).String()
			e.appendResult(results, res)
			return true
		}
		templateText = string(fileBytes)
	} else {
		templateText = strings.TrimSpace(elem.Content)
	}

	tmplName := elem.Name
	if tmplName == "" {
		tmplName = elem.ID
	}

	var tmpl interface {
		Execute(io.Writer, interface{}) error
	}
	var err error
	if html {
		tmpl, err = e.getOrParseHTMLTemplate(tmplName, templateText)
	} else {
		tmpl, err = e.getOrParseTextTemplate(tmplName, templateText)
	}
	if err != nil {
		res.ReturnCode = fmt.Sprintf("failed to parse template: %v", err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, variables); err != nil {
		res.ReturnCode = fmt.Sprintf("failed to execute template: %v", err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	outputStr := buf.String()
	res.ReturnCode = 0
	if elem.Mode == "summary" {
		res.ResultsString = fmt.Sprintf("Successfully rendered template %q (%d bytes)", tmplName, len(outputStr))
	} else {
		res.ResultsString = fmt.Sprintf("%s", outputStr)
	}
	res.Duration = time.Since(startTime).String()

	e.storeScriptOutput(elem.GetOutputVar(), outputStr)
	e.appendResult(results, res)
	return false
}
func (e *Executor) executeFileSaveNode(ctx context.Context, elem FileSaveElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}

	variables := e.registry.CopyVariables()
	rawFilePath := interpolateVars(elem.GetFilePath(), variables)
	if rawFilePath == "" {
		res.ReturnCode = "missing target file path attribute (file, path, or filename)"
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}
	filePath, pathErr := e.resolvePath(rawFilePath)
	if pathErr != nil {
		res.ReturnCode = fmt.Sprintf("invalid destination file path %s: %v", rawFilePath, pathErr)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	// 1. Determine content source (either from a variable or inline body text)
	var contentToWrite string
	inputVar := elem.GetInputVar()
	if inputVar != "" {
		val := e.registry.GetVar(inputVar)
		if val != nil {
			contentToWrite = fmt.Sprintf("%v", val)
		}
	} else {
		contentToWrite = interpolateVars(strings.TrimSpace(elem.Content), variables)
	}

	// 2. Automatically create parent directories if needed
	dir := filepath.Dir(filePath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			res.ReturnCode = fmt.Sprintf("failed to create directory structure %s: %v", dir, err)
			res.Duration = time.Since(startTime).String()
			e.appendResult(results, res)
			return true
		}
	}

	// 3. Open file in append or overwrite mode
	flags := os.O_WRONLY | os.O_CREATE
	if elem.Append != nil && *elem.Append {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}

	file, err := os.OpenFile(filePath, flags, 0644)
	if err != nil {
		res.ReturnCode = fmt.Sprintf("failed to open destination file %s: %v", filePath, err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}
	defer file.Close()

	n, err := file.WriteString(contentToWrite)
	if err != nil {
		res.ReturnCode = fmt.Sprintf("failed to write file contents to %s: %v", filePath, err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	res.ReturnCode = 0
	res.ResultsString = fmt.Sprintf("Wrote %d bytes to %s", n, filePath)
	res.Duration = time.Since(startTime).String()

	if e.verbose.Load() {
		fmt.Printf("Finished execution of FILE_SAVE %q (wrote %d bytes to %s)", elem.ID, n, filePath)
	}

	e.appendResult(results, res)
	return false
}
func (e *Executor) executeFileReadNode(ctx context.Context, elem FileReadElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}

	variables := e.registry.CopyVariables()
	rawFilePath := interpolateVars(elem.GetFilePath(), variables)
	if rawFilePath == "" {
		res.ReturnCode = "missing target file path attribute (file, path, or filename)"
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}
	filePath, pathErr := e.resolvePath(rawFilePath)
	if pathErr != nil {
		res.ReturnCode = fmt.Sprintf("invalid destination file path %s: %v", rawFilePath, pathErr)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	outVar := elem.GetOutputVar()
	if outVar == "" {
		res.ReturnCode = "missing output variable attribute (var, variable, output_var, out_var)"
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	// Read file contents from disk
	fileBytes, err := os.ReadFile(filePath)
	if err != nil {
		res.ReturnCode = fmt.Sprintf("failed to read file %s: %v", filePath, err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	contentStr := DecodeTextBytes(fileBytes)

	// Save to pipeline variables
	e.storeScriptOutput(outVar, contentStr)

	res.ReturnCode = 0
	res.ResultsString = fmt.Sprintf("Successfully read %d bytes from %s into variable %q", len(fileBytes), filePath, outVar)
	res.Duration = time.Since(startTime).String()

	if e.verbose.Load() {
		fmt.Printf("Finished execution of FILE_READ %q (read %d bytes from %s)", elem.ID, len(fileBytes), filePath)
	}

	e.appendResult(results, res)
	return false
}
func (e *Executor) executeExcelReadNode(ctx context.Context, elem ExcelReadElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}

	variables := e.registry.CopyVariables()
	rawFilePath := interpolateVars(elem.File, variables)
	filePath, pathErr := e.resolvePath(rawFilePath)
	if pathErr != nil {
		res.ReturnCode = fmt.Sprintf("invalid excel file path %s: %v", rawFilePath, pathErr)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	f, err := excelize.OpenFile(filePath)
	if err != nil {
		res.ReturnCode = fmt.Sprintf("failed to open excel file %s: %v", filePath, err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}
	defer f.Close()

	sheet := elem.Sheet
	if sheet == "" {
		sheet = f.GetSheetName(0)
	}

	rows, err := f.GetRows(sheet)
	if err != nil {
		res.ReturnCode = fmt.Sprintf("failed to read sheet %s: %v", sheet, err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	hasHeader := elem.Header == nil || *elem.Header
	var records []map[string]string

	if hasHeader && len(rows) > 0 {
		headers := rows[0]
		for _, row := range rows[1:] {
			record := make(map[string]string)
			for i, colCell := range row {
				if i < len(headers) {
					record[headers[i]] = colCell
				}
			}
			records = append(records, record)
		}
	} else if !hasHeader && len(rows) > 0 {
		for _, row := range rows {
			record := make(map[string]string)
			for i, colCell := range row {
				colName := fmt.Sprintf("col%d", i+1)
				record[colName] = colCell
			}
			records = append(records, record)
		}
	}

	jsonBytes, err := json.Marshal(records)
	if err != nil {
		res.ReturnCode = fmt.Sprintf("failed to serialize excel data to JSON: %v", err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	outVar := elem.GetOutputVar()
	e.storeScriptOutput(outVar, string(jsonBytes))

	res.ReturnCode = 0
	res.ResultsString = fmt.Sprintf("Read %d row(s) from sheet %q into %q", len(records), sheet, outVar)
	res.Duration = time.Since(startTime).String()
	e.appendResult(results, res)
	return false
}
func (e *Executor) executeExcelWriteNode(ctx context.Context, elem ExcelWriteElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}

	variables := e.registry.CopyVariables()
	rawFilePath := interpolateVars(elem.File, variables)
	filePath, pathErr := e.resolvePath(rawFilePath)
	if pathErr != nil {
		res.ReturnCode = fmt.Sprintf("invalid excel destination path %s: %v", rawFilePath, pathErr)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}
	sheet := elem.Sheet
	if sheet == "" {
		sheet = "Sheet1"
	}

	var f *excelize.File
	var err error

	// 1. Open existing file if present, otherwise create a new workbook
	if _, statErr := os.Stat(filePath); statErr == nil {
		f, err = excelize.OpenFile(filePath)
		if err != nil {
			res.ReturnCode = fmt.Sprintf("failed to open existing excel file %s: %v", filePath, err)
			res.Duration = time.Since(startTime).String()
			e.appendResult(results, res)
			return true
		}
	} else {
		f = excelize.NewFile()
	}
	defer f.Close()

	// 2. Create the sheet if it doesn't exist, or select it if it does
	sheetIdx, err := f.GetSheetIndex(sheet)
	if err != nil || sheetIdx == -1 {
		idx, err := f.NewSheet(sheet)
		if err != nil {
			res.ReturnCode = fmt.Sprintf("failed to create sheet '%s': %v", sheet, err)
			res.Duration = time.Since(startTime).String()
			e.appendResult(results, res)
			return true
		}
		sheetIdx = idx
	}
	f.SetActiveSheet(sheetIdx)

	var rowCount int

	queryText := elem.Query
	if inputVar := elem.GetInputVar(); inputVar != "" {
		queryText = e.registry.GetVarString(inputVar)
	}
	if elem.DBName != "" && strings.TrimSpace(queryText) != "" {
		queryStr := interpolateVars(strings.TrimSpace(queryText), variables)
		rows, queryErr := e.querySQLContext(ctx, elem.DBName, queryStr)
		if queryErr != nil {
			res.ReturnCode = fmt.Sprintf("query error: %v", queryErr)
			res.Duration = time.Since(startTime).String()
			e.appendResult(results, res)
			return true
		}
		defer rows.Close()

		cols, err := rows.Columns()
		if err != nil {
			res.ReturnCode = fmt.Sprintf("columns error: %v", err)
			res.Duration = time.Since(startTime).String()
			e.appendResult(results, res)
			return true
		}

		for i, col := range cols {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			f.SetCellValue(sheet, cell, col)
		}

		rowIdx := 2
		vals := make([]interface{}, len(cols))
		valPtrs := make([]interface{}, len(cols))
		for i := range vals {
			valPtrs[i] = &vals[i]
		}
		for rows.Next() {
			if err := rows.Scan(valPtrs...); err != nil {
				res.ReturnCode = fmt.Sprintf("scan error: %v", err)
				res.Duration = time.Since(startTime).String()
				e.appendResult(results, res)
				return true
			}

			for i, val := range vals {
				cell, _ := excelize.CoordinatesToCellName(i+1, rowIdx)
				if b, ok := val.([]byte); ok {
					f.SetCellValue(sheet, cell, string(b))
				} else {
					f.SetCellValue(sheet, cell, val)
				}
				vals[i] = nil
			}
			rowIdx++
		}
		if err := rows.Err(); err != nil {
			res.ReturnCode = fmt.Sprintf("rows iteration error: %v", err)
			res.Duration = time.Since(startTime).String()
			e.appendResult(results, res)
			return true
		}
		_ = rows.Close()
		rowCount = rowIdx - 2
	}

	if dir := filepath.Dir(filePath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			res.ReturnCode = fmt.Sprintf("failed to create directory structure %s: %v", dir, err)
			res.Duration = time.Since(startTime).String()
			e.appendResult(results, res)
			return true
		}
	}

	if err := f.SaveAs(filePath); err != nil {
		res.ReturnCode = fmt.Sprintf("failed to save excel file: %v", err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	res.ReturnCode = 0
	res.ResultsString = fmt.Sprintf("Wrote %d row(s) to Excel file %s (sheet: %s)", rowCount, filePath, sheet)
	res.Duration = time.Since(startTime).String()
	e.appendResult(results, res)
	return false
}

func (e *Executor) executeXMLXPathNode(ctx context.Context, elem XmlXPathElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}

	variables := e.registry.CopyVariables()

	// 1. Resolve XPath from attribute or body content
	xpathQuery := interpolateVars(elem.GetXPath(), variables)
	if xpathQuery == "" {
		res.ReturnCode = "missing XPath expression: specify 'xpath' attribute or inner body text"
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	// 2. Determine XML Source
	var rawXML string
	if elem.File != "" {
		rawFilePath := interpolateVars(elem.File, variables)
		filePath, pathErr := e.resolvePath(rawFilePath)
		if pathErr != nil {
			res.ReturnCode = fmt.Sprintf("invalid template file path %s: %v", rawFilePath, pathErr)
			res.Duration = time.Since(startTime).String()
			e.appendResult(results, res)
			return true
		}
		fileBytes, err := os.ReadFile(filePath)
		if err != nil {
			res.ReturnCode = fmt.Sprintf("failed to read xml file: %v", err)
			res.Duration = time.Since(startTime).String()
			e.appendResult(results, res)
			return true
		}
		rawXML = string(NormalizeXMLBytes(fileBytes))
	} else if inputVar := elem.GetInputVar(); inputVar != "" {
		rawXML = string(NormalizeXMLBytes([]byte(e.registry.GetVarString(inputVar))))
	}

	// 3. Parse XML & Execute Query
	doc, err := xmlquery.Parse(strings.NewReader(rawXML))
	if err != nil {
		res.ReturnCode = fmt.Sprintf("xml parse error: %v", err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	nodes, err := xmlquery.QueryAll(doc, xpathQuery)
	if err != nil {
		res.ReturnCode = fmt.Sprintf("invalid xpath query %q: %v", xpathQuery, err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	// 4. Format Results
	var resultsArray []string
	for _, n := range nodes {
		if elem.Mode == "xml" {
			resultsArray = append(resultsArray, n.OutputXML(true))
		} else {
			resultsArray = append(resultsArray, n.InnerText())
		}
	}

	var finalOutput string
	if elem.Mode == "json_array" {
		jsonBytes, _ := json.Marshal(resultsArray)
		finalOutput = string(jsonBytes)
	} else {
		finalOutput = strings.Join(resultsArray, "\n")
	}

	e.storeScriptOutput(elem.GetOutputVar(), finalOutput)

	res.ReturnCode = 0
	res.ResultsString = fmt.Sprintf("XPath query matched %d node(s)", len(nodes))
	res.Duration = time.Since(startTime).String()
	e.appendResult(results, res)
	return false
}
func formatPathNodes(nodes []*ajson.Node, mode string) string {
	mode = strings.ToLower(mode)
	if mode == "json_array" || mode == "json" || mode == "yaml" {
		var values []interface{}
		for _, node := range nodes {
			nodeBytes, err := ajson.Marshal(node)
			var val interface{}
			if err == nil {
				_ = json.Unmarshal(nodeBytes, &val)
			} else {
				val, _ = node.Value()
			}
			values = append(values, val)
		}
		if mode == "yaml" {
			data, _ := yaml.Marshal(values)
			return string(data)
		}
		if mode == "json" && len(values) == 1 {
			data, _ := json.Marshal(values[0])
			return string(data)
		}
		data, _ := json.Marshal(values)
		return string(data)
	}

	var resultsArray []string
	for _, node := range nodes {
		if node.IsString() {
			s, _ := node.GetString()
			resultsArray = append(resultsArray, s)
		} else {
			resultsArray = append(resultsArray, node.String())
		}
	}
	return strings.Join(resultsArray, "\n")
}

func (e *Executor) executeJSONPathNode(ctx context.Context, elem JsonPathElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}

	variables := e.registry.CopyVariables()

	// 1. Resolve JSONPath expression from attribute or inner body text
	jsonPathQuery := interpolateVars(elem.GetJSONPath(), variables)
	if jsonPathQuery == "" {
		res.ReturnCode = "missing JSONPath expression: specify 'path' attribute or inner body text"
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	outVar := elem.GetOutputVar()
	if outVar == "" {
		res.ReturnCode = "missing output variable attribute (output_var or out_var)"
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	// 2. Determine JSON source content (file or variable)
	var rawJSON string
	if elem.File != "" {
		rawFilePath := interpolateVars(elem.File, variables)
		filePath, pathErr := e.resolvePath(rawFilePath)
		if pathErr != nil {
			res.ReturnCode = fmt.Sprintf("invalid template file path %s: %v", rawFilePath, pathErr)
			res.Duration = time.Since(startTime).String()
			e.appendResult(results, res)
			return true
		}
		fileBytes, err := os.ReadFile(filePath)
		if err != nil {
			res.ReturnCode = fmt.Sprintf("failed to read json file %s: %v", filePath, err)
			res.Duration = time.Since(startTime).String()
			e.appendResult(results, res)
			return true
		}
		rawJSON = string(fileBytes)
	} else if inputVar := elem.GetInputVar(); inputVar != "" {
		rawJSON = e.registry.GetVarString(inputVar)
	}

	if strings.TrimSpace(rawJSON) == "" {
		res.ReturnCode = "source JSON string is empty"
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	// 3. Evaluate JSONPath query
	nodes, err := ajson.JSONPath([]byte(rawJSON), jsonPathQuery)
	if err != nil {
		res.ReturnCode = fmt.Sprintf("invalid JSONPath query %q: %v", jsonPathQuery, err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	mode := strings.ToLower(elem.Mode)
	if mode == "yaml" {
		mode = "value"
	}
	e.storeScriptOutput(outVar, formatPathNodes(nodes, mode))

	res.ReturnCode = 0
	res.ResultsString = fmt.Sprintf("JSONPath query %q matched %d node(s)", jsonPathQuery, len(nodes))
	res.Duration = time.Since(startTime).String()
	e.appendResult(results, res)
	return false
}
func convertYAMLMap(i interface{}) interface{} {
	switch x := i.(type) {
	case map[interface{}]interface{}:
		m2 := make(map[string]interface{})
		for k, v := range x {
			m2[fmt.Sprintf("%v", k)] = convertYAMLMap(v)
		}
		return m2
	case map[string]interface{}:
		m2 := make(map[string]interface{})
		for k, v := range x {
			m2[k] = convertYAMLMap(v)
		}
		return m2
	case []interface{}:
		for idx, v := range x {
			x[idx] = convertYAMLMap(v)
		}
	}
	return i
}
func (e *Executor) executeYAMLPathNode(ctx context.Context, elem YamlPathElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}

	variables := e.registry.CopyVariables()

	// 1. Resolve path query from attribute or inner body text
	pathQuery := interpolateVars(elem.GetYAMLPath(), variables)
	if pathQuery == "" {
		res.ReturnCode = "missing path expression: specify 'path' attribute or inner body text"
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	outVar := elem.GetOutputVar()
	if outVar == "" {
		res.ReturnCode = "missing output variable attribute (output_var or out_var)"
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	// 2. Load source YAML content
	var rawYAML string
	if elem.File != "" {
		rawFilePath := interpolateVars(elem.File, variables)
		filePath, pathErr := e.resolvePath(rawFilePath)
		if pathErr != nil {
			res.ReturnCode = fmt.Sprintf("invalid template file path %s: %v", rawFilePath, pathErr)
			res.Duration = time.Since(startTime).String()
			e.appendResult(results, res)
			return true
		}
		fileBytes, err := os.ReadFile(filePath)
		if err != nil {
			res.ReturnCode = fmt.Sprintf("failed to read yaml file %s: %v", filePath, err)
			res.Duration = time.Since(startTime).String()
			e.appendResult(results, res)
			return true
		}
		rawYAML = string(fileBytes)
	} else if inputVar := elem.GetInputVar(); inputVar != "" {
		rawYAML = e.registry.GetVarString(inputVar)
	}

	if strings.TrimSpace(rawYAML) == "" {
		res.ReturnCode = "source YAML string is empty"
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	// 3. Convert YAML into normalized JSON
	var yamlObj interface{}
	if err := yaml.Unmarshal([]byte(rawYAML), &yamlObj); err != nil {
		res.ReturnCode = fmt.Sprintf("yaml unmarshal error: %v", err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	normalizedObj := convertYAMLMap(yamlObj)
	jsonBytes, err := json.Marshal(normalizedObj)
	if err != nil {
		res.ReturnCode = fmt.Sprintf("failed to convert YAML to JSON: %v", err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	// 4. Evaluate path against converted JSON
	nodes, err := ajson.JSONPath(jsonBytes, pathQuery)
	if err != nil {
		res.ReturnCode = fmt.Sprintf("invalid path query %q: %v", pathQuery, err)
		res.Duration = time.Since(startTime).String()
		e.appendResult(results, res)
		return true
	}

	e.storeScriptOutput(outVar, formatPathNodes(nodes, elem.Mode))

	res.ReturnCode = 0
	res.ResultsString = fmt.Sprintf("YAML path query %q matched %d node(s)", pathQuery, len(nodes))
	res.Duration = time.Since(startTime).String()
	e.appendResult(results, res)
	return false
}
func (e *Executor) executeAssertNode(ctx context.Context, elem AssertElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}

	expectedVal := elem.Equals
	if expectedVal == "" {
		expectedVal = elem.Value
	}

	// 1. Evaluate Condition using engine's evalCondition
	passed := e.evalCondition(elem.Var, expectedVal)

	if !passed {
		errMsg := elem.Message
		if errMsg == "" {
			errMsg = fmt.Sprintf("Assertion failed for variable %q (expected: %q)", elem.Var, expectedVal)
		}

		// 2. Action A: Set a Failure Flag Variable if specified
		if elem.FailVar != "" {
			valToSet := elem.FailVal
			if valToSet == "" {
				valToSet = "true"
			}
			e.registry.SetVar(elem.FailVar, valToSet)
		}

		// 3. Action B: Execute nested <on_failure> nodes (e.g., Slack alert, SQL cleanup)
		if len(elem.FailureNodes) > 0 {
			if e.verbose.Load() {
				fmt.Printf("Assertion %q failed. Executing fallback <on_failure> block...", elem.ID)
			}
			// Execute nested child nodes recursively
			_ = e.executeNodes(ctx, elem.FailureNodes, results)
		}

		actionStr := strings.ToLower(elem.OnFailure)
		res.Duration = time.Since(startTime).String()

		// 4. Action C: Determine whether to Halt or Continue
		switch actionStr {
		case "warn", "continue":
			// Log as a warning but DO NOT halt execution (return false)
			res.ReturnCode = 0
			res.ResultsString = fmt.Sprintf("WARNING: %s (Pipeline continuing)", errMsg)
			e.appendResult(results, res)
			return false

		case "halt", "":
			fallthrough
		default:
			// Default Fail-Fast behavior: halt pipeline (return true)
			res.ReturnCode = errMsg
			res.ResultsString = fmt.Sprintf("CRITICAL ASSERTION FAILURE: %s", errMsg)
			e.appendResult(results, res)
			return true
		}
	}

	// Assertion Passed
	res.ReturnCode = 0
	res.ResultsString = fmt.Sprintf("Assertion passed on variable %q", elem.Var)
	res.Duration = time.Since(startTime).String()
	e.appendResult(results, res)
	return false
}

// executeKVNode routes Key-Value operations to the appropriate engine handler based on the registered database handle.
func (e *Executor) executeKVNode(ctx context.Context, elem KVElement, results *[]ScriptResult) bool {
	// 1. Check if the database handle is registered as a BadgerDB instance
	if _, err := e.registry.GetBadgerDB(elem.DBName); err == nil {
		return e.executeBadgerKVNode(ctx, elem, results)
	}

	// 2. Check if the database handle is registered as a bbolt instance
	if _, err := e.registry.GetBoltDB(elem.DBName); err == nil {
		return e.executeBoltKVNode(ctx, elem, results)
	}
	if _, err := e.registry.GetEtcdDB(elem.DBName); err == nil {
		return e.executeEtcdKVNode(ctx, elem, results)
	}
	if _, err := e.registry.GetRedisDB(elem.DBName); err == nil {
		return e.executeRedisKVNode(ctx, elem, results)
	}
	// 3. Check for server-based instances (Redis/Valkey, etcd) when added
	// if _, err := e.registry.GetRedisDB(elem.DBName); err == nil {
	// 	return e.executeRedisKVNode(ctx, elem, results)
	// }

	// 4. Fail fast with a clear error if the requested database handle is missing or unregistered
	startTime := time.Now()
	res := ScriptResult{
		ScriptID:   elem.ID,
		ReturnCode: fmt.Sprintf("key-value database connection '%s' not registered", elem.DBName),
		Duration:   time.Since(startTime).String(),
	}

	e.appendResult(results, res)
	return true
}
func (e *Executor) executeKVBulkNode(ctx context.Context, elem KVBulkElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}

	appendWithDuration := func(r ScriptResult) {
		r.Duration = time.Since(startTime).String()
		e.appendResult(results, r)
	}

	variables := e.registry.CopyVariables()
	srcDB := interpolateVars(elem.DBName, variables)
	targetDB := interpolateVars(elem.TargetDB, variables)
	if targetDB == "" {
		targetDB = srcDB
	}

	targetBucket := interpolateVars(elem.TargetBucket, variables)
	if targetBucket == "" {
		targetBucket = interpolateVars(elem.Bucket, variables)
	}
	if targetBucket == "" {
		targetBucket = "default"
	}

	batchSize := elem.BatchSize
	if batchSize <= 0 {
		batchSize = 10000
	}

	// 1. Resolve source extraction SQL query
	queryStr := interpolateVars(elem.Code, variables)
	if elem.VarName != "" {
		if val := e.registry.GetVar(elem.VarName); val != nil {
			strVal := strings.TrimSpace(fmt.Sprintf("%v", val))
			if strVal != "" && strVal != "<nil>" {
				queryStr = strVal
			}
		}
	}

	var totalCopied int64
	var err error
	progressFn := makeProgressCallback(ctx, "kv_bulk", elem.ID)

	// 2. Dispatch to target Key-Value engine
	if redisClient, rErr := e.registry.GetRedisDB(targetDB); rErr == nil {
		totalCopied, err = e.executeRedisBulk(ctx, redisClient, srcDB, queryStr, targetBucket, batchSize, progressFn)
	} else if etcdClient, eErr := e.registry.GetEtcdDB(targetDB); eErr == nil {
		totalCopied, err = e.executeEtcdBulk(ctx, etcdClient, srcDB, queryStr, targetBucket, batchSize, progressFn)
	} else if badgerDB, bErr := e.registry.GetBadgerDB(targetDB); bErr == nil {
		totalCopied, err = e.executeBadgerBulk(ctx, badgerDB, srcDB, queryStr, targetBucket, batchSize, progressFn)
	} else if boltDB, bErr := e.registry.GetBoltDB(targetDB); bErr == nil {
		totalCopied, err = e.executeBoltBulk(ctx, boltDB, srcDB, queryStr, targetBucket, batchSize, progressFn)
	} else {
		res.ReturnCode = fmt.Sprintf("target key-value database connection '%s' not registered", targetDB)
		appendWithDuration(res)
		return true
	}

	if err != nil {
		res.ReturnCode = err.Error()
		appendWithDuration(res)
		return true
	}

	// 3. Format result payload for observability tracking
	res.ReturnCode = 0
	res.ResultsString = fmt.Sprintf("Streamed %d row(s) directly to %s.%s", totalCopied, targetDB, targetBucket)
	e.storeScriptOutput(elem.OutputVar, fmt.Sprintf("%d", totalCopied))
	appendWithDuration(res)
	return false
}

func badgerKey(bucket, key string) []byte {
	if bucket == "" {
		bucket = "default"
	}
	return []byte(fmt.Sprintf("%s:%s", bucket, key))
}

func (e *Executor) resolveKVOperation(elem KVElement) (bucket, op, key, value string) {
	variables := e.registry.CopyVariables()
	bucket = interpolateVars(elem.Bucket, variables)
	op = strings.ToLower(interpolateVars(elem.Op, variables))
	key = interpolateVars(elem.Key, variables)
	value = interpolateVars(elem.Value, variables)
	if op == "" && elem.Code != "" {
		parts := strings.Fields(interpolateVars(elem.Code, variables))
		if len(parts) > 0 {
			op = strings.ToLower(parts[0])
		}
		if len(parts) > 1 && key == "" {
			key = parts[1]
		}
		if len(parts) > 2 && value == "" {
			value = strings.Join(parts[2:], " ")
		}
	}
	if bucket == "" {
		bucket = "default"
	}
	return
}

type kvBulkScanner struct {
	rows    *sql.Rows
	values  []interface{}
	targets []interface{}
}

func (e *Executor) openKVBulkScanner(ctx context.Context, srcDB, query string) (*kvBulkScanner, error) {
	if _, err := e.registry.GetDBHandle(srcDB); err != nil {
		return nil, fmt.Errorf("source database error: %w", err)
	}
	rows, err := e.querySQLContext(ctx, srcDB, query)
	if err != nil {
		return nil, fmt.Errorf("source query error: %w", err)
	}
	cols, err := rows.Columns()
	if err != nil {
		_ = rows.Close()
		return nil, fmt.Errorf("failed to retrieve columns: %w", err)
	}
	if len(cols) < 2 {
		_ = rows.Close()
		return nil, fmt.Errorf("source query for kv_bulk must return at least 2 columns (key, value)")
	}
	scanner := &kvBulkScanner{rows: rows}
	if len(cols) != 2 {
		scanner.values = make([]interface{}, len(cols))
		scanner.targets = make([]interface{}, len(cols))
		for i := range scanner.values {
			scanner.targets[i] = &scanner.values[i]
		}
	}
	return scanner, nil
}

func (s *kvBulkScanner) scan() (string, string, error) {
	if s.values == nil {
		var key, value string
		if err := s.rows.Scan(&key, &value); err != nil {
			return "", "", fmt.Errorf("row scan error: %w", err)
		}
		return key, value, nil
	}
	if err := s.rows.Scan(s.targets...); err != nil {
		return "", "", fmt.Errorf("row scan error: %w", err)
	}
	key, value := fmt.Sprintf("%v", s.values[0]), fmt.Sprintf("%v", s.values[1])
	for i := range s.values {
		s.values[i] = nil
	}
	return key, value, nil
}

func (s *kvBulkScanner) forEach(ctx context.Context, visit func(string, string) error) error {
	for s.rows.Next() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		key, value, err := s.scan()
		if err != nil {
			return err
		}
		if err := visit(key, value); err != nil {
			return err
		}
	}
	if err := s.rows.Err(); err != nil {
		return fmt.Errorf("rows iteration error: %w", err)
	}
	return nil
}

func newThrottledProgressReporter(cb func(rowsRead, rowsWritten int64, elapsed time.Duration), interval time.Duration) func(total int64) {
	if cb == nil {
		return func(int64) {}
	}
	if interval <= 0 {
		interval = 2 * time.Second
	}
	startTime := time.Now()
	lastReport := startTime
	return func(total int64) {
		if time.Since(lastReport) >= interval {
			now := time.Now()
			cb(total, total, now.Sub(startTime))
			lastReport = now
		}
	}
}

// executeBadgerBulk streams SQL query rows directly into BadgerDB using an optimized WriteBatch.
func (e *Executor) executeBadgerBulk(ctx context.Context, badgerDB *badger.DB, srcDB, queryStr, targetBucket string, batchSize int, progressFn func(rowsRead, rowsWritten int64, elapsed time.Duration)) (int64, error) {
	scanner, err := e.openKVBulkScanner(ctx, srcDB, queryStr)
	if err != nil {
		return 0, err
	}
	rows := scanner.rows
	defer rows.Close()

	var totalCopied int64
	reportProgress := newThrottledProgressReporter(progressFn, 2*time.Second)
	if batchSize <= 0 {
		batchSize = 1000
	}
	batchCount := 0
	wb := badgerDB.NewWriteBatch()
	defer func() { wb.Cancel() }()

	err = scanner.forEach(ctx, func(kStr, vStr string) error {
		key := badgerKey(targetBucket, kStr)
		if err := wb.Set(key, []byte(vStr)); err != nil {
			return fmt.Errorf("badger write batch set error: %w", err)
		}
		totalCopied++
		batchCount++

		if batchCount >= batchSize {
			if err := wb.Flush(); err != nil {
				return fmt.Errorf("badger write batch flush error: %w", err)
			}
			reportProgress(totalCopied)
			wb = badgerDB.NewWriteBatch()
			batchCount = 0
		}
		return nil
	})
	if err != nil {
		_ = rows.Close()
		return totalCopied, err
	}
	_ = rows.Close()

	if batchCount > 0 {
		if err := wb.Flush(); err != nil {
			return totalCopied, fmt.Errorf("badger write batch flush error: %w", err)
		}
	}

	return totalCopied, nil
}

// executeBoltBulk streams SQL query rows directly into a bbolt bucket using batch transactions.
func (e *Executor) executeBoltBulk(ctx context.Context, boltDB *goBolt.DB, srcDB, queryStr, targetBucket string, batchSize int, progressFn func(rowsRead, rowsWritten int64, elapsed time.Duration)) (int64, error) {
	scanner, err := e.openKVBulkScanner(ctx, srcDB, queryStr)
	if err != nil {
		return 0, err
	}
	rows := scanner.rows
	defer rows.Close()

	var totalCopied int64
	reportProgress := newThrottledProgressReporter(progressFn, 2*time.Second)
	var batchRows [][2]string

	flushBatch := func() error {
		if len(batchRows) == 0 {
			return nil
		}
		err := boltDB.Update(func(tx *goBolt.Tx) error {
			b, bErr := tx.CreateBucketIfNotExists([]byte(targetBucket))
			if bErr != nil {
				return bErr
			}
			for _, kv := range batchRows {
				if pErr := b.Put([]byte(kv[0]), []byte(kv[1])); pErr != nil {
					return pErr
				}
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("bbolt batch commit error: %w", err)
		}
		totalCopied += int64(len(batchRows))
		reportProgress(totalCopied)
		batchRows = batchRows[:0]
		return nil
	}

	err = scanner.forEach(ctx, func(kStr, vStr string) error {
		batchRows = append(batchRows, [2]string{kStr, vStr})
		if len(batchRows) >= batchSize {
			return flushBatch()
		}
		return nil
	})
	if err != nil {
		return totalCopied, err
	}

	if err := flushBatch(); err != nil {
		return totalCopied, err
	}

	return totalCopied, nil
}

// executeBoltKVNode handles single KV operations (GET, PUT, DELETE, SCAN) on bbolt.
func (e *Executor) executeBoltKVNode(ctx context.Context, elem KVElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}

	appendWithDuration := func(r ScriptResult) {
		r.Duration = time.Since(startTime).String()
		e.appendResult(results, r)
	}

	boltDB, err := e.registry.GetBoltDB(elem.DBName)
	if err != nil {
		res.ReturnCode = err.Error()
		appendWithDuration(res)
		return true
	}

	bucketName, op, keyStr, valStr := e.resolveKVOperation(elem)

	var resultsString string
	var rawOutput string
	var returnedRows int64 = 0

	switch op {
	case "put", "set":
		err = boltDB.Update(func(tx *goBolt.Tx) error {
			b, err := tx.CreateBucketIfNotExists([]byte(bucketName))
			if err != nil {
				return err
			}
			return b.Put([]byte(keyStr), []byte(valStr))
		})
		if err == nil {
			rawOutput = "1"
			resultsString = "(1 row(s) affected)\n"
		}

	case "delete", "del":
		err = boltDB.Update(func(tx *goBolt.Tx) error {
			b := tx.Bucket([]byte(bucketName))
			if b == nil {
				return nil
			}
			return b.Delete([]byte(keyStr))
		})
		if err == nil {
			rawOutput = "1"
			resultsString = "(1 row(s) affected)\n"
		}

	case "get":
		var valBytes []byte
		err = boltDB.View(func(tx *goBolt.Tx) error {
			b := tx.Bucket([]byte(bucketName))
			if b == nil {
				return fmt.Errorf("bucket '%s' not found", bucketName)
			}
			v := b.Get([]byte(keyStr))
			if v != nil {
				valBytes = make([]byte, len(v))
				copy(valBytes, v)
			}
			return nil
		})
		if err == nil {
			if valBytes != nil {
				returnedRows = 1
				rawOutput = string(valBytes)
				resultsString = fmt.Sprintf("KEY\tVALUE\n%s\t%s\n\n(1 row(s) returned)\n", keyStr, rawOutput)
			} else {
				resultsString = "\n(0 row(s) returned)\n"
			}
		}

	case "scan", "list":
		var buf bytes.Buffer
		buf.WriteString("KEY\tVALUE\n")
		err = boltDB.View(func(tx *goBolt.Tx) error {
			b := tx.Bucket([]byte(bucketName))
			if b == nil {
				return nil
			}
			c := b.Cursor()
			prefix := []byte(keyStr)
			for k, v := c.Seek(prefix); k != nil && strings.HasPrefix(string(k), string(prefix)); k, v = c.Next() {
				// Check context cancellation during iteration
				select {
				case <-ctx.Done():
					return ctx.Err()
				default:
				}
				buf.WriteString(fmt.Sprintf("%s\t%s\n", string(k), string(v)))
				returnedRows++
			}
			return nil
		})
		if err == nil {
			rawOutput = buf.String()
			resultsString = fmt.Sprintf("%s\n(%d row(s) returned)\n", rawOutput, returnedRows)
		}

	default:
		err = fmt.Errorf("unsupported kv operation '%s'", op)
	}

	if err != nil {
		res.ReturnCode = err.Error()
		appendWithDuration(res)
		return true
	}

	res.ReturnCode = 0
	res.ResultsString = resultsString
	e.storeScriptOutput(elem.OutputVar, rawOutput)
	appendWithDuration(res)
	return false
}

// executeBadgerKVNode handles single KV operations (GET, PUT, DELETE, SCAN) on BadgerDB.
func (e *Executor) executeBadgerKVNode(ctx context.Context, elem KVElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}

	appendWithDuration := func(r ScriptResult) {
		r.Duration = time.Since(startTime).String()
		e.appendResult(results, r)
	}

	badgerDB, err := e.registry.GetBadgerDB(elem.DBName)
	if err != nil {
		res.ReturnCode = err.Error()
		appendWithDuration(res)
		return true
	}

	bucketName, op, keyStr, valStr := e.resolveKVOperation(elem)

	var resultsString string
	var rawOutput string
	var returnedRows int64 = 0

	switch op {
	case "put", "set":
		err = badgerDB.Update(func(txn *badger.Txn) error {
			return txn.Set(badgerKey(bucketName, keyStr), []byte(valStr))
		})
		if err == nil {
			rawOutput = "1"
			resultsString = "(1 row(s) affected)\n"
		}

	case "delete", "del":
		err = badgerDB.Update(func(txn *badger.Txn) error {
			return txn.Delete(badgerKey(bucketName, keyStr))
		})
		if err == nil {
			rawOutput = "1"
			resultsString = "(1 row(s) affected)\n"
		}

	case "get":
		var valCopy []byte
		err = badgerDB.View(func(txn *badger.Txn) error {
			item, err := txn.Get(badgerKey(bucketName, keyStr))
			if err != nil {
				return err
			}
			return item.Value(func(v []byte) error {
				valCopy = append([]byte{}, v...)
				return nil
			})
		})
		if err == nil {
			returnedRows = 1
			rawOutput = string(valCopy)
			resultsString = fmt.Sprintf("KEY\tVALUE\n%s\t%s\n\n(1 row(s) returned)\n", keyStr, rawOutput)
		} else if err == badger.ErrKeyNotFound {
			err = nil
			resultsString = "\n(0 row(s) returned)\n"
		}

	case "scan", "list":
		var buf bytes.Buffer
		buf.WriteString("KEY\tVALUE\n")
		prefix := []byte(fmt.Sprintf("%s:%s", bucketName, keyStr))
		prefixTrim := fmt.Sprintf("%s:", bucketName)

		err = badgerDB.View(func(txn *badger.Txn) error {
			it := txn.NewIterator(badger.DefaultIteratorOptions)
			defer it.Close()

			for it.Seek(prefix); it.ValidForPrefix(prefix); it.Next() {
				// Check context cancellation during iteration
				select {
				case <-ctx.Done():
					return ctx.Err()
				default:
				}

				item := it.Item()
				k := item.Key()
				displayKey := strings.TrimPrefix(string(k), prefixTrim)

				_ = item.Value(func(v []byte) error {
					buf.WriteString(fmt.Sprintf("%s\t%s\n", displayKey, string(v)))
					return nil
				})
				returnedRows++
			}
			return nil
		})
		if err == nil {
			rawOutput = buf.String()
			resultsString = fmt.Sprintf("%s\n(%d row(s) returned)\n", rawOutput, returnedRows)
		}

	default:
		err = fmt.Errorf("unsupported kv operation '%s'", op)
	}

	if err != nil {
		res.ReturnCode = err.Error()
		appendWithDuration(res)
		return true
	}

	res.ReturnCode = 0
	res.ResultsString = resultsString
	e.storeScriptOutput(elem.OutputVar, rawOutput)
	appendWithDuration(res)
	return false
}
func etcdKey(bucket, key string) string {
	if bucket == "" {
		bucket = "default"
	}
	return fmt.Sprintf("%s:%s", bucket, key)
}

// executeEtcdKVNode executes single KV operations (GET, PUT, DELETE, SCAN) against etcd clusters.
func (e *Executor) executeEtcdKVNode(ctx context.Context, elem KVElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}

	appendWithDuration := func(r ScriptResult) {
		r.Duration = time.Since(startTime).String()
		e.appendResult(results, r)
	}

	cli, err := e.registry.GetEtcdDB(elem.DBName)
	if err != nil {
		res.ReturnCode = err.Error()
		appendWithDuration(res)
		return true
	}

	bucketName, op, keyStr, valStr := e.resolveKVOperation(elem)

	var resultsString string
	var rawOutput string
	var returnedRows int64 = 0

	k := etcdKey(bucketName, keyStr)

	switch op {
	case "put", "set":
		_, err = cli.Put(ctx, k, valStr)
		if err == nil {
			rawOutput = "1"
			resultsString = "(1 row(s) affected)\n"
		}

	case "delete", "del":
		var delResp *clientv3.DeleteResponse
		delResp, err = cli.Delete(ctx, k)
		if err == nil {
			rawOutput = fmt.Sprintf("%d", delResp.Deleted)
			resultsString = fmt.Sprintf("(%d row(s) affected)\n", delResp.Deleted)
		}

	case "get":
		var getResp *clientv3.GetResponse
		getResp, err = cli.Get(ctx, k)
		if err == nil {
			if len(getResp.Kvs) > 0 {
				returnedRows = 1
				rawOutput = string(getResp.Kvs[0].Value)
				resultsString = fmt.Sprintf("KEY\tVALUE\n%s\t%s\n\n(1 row(s) returned)\n", keyStr, rawOutput)
			} else {
				resultsString = "\n(0 row(s) returned)\n"
			}
		}

	case "scan", "list":
		prefix := etcdKey(bucketName, keyStr)
		prefixTrim := fmt.Sprintf("%s:", bucketName)

		var getResp *clientv3.GetResponse
		getResp, err = cli.Get(ctx, prefix, clientv3.WithPrefix())
		if err == nil {
			var buf bytes.Buffer
			buf.WriteString("KEY\tVALUE\n")
			for _, kv := range getResp.Kvs {
				displayKey := strings.TrimPrefix(string(kv.Key), prefixTrim)
				buf.WriteString(fmt.Sprintf("%s\t%s\n", displayKey, string(kv.Value)))
				returnedRows++
			}
			rawOutput = buf.String()
			resultsString = fmt.Sprintf("%s\n(%d row(s) returned)\n", rawOutput, returnedRows)
		}

	default:
		err = fmt.Errorf("unsupported kv operation '%s'", op)
	}

	if err != nil {
		res.ReturnCode = err.Error()
		appendWithDuration(res)
		return true
	}

	res.ReturnCode = 0
	res.ResultsString = resultsString
	e.storeScriptOutput(elem.OutputVar, rawOutput)
	appendWithDuration(res)
	return false
}

// executeEtcdBulk streams SQL query rows directly into etcd key namespaces.
func (e *Executor) executeEtcdBulk(ctx context.Context, etcdClient *clientv3.Client, srcDB, queryStr, targetBucket string, batchSize int, progressFn func(rowsRead, rowsWritten int64, elapsed time.Duration)) (int64, error) {
	scanner, err := e.openKVBulkScanner(ctx, srcDB, queryStr)
	if err != nil {
		return 0, err
	}
	rows := scanner.rows
	defer rows.Close()

	var totalCopied int64
	reportProgress := newThrottledProgressReporter(progressFn, 2*time.Second)
	if batchSize <= 0 {
		batchSize = 128
	} else if batchSize > 128 {
		batchSize = 128
	}

	var batchOps []clientv3.Op

	flushOps := func() error {
		if len(batchOps) == 0 {
			return nil
		}
		if _, tErr := etcdClient.Txn(ctx).Then(batchOps...).Commit(); tErr != nil {
			if strings.Contains(tErr.Error(), "Unimplemented") {
				for _, op := range batchOps {
					if _, pErr := etcdClient.Do(ctx, op); pErr != nil {
						return fmt.Errorf("etcd put fallback error: %w", pErr)
					}
				}
			} else {
				return fmt.Errorf("etcd txn batch commit error: %w", tErr)
			}
		}
		reportProgress(totalCopied)
		batchOps = batchOps[:0]
		return nil
	}

	err = scanner.forEach(ctx, func(kStr, vStr string) error {
		key := etcdKey(targetBucket, kStr)
		batchOps = append(batchOps, clientv3.OpPut(key, vStr))
		totalCopied++

		if len(batchOps) >= batchSize {
			return flushOps()
		}
		return nil
	})
	if err != nil {
		_ = rows.Close()
		return totalCopied, err
	}
	_ = rows.Close()

	if err := flushOps(); err != nil {
		return totalCopied, err
	}

	return totalCopied, nil
}

// redisKey formats key names using bucket namespaces (e.g., "bucket:key").
func redisKey(bucket, key string) string {
	if bucket == "" {
		bucket = "default"
	}
	return fmt.Sprintf("%s:%s", bucket, key)
}

// executeRedisKVNode handles single KV operations (GET, PUT, DELETE, SCAN) on Redis/Valkey.
func (e *Executor) executeRedisKVNode(ctx context.Context, elem KVElement, results *[]ScriptResult) bool {
	startTime := time.Now()
	res := ScriptResult{ScriptID: elem.ID}

	appendWithDuration := func(r ScriptResult) {
		r.Duration = time.Since(startTime).String()
		e.appendResult(results, r)
	}

	client, err := e.registry.GetRedisDB(elem.DBName)
	if err != nil {
		res.ReturnCode = err.Error()
		appendWithDuration(res)
		return true
	}

	bucketName, op, keyStr, valStr := e.resolveKVOperation(elem)

	var resultsString string
	var rawOutput string
	var returnedRows int64 = 0

	k := redisKey(bucketName, keyStr)

	switch op {
	case "put", "set":
		err = client.Set(ctx, k, valStr, 0).Err()
		if err == nil {
			rawOutput = "1"
			resultsString = "(1 row(s) affected)\n"
		}

	case "delete", "del":
		var delCount int64
		delCount, err = client.Del(ctx, k).Result()
		if err == nil {
			rawOutput = fmt.Sprintf("%d", delCount)
			resultsString = fmt.Sprintf("(%d row(s) affected)\n", delCount)
		}

	case "get":
		var val string
		val, err = client.Get(ctx, k).Result()
		if err == nil {
			returnedRows = 1
			rawOutput = val
			resultsString = fmt.Sprintf("KEY\tVALUE\n%s\t%s\n\n(1 row(s) returned)\n", keyStr, rawOutput)
		} else if err == redis.Nil {
			err = nil
			resultsString = "\n(0 row(s) returned)\n"
		}

	case "scan", "list":
		prefix := redisKey(bucketName, keyStr)
		prefixTrim := fmt.Sprintf("%s:", bucketName)

		var buf bytes.Buffer
		buf.WriteString("KEY\tVALUE\n")

		iter := client.Scan(ctx, 0, prefix+"*", 0).Iterator()
		for iter.Next(ctx) {
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
				break
			}

			fullKey := iter.Val()
			displayKey := strings.TrimPrefix(fullKey, prefixTrim)
			v, valErr := client.Get(ctx, fullKey).Result()
			if valErr == nil {
				buf.WriteString(fmt.Sprintf("%s\t%s\n", displayKey, v))
				returnedRows++
			}
		}
		err = iter.Err()
		if err == nil {
			rawOutput = buf.String()
			resultsString = fmt.Sprintf("%s\n(%d row(s) returned)\n", rawOutput, returnedRows)
		}

	default:
		err = fmt.Errorf("unsupported kv operation '%s'", op)
	}

	if err != nil {
		res.ReturnCode = err.Error()
		appendWithDuration(res)
		return true
	}

	res.ReturnCode = 0
	res.ResultsString = resultsString
	e.storeScriptOutput(elem.OutputVar, rawOutput)
	appendWithDuration(res)
	return false
}

// executeRedisBulk streams SQL query rows directly into Redis/Valkey using pipelined execution.
func (e *Executor) executeRedisBulk(ctx context.Context, redisClient *redis.Client, srcDB, queryStr, targetBucket string, batchSize int, progressFn func(rowsRead, rowsWritten int64, elapsed time.Duration)) (int64, error) {
	scanner, err := e.openKVBulkScanner(ctx, srcDB, queryStr)
	if err != nil {
		return 0, err
	}
	rows := scanner.rows
	defer rows.Close()

	if batchSize <= 0 {
		batchSize = 10000
	}

	var totalCopied int64
	reportProgress := newThrottledProgressReporter(progressFn, 2*time.Second)
	pipe := redisClient.Pipeline()
	unflushed := 0

	flushPipe := func() error {
		if unflushed == 0 {
			return nil
		}
		_, err := pipe.Exec(ctx)
		if err != nil {
			return fmt.Errorf("redis pipeline flush error: %w", err)
		}
		totalCopied += int64(unflushed)
		reportProgress(totalCopied)
		unflushed = 0
		return nil
	}

	err = scanner.forEach(ctx, func(kStr, vStr string) error {
		key := redisKey(targetBucket, kStr)
		pipe.Set(ctx, key, vStr, 0)
		unflushed++

		if unflushed >= batchSize {
			return flushPipe()
		}
		return nil
	})
	if err != nil {
		return totalCopied, err
	}

	if err := flushPipe(); err != nil {
		return totalCopied, err
	}

	return totalCopied, nil
}
