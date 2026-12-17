package flowcore

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/user"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type RunStatus string

const (
	RunStatusSucceeded RunStatus = "succeeded"
	RunStatusFailed    RunStatus = "failed"
	RunStatusCanceled  RunStatus = "canceled"
)

var sensitiveValuePattern = regexp.MustCompile(`(?i)(password|pwd|token|secret|authorization)\s*([=:])\s*([^\s,;]+)`)

// Regex matchers for log output row counts
var (
	affectedRegex = regexp.MustCompile(`\((\d+)\s+row\(s\)\s+affected\)`)
	returnedRegex = regexp.MustCompile(`\((\d+)\s+row\(s\)\s+returned\)`)
	streamedRegex = regexp.MustCompile(`Streamed\s+(\d+)\s+row\(s\)`)
	readRegex     = regexp.MustCompile(`Read\s+(\d+)\s+row\(s\)`)
	wroteRegex    = regexp.MustCompile(`Wrote\s+(\d+)\s+row\(s\)`)
)

type ErrorClass string

const (
	ErrorClassCanceled      ErrorClass = "canceled"
	ErrorClassConfiguration ErrorClass = "configuration"
	ErrorClassValidation    ErrorClass = "validation"
	ErrorClassDatabase      ErrorClass = "database"
	ErrorClassHTTP          ErrorClass = "http"
	ErrorClassFileSystem    ErrorClass = "filesystem"
	ErrorClassScript        ErrorClass = "script"
	ErrorClassTemplate      ErrorClass = "template"
	ErrorClassDataFormat    ErrorClass = "data_format"
	ErrorClassInternal      ErrorClass = "internal"
	ErrorClassUnknown       ErrorClass = "unknown"
)

type RowCounts struct {
	Read     int64 `json:"read,omitempty"`
	Written  int64 `json:"written,omitempty"`
	Affected int64 `json:"affected,omitempty"`
}

type AttemptResult struct {
	Attempt      int        `json:"attempt"`
	StartedAt    time.Time  `json:"started_at"`
	FinishedAt   time.Time  `json:"finished_at"`
	Status       RunStatus  `json:"status"`
	ErrorClass   ErrorClass `json:"error_class,omitempty"`
	ErrorMessage string     `json:"error_message,omitempty"`
	RowCounts    RowCounts  `json:"row_counts,omitempty"`
}

type NodeResult struct {
	ExecutionID       string          `json:"execution_id"`
	ParentExecutionID string          `json:"parent_execution_id,omitempty"`
	NodeID            string          `json:"node_id,omitempty"`
	NodeKind          string          `json:"node_kind"`
	NodePath          string          `json:"node_path"`
	StartedAt         time.Time       `json:"started_at"`
	FinishedAt        time.Time       `json:"finished_at"`
	Status            RunStatus       `json:"status"`
	Attempts          []AttemptResult `json:"attempts"`
	RowCounts         RowCounts       `json:"row_counts,omitempty"`
	ErrorClass        ErrorClass      `json:"error_class,omitempty"`
	ErrorMessage      string          `json:"error_message,omitempty"`
}

type RunResult struct {
	RunID        string       `json:"run_id"`
	StartedAt    time.Time    `json:"started_at"`
	FinishedAt   time.Time    `json:"finished_at"`
	Status       RunStatus    `json:"status"`
	UserName     string       `json:"user_name,omitempty"`
	Hostname     string       `json:"hostname,omitempty"`
	OptionsPath  string       `json:"options_path,omitempty"`
	ErrorClass   ErrorClass   `json:"error_class,omitempty"`
	ErrorMessage string       `json:"error_message,omitempty"`
	RowCounts    RowCounts    `json:"row_counts,omitempty"`
	Nodes        []NodeResult `json:"nodes"`
}

type EventType string

const (
	EventRunStarted      EventType = "run.started"
	EventRunFinished     EventType = "run.finished"
	EventNodeStarted     EventType = "node.started"
	EventNodeFinished    EventType = "node.finished"
	EventAttemptStarted  EventType = "attempt.started"
	EventAttemptFinished EventType = "attempt.finished"
	EventNodeProgress    EventType = "node.progress"
)

