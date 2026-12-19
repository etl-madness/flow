package builder

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/etl-madness/flowcore"
)

func TestCatalogContainsV148NodesAndDrivers(t *testing.T) {
	cat := GetCatalog()

	// Separate palette items for lock, hdfs, hadoop_job, livy, yarn_job
	for _, nodeType := range []string{"lock", "hdfs", "hadoop_job", "livy", "yarn_job"} {
		meta := cat.GetComponentByType(nodeType)
		if meta == nil {
			t.Fatalf("expected component %q in catalog", nodeType)
		}
		if meta.Tag != nodeType {
			t.Fatalf("component %q tag = %q, want %q", nodeType, meta.Tag, nodeType)
		}
	}

	// Verify Hadoop & Trino drivers and hadoop/warehouse workloads on database component
	dbMeta := cat.GetComponentByType("database")
	if dbMeta == nil {
		t.Fatal("missing database component")
	}
	var driverOpts, workloadOpts []string
	for _, f := range dbMeta.Fields {
		if f.Name == "driver" {
			driverOpts = f.Options
		}
		if f.Name == "workload" {
			workloadOpts = f.Options
		}
	}
	for _, drv := range []string{"hdfs", "webhdfs", "swebhdfs", "httpfs", "hive", "hive2", "impala", "sparksql", "trino"} {
		found := false
		for _, opt := range driverOpts {
			if opt == drv {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("database driver options missing %q", drv)
		}
	}
	for _, wl := range []string{"hadoop", "warehouse"} {
		found := false
		for _, opt := range workloadOpts {
			if opt == wl {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("database workload options missing %q", wl)
		}
	}

	// Verify sql_bulk has HDFS staging and retry fields
	bulkMeta := cat.GetComponentByType("sql_bulk")
	if bulkMeta == nil {
		t.Fatal("missing sql_bulk component")
	}
	fieldSet := map[string]bool{}
	for _, f := range bulkMeta.Fields {
		fieldSet[f.Name] = true
	}
	for _, want := range []string{"stage_store", "stage_prefix", "stage_format", "retries", "retry_delay", "retry_backoff"} {
		if !fieldSet[want] {
			t.Fatalf("sql_bulk missing field %q", want)
		}
	}
}

func TestBuilderRoundTripV148HadoopAndLockPipeline(t *testing.T) {
	storage, err := NewStorage(filepath.Join(t.TempDir(), "builder.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()

	inputXML := `<pipeline name="hadoop_etl">
    <databases>
        <database name="lock_redis" driver="redis" connection_string="redis://localhost:6379/0" />
        <database name="hdfs_web" driver="webhdfs" connection_string="http://namenode.internal:9870/webhdfs/v1?user=etl" />
        <database name="hive_dw" driver="hive" workload="hadoop" connection_string="hive://etl@hiveserver.internal:10000/analytics?auth=LDAP" />
        <database name="oltp_pg" driver="postgres" connection_string="postgres://reader@pg.internal:5432/orders?sslmode=disable" />
    </databases>
    <flow>
        <lock id="nightly_lock" db="lock_redis" key="etl:nightly" timeout="30s" ttl="10m">
            <hdfs id="mk_stage" db="hdfs_web" op="mkdir" remote_path="/staging/2026-12-03" retries="2" retry_delay="1s" />
            <sql_bulk id="load_hive" db="oltp_pg" target_db="hive_dw" target_table="analytics.orders" stage_store="hdfs_web" stage_prefix="/tmp/stage" stage_format="tsv">
                SELECT id, amount FROM orders
            </sql_bulk>
            <hadoop_job id="spark_batch" engine="livy" url="http://livy.internal:8998" file="hdfs:///apps/etl.jar" class_name="com.acme.ETL" queue="etl_batch" wait="true" poll_interval="5s" timeout="30m" />
            <livy id="pyspark_batch" url="http://livy.internal:8998" file="hdfs:///apps/features.py" queue="ml" />
            <yarn_job id="yarn_compact" url="http://rm.internal:8088" queue="etl" job_name="compact_daily">
                {"application-type":"MAPREDUCE"}
            </yarn_job>
        </lock>
    </flow>
</pipeline>`

	script, err := ImportPipelineFromBytes([]byte(inputXML), "hadoop_etl", "hadoop_etl", "hadoop_etl.xml", storage)
	if err != nil {
		t.Fatalf("ImportPipelineFromBytes failed: %v", err)
	}

	exported, err := storage.ExportPipelineXML(script.Name)
	if err != nil {
		t.Fatalf("ExportPipelineXML failed: %v", err)
	}

	for _, want := range []string{"<lock ", "</lock>", "<hdfs ", "<hadoop_job ", "<livy ", "<yarn_job ", `stage_store="hdfs_web"`, `retries="2"`} {
		if !strings.Contains(exported, want) {
			t.Fatalf("exported XML missing %q:\n%s", want, exported)
		}
	}

	// Verify exported XML parses and validates cleanly with flow v1.4.8
	cfg, err := flowcore.ParseXMLConfig([]byte(exported))
	if err != nil {
		t.Fatalf("flowcore.ParseXMLConfig failed on exported XML: %v\n%s", err, exported)
	}
	if err := flowcore.ValidateAST(cfg.PreflightNodes, cfg.FlowNodes, cfg.Databases); err != nil {
		t.Fatalf("flowcore.ValidateAST failed on exported XML: %v", err)
	}
}

func TestBuilderV148DocEndpoints(t *testing.T) {
	storage, err := NewStorage(filepath.Join(t.TempDir(), "docs.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()

	srv, err := NewServer(storage, 0)
	if err != nil {
		t.Fatal(err)
	}
	handler := srv.Handler()

	cases := map[string]string{
		"/api/docs/lock":       "Distributed Lock",
		"/api/docs/hdfs":       "Hadoop Ecosystem Guide",
		"/api/docs/hadoop-job": "Hadoop Job Execution Guide",
		"/api/docs/livy":       "Hadoop Job Execution Guide",
		"/api/docs/yarn-job":   "YARN Job Execution Guide",
		"/api/docs/kafka":      "KAFKA Node Reference",
	}
	for path, wantText := range cases {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+srv.authToken)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d: %s", path, rr.Code, rr.Body.String())
		}
		if !strings.Contains(rr.Body.String(), wantText) {
			t.Fatalf("GET %s body missing %q", path, wantText)
		}
	}
}

func TestBuilderKafkaV153OptionsAndRoundTrip(t *testing.T) {
	cat := GetCatalog()
	kafkaMeta := cat.GetComponentByType("kafka")
	if kafkaMeta == nil {
		t.Fatal("missing kafka component in catalog")
	}
	fields := map[string]ComponentField{}
	for _, f := range kafkaMeta.Fields {
		fields[f.Name] = f
	}
	for _, want := range []string{"operation", "brokers", "topic", "group", "start_offset", "commit_offsets", "timeout", "idle_timeout"} {
		if _, ok := fields[want]; !ok {
			t.Fatalf("kafka catalog component missing field %q", want)
		}
	}
	if fields["commit_offsets"].Default != "" {
		t.Fatalf("commit_offsets default = %q, want empty so write nodes omit read-only attributes", fields["commit_offsets"].Default)
	}

	storage, err := NewStorage(filepath.Join(t.TempDir(), "kafka_builder.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()

	inputXML := `<pipeline name="kafka_v153">
    <databases>
        <database name="local_db" driver="sqlite" connection_string=":memory:" />
    </databases>
    <flow>
        <kafka id="drain_group" operation="read" brokers="localhost:9092" topic="events" group="workers" idle_timeout="2s" timeout="30s" output_variable="Events" />
        <kafka id="peek_direct" operation="read" brokers="localhost:9092" topic="events" start_offset="earliest" commit_offsets="false" idle_timeout="500ms" db="local_db" target_table="kafka_events" />
        <kafka id="pub_events" operation="write" brokers="localhost:9092" topic="events-copy" input_variable="Events" />
    </flow>
</pipeline>`

	script, err := ImportPipelineFromBytes([]byte(inputXML), "kafka_v153", "kafka_v153", "kafka_v153.xml", storage)
	if err != nil {
		t.Fatalf("ImportPipelineFromBytes failed: %v", err)
	}
	exported, err := storage.ExportPipelineXML(script.Name)
	if err != nil {
		t.Fatalf("ExportPipelineXML failed: %v", err)
	}
	for _, want := range []string{`commit_offsets="false"`, `idle_timeout="2s"`, `idle_timeout="500ms"`} {
		if !strings.Contains(exported, want) {
			t.Fatalf("exported XML missing %q:\n%s", want, exported)
		}
	}

	cfg, err := flowcore.ParseXMLConfig([]byte(exported))
	if err != nil {
		t.Fatalf("flowcore.ParseXMLConfig failed: %v\n%s", err, exported)
	}
	if err := flowcore.ValidateAST(cfg.PreflightNodes, cfg.FlowNodes, cfg.Databases); err != nil {
		t.Fatalf("flowcore.ValidateAST failed: %v", err)
	}

	srv, err := NewServer(storage, 0)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/docs/kafka", nil)
	req.Header.Set("Authorization", "Bearer "+srv.authToken)
	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/docs/kafka returned %d", rr.Code)
	}
	for _, want := range []string{"commit_offsets", "idle_timeout"} {
		if !strings.Contains(rr.Body.String(), want) {
			t.Fatalf("GET /api/docs/kafka missing %q", want)
		}
	}
}
