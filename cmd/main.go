package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"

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

	opts := source.Options{
		URL:         cfg.URL,
		Method:      cfg.Method,
		Connections: cfg.Connections,
		Duration:    cfg.Duration,
	}
	res := source.Run(ctx, opts)
	sum := res.Summary()
	sum.Fprint(os.Stdout)

	if cfg.HTMLPath != "" {
		if err := writeReport(cfg.HTMLPath, res, opts); err != nil {
			fmt.Fprintf(os.Stderr, "gobench: report: %v\n", err)
			return 2
		}
		fmt.Printf("HTML report: %s\n", cfg.HTMLPath)
	}

	th := source.Thresholds{MaxP95: cfg.MaxP95, MaxErrorRate: cfg.MaxErrorRate}
	if th.Enabled() {
		if fails := th.Check(sum); len(fails) > 0 {
			fmt.Println("Thresholds: FAILED")
			for _, f := range fails {
				fmt.Printf("  - %s\n", f)
			}
			return 1
		}
		fmt.Println("Thresholds: OK")
	}
	return 0
}

func writeReport(path string, res *source.Result, opts source.Options) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	return res.WriteHTML(f, opts)
}
