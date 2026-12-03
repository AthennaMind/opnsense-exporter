package collector

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AthennaMind/opnsense-exporter/internal/options"
	"github.com/AthennaMind/opnsense-exporter/opnsense"
	"github.com/prometheus/client_golang/prometheus"
)

// Every documented probe setting must be exported, including the
// averaging period, which was described but never sent.
func TestGatewaysCollectorProbeSettings(t *testing.T) {
	const payload = `{"rows":[{"name":"WAN_GW","monitor":"192.0.2.1","monitor_disable":"0","status":"Online",` +
		`"delay":"2.0 ms","stddev":"0.6 ms","loss":"0.0 %",` +
		`"current_latencylow":"200","current_latencyhigh":"500","current_losslow":"10","current_losshigh":"20",` +
		`"current_interval":"1","current_time_period":"60","current_loss_interval":"4","current_data_length":"1"}]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, payload)
	}))
	defer server.Close()

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	client, err := opnsense.NewClient(options.OPNSenseConfig{
		Protocol: "http",
		Host:     strings.TrimPrefix(server.URL, "http://"),
	}, "test", log)
	if err != nil {
		t.Fatal(err)
	}
	collector := &gatewaysCollector{subsystem: GatewaysSubsystem}
	collector.Register(namespace, "firewall-a", log)
	adapter := &resourceUsageTestCollector{CollectorInstance: collector, client: &client}
	registry := prometheus.NewRegistry()
	registry.MustRegister(adapter)

	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	if adapter.err != nil {
		t.Fatal(adapter.err)
	}
	got := map[string]float64{}
	for _, family := range families {
		for _, m := range family.Metric {
			got[family.GetName()] = m.GetGauge().GetValue()
		}
	}
	for name, want := range map[string]float64{
		"opnsense_gateways_rtt_low_milliseconds":   200,
		"opnsense_gateways_rtt_high_milliseconds":  500,
		"opnsense_gateways_loss_low_percentage":    10,
		"opnsense_gateways_loss_high_percentage":   20,
		"opnsense_gateways_probe_interval_seconds": 1,
		"opnsense_gateways_probe_period_seconds":   60,
		"opnsense_gateways_probe_timeout_seconds":  4,
	} {
		v, ok := got[name]
		if !ok {
			t.Errorf("%s not exported", name)
			continue
		}
		if v != want {
			t.Errorf("%s = %v, want %v", name, v, want)
		}
	}
}
