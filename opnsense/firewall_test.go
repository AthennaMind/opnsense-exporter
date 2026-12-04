package opnsense

import (
	"log/slog"
	"testing"
)

// pf packet counters pass 2^31 on any busy firewall, which broke the
// collector on the 32-bit arm/v6 image (#80). The payload shape is from
// OPNsense 26.7.9. An odd value costs only its own series.
func TestFetchPFStatsByInterfaceCounters(t *testing.T) {
	const payload = `{"interfaces": {"all": {
		"cleared": "2026-11-19T05:45:11", "references": "sixteen",
		"in4_pass_packets": 2673891386856, "in4_pass_bytes": 1,
		"in4_block_packets": "2972631254",
		"out4_pass_packets": 1.8446744073679895e+19, "out4_block_packets": 0,
		"in6_pass_packets": 5, "in6_block_packets": null,
		"out6_pass_packets": [7], "out6_block_packets": 8
	}}}`
	rec := &logRecorder{}
	client := newTestClientWithLogger(t, "/api/diagnostics/firewall/pf_statistics/interfaces", 200, payload, slog.New(rec))

	data, err := client.FetchPFStatsByInterface()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(data.Interfaces) != 1 || data.Interfaces[0].InterfaceName != "all" {
		t.Fatalf("interfaces = %+v, want one named all", data.Interfaces)
	}
	stat := data.Interfaces[0]
	for name, tc := range map[string]struct {
		got  Counter
		want Counter
	}{
		"In4PassPackets":   {stat.In4PassPackets, Counter{2673891386856, true}},
		"In4BlockPackets":  {stat.In4BlockPackets, Counter{2972631254, true}},
		"Out4PassPackets":  {stat.Out4PassPackets, Counter{}},
		"Out4BlockPackets": {stat.Out4BlockPackets, Counter{0, true}},
		"In6PassPackets":   {stat.In6PassPackets, Counter{5, true}},
		"In6BlockPackets":  {stat.In6BlockPackets, Counter{0, true}},
		"Out6PassPackets":  {stat.Out6PassPackets, Counter{}},
		"Out6BlockPackets": {stat.Out6BlockPackets, Counter{8, true}},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %+v, want %+v", name, tc.got, tc.want)
		}
	}
	warns := rec.at(slog.LevelWarn)
	if len(warns) != 1 || warns[0].attrs["field"] != "interfaces.all.out6_pass_packets" {
		t.Errorf("warnings = %+v, want one for interfaces.all.out6_pass_packets", warns)
	}
}
