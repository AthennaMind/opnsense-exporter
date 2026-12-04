package main

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

// duplicateCollector sends one good series and the same series twice, as
// a collector does when the API repeats a row.
type duplicateCollector struct {
	good, dup *prometheus.Desc
}

func (c duplicateCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.good
	ch <- c.dup
}

func (c duplicateCollector) Collect(ch chan<- prometheus.Metric) {
	ch <- prometheus.MustNewConstMetric(c.good, prometheus.GaugeValue, 1)
	ch <- prometheus.MustNewConstMetric(c.dup, prometheus.GaugeValue, 2, "lan")
	ch <- prometheus.MustNewConstMetric(c.dup, prometheus.GaugeValue, 3, "lan")
}

// One series the registry rejects must not cost the whole scrape.
func TestMetricsHandlerServesTheRestOnError(t *testing.T) {
	registry := prometheus.NewRegistry()
	registry.MustRegister(duplicateCollector{
		good: prometheus.NewDesc("test_good", "good", nil, nil),
		dup:  prometheus.NewDesc("test_dup", "dup", []string{"interface"}, nil),
	})
	var logs bytes.Buffer
	handler := newMetricsHandler(registry, slog.New(slog.NewTextHandler(&logs, nil)))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body, _ := io.ReadAll(rec.Body)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, body)
	}
	if !strings.Contains(string(body), "test_good 1") {
		t.Errorf("good series missing from scrape:\n%s", body)
	}
	if !strings.Contains(logs.String(), "level=ERROR") || !strings.Contains(logs.String(), "collected before") {
		t.Errorf("duplicate series not logged as an error: %q", logs.String())
	}
}
