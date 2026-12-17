package flowcore

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
)

type callbackTestState struct {
	events     []string
	commitFail bool
}

type callbackTestConnector struct {
	name  string
	state *callbackTestState
}

func (c callbackTestConnector) Connect(context.Context) (driver.Conn, error) {
	return &callbackTestConn{callbackTestConnector: c}, nil
}
func (callbackTestConnector) Driver() driver.Driver { return bulkTestDriver{} }

type callbackTestConn struct{ callbackTestConnector }

func (*callbackTestConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected prepare")
}
func (*callbackTestConn) Close() error                { return nil }
func (c *callbackTestConn) Begin() (driver.Tx, error) { return c, nil }
func (c *callbackTestConn) Commit() error {
	c.state.events = append(c.state.events, "db-commit:"+c.name)
	if c.state.commitFail {
		return errors.New("database commit failed")
	}
	return nil
}
func (c *callbackTestConn) Rollback() error {
	c.state.events = append(c.state.events, "db-rollback:"+c.name)
	return nil
}
func (c *callbackTestConn) ExecContext(ctx context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	switch {
	case strings.HasPrefix(query, "SAVEPOINT "):
		c.state.events = append(c.state.events, "savepoint:"+c.name)
	case strings.HasPrefix(query, "RELEASE SAVEPOINT "):
		c.state.events = append(c.state.events, "release:"+c.name)
	case strings.HasPrefix(query, "ROLLBACK TO SAVEPOINT "):
		c.state.events = append(c.state.events, "savepoint-rollback:"+c.name)
	case strings.HasPrefix(query, "INSERT "):
		fields := strings.Fields(query)
		name, dbName := fields[1], fields[2]
		c.state.events = append(c.state.events, "register:"+name)
		if !registerTransactionCallbacks(ctx, dbName, func(callbackCtx context.Context) error {
			if callbackCtx.Value(transactionFrameKey{}) == nil {
				return errors.New("missing transaction context")
			}
			c.state.events = append(c.state.events, "callback:"+name)
			if name == "fail" {
				return errors.New("callback failed")
			}
			if name == "callbackpanic" {
				panic("callback panic")
			}
			return nil
		}, func() { c.state.events = append(c.state.events, "cleanup:"+name) }) {
			return nil, fmt.Errorf("no transaction for %s", dbName)
		}
		if name == "panic" {
			panic("test panic")
		}
	}
	return driver.RowsAffected(1), nil
}

func callbackTestGroup(db string, children ...PipelineNode) PipelineNode {
	return PipelineNode{Kind: NodeGroup, GroupID: "tx-" + db, DBName: db, Transaction: true, Children: children}
}

func callbackTestNode(connection, callback, db string) PipelineNode {
	return PipelineNode{Kind: NodeSQL, SQL: &SQLElement{
		ID: callback, DBName: connection, Code: "INSERT " + callback + " " + db,
	}}
}

