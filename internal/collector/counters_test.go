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

func TestSendCounter(t *testing.T) {
	desc := prometheus.NewDesc("test_counter_total", "test", nil, nil)
	for _, tc := range []struct {
		counter opnsense.Counter
		sent    bool
	}{
		{opnsense.Counter{OK: true}, true},
		{opnsense.Counter{Value: 2972631254, OK: true}, true},
		{opnsense.Counter{}, false},
		{opnsense.Counter{Value: 5}, false},
	} {
		ch := make(chan prometheus.Metric, 1)
		sendCounter(ch, desc, prometheus.CounterValue, tc.counter)
		if got := len(ch) == 1; got != tc.sent {
			t.Errorf("sendCounter(%+v) sent = %v, want %v", tc.counter, got, tc.sent)
		}
	}
}

// gatherCollector serves payload on every path, runs one collector
// through a pedantic registry and returns the gathered values by metric
// name and the collector error.
func gatherCollector(t *testing.T, collector CollectorInstance, payload string) (map[string][]float64, *opnsense.APICallError) {
	t.Helper()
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
	collector.Register(namespace, "firewall-a", log)
	adapter := &resourceUsageTestCollector{CollectorInstance: collector, client: &client}
	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(adapter)

	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]float64{}
	for _, family := range families {
		for _, m := range family.Metric {
			v := m.GetGauge().GetValue()
			if m.Counter != nil {
				v = m.GetCounter().GetValue()
			}
			got[family.GetName()] = append(got[family.GetName()], v)
		}
	}
	return got, adapter.err
}

// The #112 payload plus a malformed value. The protocol collector must not
// fail. It drops the underflowed and the malformed series and exports the
// rest.
func TestProtocolCollectorSkipsUnusableCounters(t *testing.T) {
	const payload = `{"statistics": {
		"tcp": {"sent-packets": 2972631254, "received-packets": "N/A",
		        "TCP connection count by state": {"ESTABLISHED": 3}},
		"udp": {"delivered-packets": 1.8446744073679895e+19, "output-packets": 5, "received-datagrams": 7},
		"icmp": {"icmp-calls": 8, "sent-packets": 9},
		"arp": {"sent-requests": 4, "received-requests": 6}
	}}`
	got, err := gatherCollector(t, &protocolCollector{subsystem: ProtocolSubsystem}, payload)
	if err != nil {
		t.Fatalf("collector failed: %v", err)
	}
	for _, name := range []string{"opnsense_protocol_udp_delivered_packets_total", "opnsense_protocol_tcp_received_packets_total"} {
		if v, ok := got[name]; ok {
			t.Errorf("unusable %s exported as %v", name, v)
		}
	}
	for name, want := range map[string]float64{
		"opnsense_protocol_tcp_sent_packets_total":       2972631254,
		"opnsense_protocol_udp_output_packets_total":     5,
		"opnsense_protocol_udp_received_datagrams_total": 7,
		"opnsense_protocol_icmp_calls_total":             8,
		"opnsense_protocol_arp_sent_requests_total":      4,
	} {
		if v := got[name]; len(v) != 1 || v[0] != want {
			t.Errorf("%s = %v, want %v", name, v, want)
		}
	}
	if n := len(got["opnsense_protocol_tcp_connection_count_by_state"]); n != 11 {
		t.Errorf("got %d TCP state series, want 11", n)
	}
}

// One unusable interface counter must not cost the collector. The other
// series of the same interface are still exported.
func TestInterfacesCollectorSkipsUnusableCounters(t *testing.T) {
	const payload = `{"interfaces": {"lan": {"name": "LAN", "device": "igc1", "type": "Ethernet",
		"mtu": "1500", "bytes received": "2972631254", "bytes transmitted": "1.8446744073679895e+19",
		"multicasts received": "N/A", "multicasts transmitted": "4",
		"input errors": "0", "output errors": "0", "collisions": "0"}}}`
	got, err := gatherCollector(t, &interfacesCollector{subsystem: InterfacesSubsystem}, payload)
	if err != nil {
		t.Fatalf("collector failed: %v", err)
	}
	for _, name := range []string{"opnsense_interfaces_transmitted_bytes_total", "opnsense_interfaces_received_multicasts_total"} {
		if v, ok := got[name]; ok {
			t.Errorf("unusable %s exported as %v", name, v)
		}
	}
	for name, want := range map[string]float64{
		"opnsense_interfaces_mtu_bytes":                    1500,
		"opnsense_interfaces_received_bytes_total":         2972631254,
		"opnsense_interfaces_transmitted_multicasts_total": 4,
	} {
		if v := got[name]; len(v) != 1 || v[0] != want {
			t.Errorf("%s = %v, want %v", name, v, want)
		}
	}
}

func TestFirewallCollectorSkipsUnusableCounters(t *testing.T) {
	const payload = `{"interfaces": {"all": {"in4_pass_packets": 2673891386856, "in4_block_packets": "N/A",
		"out4_pass_packets": 1.8446744073679895e+19, "out4_block_packets": 0,
		"in6_pass_packets": 5, "in6_block_packets": 6, "out6_pass_packets": 7, "out6_block_packets": 8}}}`
	got, err := gatherCollector(t, &firewallCollector{subsystem: FirewallSubsystem}, payload)
	if err != nil {
		t.Fatalf("collector failed: %v", err)
	}
	total := 0
	for name, values := range got {
		if strings.HasPrefix(name, "opnsense_firewall_") {
			total += len(values)
		}
	}
	if total != 6 {
		t.Errorf("got %d firewall series, want 6 of 8", total)
	}
	if v := got["opnsense_firewall_in_ipv4_pass_packets"]; len(v) != 1 || v[0] != 2673891386856 {
		t.Errorf("in_ipv4_pass_packets = %v, want 2673891386856", v)
	}
}
