package opnsense

import (
	"encoding/json"
	"testing"
)

func TestCounter(t *testing.T) {
	// The exact value a float above 2^63 converts to is not interesting; what
	// matters is that it decodes at all and stays a huge, positive counter.
	const huge = counter(1 << 63)
	tests := []struct {
		name string
		in   string
		want counter
		min  counter
	}{
		{name: "bare number", in: `86400`, want: 86400},
		{name: "zero", in: `0`, want: 0},
		{name: "quoted number", in: `"86400"`, want: 86400},
		{name: "null", in: `null`, want: 0},
		{name: "empty string", in: `""`, want: 0},
		// A FreeBSD counter that underflowed reaches the API as a float in
		// exponent form, and encoding/json refuses that for every integer
		// type; it is the shape that used to fail the whole collector.
		{name: "underflowed counter", in: `1.8446744073679895e+19`, min: huge},
		{name: "quoted exponent", in: `"1.8446744073679895e+19"`, min: huge},
		{name: "above the maximum", in: `1e30`, want: counter(1<<64 - 1)},
		{name: "negative", in: `-5`, want: 0},
		{name: "not a number", in: `"N/A"`, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c counter
			if err := json.Unmarshal([]byte(tt.in), &c); err != nil {
				t.Fatalf("unexpected error for %q: %v", tt.in, err)
			}
			if tt.min != 0 {
				if c < tt.min {
					t.Errorf("counter(%q) = %d, want at least %d", tt.in, c, tt.min)
				}
				return
			}
			if c != tt.want {
				t.Errorf("counter(%q) = %d, want %d", tt.in, c, tt.want)
			}
		})
	}
}

// A udp.delivered-packets that went negative on the box comes back near 2^64 in
// exponent form. One such counter used to fail the unmarshal, which took the
// whole protocol collector down on every scrape; it must decode, and the rest
// of the counters must survive beside it.
func TestFetchProtocolStatisticsToleratesAnUnderflowedCounter(t *testing.T) {
	const path = "/api/diagnostics/interface/get_protocol_statistics"
	payload := `{"statistics": {
		"tcp": {"sent-packets": 10, "received-packets": 20,
		        "TCP connection count by state": {"ESTABLISHED": 3}},
		"udp": {"delivered-packets": 1.8446744073679895e+19, "output-packets": 5, "received-datagrams": 7}
	}}`
	client := newTestClient(t, path, 200, payload)

	stats, apiErr := client.FetchProtocolStatistics()
	if apiErr != nil {
		t.Fatalf("unexpected error: %v", apiErr)
	}

	if stats.UDPDeliveredPackets < 1<<63 {
		t.Errorf("UDPDeliveredPackets = %d, want a value near 2^64", stats.UDPDeliveredPackets)
	}
	if stats.UDPOutputPackets != 5 {
		t.Errorf("UDPOutputPackets = %d, want 5", stats.UDPOutputPackets)
	}
	if stats.UDPReceivedDatagrams != 7 {
		t.Errorf("UDPReceivedDatagrams = %d, want 7", stats.UDPReceivedDatagrams)
	}
	if stats.TCPSentPackets != 10 || stats.TCPReceivedPackets != 20 {
		t.Errorf("TCP counters = %d/%d, want 10/20", stats.TCPSentPackets, stats.TCPReceivedPackets)
	}
	if got := stats.TCPConnectionCountByState["ESTABLISHED"]; got != 3 {
		t.Errorf("ESTABLISHED = %d, want 3", got)
	}
}