type ExecutionEvent struct {
	Sequence          uint64     `json:"sequence"`
	Type              EventType  `json:"type"`
	OccurredAt        time.Time  `json:"occurred_at"`
	RunID             string     `json:"run_id"`
	ExecutionID       string     `json:"execution_id,omitempty"`
	ParentExecutionID string     `json:"parent_execution_id,omitempty"`
	NodeID            string     `json:"node_id,omitempty"`
	NodeKind          string     `json:"node_kind,omitempty"`
	NodePath          string     `json:"node_path,omitempty"`
	Attempt           int        `json:"attempt,omitempty"`
	Status            RunStatus  `json:"status,omitempty"`
	UserName          string     `json:"user_name,omitempty"`
	Hostname          string     `json:"hostname,omitempty"`
	OptionsPath       string     `json:"options_path,omitempty"`
	RowCounts         RowCounts  `json:"row_counts,omitempty"`
	RowsPerSec        float64    `json:"rows_per_sec,omitempty"`
	ElapsedMs         int64      `json:"elapsed_ms,omitempty"`
	ErrorClass        ErrorClass `json:"error_class,omitempty"`
	ErrorMessage      string     `json:"error_message,omitempty"`
}

type EventSink interface {
	Emit(context.Context, ExecutionEvent) error
}

type JSONLineSink struct {
	Writer io.Writer
	mu     sync.Mutex
}

func (s *JSONLineSink) Emit(_ context.Context, event ExecutionEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return json.NewEncoder(s.Writer).Encode(event)
}

var defaultPromBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 300}

type promNodeKey struct {
	nodeKind string
	status   string
}

type promRowKey struct {
	direction string
	nodeKind  string
}

type promHistogram struct {
	buckets []uint64
	sum     float64
	count   uint64
}

// PrometheusSink implements EventSink and http.Handler to expose pipeline metrics
// in Prometheus text exposition format with zero third-party dependencies.
type PrometheusSink struct {
	mu             sync.Mutex
	buckets        []float64
	runsTotal      map[string]uint64
	nodeDuration   map[promNodeKey]*promHistogram
	rowsProcessed  map[promRowKey]uint64
	activeNodes    map[string]int64
	nodeStartTimes map[string]time.Time
}

// NewPrometheusSink returns an initialized PrometheusSink ready to receive events and serve /metrics.
func NewPrometheusSink() *PrometheusSink {
	return &PrometheusSink{
		buckets:        append([]float64(nil), defaultPromBuckets...),
		runsTotal:      make(map[string]uint64),
		nodeDuration:   make(map[promNodeKey]*promHistogram),
		rowsProcessed:  make(map[promRowKey]uint64),
		activeNodes:    make(map[string]int64),
		nodeStartTimes: make(map[string]time.Time),
	}
}

func (s *PrometheusSink) Emit(_ context.Context, event ExecutionEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch event.Type {
	case EventRunFinished:
		status := string(event.Status)
		if status == "" {
			status = "unknown"
		}
		s.runsTotal[status]++

	case EventNodeStarted:
		kind := event.NodeKind
		if kind == "" {
			kind = "unknown"
		}
		s.activeNodes[kind]++
		if event.ExecutionID != "" {
			ts := event.OccurredAt
			if ts.IsZero() {
				ts = time.Now().UTC()
			}
			s.nodeStartTimes[event.ExecutionID] = ts
		}

	case EventNodeFinished:
		kind := event.NodeKind
		if kind == "" {
			kind = "unknown"
		}
		if s.activeNodes[kind] > 0 {
			s.activeNodes[kind]--
		}

		status := string(event.Status)
		if status == "" {
			status = "unknown"
		}
		if startAt, ok := s.nodeStartTimes[event.ExecutionID]; ok {
			delete(s.nodeStartTimes, event.ExecutionID)
			endAt := event.OccurredAt
			if endAt.IsZero() {
				endAt = time.Now().UTC()
			}
			durSec := endAt.Sub(startAt).Seconds()
			if durSec < 0 {
				durSec = 0
			}
			key := promNodeKey{nodeKind: kind, status: status}
			hist, exists := s.nodeDuration[key]
			if !exists {
				hist = &promHistogram{buckets: make([]uint64, len(s.buckets))}
				s.nodeDuration[key] = hist
			}
			for i, upper := range s.buckets {
				if durSec <= upper {
					hist.buckets[i]++
				}
			}
			hist.sum += durSec
			hist.count++
		}

		if event.RowCounts.Read > 0 {
			s.rowsProcessed[promRowKey{direction: "read", nodeKind: kind}] += uint64(event.RowCounts.Read)
		}
		if event.RowCounts.Written > 0 {
			s.rowsProcessed[promRowKey{direction: "written", nodeKind: kind}] += uint64(event.RowCounts.Written)
		}
		if event.RowCounts.Affected > 0 {
			s.rowsProcessed[promRowKey{direction: "affected", nodeKind: kind}] += uint64(event.RowCounts.Affected)
		}
	}

	return nil
}

