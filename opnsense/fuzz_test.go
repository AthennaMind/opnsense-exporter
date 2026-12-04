package opnsense

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"testing"
)

// Run one target with, for example:
//
//	go test ./opnsense -run '^$' -fuzz '^FuzzParseCounter$' -fuzztime 2m
//
// Without -fuzz, go test runs every seed below as a normal test.

// oddValues are JSON values the API could send in place of a counter.
var oddValues = []string{
	`0`, `86400`, `"86400"`, `""`, `"  "`, `null`, `2972631254`, `"2972631254"`,
	`9223372036854775807`, `9223372036854775808`, `18446744073709551615`, `18446744073709551616`,
	`1.8446744073679895e+19`, `"1.8446744073679895e+19"`, `1e3`, `1e400`, `-0`, `-1`, `1.5`,
	`"N/A"`, `"NaN"`, `"Inf"`, `"0x10"`, `"0x1p4"`, `true`, `false`, `{}`, `{"value":1}`, `[]`, `[1]`,
	`"42"`, `"` + strings.Repeat("9", 400) + `"`,
}

// expectedCounter is what a counter must become for a JSON value: the
// decoder and the client check composed by hand.
func expectedCounter(raw []byte) (want Counter, warns bool) {
	s, err := jsonNumberText(raw)
	if err != nil {
		return Counter{}, true
	}
	if s == "" {
		return Counter{OK: true}, false
	}
	n, err := parseCounter(s)
	if err != nil {
		return Counter{}, true
	}
	if n >= counterUnderflow {
		return Counter{}, false
	}
	return Counter{Value: n, OK: true}, false
}

func FuzzParseCounter(f *testing.F) {
	for _, v := range oddValues {
		f.Add(strings.Trim(v, `"`))
	}
	f.Fuzz(func(t *testing.T, s string) {
		v, err := parseCounter(s)
		trimmed := strings.TrimSpace(s)

		// Every decimal uint64 must parse exactly.
		if n, uerr := strconv.ParseUint(trimmed, 10, 64); uerr == nil {
			if err != nil || v != n {
				t.Fatalf("parseCounter(%q) = %d, %v, want %d", s, v, err, n)
			}
			return
		}
		if err != nil {
			return
		}

		// Anything else it accepts must be a whole, non-negative, finite
		// number, and the result must be that number or saturate.
		f, ferr := strconv.ParseFloat(trimmed, 64)
		if ferr != nil && !(strings.Contains(ferr.Error(), "range") && math.IsInf(f, 1)) {
			t.Fatalf("parseCounter(%q) = %d accepted a value ParseFloat rejects: %v", s, v, ferr)
		}
		if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f != math.Trunc(f) {
			t.Fatalf("parseCounter(%q) = %d accepted %v", s, v, f)
		}
		if f >= 0x1p64 {
			if v != math.MaxUint64 {
				t.Fatalf("parseCounter(%q) = %d, want saturation", s, v)
			}
		} else if v != uint64(f) {
			t.Fatalf("parseCounter(%q) = %d, want %d", s, v, uint64(f))
		}
	})
}

func FuzzCounterRoundTrip(f *testing.F) {
	for _, n := range []uint64{0, 1, 2972631254, 1<<63 - 1, 1 << 63, 18446744073679894528, math.MaxUint64} {
		f.Add(n)
	}
	f.Fuzz(func(t *testing.T, n uint64) {
		text := strconv.FormatUint(n, 10)
		for _, raw := range []string{text, `"` + text + `"`, `" ` + text + ` "`} {
			var got flexUint64
			if err := json.Unmarshal([]byte(raw), &got); err != nil || got.invalid || got.value != n {
				t.Fatalf("flexUint64(%s) = %+v, %v, want %d", raw, got, err, n)
			}
		}

		// The form PHP sends above 2^63-1: the nearest float64.
		fl := float64(n)
		want := uint64(math.MaxUint64)
		if fl < 0x1p64 {
			want = uint64(fl)
		}
		if got, err := parseCounter(strconv.FormatFloat(fl, 'g', -1, 64)); err != nil || got != want {
			t.Fatalf("parseCounter(float %v) = %d, %v, want %d", fl, got, err, want)
		}

		c := &Client{log: slog.New(slog.NewTextHandler(io.Discard, nil))}
		counter := c.counter("api/test", "x", flexUint64{value: n})
		if counter.OK != (n < counterUnderflow) || (counter.OK && counter.Value != n) {
			t.Fatalf("counter(%d) = %+v", n, counter)
		}
	})
}

