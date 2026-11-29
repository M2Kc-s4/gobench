package source

import (
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"slices"
	"sync"
	"time"
)

const requestTimeout = 5 * time.Second

type Options struct {
	URL         string
	Method      string
	Connections int
	Duration    time.Duration
}

type Sample struct {
	At      time.Duration
	Latency time.Duration
	Status  int
}

type Result struct {
	Samples []Sample
	Bytes   int64
	Elapsed time.Duration
}

type workerResult struct {
	samples []Sample
	bytes   int64
}

func Run(ctx context.Context, opts Options) *Result {
	transport := &http.Transport{
		MaxIdleConns:        opts.Connections,
		MaxIdleConnsPerHost: opts.Connections,
		MaxConnsPerHost:     opts.Connections,
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: requestTimeout}

	ctx, cancel := context.WithTimeout(ctx, opts.Duration)
	defer cancel()

	start := time.Now()
	parts := make([]workerResult, opts.Connections)
	var wg sync.WaitGroup
	for i := range parts {
		wg.Add(1)
		go func(w *workerResult) {
			defer wg.Done()
			worker(ctx, client, opts, start, w)
		}(&parts[i])
	}
	wg.Wait()

	res := &Result{Elapsed: time.Since(start)}
	for i := range parts {
		res.Samples = append(res.Samples, parts[i].samples...)
		res.Bytes += parts[i].bytes
	}
	return res
}

func worker(ctx context.Context, client *http.Client, opts Options, start time.Time, w *workerResult) {
	for ctx.Err() == nil {
		req, err := http.NewRequestWithContext(ctx, opts.Method, opts.URL, nil)
		if err != nil {
			return
		}
		t0 := time.Now()
		status := 0
		resp, err := client.Do(req)
		if err == nil {
			n, _ := io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			w.bytes += n
			status = resp.StatusCode
		} else if ctx.Err() != nil {
			return
		}
		w.samples = append(w.samples, Sample{
			At:      t0.Sub(start),
			Latency: time.Since(t0),
			Status:  status,
		})
	}
}

type Summary struct {
	Total       int
	Failed      int
	Elapsed     time.Duration
	RPS         float64
	Avg         time.Duration
	Stdev       time.Duration
	Max         time.Duration
	P50         time.Duration
	P95         time.Duration
	P99         time.Duration
	Bytes       int64
	BytesPerSec float64
}

func (r *Result) Summary() Summary {
	s := Summary{Total: len(r.Samples), Elapsed: r.Elapsed, Bytes: r.Bytes}
	if s.Total == 0 {
		return s
	}
	lat := make([]time.Duration, 0, s.Total)
	var sum float64
	for _, sm := range r.Samples {
		lat = append(lat, sm.Latency)
		sum += float64(sm.Latency)
		if sm.Status < 200 || sm.Status > 299 {
			s.Failed++
		}
		if sm.Latency > s.Max {
			s.Max = sm.Latency
		}
	}
	mean := sum / float64(s.Total)
	var sq float64
	for _, l := range lat {
		d := float64(l) - mean
		sq += d * d
	}
	s.Avg = time.Duration(mean)
	s.Stdev = time.Duration(math.Sqrt(sq / float64(s.Total)))

	slices.Sort(lat)
	s.P50 = percentile(lat, 50)
	s.P95 = percentile(lat, 95)
	s.P99 = percentile(lat, 99)

	if r.Elapsed > 0 {
		s.RPS = float64(s.Total) / r.Elapsed.Seconds()
		s.BytesPerSec = float64(r.Bytes) / r.Elapsed.Seconds()
	}
	return s
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(p*float64(len(sorted))/100)) - 1
	if idx < 0 {
		idx = 0
	}
	return sorted[idx]
}

func (s Summary) Fprint(w io.Writer) {
	p := func(format string, a ...any) { _, _ = fmt.Fprintf(w, format, a...) }
	p("  Latency   avg %s  stdev %s  max %s\n", ms(s.Avg), ms(s.Stdev), ms(s.Max))
	p("  Latency Distribution\n")
	p("     50%%  %s\n", ms(s.P50))
	p("     95%%  %s\n", ms(s.P95))
	p("     99%%  %s\n", ms(s.P99))
	p("  %d requests in %.2fs, %s read\n", s.Total, s.Elapsed.Seconds(), humanBytes(float64(s.Bytes)))
	if s.Failed > 0 {
		p("  Non-2xx or errors: %d\n", s.Failed)
	}
	p("Requests/sec: %.2f\n", s.RPS)
	p("Transfer/sec: %s\n", humanBytes(s.BytesPerSec))
}

func ms(d time.Duration) string {
	return fmt.Sprintf("%.2fms", float64(d)/float64(time.Millisecond))
}

func humanBytes(b float64) string {
	const k = 1024.0
	switch {
	case b >= k*k*k:
		return fmt.Sprintf("%.2fGB", b/(k*k*k))
	case b >= k*k:
		return fmt.Sprintf("%.2fMB", b/(k*k))
	case b >= k:
		return fmt.Sprintf("%.2fKB", b/k)
	default:
		return fmt.Sprintf("%.0fB", b)
	}
}
