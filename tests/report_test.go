package tests

import (
	"bytes"
	"strings"
	"testing"
	"time"

	source "github.com/M2Kc-s4/gobench/src"
)

func TestBuckets(t *testing.T) {
	res := &source.Result{Elapsed: 2 * time.Second, Samples: []source.Sample{
		{At: 100 * time.Millisecond, Latency: 10 * time.Millisecond, Status: 200},
		{At: 200 * time.Millisecond, Latency: 20 * time.Millisecond, Status: 500},
		{At: 1500 * time.Millisecond, Latency: 30 * time.Millisecond, Status: 200},
	}}
	b := res.Buckets()
	if len(b) != 2 {
		t.Fatalf("buckets = %d, want 2", len(b))
	}
	if b[0].RPS != 2 || b[0].Errors != 1 || b[0].P95 != 20*time.Millisecond {
		t.Errorf("bucket 0 = %+v", b[0])
	}
	if b[1].RPS != 1 || b[1].Errors != 0 {
		t.Errorf("bucket 1 = %+v", b[1])
	}
}

func TestWriteHTML(t *testing.T) {
	res := &source.Result{Elapsed: time.Second, Samples: []source.Sample{
		{At: 0, Latency: 5 * time.Millisecond, Status: 200},
	}}
	var buf bytes.Buffer
	err := res.WriteHTML(&buf, source.Options{URL: "http://example.test/<x>", Method: "GET", Connections: 1, Duration: time.Second})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if strings.Count(out, "<svg") != 3 {
		t.Errorf("expected 3 charts, got %d", strings.Count(out, "<svg"))
	}
	if strings.Contains(out, "<x>") {
		t.Error("URL must be HTML-escaped")
	}
}
