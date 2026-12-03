# Prometheus Metrics Setup & Usage Guide

`flow` includes a built-in, zero-dependency **`PrometheusSink`** (`observability.go`) that implements both `flow.EventSink` and standard Go `http.Handler`. It aggregates pipeline lifecycle events in memory and serves them in standard Prometheus text exposition format (`text/plain; version=0.0.4; charset=utf-8`) without requiring any XML changes or third-party Prometheus client libraries.

---

## Exported Metrics

| Metric Name | Type | Labels | Description |
| --- | --- | --- | --- |
| `flow_runs_total` | `counter` | `status` (`succeeded`, `failed`, `canceled`) | Total number of completed pipeline runs by final status. |
| `flow_node_duration_seconds` | `histogram` | `node_kind`, `status` | Execution duration of pipeline nodes in seconds (includes `_bucket`, `_sum`, and `_count`). |
| `flow_rows_processed_total` | `counter` | `direction` (`read`, `written`, `affected`), `node_kind` | Cumulative rows read, written, or affected by node kind. |
| `flow_active_nodes` | `gauge` | `node_kind` | Current number of in-flight pipeline nodes by kind (incremented on `node.started`, decremented on `node.finished`). |

Default histogram buckets for `flow_node_duration_seconds` (in seconds):
`0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 300, +Inf`

---

## Go Setup

### 1. Standalone `/metrics` Endpoint

Create a single shared `*flow.PrometheusSink`, register it on your `flow.Executor`, and mount it on an HTTP mux:

```go
package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/etl-madness/flow"
)

func main() {
	// 1. Create a shared PrometheusSink and expose /metrics
	promSink := flow.NewPrometheusSink()

	mux := http.NewServeMux()
	mux.Handle("/metrics", promSink)

	go func() {
		log.Println("Prometheus metrics listening on :9091/metrics")
		if err := http.ListenAndServe(":9091", mux); err != nil {
			log.Fatalf("metrics server error: %v", err)
		}
	}()

	// 2. Load and initialize your pipeline
	xmlBytes, err := os.ReadFile("pipeline.xml")
	if err != nil {
		log.Fatal(err)
	}
	cfg, err := flow.ParseXMLConfig(xmlBytes)
	if err != nil {
		log.Fatal(err)
	}

	reg := flow.NewRegistry()
	if err := reg.InitVariables(cfg.Variables); err != nil {
		log.Fatal(err)
	}
	if err := reg.InitDatabases(cfg.Databases); err != nil {
		log.Fatal(err)
	}
	defer reg.CloseDatabases()

	// 3. Attach PrometheusSink to the Executor
	exec := flow.NewExecutor(reg)
	exec.SetEventSink(promSink)

	// 4. Execute pipeline runs (metrics update automatically)
	run, err := exec.ExecuteRun(context.Background(), cfg.FlowNodes)
	if err != nil {
		log.Printf("run %s failed: %v", run.RunID, err)
	}
}
```

### 2. Combining with `JSONLineSink` and `OTelTraceSink`

Use `SetEventSinks` (or `AddEventSink`) to fan out events to Prometheus, JSONL logs, and OpenTelemetry tracing simultaneously:

```go
promSink := flow.NewPrometheusSink()
otelSink := flow.NewOTelTraceSink(nil) // Uses global otel.TracerProvider
jsonSink := &flow.JSONLineSink{Writer: os.Stdout}

exec := flow.NewExecutor(reg)
exec.SetEventSinks(promSink, otelSink, jsonSink)
```

### 3. Sharing Across Concurrent Runs / API Servers (`go-flowAPI`)

`PrometheusSink` is concurrency-safe (`sync.Mutex`). In a long-lived service (such as `go-flowAPI`), instantiate **one** `flow.NewPrometheusSink()` at server startup, mount it at `GET /metrics`, and pass that same instance to every per-request `flow.Executor`:

```go
// At server startup:
promSink := flow.NewPrometheusSink()
router.Handle("/metrics", promSink)

// Inside each job execution handler:
exec := flow.NewExecutor(jobRegistry)
exec.AddEventSink(promSink)
run, err := exec.ExecuteRun(jobCtx, nodes)
```

> [!TIP]
> Do not create a new `PrometheusSink` per request—reusing a single instance ensures counters (`flow_runs_total`, `flow_rows_processed_total`) accumulate monotonically across runs as Prometheus expects.

---

## Prometheus Server Configuration

Add a scrape job to your `prometheus.yml`:

```yaml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: "flow-etl"
    metrics_path: /metrics
    static_configs:
      - targets: ["localhost:9091"]
```

Verify the endpoint locally with `curl`:

```bash
curl -s http://localhost:9091/metrics
```

### Example Exposition Output

```text
# HELP flow_runs_total Total number of completed pipeline runs by status.
# TYPE flow_runs_total counter
flow_runs_total{status="succeeded"} 12
flow_runs_total{status="failed"} 1
# HELP flow_node_duration_seconds Duration of pipeline node executions in seconds.
# TYPE flow_node_duration_seconds histogram
flow_node_duration_seconds_bucket{node_kind="sql_bulk",status="succeeded",le="0.005"} 0
flow_node_duration_seconds_bucket{node_kind="sql_bulk",status="succeeded",le="0.5"} 4
flow_node_duration_seconds_bucket{node_kind="sql_bulk",status="succeeded",le="5"} 11
flow_node_duration_seconds_bucket{node_kind="sql_bulk",status="succeeded",le="+Inf"} 12
flow_node_duration_seconds_sum{node_kind="sql_bulk",status="succeeded"} 14.82
flow_node_duration_seconds_count{node_kind="sql_bulk",status="succeeded"} 12
# HELP flow_rows_processed_total Total number of rows processed by direction and node kind.
# TYPE flow_rows_processed_total counter
flow_rows_processed_total{direction="read",node_kind="sql_bulk"} 1200000
flow_rows_processed_total{direction="written",node_kind="sql_bulk"} 1200000
# HELP flow_active_nodes Current number of active in-flight pipeline nodes by kind.
# TYPE flow_active_nodes gauge
flow_active_nodes{node_kind="sql_bulk"} 0
```

---

## Useful PromQL Queries & Alerts

### PromQL Dashboard Queries

- **Pipeline failure rate (last 15m):**
  ```promql
  sum(rate(flow_runs_total{status="failed"}[15m]))
    / clamp_min(sum(rate(flow_runs_total[15m])), 1e-9)
  ```
- **95th percentile node execution latency by node kind:**
  ```promql
  histogram_quantile(
    0.95,
    sum by (le, node_kind) (rate(flow_node_duration_seconds_bucket[5m]))
  )
  ```
- **Bulk write throughput (rows/sec):**
  ```promql
  sum by (node_kind) (rate(flow_rows_processed_total{direction="written"}[5m]))
  ```
- **Currently running nodes:**
  ```promql
  sum by (node_kind) (flow_active_nodes)
  ```

### Sample Alerting Rules

```yaml
groups:
  - name: flow_pipeline_alerts
    rules:
      - alert: FlowPipelineFailuresDetected
        expr: increase(flow_runs_total{status="failed"}[15m]) > 0
        for: 1m
        labels:
          severity: warning
        annotations:
          summary: "Flow ETL pipeline failures detected"
          description: "{{ $value }} pipeline run(s) failed in the last 15 minutes."

      - alert: FlowSlowBulkStep
        expr: >
          histogram_quantile(0.95, sum by (le) (rate(flow_node_duration_seconds_bucket{node_kind="sql_bulk"}[15m]))) > 60
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "Slow sql_bulk execution detected"
          description: "p95 sql_bulk duration exceeded 60s."
```