func FuzzFlexUint64(f *testing.F) {
	for _, v := range oddValues {
		f.Add([]byte(v))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		if !json.Valid(raw) {
			return
		}
		// Whatever the counter holds, the decode must succeed and the
		// neighbours must survive.
		var obj struct {
			A flexUint64 `json:"a"`
			B flexUint64 `json:"b"`
		}
		doc := append(append([]byte(`{"a":`), raw...), []byte(`,"b":7}`)...)
		if err := json.Unmarshal(doc, &obj); err != nil {
			t.Fatalf("decode failed for %s: %v", raw, err)
		}
		var list []flexUint64
		if err := json.Unmarshal(append(append([]byte(`[`), raw...), []byte(`,7]`)...), &list); err != nil {
			t.Fatalf("decode as list element failed for %s: %v", raw, err)
		}
		if obj.B != (flexUint64{value: 7}) || len(list) != 2 || list[1] != (flexUint64{value: 7}) {
			t.Fatalf("neighbour lost for %s: %+v %+v", raw, obj.B, list)
		}
		if obj.A != list[0] {
			t.Fatalf("object and list decode differ for %s: %+v %+v", raw, obj.A, list[0])
		}
		if obj.A.invalid && obj.A.raw == "" {
			t.Fatalf("invalid without raw text for %s", raw)
		}

		rec := &logRecorder{}
		c := &Client{log: slog.New(rec)}
		got := c.counter("api/test", "a", obj.A)
		want, warns := expectedCounter(bytes.TrimSpace(raw))
		if got != want {
			t.Fatalf("counter(%s) = %+v, want %+v", raw, got, want)
		}
		if n := len(rec.at(slog.LevelWarn)); (n == 1) != warns || n > 1 {
			t.Fatalf("counter(%s) logged %d warnings, want warning %v", raw, n, warns)
		}
	})
}

