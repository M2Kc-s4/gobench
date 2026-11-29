package tests

import (
	"errors"
	"flag"
	"io"
	"testing"
	"time"

	source "github.com/M2Kc-s4/gobench/src"
)

func TestParse_Valid(t *testing.T) {
	cfg, err := source.Parse([]string{"-c", "50", "-d", "30s", "-m", "post", "http://localhost:8080/api"}, io.Discard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Connections != 50 || cfg.Duration != 30*time.Second || cfg.Method != "POST" {
		t.Errorf("wrong config: %+v", cfg)
	}
	if cfg.URL != "http://localhost:8080/api" {
		t.Errorf("wrong url: %q", cfg.URL)
	}
}

func TestParse_Defaults(t *testing.T) {
	cfg, err := source.Parse([]string{"http://localhost:8080"}, io.Discard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Connections != 10 || cfg.Duration != 10*time.Second || cfg.Method != "GET" {
		t.Errorf("wrong defaults: %+v", cfg)
	}
}

func TestParse_Invalid(t *testing.T) {
	const u = "http://localhost:8080"
	tests := []struct {
		name string
		args []string
	}{
		{"no url", []string{"-c", "10"}},
		{"url without scheme", []string{"localhost:8080"}},
		{"zero connections", []string{"-c", "0", u}},
		{"negative duration", []string{"-d", "-5s", u}},
		{"unknown method", []string{"-m", "FOO", u}},
		{"unknown flag", []string{"--nope", u}},
		{"error limit over 100", []string{"--max-errors", "150", u}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := source.Parse(tt.args, io.Discard); err == nil {
				t.Errorf("expected error for args %v", tt.args)
			}
		})
	}
}

func TestParse_Help(t *testing.T) {
	_, err := source.Parse([]string{"-h"}, io.Discard)
	if !errors.Is(err, flag.ErrHelp) {
		t.Errorf("err = %v, want flag.ErrHelp", err)
	}
}
