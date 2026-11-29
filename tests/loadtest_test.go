package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	source "github.com/M2Kc-s4/gobench/src"
)

func TestSummary_Percentiles(t *testing.T) {
	res := &source.Result{Elapsed: time.Second}
	for i := 1; i <= 100; i++ {
		res.Samples = append(res.Samples, source.Sample{Latency: time.Duration(i) * time.Millisecond, Status: 200})
	}
	s := res.Summary()
	if s.P50 != 50*time.Millisecond || s.P95 != 95*time.Millisecond || s.P99 != 99*time.Millisecond {
		t.Errorf("percentiles = %v %v %v, want 50ms 95ms 99ms", s.P50, s.P95, s.P99)
	}
	if s.Max != 100*time.Millisecond {
		t.Errorf("max = %v, want 100ms", s.Max)
	}
	if s.RPS != 100 {
		t.Errorf("rps = %v, want 100", s.RPS)
	}
	if s.Failed != 0 {
		t.Errorf("failed = %d, want 0", s.Failed)
	}
}

func TestSummary_CountsFailures(t *testing.T) {
	res := &source.Result{Elapsed: time.Second, Samples: []source.Sample{
		{Latency: time.Millisecond, Status: 200},
		{Latency: time.Millisecond, Status: 500},
		{Latency: time.Millisecond, Status: 0},
		{Latency: time.Millisecond, Status: 204},
	}}
	s := res.Summary()
	if s.Total != 4 || s.Failed != 2 {
		t.Errorf("total=%d failed=%d, want 4 and 2", s.Total, s.Failed)
	}
}

func TestRun_AgainstTestServer(t *testing.T) {
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if hits.Add(1)%2 == 0 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	res := source.Run(context.Background(), source.Options{
		URL: srv.URL, Method: "GET", Connections: 2, Duration: 300 * time.Millisecond,
	})
	s := res.Summary()

	if s.Total == 0 {
		t.Fatal("no requests were made")
	}
	// Requests interrupted at the end are not counted, at most one per connection.
	if diff := hits.Load() - int64(s.Total); diff < 0 || diff > 2 {
		t.Errorf("server saw %d requests, summary has %d", hits.Load(), s.Total)
	}
	if s.Failed == 0 || s.Failed >= s.Total {
		t.Errorf("failed = %d of %d, expected roughly half", s.Failed, s.Total)
	}
}

func TestRun_UnreachableHost(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()

	res := source.Run(context.Background(), source.Options{
		URL: url, Method: "GET", Connections: 2, Duration: 200 * time.Millisecond,
	})
	s := res.Summary()
	if s.Total == 0 || s.Failed != s.Total {
		t.Errorf("total=%d failed=%d, want all requests failed", s.Total, s.Failed)
	}
}