func escapePromLabel(v string) string {
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, "\n", `\n`)
	v = strings.ReplaceAll(v, `"`, `\"`)
	return v
}

// ServeHTTP renders all tracked metrics in Prometheus text exposition format.
func (s *PrometheusSink) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")

	var b strings.Builder

	b.WriteString("# HELP flow_runs_total Total number of completed pipeline runs by status.\n")
	b.WriteString("# TYPE flow_runs_total counter\n")
	runStatuses := make([]string, 0, len(s.runsTotal))
	for st := range s.runsTotal {
		runStatuses = append(runStatuses, st)
	}
	sort.Strings(runStatuses)
	for _, st := range runStatuses {
		fmt.Fprintf(&b, "flow_runs_total{status=\"%s\"} %d\n", escapePromLabel(st), s.runsTotal[st])
	}

	b.WriteString("# HELP flow_node_duration_seconds Duration of pipeline node executions in seconds.\n")
	b.WriteString("# TYPE flow_node_duration_seconds histogram\n")
	durKeys := make([]promNodeKey, 0, len(s.nodeDuration))
	for k := range s.nodeDuration {
		durKeys = append(durKeys, k)
	}
	sort.Slice(durKeys, func(i, j int) bool {
		if durKeys[i].nodeKind != durKeys[j].nodeKind {
			return durKeys[i].nodeKind < durKeys[j].nodeKind
		}
		return durKeys[i].status < durKeys[j].status
	})
	for _, k := range durKeys {
		hist := s.nodeDuration[k]
		kind := escapePromLabel(k.nodeKind)
		status := escapePromLabel(k.status)
		for i, upper := range s.buckets {
			fmt.Fprintf(&b, "flow_node_duration_seconds_bucket{node_kind=\"%s\",status=\"%s\",le=\"%s\"} %d\n",
				kind, status, strconv.FormatFloat(upper, 'g', -1, 64), hist.buckets[i])
		}
		fmt.Fprintf(&b, "flow_node_duration_seconds_bucket{node_kind=\"%s\",status=\"%s\",le=\"+Inf\"} %d\n", kind, status, hist.count)
		fmt.Fprintf(&b, "flow_node_duration_seconds_sum{node_kind=\"%s\",status=\"%s\"} %s\n", kind, status, strconv.FormatFloat(hist.sum, 'g', -1, 64))
		fmt.Fprintf(&b, "flow_node_duration_seconds_count{node_kind=\"%s\",status=\"%s\"} %d\n", kind, status, hist.count)
	}

	b.WriteString("# HELP flow_rows_processed_total Total number of rows processed by direction and node kind.\n")
	b.WriteString("# TYPE flow_rows_processed_total counter\n")
	rowKeys := make([]promRowKey, 0, len(s.rowsProcessed))
	for k := range s.rowsProcessed {
		rowKeys = append(rowKeys, k)
	}
	sort.Slice(rowKeys, func(i, j int) bool {
		if rowKeys[i].direction != rowKeys[j].direction {
			return rowKeys[i].direction < rowKeys[j].direction
		}
		return rowKeys[i].nodeKind < rowKeys[j].nodeKind
	})
	for _, k := range rowKeys {
		fmt.Fprintf(&b, "flow_rows_processed_total{direction=\"%s\",node_kind=\"%s\"} %d\n",
			escapePromLabel(k.direction), escapePromLabel(k.nodeKind), s.rowsProcessed[k])
	}

	b.WriteString("# HELP flow_active_nodes Current number of active in-flight pipeline nodes by kind.\n")
	b.WriteString("# TYPE flow_active_nodes gauge\n")
	activeKinds := make([]string, 0, len(s.activeNodes))
	for k := range s.activeNodes {
		activeKinds = append(activeKinds, k)
	}
	sort.Strings(activeKinds)
	for _, k := range activeKinds {
		fmt.Fprintf(&b, "flow_active_nodes{node_kind=\"%s\"} %d\n", escapePromLabel(k), s.activeNodes[k])
	}

	_, _ = io.WriteString(w, b.String())
}

