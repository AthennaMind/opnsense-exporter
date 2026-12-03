package opnsense

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AthennaMind/opnsense-exporter/internal/options"
	"github.com/prometheus/common/promslog"
)

func TestParseGatewayStatus(t *testing.T) {
	logger := promslog.NewNopLogger()
	tests := []struct {
		name string
		in   string
		want GatewayStatusType
	}{
		{"online", "Online", GatewayStatusOnline},
		{"offline", "Offline", GatewayStatusOffline},
		{"pending", "Pending", GatewayStatusPeding},
		{"packetloss", "Packetloss", GatewayStatusLoss},
		{"latency", "Latency", GatewayStatusLatency},
		{"forced", "Offline (forced)", GatewayStatusForcedDown},
		{"combined latency packetloss", "Latency, Packetloss", GatewayStatusLoss},
		{"combined online latency", "Online, Latency", GatewayStatusLatency},
		{"unknown", "Mystery", GatewayStatusUnknown},
		{"empty", "", GatewayStatusUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseGatewayStatus(tt.in, logger, tt.in)
			if got != tt.want {
				t.Errorf("parseGatewayStatus(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

// OPNsense sends "~" for delay, stddev and loss when dpinger has no data
// for a gateway. That must map to -1 without a warning on every scrape,
// while a malformed value still warns.
func TestFetchGatewaysUnavailableMonitorValues(t *testing.T) {
	const payload = `{"total":4,"rowCount":4,"current":1,"rows":[
		{"name":"WAN_DHCP","disabled":false,"monitor_disable":"0","status":"Online","delay":"1.234 ms","stddev":"0.321 ms","loss":"0.0 %"},
		{"name":"WAN_PENDING","disabled":false,"monitor_disable":"0","status":"Pending","delay":"~","stddev":" ~ ","loss":"~"},
		{"name":"WAN_BROKEN","disabled":false,"monitor_disable":"0","status":"Online","delay":"fast","stddev":"~","loss":"~"},
		{"name":"WAN_OFF","disabled":true,"monitor_disable":"0","status":"Offline","delay":"~","stddev":"~","loss":"~"}
	]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/routing/settings/searchGateway" {
			t.Errorf("unexpected request: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, payload)
	}))
	defer server.Close()

	var logs bytes.Buffer
	client, err := NewClient(options.OPNSenseConfig{
		Protocol: "http",
		Host:     strings.TrimPrefix(server.URL, "http://"),
	}, "test", slog.New(slog.NewTextHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}

	data, apiErr := client.FetchGateways()
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	want := map[string][3]float64{
		"WAN_DHCP":    {1.234, 0.321, 0},
		"WAN_PENDING": {-1, -1, -1},
		"WAN_BROKEN":  {-1, -1, -1},
		"WAN_OFF":     {-1, -1, -1},
	}
	if len(data.Gateways) != len(want) {
		t.Fatalf("got %d gateways, want %d", len(data.Gateways), len(want))
	}
	for _, g := range data.Gateways {
		w, ok := want[g.Name]
		if !ok {
			t.Errorf("unexpected gateway %q", g.Name)
			continue
		}
		if got := [3]float64{g.Delay, g.StdDev, g.Loss}; got != w {
			t.Errorf("%s: delay, stddev, loss = %v, want %v", g.Name, got, w)
		}
	}

	if strings.Contains(logs.String(), "'~'") {
		t.Errorf("unavailable values must not warn, got logs:\n%s", logs.String())
	}
	if n := strings.Count(logs.String(), "level=WARN"); n != 1 || !strings.Contains(logs.String(), "'fast'") {
		t.Errorf("want exactly one warning for the malformed value, got %d:\n%s", n, logs.String())
	}
}
