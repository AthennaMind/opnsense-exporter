package collector

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/AthennaMind/opnsense-exporter/internal/options"
	"github.com/AthennaMind/opnsense-exporter/opnsense"
	"github.com/prometheus/client_golang/prometheus"
)

func TestSystemResourceCollectors(t *testing.T) {
	for _, tc := range []struct {
		name      string
		collector CollectorInstance
		path      string
		payload   string
		bad       string
		want      []string
	}{
		{
			name:      "memory",
			collector: &memoryCollector{},
			path:      "/api/diagnostics/system/system_resources",
			payload:   `{"memory":{"total":"17057345536","used":2648199402,"arc":"1366494928"}}`,
			bad:       `{"memory":{"used":"N/A"}}`,
			want: []string{
				"opnsense_memory_arc_bytes{} 1.366494928e+09",
				"opnsense_memory_total_bytes{} 1.7057345536e+10",
				"opnsense_memory_used_bytes{} 2.648199402e+09",
			},
		},
		{
			name:      "memory without arc",
			collector: &memoryCollector{},
			path:      "/api/diagnostics/system/system_resources",
			payload:   `{"memory":{"total":"1024","used":512}}`,
			bad:       `[]`,
			want: []string{
				"opnsense_memory_total_bytes{} 1024",
				"opnsense_memory_used_bytes{} 512",
			},
		},
		{
			name:      "swap",
			collector: &swapCollector{},
			path:      "/api/diagnostics/system/system_swap",
			payload:   `{"swap":[{"device":"/dev/ada0p2","total":"2097152","used":"1"}]}`,
			bad:       `null`,
			want: []string{
				"opnsense_swap_total_bytes{device=/dev/ada0p2} 2.147483648e+09",
				"opnsense_swap_used_bytes{device=/dev/ada0p2} 1024",
			},
		},
		{
			name:      "disk",
			collector: &diskCollector{},
			path:      "/api/diagnostics/system/system_disk",
			payload:   `{"devices":[{"device":"zroot/ROOT/default","type":"zfs","total_bytes":1000,"used_bytes":400,"available_bytes":600,"mountpoint":"/"}]}`,
			bad:       `{"devices":[{"device":"zroot/ROOT/default","type":"zfs","blocks":"457G","used":"1.6G","available":"456G","mountpoint":"/"}]}`,
			want: []string{
				"opnsense_disk_available_bytes{device=zroot/ROOT/default,mountpoint=/,type=zfs} 600",
				"opnsense_disk_total_bytes{device=zroot/ROOT/default,mountpoint=/,type=zfs} 1000",
				"opnsense_disk_used_bytes{device=zroot/ROOT/default,mountpoint=/,type=zfs} 400",
			},
		},
		{
			name:      "system",
			collector: &systemCollector{},
			path:      "/api/diagnostics/system/system_time",
			payload:   `{"uptime":"1 day, 00:00:05","loadavg":"0.38, 0.22, 0.18"}`,
			bad:       `{"uptime":"1 day, 00:00:05","loadavg":"N/A"}`,
			want: []string{
				"opnsense_system_load15{} 0.18",
				"opnsense_system_load1{} 0.38",
				"opnsense_system_load5{} 0.22",
				"opnsense_system_uptime_seconds{} 86405",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Scrape 1 succeeds, scrape 2 gets a 403, scrape 3 a bad
			// payload, scrape 4 succeeds again.
			responses := []struct {
				status  int
				payload string
			}{
				{http.StatusOK, tc.payload},
				{http.StatusForbidden, `{"message":"Forbidden"}`},
				{http.StatusOK, tc.bad},
				{http.StatusOK, tc.payload},
			}
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tc.path || requests >= len(responses) {
					t.Errorf("unexpected request: %s", r.URL.Path)
					http.NotFound(w, r)
					return
				}
				response := responses[requests]
				requests++
				w.WriteHeader(response.status)
				_, _ = io.WriteString(w, response.payload)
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
			tc.collector.Register(namespace, "firewall-a", log)
			adapter := &resourceUsageTestCollector{CollectorInstance: tc.collector, client: &client}
			registry := prometheus.NewPedanticRegistry()
			registry.MustRegister(adapter)
			for scrape := range responses {
				families, err := registry.Gather()
				if err != nil {
					t.Fatal(err)
				}
				if scrape == 1 || scrape == 2 {
					if adapter.err == nil || len(families) != 0 {
						t.Fatalf("scrape %d: failed scrape must return error without stale or zero metrics: err=%v metrics=%v", scrape, adapter.err, families)
					}
					continue
				}
				if adapter.err != nil {
					t.Fatal(adapter.err)
				}
				// Flatten each series to "name{label=value,...} value",
				// leaving out the instance label which every series has.
				var got []string
				for _, family := range families {
					if family.GetType().String() != "GAUGE" {
						t.Errorf("%s: want gauge, got %s", family.GetName(), family.GetType())
					}
					for _, m := range family.Metric {
						var labels []string
						instance := ""
						for _, l := range m.Label {
							if l.GetName() == instanceLabelName {
								instance = l.GetValue()
								continue
							}
							labels = append(labels, l.GetName()+"="+l.GetValue())
						}
						if instance != "firewall-a" {
							t.Errorf("%s: missing instance label: %v", family.GetName(), m.Label)
						}
						got = append(got, fmt.Sprintf("%s{%s} %g", family.GetName(), strings.Join(labels, ","), m.GetGauge().GetValue()))
					}
				}
				sort.Strings(got)
				if strings.Join(got, "\n") != strings.Join(tc.want, "\n") {
					t.Errorf("scrape %d:\ngot:\n%s\nwant:\n%s", scrape, strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
				}
			}
		})
	}
}

func TestDisableSystemResourceCollectors(t *testing.T) {
	collector := &Collector{collectors: []CollectorInstance{
		&memoryCollector{},
		&swapCollector{},
		&diskCollector{},
		&systemCollector{},
		&mbufCollector{},
	}}
	for _, disable := range []Option{
		WithoutMemoryCollector(),
		WithoutSwapCollector(),
		WithoutDiskCollector(),
		WithoutSystemCollector(),
	} {
		if err := disable(collector); err != nil {
			t.Fatal(err)
		}
	}
	if len(collector.collectors) != 1 || collector.collectors[0].Name() != MbufSubsystem {
		t.Fatalf("disabling system resource collectors must keep the others, left %d", len(collector.collectors))
	}
}