type otelSpanEntry struct {
	ctx  context.Context
	span trace.Span
}

// OTelTraceSink implements EventSink to emit correlated OpenTelemetry root and child spans
// for pipeline runs and node executions.
type OTelTraceSink struct {
	tracer    trace.Tracer
	mu        sync.Mutex
	runSpans  map[string]otelSpanEntry
	nodeSpans map[string]otelSpanEntry
}

// NewOTelTraceSink creates an OTelTraceSink backed by the provided Tracer
// (or the global OpenTelemetry tracer if tracer is nil).
func NewOTelTraceSink(tracer trace.Tracer) *OTelTraceSink {
	if tracer == nil {
		tracer = otel.Tracer("github.com/etl-madness/flow")
	}
	return &OTelTraceSink{
		tracer:    tracer,
		runSpans:  make(map[string]otelSpanEntry),
		nodeSpans: make(map[string]otelSpanEntry),
	}
}

func (s *OTelTraceSink) Emit(ctx context.Context, event ExecutionEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch event.Type {
	case EventRunStarted:
		if ctx == nil {
			ctx = context.Background()
		}
		spanCtx, span := s.tracer.Start(ctx, "flow.run",
			trace.WithAttributes(
				attribute.String("run_id", event.RunID),
				attribute.String("options_path", event.OptionsPath),
			),
		)
		s.runSpans[event.RunID] = otelSpanEntry{ctx: spanCtx, span: span}

	case EventNodeStarted:
		parentCtx := ctx
		if event.ParentExecutionID != "" {
			if parent, ok := s.nodeSpans[event.ParentExecutionID]; ok {
				parentCtx = parent.ctx
			}
		} else if root, ok := s.runSpans[event.RunID]; ok {
			parentCtx = root.ctx
		}
		if parentCtx == nil {
			parentCtx = context.Background()
		}
		spanName := "flow.node"
		if event.NodeKind != "" {
			spanName = "flow.node." + event.NodeKind
		}
		spanCtx, span := s.tracer.Start(parentCtx, spanName,
			trace.WithAttributes(
				attribute.String("run_id", event.RunID),
				attribute.String("execution_id", event.ExecutionID),
				attribute.String("node_id", event.NodeID),
				attribute.String("node_kind", event.NodeKind),
				attribute.String("node_path", event.NodePath),
			),
		)
		if event.ExecutionID != "" {
			s.nodeSpans[event.ExecutionID] = otelSpanEntry{ctx: spanCtx, span: span}
		}

	case EventNodeFinished:
		entry, ok := s.nodeSpans[event.ExecutionID]
		if !ok {
			return nil
		}
		delete(s.nodeSpans, event.ExecutionID)
		attrs := []attribute.KeyValue{
			attribute.String("status", string(event.Status)),
			attribute.Int64("rows_read", event.RowCounts.Read),
			attribute.Int64("rows_written", event.RowCounts.Written),
			attribute.Int64("rows_affected", event.RowCounts.Affected),
		}
		if event.ErrorClass != "" {
			attrs = append(attrs, attribute.String("error_class", string(event.ErrorClass)))
		}
		entry.span.SetAttributes(attrs...)
		if event.Status == RunStatusFailed || event.Status == RunStatusCanceled {
			entry.span.SetStatus(codes.Error, event.ErrorMessage)
		} else {
			entry.span.SetStatus(codes.Ok, "")
		}
		entry.span.End()

	case EventRunFinished:
		entry, ok := s.runSpans[event.RunID]
		if !ok {
			return nil
		}
		delete(s.runSpans, event.RunID)
		attrs := []attribute.KeyValue{
			attribute.String("status", string(event.Status)),
			attribute.Int64("rows_read", event.RowCounts.Read),
			attribute.Int64("rows_written", event.RowCounts.Written),
			attribute.Int64("rows_affected", event.RowCounts.Affected),
		}
		if event.ErrorClass != "" {
			attrs = append(attrs, attribute.String("error_class", string(event.ErrorClass)))
		}
		entry.span.SetAttributes(attrs...)
		if event.Status == RunStatusFailed || event.Status == RunStatusCanceled {
			entry.span.SetStatus(codes.Error, event.ErrorMessage)
		} else {
			entry.span.SetStatus(codes.Ok, "")
		}
		entry.span.End()
	}

	return nil
}

