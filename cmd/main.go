package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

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

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	fmt.Printf("Running %s test @ %s\n", cfg.Duration, cfg.URL)
	fmt.Printf("  %d connections, method %s\n", cfg.Connections, cfg.Method)

	res := source.Run(ctx, source.Options{
		URL:         cfg.URL,
		Method:      cfg.Method,
		Connections: cfg.Connections,
		Duration:    cfg.Duration,
		Timeout:     time.Second + 5,
	})
	res.Summary().Fprint(os.Stdout)
	return 0
}