// setJSONPath returns base with the value at path replaced by raw.
// Numbers are kept as written, so large counters stay exact.
func setJSONPath(t *testing.T, base []byte, path []string, raw []byte) []byte {
	dec := json.NewDecoder(bytes.NewReader(base))
	dec.UseNumber()
	var doc map[string]any
	if err := dec.Decode(&doc); err != nil {
		t.Fatal(err)
	}
	node := doc
	for _, key := range path[:len(path)-1] {
		next, ok := node[key].(map[string]any)
		if !ok {
			t.Fatalf("path %v does not exist in the fixture", path)
		}
		node = next
	}
	node[path[len(path)-1]] = json.RawMessage(raw)
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// fuzzCounterEndpoint replaces one value in a real payload with fuzz
// input. The decode must never fail. Only the counter at that path may
// change, and it must match expectedCounter. Paths that are not
// published must change nothing at all.
func fuzzCounterEndpoint(f *testing.F, base string, paths [][]string, parse func(*Client, []byte) (map[string]Counter, error)) {
	f.Helper()
	quiet := &Client{log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	baseline, err := parse(quiet, []byte(base))
	if err != nil {
		f.Fatal(err)
	}
	for _, v := range oddValues {
		for i := range paths {
			f.Add(uint8(i), []byte(v))
		}
	}
	f.Fuzz(func(t *testing.T, idx uint8, raw []byte) {
		if !json.Valid(raw) {
			return
		}
		path := paths[int(idx)%len(paths)]
		target := strings.Join(path, ".")
		rec := &logRecorder{}
		got, err := parse(&Client{log: slog.New(rec)}, setJSONPath(t, []byte(base), path, raw))
		if err != nil {
			t.Fatalf("decode failed with %s = %s: %v", target, raw, err)
		}
		if len(got) != len(baseline) {
			t.Fatalf("got %d counters, want %d", len(got), len(baseline))
		}
		want, warns := expectedCounter(bytes.TrimSpace(raw))
		_, published := baseline[target]
		for name, counter := range got {
			if counter.OK && counter.Value >= counterUnderflow {
				t.Errorf("%s exported an underflowed value %d", name, counter.Value)
			}
			switch {
			case name == target && counter != want:
				t.Errorf("%s = %+v for %s, want %+v", name, counter, raw, want)
			case name != target && counter != baseline[name]:
				t.Errorf("%s changed to %+v when %s = %s", name, counter, target, raw)
			}
		}
		warnings := rec.at(slog.LevelWarn)
		if published && warns {
			if len(warnings) != 1 || warnings[0].attrs["field"] != target {
				t.Errorf("warnings = %+v, want one for %s", warnings, target)
			}
		} else if len(warnings) != 0 {
			t.Errorf("unexpected warnings for %s = %s: %+v", target, raw, warnings)
		}
	})
}

func FuzzProtocolStatisticsValue(f *testing.F) {
	paths := [][]string{
		// Sections and fields the exporter does not publish.
		{"statistics", "icmp", "icmp-address-responses"},
		{"statistics", "pfsync", "input-histogram"},
		{"statistics", "ip", "received-packets"},
		{"statistics", "carp"},
	}
	stats := func(sec string, keys ...string) {
		for _, k := range keys {
			paths = append(paths, []string{"statistics", sec, k})
		}
	}
	stats("tcp", "sent-packets", "received-packets")
	stats("udp", "received-datagrams", "dropped-incomplete-headers", "dropped-bad-data-length",
		"dropped-bad-checksum", "dropped-no-checksum", "dropped-no-socket", "dropped-broadcast-multicast",
		"dropped-full-socket-buffer", "delivered-packets", "output-packets")
	stats("icmp", "icmp-calls", "dropped-bad-code", "dropped-too-short", "dropped-bad-checksum",
		"dropped-bad-length", "dropped-multicast-echo", "dropped-multicast-timestamp", "sent-packets")
	stats("arp", "sent-requests", "received-requests")
	for _, state := range []string{"CLOSED", "LISTEN", "SYN_SENT", "SYN_RCVD", "ESTABLISHED", "CLOSE_WAIT",
		"FIN_WAIT_1", "CLOSING", "LAST_ACK", "FIN_WAIT_2", "TIME_WAIT"} {
		paths = append(paths, []string{"statistics", "tcp", "TCP connection count by state", state})
	}

	fuzzCounterEndpoint(f, protocolStatisticsFixture(f), paths, func(c *Client, body []byte) (map[string]Counter, error) {
		var resp protocolStatisticsResponse
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, err
		}
		s := c.parseProtocolStatistics("api/test", &resp)
		out := map[string]Counter{
			"statistics.tcp.sent-packets":       s.TCPSentPackets,
			"statistics.tcp.received-packets":   s.TCPReceivedPackets,
			"statistics.arp.sent-requests":      s.ARPSentRequests,
			"statistics.arp.received-requests":  s.ARPReceivedRequests,
			"statistics.icmp.icmp-calls":        s.ICMPCalls,
			"statistics.icmp.sent-packets":      s.ICMPSentPackets,
			"statistics.udp.delivered-packets":  s.UDPDeliveredPackets,
			"statistics.udp.output-packets":     s.UDPOutputPackets,
			"statistics.udp.received-datagrams": s.UDPReceivedDatagrams,
		}
		for state, v := range s.TCPConnectionCountByState {
			out["statistics.tcp.TCP connection count by state."+state] = v
		}
		for reason, key := range map[string]string{"BAD_CODE": "dropped-bad-code", "TOO_SHORT": "dropped-too-short",
			"BAD_CHECKSUM": "dropped-bad-checksum", "BAD_LENGTH": "dropped-bad-length",
			"MULTICAST_ECHO": "dropped-multicast-echo", "MULTICAST_TIMESTAMP": "dropped-multicast-timestamp"} {
			out["statistics.icmp."+key] = s.ICMPDroppedByReason[reason]
		}
		for reason, key := range map[string]string{"INCOMPLETE_HEADERS": "dropped-incomplete-headers",
			"BAD_DATA_LENGTH": "dropped-bad-data-length", "BAD_CHECKSUM": "dropped-bad-checksum",
			"NO_CHECKSUM": "dropped-no-checksum", "NO_SOCKET": "dropped-no-socket",
			"BROADCAST_MULTICAST": "dropped-broadcast-multicast", "FULL_SOCKET_BUFFER": "dropped-full-socket-buffer"} {
			out["statistics.udp."+key] = s.UDPDroppedByReason[reason]
		}
		return out, nil
	})
}

// interfacesFuzzBase has the shape of api/diagnostics/traffic/interface on
// OPNsense 26.7.9, with made up names and values.
const interfacesFuzzBase = `{"interfaces": {
	"lan": {"name": "LAN", "device": "igc1", "type": "Ethernet", "mtu": "1500", "flags": "0x8843",
		"line rate": "1000000000 bit/s", "bytes received": "2707193414804", "bytes transmitted": "738361567225",
		"packets received": "4294967296", "packets transmitted": "2972631254", "multicasts received": "12",
		"multicasts transmitted": "13", "input errors": "0", "output errors": "1", "collisions": "2"},
	"wan": {"name": "WAN", "device": "pppoe0", "type": "Proprietary virtual interface", "mtu": "1492",
		"bytes received": "5", "bytes transmitted": "6", "packets received": "7", "packets transmitted": "8",
		"multicasts received": "9", "multicasts transmitted": "10", "input errors": "11", "output errors": "12",
		"collisions": "13"}
}}`

func FuzzInterfacesValue(f *testing.F) {
	paths := [][]string{{"interfaces", "lan", "flags"}, {"interfaces", "lan", "line rate"}}
	for _, k := range []string{"mtu", "bytes received", "bytes transmitted", "packets received", "packets transmitted",
		"multicasts received", "multicasts transmitted", "input errors", "output errors", "collisions"} {
		paths = append(paths, []string{"interfaces", "lan", k}, []string{"interfaces", "wan", k})
	}
	fuzzCounterEndpoint(f, interfacesFuzzBase, paths, func(c *Client, body []byte) (map[string]Counter, error) {
		var resp interfaceResponse
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, err
		}
		out := map[string]Counter{}
		for _, i := range c.parseInterfaces("api/test", &resp).Interfaces {
			key := "interfaces." + strings.ToLower(i.Name) + "."
			out[key+"mtu"] = i.MTU
			out[key+"bytes received"] = i.BytesReceived
			out[key+"bytes transmitted"] = i.BytesTransmitted
			out[key+"packets received"] = i.PacketsReceived
			out[key+"packets transmitted"] = i.PacketsTransmitted
			out[key+"multicasts received"] = i.MulticastsReceived
			out[key+"multicasts transmitted"] = i.MulticastsTransmitted
			out[key+"input errors"] = i.InputErrors
			out[key+"output errors"] = i.OutputErrors
			out[key+"collisions"] = i.Collisions
		}
		return out, nil
	})
}