func ClassifyError(err error) ErrorClass {
	if err == nil {
		return ""
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return ErrorClassCanceled
	}
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		return ErrorClassFileSystem
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return ErrorClassHTTP
	}
	return classifyErrorMessage(err.Error())
}

func classifyErrorMessage(message string) ErrorClass {
	message = strings.ToLower(message)
	switch {
	case strings.Contains(message, "context canceled"), strings.Contains(message, "deadline exceeded"):
		return ErrorClassCanceled
	case strings.Contains(message, "assertion"), strings.Contains(message, "validation"):
		return ErrorClassValidation
	case strings.Contains(message, "database"), strings.Contains(message, "sql "), strings.Contains(message, "query error"), strings.Contains(message, "transaction"):
		return ErrorClassDatabase
	case strings.Contains(message, "http"), strings.Contains(message, "url"):
		return ErrorClassHTTP
	case strings.Contains(message, "file"), strings.Contains(message, "directory"):
		return ErrorClassFileSystem
	case strings.Contains(message, "template"):
		return ErrorClassTemplate
	case strings.Contains(message, "json"), strings.Contains(message, "yaml"), strings.Contains(message, "xml"), strings.Contains(message, "excel"):
		return ErrorClassDataFormat
	case strings.Contains(message, "script"), strings.Contains(message, "interpreter"), strings.Contains(message, "command"):
		return ErrorClassScript
	default:
		return ErrorClassUnknown
	}
}

type executionScope struct {
	collector         *runCollector
	parentExecutionID string
	path              string
}

type executionScopeKey struct{}

func scopeFromContext(ctx context.Context) *executionScope {
	scope, _ := ctx.Value(executionScopeKey{}).(*executionScope)
	return scope
}

type runCollector struct {
	mu       sync.Mutex
	run      RunResult
	sequence uint64
	sinks    []EventSink
}

func newRunCollector(sinks []EventSink, optionsPath string) *runCollector {
	startedAt := time.Now().UTC()
	userName, hostname := runtimeIdentity()
	return &runCollector{run: RunResult{RunID: newExecutionID(), StartedAt: startedAt, UserName: userName, Hostname: hostname, OptionsPath: optionsPath}, sinks: sinks}
}

func (c *runCollector) emit(ctx context.Context, event ExecutionEvent) {
	c.mu.Lock()
	c.sequence++
	event.Sequence = c.sequence
	event.OccurredAt = time.Now().UTC()
	event.RunID = c.run.RunID
	event.UserName = c.run.UserName
	event.Hostname = c.run.Hostname
	event.OptionsPath = c.run.OptionsPath

	// Only apply global run-level counts to run lifecycle events.
	// Preserves node and attempt event RowCounts.
	if event.Type == EventRunStarted || event.Type == EventRunFinished {
		event.RowCounts = c.run.RowCounts
	}

	sinks := append([]EventSink(nil), c.sinks...)
	c.mu.Unlock()

	for _, sink := range sinks {
		if sink != nil {
			_ = sink.Emit(ctx, event)
		}
	}
}

