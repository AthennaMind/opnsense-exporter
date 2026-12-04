package opnsense

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AthennaMind/opnsense-exporter/internal/options"
)

// IPsec tunnels move more than 2 GiB, which overflowed int on the 32-bit
// arm/v6 image (#80). Phase 1 sends numbers, phase 2 sends strings. An
// underflowed or malformed value costs only its own series.
func TestFetchIPsecLargeCounters(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/ipsec/sessions/search_phase1":
			_, _ = io.WriteString(w, `{"rows": [{"phase1desc": "site-b", "connected": true, "ikeid": "con1",
				"name": "con1", "install-time": "60", "bytes-in": 2972631254, "bytes-out": 1.8446744073679895e+19,
				"packets-in": 4294967296, "packets-out": 7}]}`)
		case "/api/ipsec/sessions/search_phase2":
			_, _ = io.WriteString(w, `{"rows": [{"phase2desc": "lan", "name": "con1-1", "install-time": "30",
				"rekey-time": "3000", "life-time": "3600", "bytes-in": "2972631254", "bytes-out": "4294967296",
				"packets-in": "1.8446744073679895e+19", "packets-out": "n/a"}]}`)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	client, err := NewClient(options.OPNSenseConfig{
		Protocol: "http",
		Host:     strings.TrimPrefix(server.URL, "http://"),
	}, "test", slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}

	data, apiErr := client.FetchIPsecPhase1()
	if apiErr != nil {
		t.Fatalf("unexpected error: %v", apiErr)
	}
	if len(data.Rows) != 1 || len(data.Rows[0].Phase2) != 1 {
		t.Fatalf("got %d phase 1 rows, want 1 with 1 phase 2 row", len(data.Rows))
	}
	p1, p2 := data.Rows[0], data.Rows[0].Phase2[0]
	if p1.Connected != 1 || p1.InstallTime != 60 || p2.InstallTime != 30 || p2.RekeyTime != 3000 || p2.LifeTime != 3600 {
		t.Errorf("connected %d, times %d/%d/%d/%d", p1.Connected, p1.InstallTime, p2.InstallTime, p2.RekeyTime, p2.LifeTime)
	}
	for name, tc := range map[string]struct {
		got  Counter
		want Counter
	}{
		"phase 1 BytesIn":    {p1.BytesIn, Counter{2972631254, true}},
		"phase 1 BytesOut":   {p1.BytesOut, Counter{}},
		"phase 1 PacketsIn":  {p1.PacketsIn, Counter{4294967296, true}},
		"phase 1 PacketsOut": {p1.PacketsOut, Counter{7, true}},
		"phase 2 BytesIn":    {p2.BytesIn, Counter{2972631254, true}},
		"phase 2 BytesOut":   {p2.BytesOut, Counter{4294967296, true}},
		"phase 2 PacketsIn":  {p2.PacketsIn, Counter{}},
		"phase 2 PacketsOut": {p2.PacketsOut, Counter{}},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %+v, want %+v", name, tc.got, tc.want)
		}
	}
}
