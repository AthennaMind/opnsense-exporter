package collector

import (
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AthennaMind/opnsense-exporter/internal/options"
	"github.com/AthennaMind/opnsense-exporter/opnsense"
	"github.com/prometheus/client_golang/prometheus"
)

const unboundCollectorFixture = `{
  "status": "ok",
  "data": {
    "total": {
      "num": {"queries": "100", "cachehits": "60", "cachemiss": "40", "recursivereplies": "40",
              "queries_cookie_valid": "2", "queries_cookie_client": "1"},
      "query": {"queue_time_us": {"max": "1500"}},
      "recursion": {"time": {"avg": "0.05", "median": "0.04"}}
    },
    "time": {"up": "3600"},
    "mem": {"cache": {"rrset": "1000", "message": "500"}, "mod": {"validator": "42"}, "streamwait": "0"},
    "num": {
      "query": {"type": {"A": "70", "AAAA": "30"}, "tls": {"__value__": "5", "resume": "2"}},
      "answer": {"rcode": {"NOERROR": "90", "NXDOMAIN": "10", "nodata": "20"}, "secure": "8", "bogus": "1"}
    },
    "msg": {"cache": {"count": "12", "max_collisions": "3"}},
    "histogram": [
      {"from": [0, 0], "to": [0, 1], "value": "0"},
      {"from": [0, 1], "to": [0, 65536], "value": "30"},
      {"from": [0, 65536], "to": [1, 0], "value": "10"}
    ]
  }
}`

type unboundTestCollector struct {
	CollectorInstance
	client *opnsense.Client
	err    *opnsense.APICallError
}

func (c *unboundTestCollector) Collect(ch chan<- prometheus.Metric) {
	c.err = c.Update(c.client, ch)
}

// newUnboundRegistry serves payload as the stats endpoint and registers
// the unbound collector in a pedantic registry.
func newUnboundRegistry(t *testing.T, payload string) (*prometheus.Registry, *unboundTestCollector) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/unbound/diagnostics/stats" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, payload)
	}))
	t.Cleanup(server.Close)

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	client, err := opnsense.NewClient(options.OPNSenseConfig{
		Protocol: "http",
		Host:     strings.TrimPrefix(server.URL, "http://"),
	}, "test", log)
	if err != nil {
		t.Fatal(err)
	}

	collector := &unboundDNSCollector{subsystem: UnboundDNSSubsystem}
	collector.Register(namespace, "firewall-a", log)
	adapter := &unboundTestCollector{CollectorInstance: collector, client: &client}
	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(adapter)
	return registry, adapter
}