func (c *runCollector) startNode(ctx context.Context, parentID, nodeID, nodeKind, path string) (context.Context, string) {
	startedAt := time.Now().UTC()
	executionID := newExecutionID()
	node := NodeResult{
		ExecutionID: executionID, ParentExecutionID: parentID, NodeID: nodeID, NodeKind: nodeKind, NodePath: path,
		StartedAt: startedAt, Attempts: []AttemptResult{{Attempt: 1, StartedAt: startedAt}},
	}

	c.mu.Lock()
	c.run.Nodes = append(c.run.Nodes, node)
	c.mu.Unlock()

	event := eventFromNode(EventNodeStarted, node)
	c.emit(ctx, event)
	c.emit(ctx, eventFromNode(EventAttemptStarted, node))
	return context.WithValue(ctx, executionScopeKey{}, &executionScope{collector: c, parentExecutionID: executionID, path: path}), executionID
}

func (c *runCollector) recordAttemptRetry(ctx context.Context, executionID string, nextAttempt int, prevErrClass ErrorClass, prevErrMsg string) {
	now := time.Now().UTC()
	redactedErr := redactErrorMessage(prevErrMsg)
	if redactedErr == "" {
		redactedErr = "pipeline node attempt failed"
	}

	c.mu.Lock()
	for index := range c.run.Nodes {
		node := &c.run.Nodes[index]
		if node.ExecutionID != executionID {
			continue
		}
		if len(node.Attempts) > 0 {
			prev := &node.Attempts[len(node.Attempts)-1]
			prev.FinishedAt = now
			prev.Status = RunStatusFailed
			prev.ErrorClass = prevErrClass
			prev.ErrorMessage = redactedErr
		}
		failedSnapshot := *node
		failedSnapshot.Status = RunStatusFailed
		failedSnapshot.ErrorClass = prevErrClass
		failedSnapshot.ErrorMessage = redactedErr

		node.Attempts = append(node.Attempts, AttemptResult{
			Attempt:   nextAttempt,
			StartedAt: now,
		})
		nextSnapshot := *node
		nextSnapshot.Status = ""
		nextSnapshot.ErrorClass = ""
		nextSnapshot.ErrorMessage = ""
		c.mu.Unlock()

		c.emit(ctx, eventFromNode(EventAttemptFinished, failedSnapshot))
		c.emit(ctx, eventFromNode(EventAttemptStarted, nextSnapshot))
		return
	}
	c.mu.Unlock()
}

func (c *runCollector) finishNode(ctx context.Context, executionID string, hasError bool, result ScriptResult) {
	finishedAt := time.Now().UTC()
	c.mu.Lock()
	for index := range c.run.Nodes {
		node := &c.run.Nodes[index]
		if node.ExecutionID != executionID {
			continue
		}
		node.FinishedAt = finishedAt
		node.Status = RunStatusSucceeded
		if err := ctx.Err(); err != nil {
			node.Status = RunStatusCanceled
			node.ErrorMessage = err.Error()
			node.ErrorClass = ClassifyError(err)
		} else if hasError {
			node.Status = RunStatusFailed
			node.ErrorMessage = redactErrorMessage(scriptResultError(result))
			if node.ErrorMessage == "" {
				node.ErrorMessage = "pipeline node failed"
			}
			node.ErrorClass = classifyErrorMessage(node.ErrorMessage)
		}
		node.RowCounts = rowCountsFromResult(result)

		// Accumulate node totals into pipeline run totals
		c.run.RowCounts.Read += node.RowCounts.Read
		c.run.RowCounts.Written += node.RowCounts.Written
		c.run.RowCounts.Affected += node.RowCounts.Affected

		if len(node.Attempts) > 0 {
			attempt := &node.Attempts[len(node.Attempts)-1]
			attempt.FinishedAt = finishedAt
			attempt.Status = node.Status
			attempt.ErrorClass = node.ErrorClass
			attempt.ErrorMessage = node.ErrorMessage
			attempt.RowCounts = node.RowCounts
		}
		finished := *node
		c.mu.Unlock()
		c.emit(ctx, eventFromNode(EventAttemptFinished, finished))
		c.emit(ctx, eventFromNode(EventNodeFinished, finished))
		return
	}
	c.mu.Unlock()
}

