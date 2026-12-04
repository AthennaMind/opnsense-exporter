package opnsense

import (
	"log/slog"
	"os"
	"strings"
	"testing"
)

const protocolStatisticsPath = "/api/diagnostics/interface/get_protocol_statistics"

// protocolStatisticsFixture is a full response captured from OPNsense
// 26.7.9, including the sections the exporter does not publish.
func protocolStatisticsFixture(t testing.TB) string {
	t.Helper()
	b, err := os.ReadFile("testdata/protocol_statistics_26.7.9.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestFetchProtocolStatisticsLive(t *testing.T) {
	rec := &logRecorder{}
	client := newTestClientWithLogger(t, protocolStatisticsPath, 200, protocolStatisticsFixture(t), slog.New(rec))

	stats, err := client.FetchProtocolStatistics()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for name, tc := range map[string]struct {
		got  Counter
		want uint64
	}{
		"TCPSentPackets":      {stats.TCPSentPackets, 34909908},
		"TCPReceivedPackets":  {stats.TCPReceivedPackets, 32354028},
		"LISTEN":              {stats.TCPConnectionCountByState["LISTEN"], 70},
		"ESTABLISHED":         {stats.TCPConnectionCountByState["ESTABLISHED"], 8},
		"UDPDeliveredPackets": {stats.UDPDeliveredPackets, 17316711},
		"UDPOutputPackets":    {stats.UDPOutputPackets, 19916395},
		"UDP NO_SOCKET":       {stats.UDPDroppedByReason["NO_SOCKET"], 97581},
		"ICMPCalls":           {stats.ICMPCalls, 88},
		"ARPReceivedRequests": {stats.ARPReceivedRequests, 679427},
	} {
		if !tc.got.OK || tc.got.Value != tc.want {
			t.Errorf("%s = %+v, want %d", name, tc.got, tc.want)
		}
	}
	if len(stats.TCPConnectionCountByState) != 11 || len(stats.ICMPDroppedByReason) != 6 || len(stats.UDPDroppedByReason) != 7 {
		t.Errorf("map sizes = %d/%d/%d, want 11/6/7", len(stats.TCPConnectionCountByState), len(stats.ICMPDroppedByReason), len(stats.UDPDroppedByReason))
	}
	if warns := rec.at(slog.LevelWarn); len(warns) != 0 {
		t.Errorf("unexpected warnings: %+v", warns)
	}
}

// A counter that went below zero reaches the API near 2^64, and PHP sends
// it in exponent form. Before the fix one such value failed the whole
// decode, so every protocol metric was lost on every scrape (#112). Now
// only that counter is left out, and the sections the exporter does not
// publish cannot break the decode at all.
func TestFetchProtocolStatisticsUnderflowedCounter(t *testing.T) {
	const payload = `{"statistics": {
		"tcp": {"sent-packets": 2972631254, "received-packets": "20",
		        "TCP connection count by state": {"ESTABLISHED": 3}},
		"udp": {"delivered-packets": 1.8446744073679895e+19, "output-packets": 5,
		        "received-datagrams": 7, "dropped-no-socket": 9},
		"icmp": {"icmp-calls": 1.8446744073679895e+19, "sent-packets": 11,
		         "dropped-bad-code": 2, "icmp-address-responses": 1},
		"pfsync": {"input-histogram": {"not": "a list"}},
		"ip6": "unexpected",
		"arp": {"sent-requests": 4, "received-requests": 6}
	}}`
	rec := &logRecorder{}
	client := newTestClientWithLogger(t, protocolStatisticsPath, 200, payload, slog.New(rec))

	stats, err := client.FetchProtocolStatistics()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.UDPDeliveredPackets.OK || stats.ICMPCalls.OK {
		t.Errorf("underflowed counters kept: %+v %+v", stats.UDPDeliveredPackets, stats.ICMPCalls)
	}
	for name, tc := range map[string]struct {
		got  Counter
		want uint64
	}{
		"TCPSentPackets":       {stats.TCPSentPackets, 2972631254},
		"TCPReceivedPackets":   {stats.TCPReceivedPackets, 20},
		"ESTABLISHED":          {stats.TCPConnectionCountByState["ESTABLISHED"], 3},
		"TIME_WAIT (absent)":   {stats.TCPConnectionCountByState["TIME_WAIT"], 0},
		"UDPOutputPackets":     {stats.UDPOutputPackets, 5},
		"UDPReceivedDatagrams": {stats.UDPReceivedDatagrams, 7},
		"UDP NO_SOCKET":        {stats.UDPDroppedByReason["NO_SOCKET"], 9},
		"ICMPSentPackets":      {stats.ICMPSentPackets, 11},
		"ICMP BAD_CODE":        {stats.ICMPDroppedByReason["BAD_CODE"], 2},
		"ARPSentRequests":      {stats.ARPSentRequests, 4},
		"ARPReceivedRequests":  {stats.ARPReceivedRequests, 6},
	} {
		if !tc.got.OK || tc.got.Value != tc.want {
			t.Errorf("%s = %+v, want %d", name, tc.got, tc.want)
		}
	}
	if warns := rec.at(slog.LevelWarn); len(warns) != 0 {
		t.Errorf("an underflow is expected and must not warn: %+v", warns)
	}
	if debugs := rec.with(slog.LevelDebug, "ignoring underflowed counter"); len(debugs) != 2 {
		t.Errorf("got %d underflow records, want one per underflowed counter", len(debugs))
	}
}

// A value that is not a number at all costs only its own series. It is
// logged as a warning with the field, so the change can be found.
func TestFetchProtocolStatisticsMalformedCounter(t *testing.T) {
	const payload = `{"statistics": {"udp": {"delivered-packets": "N/A", "output-packets": 5},
		"tcp": {"sent-packets": {"value": 1}, "received-packets": 20}}}`
	rec := &logRecorder{}
	client := newTestClientWithLogger(t, protocolStatisticsPath, 200, payload, slog.New(rec))

	stats, err := client.FetchProtocolStatistics()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.UDPDeliveredPackets.OK || stats.TCPSentPackets.OK {
		t.Errorf("malformed counters kept: %+v %+v", stats.UDPDeliveredPackets, stats.TCPSentPackets)
	}
	if !stats.UDPOutputPackets.OK || stats.UDPOutputPackets.Value != 5 || !stats.TCPReceivedPackets.OK || stats.TCPReceivedPackets.Value != 20 {
		t.Errorf("neighbours = %+v %+v, want 5 and 20", stats.UDPOutputPackets, stats.TCPReceivedPackets)
	}
	warns := rec.at(slog.LevelWarn)
	if len(warns) != 2 {
		t.Fatalf("got %d warnings, want 2: %+v", len(warns), warns)
	}
	fields := warns[0].attrs["field"] + " " + warns[1].attrs["field"]
	for _, want := range []string{"statistics.udp.delivered-packets", "statistics.tcp.sent-packets"} {
		if !strings.Contains(fields, want) {
			t.Errorf("warnings %v do not name %s", fields, want)
		}
	}
}

// A section that changes type is a change of the response itself, not a
// single odd value. That still fails the call, so the collector reports
// an error instead of exporting a partial picture.
func TestFetchProtocolStatisticsChangedSection(t *testing.T) {
	const payload = `{"statistics": {"udp": [1, 2, 3], "tcp": {"sent-packets": 1}}}`
	client := newTestClient(t, protocolStatisticsPath, 200, payload)

	if _, err := client.FetchProtocolStatistics(); err == nil {
		t.Fatal("expected an error for a section that is not an object")
	}
}