// pfStatsFuzzBase has the shape of
// api/diagnostics/firewall/pf_statistics/interfaces on OPNsense 26.7.9.
const pfStatsFuzzBase = `{"interfaces": {
	"all": {"cleared": "2026-11-19T05:45:11", "references": 16, "in4_pass_packets": 2673891386856,
		"in4_pass_bytes": 1, "in4_block_packets": 2972631254, "out4_pass_packets": 3, "out4_block_packets": 4,
		"in6_pass_packets": 5, "in6_block_packets": 6, "out6_pass_packets": 7, "out6_block_packets": 8},
	"igc1": {"cleared": "2026-11-19T05:45:11", "references": 2, "in4_pass_packets": 11, "in4_block_packets": 12,
		"out4_pass_packets": 13, "out4_block_packets": 14, "in6_pass_packets": 15, "in6_block_packets": 16,
		"out6_pass_packets": 17, "out6_block_packets": 18}
}}`

func FuzzPFStatsValue(f *testing.F) {
	paths := [][]string{{"interfaces", "all", "cleared"}, {"interfaces", "all", "references"}, {"interfaces", "all", "in4_pass_bytes"}}
	for _, k := range []string{"in4_pass_packets", "in4_block_packets", "out4_pass_packets", "out4_block_packets",
		"in6_pass_packets", "in6_block_packets", "out6_pass_packets", "out6_block_packets"} {
		paths = append(paths, []string{"interfaces", "all", k}, []string{"interfaces", "igc1", k})
	}
	fuzzCounterEndpoint(f, pfStatsFuzzBase, paths, func(c *Client, body []byte) (map[string]Counter, error) {
		var resp firewallPFStatsResponse
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, err
		}
		out := map[string]Counter{}
		for _, s := range c.parsePFStats("api/test", &resp).Interfaces {
			key := "interfaces." + s.InterfaceName + "."
			out[key+"in4_pass_packets"] = s.In4PassPackets
			out[key+"in4_block_packets"] = s.In4BlockPackets
			out[key+"out4_pass_packets"] = s.Out4PassPackets
			out[key+"out4_block_packets"] = s.Out4BlockPackets
			out[key+"in6_pass_packets"] = s.In6PassPackets
			out[key+"in6_block_packets"] = s.In6BlockPackets
			out[key+"out6_pass_packets"] = s.Out6PassPackets
			out[key+"out6_block_packets"] = s.Out6BlockPackets
		}
		return out, nil
	})
}