func (c *runCollector) finish(ctx context.Context, hasError bool) RunResult {
	c.mu.Lock()
	c.run.FinishedAt = time.Now().UTC()
	c.run.Status = RunStatusSucceeded
	if hasError {
		c.run.Status = RunStatusFailed
		c.run.ErrorMessage = "pipeline execution encountered errors"
		c.run.ErrorClass = ErrorClassUnknown
		for _, node := range c.run.Nodes {
			if node.Status == RunStatusFailed {
				c.run.ErrorMessage = node.ErrorMessage
				c.run.ErrorClass = node.ErrorClass
				break
			}
		}
	}
	if err := ctx.Err(); err != nil {
		c.run.Status = RunStatusCanceled
		c.run.ErrorMessage = err.Error()
		c.run.ErrorClass = ClassifyError(err)
	}
	run := c.run
	c.mu.Unlock()
	c.emit(ctx, ExecutionEvent{Type: EventRunFinished, Status: run.Status, UserName: run.UserName, Hostname: run.Hostname, OptionsPath: run.OptionsPath, ErrorClass: run.ErrorClass, ErrorMessage: run.ErrorMessage, RowCounts: run.RowCounts})
	return run
}

func eventFromNode(eventType EventType, node NodeResult) ExecutionEvent {
	event := ExecutionEvent{Type: eventType, ExecutionID: node.ExecutionID, ParentExecutionID: node.ParentExecutionID, NodeID: node.NodeID, NodeKind: node.NodeKind, NodePath: node.NodePath, Status: node.Status, RowCounts: node.RowCounts, ErrorClass: node.ErrorClass, ErrorMessage: node.ErrorMessage}
	if len(node.Attempts) > 0 {
		event.Attempt = node.Attempts[len(node.Attempts)-1].Attempt
	}
	return event
}

