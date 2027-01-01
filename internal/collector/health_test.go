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

type healthTestCollector struct {
	*Collector
	err error
}

func (c *healthTestCollector) Describe(ch chan<- *prometheus.Desc) {
	c.isUp.Describe(ch)
	c.firewallHealthStatus.Describe(ch)
}

func (c *healthTestCollector) Collect(ch chan<- prometheus.Metric) {
	c.err = c.collectHealthMetrics(ch)
}

func TestCollectHealthMetrics(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		payload string
		wantErr bool
		want    map[string]float64
	}{
		{
			name:    "nothing to report",
			status:  http.StatusOK,
			payload: `{"metadata":{"system":{"status":2},"subsystems":[]}}`,
			want:    map[string]float64{"up": 1, "firewall_status": 1},
		},
		{
			name:    "firewall error",
			status:  http.StatusOK,
			payload: `{"metadata":{"system":{"status":"ERROR"},"subsystems":[]},"subsystems":{"firewall":{"statusCode":-1,"status":"ERROR"}}}`,
			want:    map[string]float64{"up": 0, "firewall_status": 0},
		},
		{
			name:    "error in another subsystem",
			status:  http.StatusOK,
			payload: `{"metadata":{"system":{"status":"ERROR"},"subsystems":[]},"subsystems":{"crashreporter":{"statusCode":-1,"status":"ERROR"}}}`,
			want:    map[string]float64{"up": 0, "firewall_status": 1},
		},
		{
			name:    "status call fails",
			status:  http.StatusForbidden,
			payload: `{"message":"Forbidden"}`,
			wantErr: true,
			want:    map[string]float64{"up": 0},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.payload)
			}))
			defer server.Close()

			client, err := opnsense.NewClient(options.OPNSenseConfig{
				Protocol: "http",
				Host:     strings.TrimPrefix(server.URL, "http://"),
			}, "test", slog.New(slog.NewTextHandler(io.Discard, nil)))
			if err != nil {
				t.Fatal(err)
			}

			collector := &healthTestCollector{Collector: &Collector{
				Client:               &client,
				isUp:                 prometheus.NewGauge(prometheus.GaugeOpts{Name: "up"}),
				firewallHealthStatus: prometheus.NewGauge(prometheus.GaugeOpts{Name: "firewall_status"}),
			}}
			registry := prometheus.NewPedanticRegistry()
			registry.MustRegister(collector)

			families, err := registry.Gather()
			if err != nil {
				t.Fatal(err)
			}
			if gotErr := collector.err != nil; gotErr != tc.wantErr {
				t.Errorf("collectHealthMetrics() error = %v, want error %v", collector.err, tc.wantErr)
			}
			if len(families) != len(tc.want) {
				t.Errorf("got %d metrics, want %d: %v", len(families), len(tc.want), families)
			}
			for _, family := range families {
				want, ok := tc.want[family.GetName()]
				if !ok {
					t.Errorf("unexpected metric %s", family.GetName())
					continue
				}
				if got := family.Metric[0].GetGauge().GetValue(); got != want {
					t.Errorf("%s = %v, want %v", family.GetName(), got, want)
				}
			}
		})
	}
}
