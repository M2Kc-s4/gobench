package source

import (
	"fmt"
	"html/template"
	"io"
	"math"
	"slices"
	"strings"
	"time"
)

type Bucket struct {
	Second int
	RPS    float64
	P50    time.Duration
	P95    time.Duration
	P99    time.Duration
	Errors int
}

func (r *Result) Buckets() []Bucket {
	groups := map[int][]Sample{}
	maxSec := -1
	for _, s := range r.Samples {
		sec := int(s.At / time.Second)
		groups[sec] = append(groups[sec], s)
		if sec > maxSec {
			maxSec = sec
		}
	}

	var out []Bucket
	for sec := 0; sec <= maxSec; sec++ {
		span := time.Second
		if rest := r.Elapsed - time.Duration(sec)*time.Second; rest < span {
			span = rest
		}
		if sec > 0 && span < 500*time.Millisecond {
			continue
		}
		if span <= 0 {
			span = time.Second
		}

		g := groups[sec]
		b := Bucket{Second: sec, RPS: float64(len(g)) / span.Seconds()}
		lat := make([]time.Duration, 0, len(g))
		for _, s := range g {
			lat = append(lat, s.Latency)
			if s.Status < 200 || s.Status > 299 {
				b.Errors++
			}
		}
		slices.Sort(lat)
		b.P50 = percentile(lat, 50)
		b.P95 = percentile(lat, 95)
		b.P99 = percentile(lat, 99)
		out = append(out, b)
	}
	return out
}

type series struct {
	name   string
	color  string
	values []float64
}

func lineChart(unit string, xs []int, ss []series) template.HTML {
	const (
		w, h        = 640.0, 260.0
		left, right = 60.0, 15.0
		top, bottom = 30.0, 35.0
	)
	maxV := 0.0
	for _, s := range ss {
		for _, v := range s.values {
			maxV = math.Max(maxV, v)
		}
	}
	if maxV == 0 {
		maxV = 1
	}
	px := func(i int) float64 {
		if len(xs) < 2 {
			return left + (w-left-right)/2
		}
		return left + float64(i)*(w-left-right)/float64(len(xs)-1)
	}
	py := func(v float64) float64 { return h - bottom - v/maxV*(h-top-bottom) }

	var b strings.Builder
	fmt.Fprintf(&b, `<svg viewBox="0 0 %.0f %.0f" width="100%%" role="img">`, w, h)
	for _, f := range []float64{0, 0.5, 1} {
		y := py(maxV * f)
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#ddd"/>`, left, y, w-right, y)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-size="11" text-anchor="end" fill="#555">%.1f</text>`, left-6, y+4, maxV*f)
	}
	if len(xs) > 0 {
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-size="11" fill="#555">%ds</text>`, px(0), h-12, xs[0])
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-size="11" text-anchor="end" fill="#555">%ds</text>`, px(len(xs)-1), h-12, xs[len(xs)-1])
	}
	fmt.Fprintf(&b, `<text x="5" y="15" font-size="11" fill="#555">%s</text>`, unit)

	for i, s := range ss {
		lx := left + float64(i)*110
		fmt.Fprintf(&b, `<rect x="%.1f" y="8" width="10" height="10" fill="%s"/>`, lx+60, s.color)
		fmt.Fprintf(&b, `<text x="%.1f" y="17" font-size="12">%s</text>`, lx+74, s.name)

		var pts strings.Builder
		for j, v := range s.values {
			fmt.Fprintf(&pts, "%.1f,%.1f ", px(j), py(v))
		}
		fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="2"/>`, pts.String(), s.color)
		if len(xs) < 40 {
			for j, v := range s.values {
				fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="2.5" fill="%s"/>`, px(j), py(v), s.color)
			}
		}
	}
	b.WriteString(`</svg>`)
	return template.HTML(b.String()) //nolint:gosec // generated here from numbers and fixed strings
}

type row struct{ K, V string }

type pageData struct {
	Title    string
	Rows     []row
	RPSChart template.HTML
	LatChart template.HTML
	ErrChart template.HTML
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>gobench report</title>
<style>
body{font-family:system-ui,sans-serif;max-width:900px;margin:2rem auto;padding:0 1rem;color:#222}
table{border-collapse:collapse}
td,th{padding:.3rem .9rem;border-bottom:1px solid #ddd;text-align:left}
h2{margin-top:2rem}
</style></head><body>
<h1>gobench report</h1>
<p>{{.Title}}</p>
<table>{{range .Rows}}<tr><th>{{.K}}</th><td>{{.V}}</td></tr>{{end}}</table>
<h2>Requests per second</h2>{{.RPSChart}}
<h2>Latency</h2>{{.LatChart}}
<h2>Errors per second</h2>{{.ErrChart}}
</body></html>
`))

func (r *Result) WriteHTML(w io.Writer, opts Options) error {
	s := r.Summary()
	buckets := r.Buckets()

	var xs []int
	var rps, p50, p95, p99, errs []float64
	for _, b := range buckets {
		xs = append(xs, b.Second)
		rps = append(rps, b.RPS)
		p50 = append(p50, float64(b.P50)/float64(time.Millisecond))
		p95 = append(p95, float64(b.P95)/float64(time.Millisecond))
		p99 = append(p99, float64(b.P99)/float64(time.Millisecond))
		errs = append(errs, float64(b.Errors))
	}

	data := pageData{
		Title: fmt.Sprintf("%s %s, %d connections, %s", opts.Method, opts.URL, opts.Connections, opts.Duration),
		Rows: []row{
			{"Generated", time.Now().Format("2006-01-02 15:04:05")},
			{"Total requests", fmt.Sprint(s.Total)},
			{"Failed (non-2xx or errors)", fmt.Sprint(s.Failed)},
			{"Requests/sec", fmt.Sprintf("%.2f", s.RPS)},
			{"Latency avg", ms(s.Avg)},
			{"Latency p50", ms(s.P50)},
			{"Latency p95", ms(s.P95)},
			{"Latency p99", ms(s.P99)},
			{"Latency max", ms(s.Max)},
			{"Transfer/sec", humanBytes(s.BytesPerSec)},
		},
		RPSChart: lineChart("req/s", xs, []series{{"RPS", "#2563eb", rps}}),
		LatChart: lineChart("ms", xs, []series{
			{"p50", "#16a34a", p50},
			{"p95", "#d97706", p95},
			{"p99", "#dc2626", p99},
		}),
		ErrChart: lineChart("errors", xs, []series{{"errors", "#dc2626", errs}}),
	}
	return page.Execute(w, data)
}
