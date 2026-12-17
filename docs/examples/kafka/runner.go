package main

import (
	"context"
	"fmt"
	"os"

	flow "github.com/etl-madness/flowcore"
)

func run() error {
	if len(os.Args) != 2 {
		return fmt.Errorf("usage: go run ./docs/examples/kafka <pipeline.xml>")
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		return err
	}
	cfg, err := flow.ParseXMLConfig(raw)
	if err != nil {
		return err
	}
	if err := flow.ValidateAST(cfg.PreflightNodes, cfg.FlowNodes, cfg.Databases); err != nil {
		return err
	}
	registry := flow.NewRegistry()
	if err := registry.InitVariables(cfg.Variables); err != nil {
		return err
	}
	if err := registry.InitDatabases(cfg.Databases); err != nil {
		return err
	}
	defer registry.CloseDatabases()

	executor := flow.NewExecutor(registry)
	for _, nodes := range [][]flow.PipelineNode{cfg.PreflightNodes, cfg.FlowNodes} {
		if len(nodes) == 0 {
			continue
		}
		results, err := executor.Execute(context.Background(), nodes)
		for _, result := range results {
			fmt.Printf("%s: %v\n", result.ScriptID, result.ReturnCode)
			if result.ResultsString != "" {
				fmt.Println(result.ResultsString)
			}
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
