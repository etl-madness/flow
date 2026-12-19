package main

import (
	"strings"
	"testing"

	"github.com/etl-madness/flowcore"
)

func TestNodeIdentityAndRegistrationV148Nodes(t *testing.T) {
	sink := NewDatabaseSink(nil, "sqlite")
	nodes := []flowcore.PipelineNode{
		{
			Kind: flowcore.NodeLock,
			Lock: &flowcore.LockElement{
				ID:     "etl_lock",
				DBName: "lock_db",
				Key:    "orders:daily",
				Children: []flowcore.PipelineNode{
					{
						Kind: flowcore.NodeHDFS,
						HDFS: &flowcore.HDFSElement{
							ID:         "upload_stage",
							DBName:     "hdfs_web",
							Op:         "put",
							RemotePath: "/staging/orders.csv",
						},
					},
				},
			},
		},
		{
			Kind: flowcore.NodeHadoopJob,
			HadoopJob: &flowcore.HadoopJobElement{
				ID:     "spark_agg",
				Engine: "livy",
				URL:    "http://livy.internal:8998",
			},
		},
	}

	// Verify nodeIdentityFromAST
	if kind, id := nodeIdentityFromAST(nodes[0]); kind != "lock" || id != "etl_lock" {
		t.Fatalf("lock identity = (%q, %q), want (lock, etl_lock)", kind, id)
	}
	if kind, id := nodeIdentityFromAST(nodes[0].Lock.Children[0]); kind != "hdfs" || id != "upload_stage" {
		t.Fatalf("hdfs identity = (%q, %q), want (hdfs, upload_stage)", kind, id)
	}
	if kind, id := nodeIdentityFromAST(nodes[1]); kind != "hadoop_job" || id != "spark_agg" {
		t.Fatalf("hadoop_job identity = (%q, %q), want (hadoop_job, spark_agg)", kind, id)
	}
	// Nil payload fallbacks
	if kind, _ := nodeIdentityFromAST(flowcore.PipelineNode{Kind: flowcore.NodeLock}); kind != "lock" {
		t.Fatalf("nil lock kind = %q", kind)
	}
	if kind, _ := nodeIdentityFromAST(flowcore.PipelineNode{Kind: flowcore.NodeHDFS}); kind != "hdfs" {
		t.Fatalf("nil hdfs kind = %q", kind)
	}
	if kind, _ := nodeIdentityFromAST(flowcore.PipelineNode{Kind: flowcore.NodeHadoopJob}); kind != "hadoop_job" {
		t.Fatalf("nil hadoop_job kind = %q", kind)
	}

	// Verify RegisterNodes captures lock and nested hdfs targets
	sink.RegisterNodes(nodes)
	if tgt, ok := sink.nodeTargets["etl_lock"]; !ok || tgt.NodeKind != "lock" || tgt.DBName != "lock_db" {
		t.Fatalf("expected etl_lock target, got %+v (ok=%v)", tgt, ok)
	}
	if tgt, ok := sink.nodeTargets["upload_stage"]; !ok || tgt.NodeKind != "hdfs" || tgt.DBName != "hdfs_web" {
		t.Fatalf("expected upload_stage target, got %+v (ok=%v)", tgt, ok)
	}
}

func TestGenerateMermaidV148Nodes(t *testing.T) {
	xmlInput := `
<pipeline>
  <databases>
    <database name="lock_redis" driver="redis" connection_string="redis://localhost:6379/0" />
    <database name="hdfs_web" driver="webhdfs" connection_string="http://namenode:9870/webhdfs/v1?user=etl" />
  </databases>
  <flow>
    <lock id="batch_lock" db="lock_redis" key="etl:nightly" timeout="30s" ttl="5m">
      <hdfs id="put_orders" db="hdfs_web" op="put" local_path="orders.csv" remote_path="/staging/orders.csv" />
      <hadoop_job id="spark_job" engine="livy" url="http://livy:8998" file="hdfs:///apps/etl.jar" queue="etl_batch" />
      <livy id="pyspark_job" url="http://livy:8998" file="hdfs:///apps/feat.py" job_name="build_features" />
      <yarn_job id="yarn_compact" url="http://rm:8088" queue="etl" job_name="compact_daily">
        {"application-type":"MAPREDUCE"}
      </yarn_job>
    </lock>
    <lock id="empty_lock" db="lock_redis" />
  </flow>
</pipeline>`

	diagramPtr, err := generateMermaid([]byte(xmlInput))
	if err != nil {
		t.Fatalf("generateMermaid failed: %v", err)
	}
	diagram := *diagramPtr
	for _, want := range []string{
		"🔒 Lock: etl:nightly",
		"🔓 Release",
		"put_orders<br/>(HDFS PUT)<br/>🐘 /staging/orders.csv",
		"spark_job<br/>(HADOOP_JOB / LIVY)<br/>🚀 hdfs:///apps/etl.jar<br/>queue: etl_batch",
		"pyspark_job<br/>(LIVY / LIVY)<br/>🚀 build_features",
		"yarn_compact<br/>(YARN_JOB / YARN)<br/>🚀 compact_daily<br/>queue: etl",
		"🔒 Lock: empty_lock",
	} {
		if !strings.Contains(diagram, want) {
			t.Fatalf("mermaid diagram missing %q:\n%s", want, diagram)
		}
	}
}