func TestUnboundDNSCollector(t *testing.T) {
	registry, adapter := newUnboundRegistry(t, unboundCollectorFixture)
	families, gatherErr := registry.Gather()
	if gatherErr != nil {
		t.Fatal(gatherErr)
	}
	if adapter.err != nil {
		t.Fatal(adapter.err)
	}

	byName := make(map[string]int, len(families))
	for i, f := range families {
		byName[f.GetName()] = i
	}

	value := func(name string, labels map[string]string) (float64, bool) {
		i, ok := byName[name]
		if !ok {
			return 0, false
		}
	metrics:
		for _, m := range families[i].Metric {
			got := make(map[string]string, len(m.Label))
			for _, l := range m.Label {
				got[l.GetName()] = l.GetValue()
			}
			if got[instanceLabelName] != "firewall-a" {
				continue
			}
			for k, v := range labels {
				if got[k] != v {
					continue metrics
				}
			}
			if m.Counter != nil {
				return m.Counter.GetValue(), true
			}
			return m.Gauge.GetValue(), true
		}
		return 0, false
	}

	for _, tc := range []struct {
		name   string
		labels map[string]string
		want   float64
	}{
		{"opnsense_unbound_dns_uptime_seconds", nil, 3600},
		{"opnsense_unbound_dns_queries_total", nil, 100},
		{"opnsense_unbound_dns_cache_hits_total", nil, 60},
		{"opnsense_unbound_dns_cache_misses_total", nil, 40},
		{"opnsense_unbound_dns_query_queue_time_max_seconds", nil, 0.0015},
		{"opnsense_unbound_dns_recursion_time_avg_seconds", nil, 0.05},
		{"opnsense_unbound_dns_queries_tls_total", nil, 5},
		{"opnsense_unbound_dns_queries_tls_resume_total", nil, 2},
		{"opnsense_unbound_dns_answer_secure_total", nil, 8},
		{"opnsense_unbound_dns_answer_bogus_total", nil, 1},
		{"opnsense_unbound_dns_answers_nodata_total", nil, 20},
		{"opnsense_unbound_dns_memory_stream_wait_bytes", nil, 0},
		{"opnsense_unbound_dns_queries_cookie_total", map[string]string{"status": "valid"}, 2},
		{"opnsense_unbound_dns_queries_cookie_total", map[string]string{"status": "client"}, 1},
		{"opnsense_unbound_dns_query_types_total", map[string]string{"type": "A"}, 70},
		{"opnsense_unbound_dns_query_types_total", map[string]string{"type": "AAAA"}, 30},
		{"opnsense_unbound_dns_answer_rcodes_total", map[string]string{"rcode": "NOERROR"}, 90},
		{"opnsense_unbound_dns_answer_rcodes_total", map[string]string{"rcode": "NXDOMAIN"}, 10},
		{"opnsense_unbound_dns_memory_caches_bytes", map[string]string{"cache": "rrset"}, 1000},
		{"opnsense_unbound_dns_memory_modules_bytes", map[string]string{"module": "validator"}, 42},
		{"opnsense_unbound_dns_cache_entries", map[string]string{"cache": "message"}, 12},
		{"opnsense_unbound_dns_cache_max_collisions", map[string]string{"cache": "message"}, 3},
	} {
		got, ok := value(tc.name, tc.labels)
		if !ok {
			t.Errorf("%s%v missing", tc.name, tc.labels)
			continue
		}
		if got != tc.want {
			t.Errorf("%s%v = %v, want %v", tc.name, tc.labels, got, tc.want)
		}
	}

	if _, ok := value("opnsense_unbound_dns_answer_rcodes_total", map[string]string{"rcode": "nodata"}); ok {
		t.Error("nodata must not be exported as an rcode")
	}
	if _, ok := byName["opnsense_unbound_dns_queries_ipv6_total"]; ok {
		t.Error("stats absent from the response must not be exported")
	}

	histIndex, ok := byName["opnsense_unbound_dns_recursion_time_seconds"]
	if !ok {
		t.Fatal("recursion time histogram missing")
	}
	h := families[histIndex].Metric[0].GetHistogram()
	if h.GetSampleCount() != 40 {
		t.Errorf("histogram count = %d, want 40", h.GetSampleCount())
	}
	if h.GetSampleSum() != 0.05*40 {
		t.Errorf("histogram sum = %v, want %v", h.GetSampleSum(), 0.05*40)
	}
	wantCumulative := []uint64{0, 30, 40}
	if len(h.Bucket) != len(wantCumulative) {
		t.Fatalf("got %d buckets, want %d", len(h.Bucket), len(wantCumulative))
	}
	for i, b := range h.Bucket {
		if b.GetCumulativeCount() != wantCumulative[i] {
			t.Errorf("bucket %v cumulative = %d, want %d", b.GetUpperBound(), b.GetCumulativeCount(), wantCumulative[i])
		}
	}
}

