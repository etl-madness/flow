package flowcore

import (
	"fmt"
	"strings"
	"time"
)

// ValidateAST verifies script IDs, database names, and structural rules across preflight and flow ASTs.
func ValidateAST(preflightNodes []PipelineNode, flowNodes []PipelineNode, registeredDBs []DatabaseConfig) error {
	var errs []string
	knownIDs := make(map[string]bool)

	definedDBs := make(map[string]bool)
	for _, db := range registeredDBs {
		definedDBs[db.Name] = true
	}

	clonePinned := func(src map[string]bool) map[string]bool {
		dst := make(map[string]bool, len(src)+1)
		for k, v := range src {
			dst[k] = v
		}
		return dst
	}

	var checkParallelPinnedDBs func(nodes []PipelineNode, activePinnedDBs map[string]bool, reported map[string]bool)
	checkParallelPinnedDBs = func(nodes []PipelineNode, activePinnedDBs map[string]bool, reported map[string]bool) {
		checkDB := func(dbName string) {
			if dbName != "" && activePinnedDBs[dbName] && !reported[dbName] {
				reported[dbName] = true
				errs = append(errs, fmt.Sprintf("parallel block cannot share active transaction or session on database '%s'", dbName))
			}
		}
		for _, n := range nodes {
			switch n.Kind {
			case NodeKafka:
				if n.Kafka != nil {
					checkDB(n.Kafka.DBName)
				}
			case NodeSQL:
				if n.SQL != nil {
					checkDB(n.SQL.DBName)
				}
			case NodeSQLBulk:
				if n.SQLBulk != nil {
					checkDB(n.SQLBulk.DBName)
					targetDB := n.SQLBulk.TargetDB
					if targetDB == "" {
						targetDB = n.SQLBulk.DBName
					}
					checkDB(targetDB)
				}
			case NodeKVBulk:
				if n.KVBulk != nil {
					checkDB(n.KVBulk.DBName)
					checkDB(n.KVBulk.TargetDB)
				}
			case NodeForEach:
				if n.ForEachScript != nil {
					checkDB(n.ForEachScript.DBName)
				}
				checkParallelPinnedDBs(n.Children, activePinnedDBs, reported)
			case NodeExcelWrite:
				if n.ExcelWrite != nil {
					checkDB(n.ExcelWrite.DBName)
				}
			case NodeGroup:
				if n.Transaction || n.Session {
					checkDB(n.DBName)
				}
				checkParallelPinnedDBs(n.Children, activePinnedDBs, reported)
			case NodeParallel, NodeWhile:
				checkParallelPinnedDBs(n.Children, activePinnedDBs, reported)
			case NodeIf:
				checkParallelPinnedDBs(n.Children, activePinnedDBs, reported)
				checkParallelPinnedDBs(n.ElseNodes, activePinnedDBs, reported)
			case NodeAssert:
				if n.Assert != nil {
					checkParallelPinnedDBs(n.Assert.FailureNodes, activePinnedDBs, reported)
				}
			case NodeLock:
				if n.Lock != nil {
					checkDB(n.Lock.DBName)
					checkParallelPinnedDBs(n.Lock.Children, activePinnedDBs, reported)
				}
			}
		}
	}

	var inspect func(nodes []PipelineNode, activePinnedDBs map[string]bool)
	inspect = func(nodes []PipelineNode, activePinnedDBs map[string]bool) {
		for _, node := range nodes {
			switch node.Kind {
			case NodeKafka:
				k := node.Kafka
				if k == nil {
					errs = append(errs, "kafka node is missing its configuration")
					break
				}
				if k.ID != "" {
					if knownIDs[k.ID] {
						errs = append(errs, fmt.Sprintf("duplicate ID found: '%s'", k.ID))
					}
					knownIDs[k.ID] = true
				}
				if k.DBName != "" && !definedDBs[k.DBName] {
					errs = append(errs, fmt.Sprintf("kafka node '%s' references unregistered database '%s'", k.ID, k.DBName))
				}
				for _, message := range validateKafkaElement(*k) {
					errs = append(errs, fmt.Sprintf("kafka node '%s': %s", k.ID, message))
				}
			case NodeKV:
				k := node.KV
				if k != nil {
					if k.ID != "" {
						if knownIDs[k.ID] {
							errs = append(errs, fmt.Sprintf("duplicate KV ID found: '%s'", k.ID))
						}
						knownIDs[k.ID] = true
					}
					if k.DBName == "" {
						errs = append(errs, fmt.Sprintf("kv node '%s' is missing required 'db' attribute", k.ID))
					} else if !definedDBs[k.DBName] {
						errs = append(errs, fmt.Sprintf("kv node '%s' references unregistered database '%s'", k.ID, k.DBName))
					}
					if k.Op == "" && strings.TrimSpace(k.Code) == "" && k.VarName == "" {
						errs = append(errs, fmt.Sprintf("kv node '%s' must specify 'op' attribute or an inline command body", k.ID))
					}
				}

			case NodeKVBulk:
				kb := node.KVBulk
				if kb != nil {
					if kb.ID != "" {
						if knownIDs[kb.ID] {
							errs = append(errs, fmt.Sprintf("duplicate KVBulk ID found: '%s'", kb.ID))
						}
						knownIDs[kb.ID] = true
					}
					if kb.DBName == "" {
						errs = append(errs, fmt.Sprintf("kv_bulk node '%s' is missing required 'db' attribute", kb.ID))
					} else if !definedDBs[kb.DBName] {
						errs = append(errs, fmt.Sprintf("kv_bulk '%s' references unregistered source database '%s'", kb.ID, kb.DBName))
					}
					if kb.TargetDB != "" && !definedDBs[kb.TargetDB] {
						errs = append(errs, fmt.Sprintf("kv_bulk '%s' target_db references unregistered database '%s'", kb.ID, kb.TargetDB))
					}
					if strings.TrimSpace(kb.Code) == "" && kb.VarName == "" {
						errs = append(errs, fmt.Sprintf("kv_bulk '%s' has an empty body and no driver variable", kb.ID))
					}
				}
			case NodeAssert:
				a := node.Assert
				if a != nil {
					if a.ID != "" {
						if knownIDs[a.ID] {
							errs = append(errs, fmt.Sprintf("duplicate ID found: '%s'", a.ID))
						}
						knownIDs[a.ID] = true
					}
					if a.Var == "" {
						errs = append(errs, fmt.Sprintf("assert node '%s' is missing required 'input_variable' attribute", a.ID))
					}
					if len(a.FailureNodes) > 0 {
						inspect(a.FailureNodes, activePinnedDBs)
					}
				}
			case NodeSQL:
				s := node.SQL
				if s != nil {
					if s.ID != "" {
						if knownIDs[s.ID] {
							errs = append(errs, fmt.Sprintf("duplicate script ID found: '%s'", s.ID))
						}
						knownIDs[s.ID] = true
					}
					if s.DBName != "" && !definedDBs[s.DBName] {
						errs = append(errs, fmt.Sprintf("sql script '%s' references unregistered database '%s'", s.ID, s.DBName))
					}
					if strings.TrimSpace(s.Code) == "" && s.VarName == "" {
						errs = append(errs, fmt.Sprintf("sql script '%s' has an empty body and no driver variable", s.ID))
					}
				}
			case NodeSQLBulk:
				s := node.SQLBulk
				if s != nil {
					if s.ID != "" {
						if knownIDs[s.ID] {
							errs = append(errs, fmt.Sprintf("duplicate script ID found: '%s'", s.ID))
						}
						knownIDs[s.ID] = true
					}
					if s.DBName != "" && !definedDBs[s.DBName] {
						errs = append(errs, fmt.Sprintf("sql_bulk '%s' references unregistered database '%s'", s.ID, s.DBName))
					}
					if s.TargetTable == "" {
						errs = append(errs, fmt.Sprintf("sql_bulk node '%s' is missing 'target_table' attribute", s.ID))
					}
					if s.TargetDB != "" && !definedDBs[s.TargetDB] {
						errs = append(errs, fmt.Sprintf("sql_bulk '%s' target_db references unregistered database '%s'", s.ID, s.TargetDB))
					}
					if strings.TrimSpace(s.Code) == "" && s.VarName == "" {
						errs = append(errs, fmt.Sprintf("sql_bulk '%s' has an empty body and no driver variable", s.ID))
					}
				}
			case NodeHTTPClient:
				h := node.HTTPClient
				if h.ID != "" {
					if knownIDs[h.ID] {
						errs = append(errs, fmt.Sprintf("duplicate script/HTTP ID found: '%s'", h.ID))
					}
					knownIDs[h.ID] = true
				}
				if h.URI == "" && h.URL == "" {
					errs = append(errs, fmt.Sprintf("HTTP_CLIENT '%s' is missing 'uri' or 'url' attribute", h.ID))
				}
			case NodeScript:
				s := node.Script
				if s.ID != "" {
					if knownIDs[s.ID] {
						errs = append(errs, fmt.Sprintf("duplicate script ID found: '%s'", s.ID))
					}
					knownIDs[s.ID] = true
				}

				if strings.TrimSpace(s.Code) == "" && strings.TrimSpace(s.VarName) == "" && strings.TrimSpace(s.FilePath) == "" {
					errs = append(errs, fmt.Sprintf("script '%s' has an empty body, no file_path, and no driver variable", s.ID))
				}

			case NodeParallel:
				if node.MaxThreads < 0 {
					errs = append(errs, fmt.Sprintf("parallel block has invalid max_threads: %d", node.MaxThreads))
				}
				if len(node.Children) == 0 {
					errs = append(errs, "parallel block contains no child scripts")
				}
				if len(activePinnedDBs) > 0 {
					checkParallelPinnedDBs(node.Children, activePinnedDBs, make(map[string]bool))
				}
				inspect(node.Children, activePinnedDBs)

			case NodeIf:
				if node.IfVar == "" {
					errs = append(errs, "<if> condition tag is missing a target variable name")
				}
				if len(node.Children) == 0 && len(node.ElseNodes) == 0 {
					errs = append(errs, "<if> block contains neither <then> nor <else> child nodes")
				}
				inspect(node.Children, activePinnedDBs)
				inspect(node.ElseNodes, activePinnedDBs)

			case NodeForEach:
				if node.ForEachScript != nil && node.ForEachScript.DBName != "" {
					if !definedDBs[node.ForEachScript.DBName] {
						errs = append(errs, fmt.Sprintf("foreach '%s' driver query references unregistered database '%s'", node.GroupID, node.ForEachScript.DBName))
					}
				}
				inspect(node.Children, activePinnedDBs)

			case NodeWhile:
				if node.IfVar == "" {
					errs = append(errs, fmt.Sprintf("<while> loop '%s' is missing condition/var attributes", node.GroupID))
				}
				if len(node.Children) == 0 {
					errs = append(errs, fmt.Sprintf("<while> loop '%s' contains no child nodes", node.GroupID))
				}
				inspect(node.Children, activePinnedDBs)

			case NodeFileSave:
				f := node.FileSave
				if f != nil {
					if f.ID != "" {
						if knownIDs[f.ID] {
							errs = append(errs, fmt.Sprintf("duplicate ID found: '%s'", f.ID))
						}
						knownIDs[f.ID] = true
					}
					if f.GetFilePath() == "" {
						errs = append(errs, fmt.Sprintf("file_save node '%s' is missing target file path attribute", f.ID))
					}
				}

			case NodeFileRead:
				f := node.FileRead
				if f != nil {
					if f.ID != "" {
						if knownIDs[f.ID] {
							errs = append(errs, fmt.Sprintf("duplicate ID found: '%s'", f.ID))
						}
						knownIDs[f.ID] = true
					}
					if f.GetFilePath() == "" {
						errs = append(errs, fmt.Sprintf("file_read node '%s' is missing target file path attribute", f.ID))
					}
					if f.GetOutputVar() == "" {
						errs = append(errs, fmt.Sprintf("file_read node '%s' is missing required output variable attribute", f.ID))
					}
				}

			case NodeExcelRead:
				e := node.ExcelRead
				if e != nil {
					if e.ID != "" {
						if knownIDs[e.ID] {
							errs = append(errs, fmt.Sprintf("duplicate ID found: '%s'", e.ID))
						}
						knownIDs[e.ID] = true
					}
					if e.File == "" {
						errs = append(errs, fmt.Sprintf("excel_read node '%s' is missing required 'file' attribute", e.ID))
					}
				}

			case NodeExcelWrite:
				e := node.ExcelWrite
				if e != nil {
					if e.ID != "" {
						if knownIDs[e.ID] {
							errs = append(errs, fmt.Sprintf("duplicate ID found: '%s'", e.ID))
						}
						knownIDs[e.ID] = true
					}
					if e.File == "" {
						errs = append(errs, fmt.Sprintf("excel_write node '%s' is missing required 'file' attribute", e.ID))
					}
					if e.DBName != "" && !definedDBs[e.DBName] {
						errs = append(errs, fmt.Sprintf("excel_write node '%s' references unregistered database '%s'", e.ID, e.DBName))
					}
				}

			case NodeTemplate:
				t := node.Template
				if t != nil {
					if t.ID != "" {
						if knownIDs[t.ID] {
							errs = append(errs, fmt.Sprintf("duplicate ID found: '%s'", t.ID))
						}
						knownIDs[t.ID] = true
					}
					if t.File == "" && strings.TrimSpace(t.Content) == "" {
						errs = append(errs, fmt.Sprintf("template node '%s' must specify 'file' or inline content", t.ID))
					}
				}

			case NodeHtmlTemplate:
				h := node.HtmlTemplate
				if h != nil {
					if h.ID != "" {
						if knownIDs[h.ID] {
							errs = append(errs, fmt.Sprintf("duplicate ID found: '%s'", h.ID))
						}
						knownIDs[h.ID] = true
					}
					if h.File == "" && strings.TrimSpace(h.Content) == "" {
						errs = append(errs, fmt.Sprintf("html_template node '%s' must specify 'file' or inline content", h.ID))
					}
				}

			case NodeXMLXPath:
				x := node.XmlXPath
				if x != nil {
					if x.ID != "" {
						if knownIDs[x.ID] {
							errs = append(errs, fmt.Sprintf("duplicate ID found: '%s'", x.ID))
						}
						knownIDs[x.ID] = true
					}
					if x.File == "" && x.Var == "" {
						errs = append(errs, fmt.Sprintf("xml_xpath node '%s' must specify source 'file' or 'input_variable' attribute", x.ID))
					}
					if x.GetXPath() == "" {
						errs = append(errs, fmt.Sprintf("xml_xpath node '%s' is missing required 'xpath' expression", x.ID))
					}
				}

			case NodeJSONPath:
				j := node.JsonPath
				if j != nil {
					if j.ID != "" {
						if knownIDs[j.ID] {
							errs = append(errs, fmt.Sprintf("duplicate ID found: '%s'", j.ID))
						}
						knownIDs[j.ID] = true
					}
					if j.File == "" && j.Var == "" {
						errs = append(errs, fmt.Sprintf("json_path node '%s' must specify source 'file' or 'input_variable' attribute", j.ID))
					}
					if j.GetJSONPath() == "" {
						errs = append(errs, fmt.Sprintf("json_path node '%s' is missing required 'path' expression", j.ID))
					}
				}

			case NodeYAMLPath:
				y := node.YamlPath
				if y != nil {
					if y.ID != "" {
						if knownIDs[y.ID] {
							errs = append(errs, fmt.Sprintf("duplicate ID found: '%s'", y.ID))
						}
						knownIDs[y.ID] = true
					}
					if y.File == "" && y.Var == "" {
						errs = append(errs, fmt.Sprintf("yaml_path node '%s' must specify source 'file' or 'input_variable' attribute", y.ID))
					}
					if y.GetYAMLPath() == "" {
						errs = append(errs, fmt.Sprintf("yaml_path node '%s' is missing required 'path' expression", y.ID))
					}
				}

			case NodeGroup:
				if node.Transaction {
					if node.DBName == "" {
						errs = append(errs, "transaction group is missing 'db' or 'database' attribute")
					} else if !definedDBs[node.DBName] {
						errs = append(errs, fmt.Sprintf("transaction group references unregistered database '%s'", node.DBName))
					}
				}
				if node.Session {
					if node.DBName == "" {
						errs = append(errs, "session group is missing 'db' or 'database' attribute")
					} else if !definedDBs[node.DBName] {
						errs = append(errs, fmt.Sprintf("session group references unregistered database '%s'", node.DBName))
					}
				}
				nextPinned := activePinnedDBs
				if (node.Transaction || node.Session) && node.DBName != "" {
					nextPinned = clonePinned(activePinnedDBs)
					nextPinned[node.DBName] = true
				}
				inspect(node.Children, nextPinned)

			case NodeLock:
				l := node.Lock
				if l != nil {
					if l.ID != "" {
						if knownIDs[l.ID] {
							errs = append(errs, fmt.Sprintf("duplicate ID found: '%s'", l.ID))
						}
						knownIDs[l.ID] = true
					}
					if l.DBName == "" {
						errs = append(errs, fmt.Sprintf("lock node '%s' is missing required 'db' attribute", l.ID))
					} else if !definedDBs[l.DBName] {
						errs = append(errs, fmt.Sprintf("lock node '%s' references unregistered database '%s'", l.ID, l.DBName))
					}
					if strings.TrimSpace(l.Key) == "" {
						errs = append(errs, fmt.Sprintf("lock node '%s' is missing required 'key' attribute", l.ID))
					}
					if l.Timeout != "" {
						if d, err := time.ParseDuration(l.Timeout); err != nil || d < 0 {
							errs = append(errs, fmt.Sprintf("lock node '%s' has invalid timeout '%s'", l.ID, l.Timeout))
						}
					}
					if l.TTL != "" {
						if d, err := time.ParseDuration(l.TTL); err != nil || d <= 0 {
							errs = append(errs, fmt.Sprintf("lock node '%s' has invalid ttl '%s'", l.ID, l.TTL))
						}
					}
					if len(l.Children) == 0 {
						errs = append(errs, fmt.Sprintf("lock node '%s' contains no child nodes", l.ID))
					}
					inspect(l.Children, activePinnedDBs)
				}

			case NodeHDFS:
				h := node.HDFS
				if h != nil {
					if h.ID != "" {
						if knownIDs[h.ID] {
							errs = append(errs, fmt.Sprintf("duplicate ID found: '%s'", h.ID))
						}
						knownIDs[h.ID] = true
					}
					if h.DBName == "" {
						errs = append(errs, fmt.Sprintf("hdfs node '%s' is missing required 'db' attribute", h.ID))
					} else if !definedDBs[h.DBName] {
						errs = append(errs, fmt.Sprintf("hdfs node '%s' references unregistered database '%s'", h.ID, h.DBName))
					}
					switch h.Op {
					case "list", "stat", "mkdir", "delete", "rm":
						if strings.TrimSpace(h.RemotePath) == "" {
							errs = append(errs, fmt.Sprintf("hdfs node '%s' op '%s' requires 'remote_path'", h.ID, h.Op))
						}
					case "get", "download", "put", "upload":
						if strings.TrimSpace(h.RemotePath) == "" || strings.TrimSpace(h.LocalPath) == "" {
							errs = append(errs, fmt.Sprintf("hdfs node '%s' op '%s' requires both 'remote_path' and 'local_path'", h.ID, h.Op))
						}
					case "move", "rename", "mv":
						if strings.TrimSpace(h.RemotePath) == "" || strings.TrimSpace(h.DestPath) == "" {
							errs = append(errs, fmt.Sprintf("hdfs node '%s' op '%s' requires both 'remote_path' and 'dest_path'", h.ID, h.Op))
						}
					default:
						errs = append(errs, fmt.Sprintf("hdfs node '%s' has unsupported op '%s'", h.ID, h.Op))
					}
				}

			case NodeHadoopJob:
				hj := node.HadoopJob
				if hj != nil {
					if hj.ID != "" {
						if knownIDs[hj.ID] {
							errs = append(errs, fmt.Sprintf("duplicate ID found: '%s'", hj.ID))
						}
						knownIDs[hj.ID] = true
					}
					if strings.TrimSpace(hj.URL) == "" {
						errs = append(errs, fmt.Sprintf("hadoop_job node '%s' is missing required 'url' attribute", hj.ID))
					}
					switch hj.Engine {
					case "livy", "":
						if strings.TrimSpace(hj.File) == "" && strings.TrimSpace(hj.Payload) == "" {
							errs = append(errs, fmt.Sprintf("hadoop_job '%s' (livy) requires 'file' attribute or inline JSON payload", hj.ID))
						}
					case "yarn":
						if strings.TrimSpace(hj.Payload) == "" {
							errs = append(errs, fmt.Sprintf("hadoop_job '%s' (yarn) requires inline JSON application submission payload", hj.ID))
						}
					default:
						errs = append(errs, fmt.Sprintf("hadoop_job '%s' has unsupported engine '%s' (expected 'livy' or 'yarn')", hj.ID, hj.Engine))
					}
				}
			}
		}
	}

	// Inspect both preflight and flow node trees
	inspect(preflightNodes, nil)
	inspect(flowNodes, nil)

	if len(errs) > 0 {
		return fmt.Errorf("XML semantic validation failed:\n - %s", strings.Join(errs, "\n - "))
	}
	return nil
}
