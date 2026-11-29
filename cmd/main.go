package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	source "github.com/M2Kc-s4/gobench/src"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	cfg, err := source.Parse(args, os.Stdout)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		fmt.Fprintf(os.Stderr, "gobench: %v\nRun 'gobench -h' for usage.\n", err)
		return 2
	}
	fmt.Printf("Running %s test @ %s\n", cfg.Duration, cfg.URL)
	fmt.Printf("  %d connections, method %s\n", cfg.Connections, cfg.Method)
	return 0
}