func newExecutionID() string {
	bytes := make([]byte, 16)
	if _, err := cryptorand.Read(bytes); err != nil {
		return time.Now().UTC().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(bytes)
}

var (
	identityOnce   sync.Once
	cachedUserName string
	cachedHostname string
)

func resetRuntimeIdentityForTest() {
	identityOnce = sync.Once{}
	cachedUserName = ""
	cachedHostname = ""
}

func runtimeIdentity() (string, string) {
	identityOnce.Do(func() {
		cachedUserName, cachedHostname = computeRuntimeIdentity()
	})
	return cachedUserName, cachedHostname
}

func computeRuntimeIdentity() (string, string) {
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

func fqdnHostname() string {
	hostname, err := os.Hostname()
	if err != nil || hostname == "" {
		return ""
	}
	hostname = strings.TrimSuffix(hostname, ".")
	if strings.Contains(hostname, ".") {
		return hostname
	}

	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	resolver := net.DefaultResolver

	if canonical, err := resolver.LookupCNAME(ctx, hostname); err == nil {
		canonical = strings.TrimSuffix(canonical, ".")
		if strings.Contains(canonical, ".") {
			return canonical
		}
	}

	if addresses, err := resolver.LookupIPAddr(ctx, hostname); err == nil {
		for _, addr := range addresses {
			if ctx.Err() != nil {
				return hostname
			}
			if names, err := resolver.LookupAddr(ctx, addr.IP.String()); err == nil {
				for _, name := range names {
					name = strings.TrimSuffix(name, ".")
					if strings.Contains(name, ".") {
						return name
					}
				}
			}
		}
	}

	if interfaces, err := net.Interfaces(); err == nil {
		for _, iface := range interfaces {
			if ctx.Err() != nil {
				return hostname
			}
			addresses, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, address := range addresses {
				if ctx.Err() != nil {
					return hostname
				}
				var ip net.IP
				switch v := address.(type) {
				case *net.IPNet:
					ip = v.IP
				case *net.IPAddr:
					ip = v.IP
				}
				if ip == nil || ip.IsLoopback() || ip.To4() == nil {
					continue
				}
				if names, err := resolver.LookupAddr(ctx, ip.String()); err == nil {
					for _, name := range names {
						name = strings.TrimSuffix(name, ".")
						if strings.Contains(name, ".") {
							return name
						}
					}
				}
			}
		}
	}

	return hostname
}

func scriptResultError(result ScriptResult) string {
	if result.ReturnCode == nil || result.ReturnCode == 0 || result.ReturnCode == "0" {
		return ""
	}
	if message, ok := result.ReturnCode.(string); ok {
		return message
	}
	return "pipeline node failed"
}

func redactErrorMessage(message string) string {
	return sensitiveValuePattern.ReplaceAllString(message, "$1$2[REDACTED]")
}

func nodeIdentity(node PipelineNode) (string, string) {
	switch node.Kind {
	case NodeKafka:
		if node.Kafka != nil {
			return "kafka", node.Kafka.ID
		}
		return "kafka", ""
	case NodeKV:
		if node.KV != nil {
			return "kv", node.KV.ID
		}
		return "kv", ""
	case NodeKVBulk:
		if node.KVBulk != nil {
			return "kv_bulk", node.KVBulk.ID
		}
		return "kv_bulk", ""
	case NodeAssert:
		return "assert", node.Assert.ID
	case NodeSQL:
		if node.SQL != nil {
			return "sql", node.SQL.ID
		}
		return "sql", ""
	case NodeSQLBulk:
		if node.SQLBulk != nil {
			return "sql_bulk", node.SQLBulk.ID
		}
		return "sql_bulk", ""
	case NodeScript:
		return "script", node.Script.ID
	case NodeHTTPClient:
		return "http_client", node.HTTPClient.ID
	case NodeTemplate:
		return "template", node.Template.ID
	case NodeHtmlTemplate:
		return "template_html", node.HtmlTemplate.ID
	case NodeFileSave:
		return "file_save", node.FileSave.ID
	case NodeFileRead:
		return "file_read", node.FileRead.ID
	case NodeExcelRead:
		return "excel_read", node.ExcelRead.ID
	case NodeExcelWrite:
		return "excel_write", node.ExcelWrite.ID
	case NodeXMLXPath:
		return "xml_xpath", node.XmlXPath.ID
	case NodeJSONPath:
		return "json_path", node.JsonPath.ID
	case NodeYAMLPath:
		return "yaml_path", node.YamlPath.ID
	case NodeGroup:
		return "group", node.GroupID
	case NodeParallel:
		return "parallel", node.GroupID
	case NodeIf:
		return "if", node.GroupID
	case NodeForEach:
		return "foreach", node.GroupID
	case NodeWhile:
		return "while", node.GroupID
	case NodeLock:
		if node.Lock != nil {
			return "lock", node.Lock.ID
		}
		return "lock", node.GroupID
	case NodeHDFS:
		if node.HDFS != nil {
			return "hdfs", node.HDFS.ID
		}
		return "hdfs", ""
	case NodeHadoopJob:
		if node.HadoopJob != nil {
			return "hadoop_job", node.HadoopJob.ID
		}
		return "hadoop_job", ""
	default:
		return "unknown", ""
	}
}

func nodeResultFor(node PipelineNode, results []ScriptResult) ScriptResult {
	_, nodeID := nodeIdentity(node)
	for index := len(results) - 1; index >= 0; index-- {
		if nodeID == "" || results[index].ScriptID == nodeID {
			return results[index]
		}
	}
	return ScriptResult{}
}

func rowCountsFromResult(result ScriptResult) RowCounts {
	if matches := affectedRegex.FindStringSubmatch(result.ResultsString); len(matches) > 1 {
		if count, err := strconv.ParseInt(matches[1], 10, 64); err == nil {
			return RowCounts{Affected: count}
		}
	}
	if matches := streamedRegex.FindStringSubmatch(result.ResultsString); len(matches) > 1 {
		if count, err := strconv.ParseInt(matches[1], 10, 64); err == nil {
			return RowCounts{Read: count, Written: count}
		}
	}
	if matches := returnedRegex.FindStringSubmatch(result.ResultsString); len(matches) > 1 {
		if count, err := strconv.ParseInt(matches[1], 10, 64); err == nil {
			return RowCounts{Read: count}
		}
	}
	if matches := readRegex.FindStringSubmatch(result.ResultsString); len(matches) > 1 {
		if count, err := strconv.ParseInt(matches[1], 10, 64); err == nil {
			return RowCounts{Read: count}
		}
	}
	if matches := wroteRegex.FindStringSubmatch(result.ResultsString); len(matches) > 1 {
		if count, err := strconv.ParseInt(matches[1], 10, 64); err == nil {
			return RowCounts{Written: count}
		}
	}
	return RowCounts{}
}