func TestUnboundDNSCollectorBogusPayloads(t *testing.T) {
	const up = `"time":{"up":"1"}`
	for _, tc := range []struct {
		name      string
		payload   string
		wantErr   bool
		wantNames []string
		noNames   []string
	}{
		{name: "html login page", payload: `<html>login</html>`, wantErr: true},
		{name: "empty body", payload: ``, wantErr: true},
		{name: "data null", payload: `{"status":"ok","data":null}`, wantErr: true},
		{name: "status failed", payload: `{"status":"failed","message":"unbound not running"}`, wantErr: true},
		{name: "uptime nan", payload: `{"status":"ok","data":{"time":{"up":"nan"}}}`, wantErr: true},
		{
			name:      "nan inf negative values",
			payload:   `{"status":"ok","data":{` + up + `,"total":{"num":{"queries":"Inf","cachehits":"-inf","cachemiss":"NaN","prefetch":"-5","expired":"","recursivereplies":"3"}}}}`,
			wantNames: []string{"opnsense_unbound_dns_uptime_seconds", "opnsense_unbound_dns_recursive_replies_total"},
			noNames:   []string{"opnsense_unbound_dns_queries_total", "opnsense_unbound_dns_cache_hits_total", "opnsense_unbound_dns_cache_misses_total", "opnsense_unbound_dns_prefetches_total", "opnsense_unbound_dns_expired_replies_total"},
		},
		{
			name:      "empty and invalid utf8 family labels",
			payload:   "{\"status\":\"ok\",\"data\":{" + up + ",\"num\":{\"query\":{\"type\":{\"\":\"5\",\"\xff\xfe\":\"6\",\"A\":\"1\"}}}}}",
			wantNames: []string{"opnsense_unbound_dns_query_types_total"},
		},
		{
			name:      "broken histogram keeps other metrics",
			payload:   `{"status":"ok","data":{` + up + `,"total":{"num":{"queries":"9"},"recursion":{"time":{"avg":"0.1"}}},"histogram":[{"to":[0,1],"value":"x"}]}}`,
			wantNames: []string{"opnsense_unbound_dns_queries_total"},
			noNames:   []string{"opnsense_unbound_dns_recursion_time_seconds"},
		},
		{
			name:    "histogram without average is skipped",
			payload: `{"status":"ok","data":{` + up + `,"histogram":[{"to":[0,1],"value":"4"}]}}`,
			noNames: []string{"opnsense_unbound_dns_recursion_time_seconds"},
		},
		{
			name:    "histogram with nan average is skipped",
			payload: `{"status":"ok","data":{` + up + `,"total":{"recursion":{"time":{"avg":"nan"}}},"histogram":[{"to":[0,1],"value":"4"}]}}`,
			noNames: []string{"opnsense_unbound_dns_recursion_time_seconds", "opnsense_unbound_dns_recursion_time_avg_seconds"},
		},
		{
			name:      "duplicate histogram bounds",
			payload:   `{"status":"ok","data":{` + up + `,"total":{"recursion":{"time":{"avg":"0.1"}}},"histogram":[{"to":[0,1],"value":"1"},{"to":[0,1],"value":"2"}]}}`,
			wantNames: []string{"opnsense_unbound_dns_recursion_time_seconds"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			registry, adapter := newUnboundRegistry(t, tc.payload)
			families, gatherErr := registry.Gather()
			if gatherErr != nil {
				t.Fatalf("gather must never fail, a failed gather breaks the whole scrape: %v", gatherErr)
			}
			collectErr := adapter.err
			if tc.wantErr {
				if collectErr == nil || len(families) != 0 {
					t.Fatalf("want collector error and no metrics, got err=%v metrics=%d", collectErr, len(families))
				}
				return
			}
			if collectErr != nil {
				t.Fatalf("unexpected collector error: %v", collectErr)
			}
			got := make(map[string]bool, len(families))
			for _, f := range families {
				got[f.GetName()] = true
				for _, m := range f.Metric {
					for _, v := range []float64{m.GetCounter().GetValue(), m.GetGauge().GetValue(), m.GetHistogram().GetSampleSum()} {
						if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
							t.Errorf("%s exported bogus value %v", f.GetName(), v)
						}
					}
				}
			}
			for _, name := range tc.wantNames {
				if !got[name] {
					t.Errorf("%s missing", name)
				}
			}
			for _, name := range tc.noNames {
				if got[name] {
					t.Errorf("%s must not be exported", name)
				}
			}
		})
	}
}
