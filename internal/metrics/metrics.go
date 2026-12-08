// Package metrics keeps the counters and histograms the dashboard needs and writes them in
// the Prometheus text format. Every label has a small fixed set of values, so cardinality is bounded.
package metrics

import (
	"database/sql"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Buckets are placed around the 300 ms and 1.5 s latency targets (seconds).
var Buckets = []float64{0.025, 0.05, 0.1, 0.2, 0.3, 0.5, 0.8, 1.5, 3}

// ConfidenceBuckets are placed where the precision thresholds sit.
var ConfidenceBuckets = []float64{0.4, 0.5, 0.6, 0.7, 0.8, 0.9, 0.95, 1}

type hist struct {
	counts []uint64 // per bucket; cumulative is computed on output
	sum    float64
	n      uint64
}

func newHist(buckets int) *hist { return &hist{counts: make([]uint64, buckets)} }

func (h *hist) observe(v float64, buckets []float64) {
	for i, b := range buckets {
		if v <= b {
			h.counts[i]++
			break
		}
	}
	h.sum += v
	h.n++
}

// Metrics is safe for concurrent use.
type Metrics struct {
	mu            sync.Mutex
	requests      map[string]uint64 // endpoint|status_class|traffic_class
	latency       map[string]*hist  // endpoint|traffic_class
	results       map[string]uint64 // precision|traffic_class
	sources       map[string]uint64 // source|outcome
	warnings      map[string]uint64 // warning|traffic_class
	unmatched     map[string]uint64 // kind|traffic_class
	fallbacks     map[string]uint64 // traffic_class
	confidence    map[string]*hist  // precision|traffic_class
	sourceLatency map[string]*hist  // source|outcome
	dbPool        sql.DBStats
	dbPoolSet     bool
	logDropped    atomic.Uint64
}

// New returns an empty Metrics.
func New() *Metrics {
	return &Metrics{
		requests:      map[string]uint64{},
		latency:       map[string]*hist{},
		results:       map[string]uint64{},
		sources:       map[string]uint64{},
		warnings:      map[string]uint64{},
		unmatched:     map[string]uint64{},
		fallbacks:     map[string]uint64{},
		confidence:    map[string]*hist{},
		sourceLatency: map[string]*hist{},
	}
}

// ObserveRequest records one finished HTTP request.
func (m *Metrics) ObserveRequest(endpoint string, status int, trafficClass string, d time.Duration) {
	class := fmt.Sprintf("%dxx", status/100)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.requests[endpoint+"|"+class+"|"+trafficClass]++
	key := endpoint + "|" + trafficClass
	h := m.latency[key]
	if h == nil {
		h = newHist(len(Buckets))
		m.latency[key] = h
	}
	h.observe(d.Seconds(), Buckets)
}

// ObserveResult records the precision class of one geocode answer.
func (m *Metrics) ObserveResult(precision, trafficClass string) {
	m.mu.Lock()
	m.results[precision+"|"+trafficClass]++
	m.mu.Unlock()
}

// ObserveConfidence records the confidence of one pinned answer.
func (m *Metrics) ObserveConfidence(precision, trafficClass string, confidence float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := precision + "|" + trafficClass
	h := m.confidence[key]
	if h == nil {
		h = newHist(len(ConfidenceBuckets))
		m.confidence[key] = h
	}
	h.observe(confidence, ConfidenceBuckets)
}

// ObserveWarnings counts the warnings on one answer.
func (m *Metrics) ObserveWarnings(warnings []string, trafficClass string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, w := range warnings {
		m.warnings[w+"|"+trafficClass]++
	}
}

// ObserveUnmatched counts the supplied parts an answer could not match.
func (m *Metrics) ObserveUnmatched(unmatched []string, trafficClass string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range unmatched {
		kind, _, _ := strings.Cut(u, ":")
		if kind == "" {
			kind = "unknown"
		}
		m.unmatched[kind+"|"+trafficClass]++
	}
}

// ObserveFallback counts an answer that pinned a location even though a supplied part was unmatched.
func (m *Metrics) ObserveFallback(trafficClass string) {
	m.mu.Lock()
	m.fallbacks[trafficClass]++
	m.mu.Unlock()
}

// ObserveSource records whether a source answered ("ok") or failed ("error").
func (m *Metrics) ObserveSource(source, outcome string) {
	m.mu.Lock()
	m.sources[source+"|"+outcome]++
	m.mu.Unlock()
}

// ObserveSourceDuration records how long one source took.
func (m *Metrics) ObserveSourceDuration(source, outcome string, d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := source + "|" + outcome
	h := m.sourceLatency[key]
	if h == nil {
		h = newHist(len(Buckets))
		m.sourceLatency[key] = h
	}
	h.observe(d.Seconds(), Buckets)
}

// SetDBPool records the database pool state at scrape time.
func (m *Metrics) SetDBPool(s sql.DBStats) {
	m.mu.Lock()
	m.dbPool = s
	m.dbPoolSet = true
	m.mu.Unlock()
}

// LogDropped counts request-log rows dropped because the writer queue was full.
func (m *Metrics) LogDropped() { m.logDropped.Add(1) }

// WritePrometheus writes the Prometheus text exposition format.
func (m *Metrics) WritePrometheus(w io.Writer) {
	m.mu.Lock()
	defer m.mu.Unlock()

	fmt.Fprintln(w, "# HELP geocode_http_requests_total HTTP requests by endpoint, status class and traffic class.")
	fmt.Fprintln(w, "# TYPE geocode_http_requests_total counter")
	for _, k := range sortedKeys(m.requests) {
		p := strings.Split(k, "|")
		fmt.Fprintf(w, "geocode_http_requests_total{endpoint=%q,status_class=%q,traffic_class=%q} %d\n", p[0], p[1], p[2], m.requests[k])
	}

	fmt.Fprintln(w, "# HELP geocode_http_request_duration_seconds Request latency by endpoint and traffic class.")
	fmt.Fprintln(w, "# TYPE geocode_http_request_duration_seconds histogram")
	hkeys := make([]string, 0, len(m.latency))
	for k := range m.latency {
		hkeys = append(hkeys, k)
	}
	sort.Strings(hkeys)
	for _, k := range hkeys {
		p := strings.Split(k, "|")
		h := m.latency[k]
		var cum uint64
		for i, b := range Buckets {
			cum += h.counts[i]
			fmt.Fprintf(w, "geocode_http_request_duration_seconds_bucket{endpoint=%q,traffic_class=%q,le=\"%g\"} %d\n", p[0], p[1], b, cum)
		}
		fmt.Fprintf(w, "geocode_http_request_duration_seconds_bucket{endpoint=%q,traffic_class=%q,le=\"+Inf\"} %d\n", p[0], p[1], h.n)
		fmt.Fprintf(w, "geocode_http_request_duration_seconds_sum{endpoint=%q,traffic_class=%q} %g\n", p[0], p[1], h.sum)
		fmt.Fprintf(w, "geocode_http_request_duration_seconds_count{endpoint=%q,traffic_class=%q} %d\n", p[0], p[1], h.n)
	}

	fmt.Fprintln(w, "# HELP geocode_results_total Geocode answers by precision class and traffic class.")
	fmt.Fprintln(w, "# TYPE geocode_results_total counter")
	for _, k := range sortedKeys(m.results) {
		p := strings.Split(k, "|")
		fmt.Fprintf(w, "geocode_results_total{precision=%q,traffic_class=%q} %d\n", p[0], p[1], m.results[k])
	}

	fmt.Fprintln(w, "# HELP geocode_confidence Geocode answer confidence by precision class and traffic class.")
	fmt.Fprintln(w, "# TYPE geocode_confidence histogram")
	ckeys := make([]string, 0, len(m.confidence))
	for k := range m.confidence {
		ckeys = append(ckeys, k)
	}
	sort.Strings(ckeys)
	for _, k := range ckeys {
		p := strings.Split(k, "|")
		h := m.confidence[k]
		var cum uint64
		for i, b := range ConfidenceBuckets {
			cum += h.counts[i]
			fmt.Fprintf(w, "geocode_confidence_bucket{precision=%q,traffic_class=%q,le=\"%g\"} %d\n", p[0], p[1], b, cum)
		}
		fmt.Fprintf(w, "geocode_confidence_bucket{precision=%q,traffic_class=%q,le=\"+Inf\"} %d\n", p[0], p[1], h.n)
		fmt.Fprintf(w, "geocode_confidence_sum{precision=%q,traffic_class=%q} %g\n", p[0], p[1], h.sum)
		fmt.Fprintf(w, "geocode_confidence_count{precision=%q,traffic_class=%q} %d\n", p[0], p[1], h.n)
	}

	fmt.Fprintln(w, "# HELP geocode_warnings_total Warnings attached to geocode answers by code and traffic class.")
	fmt.Fprintln(w, "# TYPE geocode_warnings_total counter")
	for _, k := range sortedKeys(m.warnings) {
		p := strings.Split(k, "|")
		fmt.Fprintf(w, "geocode_warnings_total{warning=%q,traffic_class=%q} %d\n", p[0], p[1], m.warnings[k])
	}

	fmt.Fprintln(w, "# HELP geocode_unmatched_total Supplied parts an answer could not match, by kind and traffic class.")
	fmt.Fprintln(w, "# TYPE geocode_unmatched_total counter")
	for _, k := range sortedKeys(m.unmatched) {
		p := strings.Split(k, "|")
		fmt.Fprintf(w, "geocode_unmatched_total{kind=%q,traffic_class=%q} %d\n", p[0], p[1], m.unmatched[k])
	}

	fmt.Fprintln(w, "# HELP geocode_fallbacks_total Answers with a pin even though a supplied part was unmatched.")
	fmt.Fprintln(w, "# TYPE geocode_fallbacks_total counter")
	for _, k := range sortedKeys(m.fallbacks) {
		fmt.Fprintf(w, "geocode_fallbacks_total{traffic_class=%q} %d\n", k, m.fallbacks[k])
	}

	fmt.Fprintln(w, "# HELP geocode_source_calls_total Source calls by source and outcome.")
	fmt.Fprintln(w, "# TYPE geocode_source_calls_total counter")
	for _, k := range sortedKeys(m.sources) {
		p := strings.Split(k, "|")
		fmt.Fprintf(w, "geocode_source_calls_total{source=%q,outcome=%q} %d\n", p[0], p[1], m.sources[k])
	}

	fmt.Fprintln(w, "# HELP geocode_source_duration_seconds Source latency by source and outcome.")
	fmt.Fprintln(w, "# TYPE geocode_source_duration_seconds histogram")
	skeys := make([]string, 0, len(m.sourceLatency))
	for k := range m.sourceLatency {
		skeys = append(skeys, k)
	}
	sort.Strings(skeys)
	for _, k := range skeys {
		p := strings.Split(k, "|")
		h := m.sourceLatency[k]
		var cum uint64
		for i, b := range Buckets {
			cum += h.counts[i]
			fmt.Fprintf(w, "geocode_source_duration_seconds_bucket{source=%q,outcome=%q,le=\"%g\"} %d\n", p[0], p[1], b, cum)
		}
		fmt.Fprintf(w, "geocode_source_duration_seconds_bucket{source=%q,outcome=%q,le=\"+Inf\"} %d\n", p[0], p[1], h.n)
		fmt.Fprintf(w, "geocode_source_duration_seconds_sum{source=%q,outcome=%q} %g\n", p[0], p[1], h.sum)
		fmt.Fprintf(w, "geocode_source_duration_seconds_count{source=%q,outcome=%q} %d\n", p[0], p[1], h.n)
	}

	if m.dbPoolSet {
		fmt.Fprintln(w, "# HELP geocode_db_pool_open_connections Open database connections.")
		fmt.Fprintln(w, "# TYPE geocode_db_pool_open_connections gauge")
		fmt.Fprintf(w, "geocode_db_pool_open_connections %d\n", m.dbPool.OpenConnections)
		fmt.Fprintln(w, "# HELP geocode_db_pool_in_use_connections Database connections in use.")
		fmt.Fprintln(w, "# TYPE geocode_db_pool_in_use_connections gauge")
		fmt.Fprintf(w, "geocode_db_pool_in_use_connections %d\n", m.dbPool.InUse)
		fmt.Fprintln(w, "# HELP geocode_db_pool_idle_connections Idle database connections.")
		fmt.Fprintln(w, "# TYPE geocode_db_pool_idle_connections gauge")
		fmt.Fprintf(w, "geocode_db_pool_idle_connections %d\n", m.dbPool.Idle)
		fmt.Fprintln(w, "# HELP geocode_db_pool_max_open_connections Maximum open database connections.")
		fmt.Fprintln(w, "# TYPE geocode_db_pool_max_open_connections gauge")
		fmt.Fprintf(w, "geocode_db_pool_max_open_connections %d\n", m.dbPool.MaxOpenConnections)
		fmt.Fprintln(w, "# HELP geocode_db_pool_wait_total Times a request waited for a database connection.")
		fmt.Fprintln(w, "# TYPE geocode_db_pool_wait_total counter")
		fmt.Fprintf(w, "geocode_db_pool_wait_total %d\n", m.dbPool.WaitCount)
		fmt.Fprintln(w, "# HELP geocode_db_pool_wait_seconds_total Total time spent waiting for a database connection.")
		fmt.Fprintln(w, "# TYPE geocode_db_pool_wait_seconds_total counter")
		fmt.Fprintf(w, "geocode_db_pool_wait_seconds_total %g\n", m.dbPool.WaitDuration.Seconds())
	}

	fmt.Fprintln(w, "# HELP geocode_request_log_dropped_total Request-log rows dropped because the queue was full.")
	fmt.Fprintln(w, "# TYPE geocode_request_log_dropped_total counter")
	fmt.Fprintf(w, "geocode_request_log_dropped_total %d\n", m.logDropped.Load())
}

func sortedKeys(m map[string]uint64) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
