package collector

import (
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/AthennaMind/opnsense-exporter/internal/options"
	"github.com/AthennaMind/opnsense-exporter/opnsense"
	"github.com/prometheus/client_golang/prometheus"
)

// FuzzCounterCollectors serves any bytes as the API response to the four
// counter collectors. A collector may report an error for a response it
// cannot decode, but it must never panic, never break the registry and
// never export a negative, non-finite or underflowed value.
//
//	go test ./internal/collector -run '^$' -fuzz '^FuzzCounterCollectors$' -fuzztime 2m
func FuzzCounterCollectors(f *testing.F) {
	var payload atomic.Pointer[[]byte]
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(*payload.Load())
	}))
	f.Cleanup(server.Close)

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	client, err := opnsense.NewClient(options.OPNSenseConfig{
		Protocol: "http",
		Host:     strings.TrimPrefix(server.URL, "http://"),
	}, "test", log)
	if err != nil {
		f.Fatal(err)
	}
	newCollectors := []func() CollectorInstance{
		func() CollectorInstance { return &protocolCollector{subsystem: ProtocolSubsystem} },
		func() CollectorInstance { return &interfacesCollector{subsystem: InterfacesSubsystem} },
		func() CollectorInstance { return &firewallCollector{subsystem: FirewallSubsystem} },
		func() CollectorInstance { return &ipsecCollector{subsystem: IPsecSubsystem} },
	}

	for _, seed := range []string{
		`{"statistics": {"tcp": {"sent-packets": 1}, "udp": {"delivered-packets": 1.8446744073679895e+19}}}`,
		`{"statistics": {"udp": [1]}}`,
		`{"interfaces": {"lan": {"name": "LAN", "mtu": "1500", "bytes received": "N/A", "bytes transmitted": 7}}}`,
		`{"interfaces": {"all": {"in4_pass_packets": 2673891386856, "out4_pass_packets": {}}}}`,
		`{"rows": [{"name": "con1", "ikeid": "con1", "bytes-in": 2972631254, "bytes-out": -1, "packets-in": "x",
			"spi-in": "c1", "spi-out": "c2", "install-time": "30", "rekey-time": "", "life-time": "3600"}]}`,
		`{"rows": [{"name": "a"}, {"name": "a"}]}`,
		`null`, `[]`, `{}`, `"x"`, ``, `{"interfaces": null}`, `{"interfaces": {"lan": null}}`,
	} {
		for i := range newCollectors {
			f.Add(uint8(i), []byte(seed))
		}
	}

	f.Fuzz(func(t *testing.T, which uint8, data []byte) {
		payload.Store(&data)
		collector := newCollectors[int(which)%len(newCollectors)]()
		collector.Register(namespace, "firewall-a", log)
		adapter := &resourceUsageTestCollector{CollectorInstance: collector, client: &client}
		registry := prometheus.NewPedanticRegistry()
		registry.MustRegister(adapter)

		// A response that repeats a row repeats a label set. The registry
		// rejects the second series, and newMetricsHandler in main.go logs
		// it and serves the rest. Any other gather error is a bug.
		families, err := registry.Gather()
		if errs, ok := err.(prometheus.MultiError); ok {
			for _, e := range errs {
				if !strings.Contains(e.Error(), "collected before with the same name and label values") {
					t.Fatalf("%s: gather failed for %q: %v", collector.Name(), data, e)
				}
			}
		} else if err != nil {
			t.Fatalf("%s: gather failed for %q: %v", collector.Name(), data, err)
		}
		for _, family := range families {
			for _, m := range family.Metric {
				v := m.GetGauge().GetValue()
				if m.Counter != nil {
					v = m.GetCounter().GetValue()
				}
				if math.IsNaN(v) || math.IsInf(v, 0) {
					t.Fatalf("%s = %v for %q", family.GetName(), v, data)
				}
				// IPsec times come from strconv.Atoi and can be negative.
				if collector.Name() != IPsecSubsystem && (v < 0 || v >= 1<<63) {
					t.Fatalf("%s = %v for %q", family.GetName(), v, data)
				}
			}
		}
	})
}
