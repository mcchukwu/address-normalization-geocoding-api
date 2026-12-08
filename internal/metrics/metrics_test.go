package metrics

import (
	"database/sql"
	"strings"
	"testing"
	"time"
)

func TestExposition(t *testing.T) {
	m := New()
	m.ObserveRequest("geocode", 200, "real", 40*time.Millisecond)
	m.ObserveRequest("geocode", 200, "real", 400*time.Millisecond)
	m.ObserveRequest("geocode", 429, "real", time.Millisecond)
	m.ObserveResult("street", "real")
	m.ObserveConfidence("street", "real", 0.7)
	m.ObserveWarnings([]string{"low_confidence", "landmark_not_matched"}, "real")
	m.ObserveUnmatched([]string{"street:ikorodu road", "landmark:first bank"}, "real")
	m.ObserveFallback("real")
	m.ObserveSource("fixture", "ok")
	m.ObserveSourceDuration("fixture", "ok", 50*time.Millisecond)
	m.SetDBPool(sql.DBStats{OpenConnections: 2, InUse: 1, Idle: 1, MaxOpenConnections: 10, WaitCount: 3, WaitDuration: 250 * time.Millisecond})
	m.LogDropped()

	var b strings.Builder
	m.WritePrometheus(&b)
	out := b.String()
	for _, want := range []string{
		`geocode_http_requests_total{endpoint="geocode",status_class="2xx",traffic_class="real"} 2`,
		`geocode_http_requests_total{endpoint="geocode",status_class="4xx",traffic_class="real"} 1`,
		`geocode_http_request_duration_seconds_bucket{endpoint="geocode",traffic_class="real",le="0.05"} 2`,
		`geocode_http_request_duration_seconds_bucket{endpoint="geocode",traffic_class="real",le="0.5"} 3`,
		`geocode_http_request_duration_seconds_bucket{endpoint="geocode",traffic_class="real",le="+Inf"} 3`,
		`geocode_http_request_duration_seconds_count{endpoint="geocode",traffic_class="real"} 3`,
		`geocode_results_total{precision="street",traffic_class="real"} 1`,
		`geocode_confidence_bucket{precision="street",traffic_class="real",le="0.7"} 1`,
		`geocode_warnings_total{warning="low_confidence",traffic_class="real"} 1`,
		`geocode_warnings_total{warning="landmark_not_matched",traffic_class="real"} 1`,
		`geocode_unmatched_total{kind="street",traffic_class="real"} 1`,
		`geocode_unmatched_total{kind="landmark",traffic_class="real"} 1`,
		`geocode_fallbacks_total{traffic_class="real"} 1`,
		`geocode_source_calls_total{source="fixture",outcome="ok"} 1`,
		`geocode_source_duration_seconds_count{source="fixture",outcome="ok"} 1`,
		`geocode_db_pool_wait_total 3`,
		`geocode_request_log_dropped_total 1`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing line: %s\n---\n%s", want, out)
		}
	}
}
