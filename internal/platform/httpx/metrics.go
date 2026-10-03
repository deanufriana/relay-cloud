package httpx

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Metrics is a hand-rolled Prometheus text-format registry (PRD §11.3).
//
// A full client library is not warranted for six counters, and §3.1 rules out adding
// dependencies casually. Output is the standard exposition format, so it scrapes
// anywhere.
type Metrics struct {
	mu sync.RWMutex

	requests   map[metricKey]int
	durations  map[metricKey]float64 // seconds, summed; the histogram below buckets it
	histogram  map[metricKey][]int64
	inFlight   int64
	gauges     map[string]float64
	gaugeFuncs map[string]func() float64

	startedAt time.Time
	// buckets are upper bounds in seconds.
	buckets []float64
}

type metricKey struct {
	route  string
	method string
	status int
}

// NewMetrics builds the registry with sane latency buckets.
func NewMetrics() *Metrics {
	return &Metrics{
		requests:   map[metricKey]int{},
		durations:  map[metricKey]float64{},
		histogram:  map[metricKey][]int64{},
		gauges:     map[string]float64{},
		gaugeFuncs: map[string]func() float64{},
		startedAt:  time.Now(),
		buckets:    []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.15, 0.3, 0.5, 1, 2.5, 5},
	}
}

// RegisterGaugeFunc exposes an on-demand gauge, e.g. pool stats.
func (m *Metrics) RegisterGaugeFunc(name string, fn func() float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gaugeFuncs[name] = fn
}

// SetGauge records an instantaneous value.
func (m *Metrics) SetGauge(name string, v float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gauges[name] = v
}

// Observe records one request.
func (m *Metrics) Observe(route, method string, status int, dur time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := metricKey{route: route, method: method, status: status}
	m.requests[k]++
	m.durations[k] += dur.Seconds()

	bucket := make([]int64, len(m.buckets)+1)
	if h, ok := m.histogram[k]; ok {
		copy(bucket, h)
	}
	secs := dur.Seconds()
	for i, b := range m.buckets {
		if secs <= b {
			bucket[i]++
		}
	}
	bucket[len(m.buckets)]++
	m.histogram[k] = bucket
}

// Render writes the exposition text.
func (m *Metrics) Render() string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var b strings.Builder
	b.WriteString("# HELP senjapos_http_requests_total Requests by route, method and status.\n")
	b.WriteString("# TYPE senjapos_http_requests_total counter\n")
	for _, k := range sortedKeys(m.requests) {
		fmt.Fprintf(&b, "senjapos_http_requests_total{route=%q,method=%q,status=%q} %d\n",
			k.route, k.method, strconv.Itoa(k.status), m.requests[k])
	}

	b.WriteString("# HELP senjapos_http_request_duration_seconds Request latency by route.\n")
	b.WriteString("# TYPE senjapos_http_request_duration_seconds summary\n")
	for _, k := range sortedKeys(m.requests) {
		fmt.Fprintf(&b, "senjapos_http_request_duration_seconds_sum{route=%q,method=%q} %s\n",
			k.route, k.method, strconv.FormatFloat(m.durations[k], 'f', 6, 64))
		fmt.Fprintf(&b, "senjapos_http_request_duration_seconds_count{route=%q,method=%q} %d\n",
			k.route, k.method, m.requests[k])
	}

	b.WriteString("# HELP senjapos_http_request_duration_bucket Request latency histogram by route.\n")
	b.WriteString("# TYPE senjapos_http_request_duration_bucket histogram\n")
	for _, k := range sortedKeys(m.requests) {
		counts := m.histogram[k]
		for i, bound := range m.buckets {
			fmt.Fprintf(&b, "senjapos_http_request_duration_bucket{route=%q,method=%q,le=%q} %d\n",
				k.route, k.method, strconv.FormatFloat(bound, 'f', -1, 64), counts[i])
		}
		fmt.Fprintf(&b, "senjapos_http_request_duration_bucket{route=%q,method=%q,le=\"+Inf\"} %d\n",
			k.route, k.method, counts[len(counts)-1])
	}

	b.WriteString("# HELP senjapos_uptime_seconds Process uptime.\n")
	b.WriteString("# TYPE senjapos_uptime_seconds gauge\n")
	fmt.Fprintf(&b, "senjapos_uptime_seconds %s\n",
		strconv.FormatFloat(time.Since(m.startedAt).Seconds(), 'f', 3, 64))

	gaugeNames := make([]string, 0, len(m.gauges))
	for name := range m.gauges {
		gaugeNames = append(gaugeNames, name)
	}
	sort.Strings(gaugeNames)
	for _, name := range gaugeNames {
		fmt.Fprintf(&b, "senjapos_%s %s\n", name, strconv.FormatFloat(m.gauges[name], 'f', 3, 64))
	}
	for name, fn := range m.gaugeFuncs {
		fmt.Fprintf(&b, "senjapos_%s %s\n", name, strconv.FormatFloat(fn(), 'f', 3, 64))
	}
	return b.String()
}

func sortedKeys(m map[metricKey]int) []metricKey {
	out := make([]metricKey, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].route != out[j].route {
			return out[i].route < out[j].route
		}
		if out[i].method != out[j].method {
			return out[i].method < out[j].method
		}
		return out[i].status < out[j].status
	})
	return out
}

// MetricsMiddleware records one sample per request.
func MetricsMiddleware(m *Metrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		// FullPath is the route PATTERN, never the raw URL: card IDs in a path must not
		// create a new time series per request.
		m.Observe(c.FullPath(), c.Request.Method, c.Writer.Status(), time.Since(start))
	}
}