func TestTransactionCallbacks(t *testing.T) {
	failNode := PipelineNode{Kind: NodeAssert, Assert: &AssertElement{ID: "failure", Var: "unset", Equals: "expected"}}
	tests := []struct {
		name       string
		children   []PipelineNode
		dbFail     bool
		wantErr    bool
		errMessage string
		want       []string
	}{
		{
			name:     "outer commit ordering",
			children: []PipelineNode{callbackTestNode("a", "one", "a"), callbackTestNode("a", "two", "a")},
			want:     []string{"register:one", "register:two", "db-commit:a", "callback:one", "callback:two", "cleanup:one", "cleanup:two"},
		},
		{
			name: "nested success transfers through different database",
			children: []PipelineNode{
				callbackTestNode("a", "one", "a"),
				callbackTestGroup("b", callbackTestNode("b", "b", "b"),
					callbackTestGroup("a", callbackTestNode("a", "nested", "a")),
					callbackTestNode("b", "outer", "a")),
				callbackTestNode("a", "last", "a"),
			},
			want: []string{"register:one", "register:b", "savepoint:a", "register:nested", "release:a", "register:outer", "db-commit:b", "callback:b", "cleanup:b", "register:last", "db-commit:a", "callback:one", "callback:nested", "callback:outer", "callback:last", "cleanup:one", "cleanup:nested", "cleanup:outer", "cleanup:last"},
		},
		{
			name: "nested rollback",
			children: []PipelineNode{callbackTestNode("a", "one", "a"),
				callbackTestGroup("a", callbackTestNode("a", "nested", "a"), failNode)},
			wantErr: true,
			want:    []string{"register:one", "savepoint:a", "register:nested", "savepoint-rollback:a", "cleanup:nested", "db-rollback:a", "cleanup:one"},
		},
		{
			name:     "outer rollback after nested success",
			children: []PipelineNode{callbackTestGroup("a", callbackTestNode("a", "nested", "a")), failNode},
			wantErr:  true,
			want:     []string{"savepoint:a", "register:nested", "release:a", "db-rollback:a", "cleanup:nested"},
		},
		{
			name: "intermediate rollback after nested success",
			children: []PipelineNode{callbackTestGroup("a",
				callbackTestGroup("a", callbackTestNode("a", "nested", "a")), failNode)},
			wantErr: true,
			want:    []string{"savepoint:a", "savepoint:a", "register:nested", "release:a", "savepoint-rollback:a", "cleanup:nested", "db-rollback:a"},
		},
		{
			name:     "database commit failure",
			children: []PipelineNode{callbackTestNode("a", "one", "a")}, dbFail: true,
			wantErr: true, errMessage: "failed to commit transaction:",
			want: []string{"register:one", "db-commit:a", "cleanup:one"},
		},
		{
			name:     "callback failure",
			children: []PipelineNode{callbackTestNode("a", "one", "a"), callbackTestNode("a", "fail", "a"), callbackTestNode("a", "later", "a")},
			wantErr:  true, errMessage: "failed to commit transaction callbacks: callback failed",
			want: []string{"register:one", "register:fail", "register:later", "db-commit:a", "callback:one", "callback:fail", "cleanup:one", "cleanup:fail", "cleanup:later"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := &callbackTestState{commitFail: tt.dbFail}
			registry := NewRegistry()
			for _, name := range []string{"a", "b"} {
				registry.dbRegistry[name] = DBHandle{Conn: sql.OpenDB(callbackTestConnector{name: name, state: state}), Driver: "sqlite"}
			}
			defer registry.CloseDatabases()
			results, err := NewExecutor(registry).Execute(context.Background(), []PipelineNode{callbackTestGroup("a", tt.children...)})
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, results = %#v", err, results)
			}
			if tt.errMessage != "" {
				found := false
				for _, result := range results {
					if strings.Contains(fmt.Sprint(result.ReturnCode), tt.errMessage) {
						found = true
					}
				}
				if !found {
					t.Fatalf("missing error %q in %#v", tt.errMessage, results)
				}
			}
			if !reflect.DeepEqual(state.events, tt.want) {
				t.Fatalf("events = %v, want %v", state.events, tt.want)
			}
		})
	}
}

func TestTransactionCallbackPanic(t *testing.T) {
	for _, tt := range []struct {
		name string
		want []string
	}{
		{"panic", []string{"register:panic", "db-rollback:a", "cleanup:panic"}},
		{"callbackpanic", []string{"register:callbackpanic", "db-commit:a", "callback:callbackpanic", "cleanup:callbackpanic"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			state := &callbackTestState{}
			registry := NewRegistry()
			registry.dbRegistry["a"] = DBHandle{Conn: sql.OpenDB(callbackTestConnector{name: "a", state: state}), Driver: "sqlite"}
			defer registry.CloseDatabases()
			func() {
				defer func() {
					if recover() == nil {
						t.Error("expected panic")
					}
				}()
				_, _ = NewExecutor(registry).Execute(context.Background(), []PipelineNode{
					callbackTestGroup("a", callbackTestNode("a", tt.name, "a")),
				})
			}()
			if !reflect.DeepEqual(state.events, tt.want) {
				t.Fatalf("events = %v, want %v", state.events, tt.want)
			}
		})
	}
}

func TestTransactionCallbackFrameLifecycle(t *testing.T) {
	if registerTransactionCallbacks(context.Background(), "missing", nil, nil) {
		t.Fatal("registered without a transaction")
	}
	ctx, outer := newTransactionFrame(context.Background(), "a")
	ctx, inner := newTransactionFrame(ctx, "b")
	if !registerTransactionCallbacks(ctx, "a", nil, nil) {
		t.Fatal("did not find outer database")
	}
	inner.cleanup()
	outer.cleanup()
	if registerTransactionCallbacks(ctx, "a", nil, nil) {
		t.Fatal("registered after transaction closed")
	}
}

func TestTransactionCallbacksConcurrentRegistration(t *testing.T) {
	ctx, frame := newTransactionFrame(context.Background(), "a")
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if !registerTransactionCallbacks(ctx, "a", nil, nil) {
				t.Error("registration failed")
			}
		}()
	}
	wg.Wait()
	if got := len(frame.takeCallbacks()); got != 32 {
		t.Fatalf("registered %d callbacks, want 32", got)
	}
}
