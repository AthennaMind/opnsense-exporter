package opnsense

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/AthennaMind/opnsense-exporter/internal/options"
)

// newTestClient serves one fixed response for path.
func newTestClient(t *testing.T, path string, status int, payload string) *Client {
	t.Helper()
	return newTestClientWithLogger(t, path, status, payload, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

// newTestClientWithLogger is newTestClient with the client logging to log.
func newTestClientWithLogger(t *testing.T, path string, status int, payload string, log *slog.Logger) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != path {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if status != 0 {
			w.WriteHeader(status)
		}
		_, _ = io.WriteString(w, payload)
	}))
	t.Cleanup(server.Close)
	client, err := NewClient(options.OPNSenseConfig{
		Protocol: "http",
		Host:     strings.TrimPrefix(server.URL, "http://"),
	}, "test", log)
	if err != nil {
		t.Fatal(err)
	}
	return &client
}

func checkAPIError(t *testing.T, apiErr *APICallError, path string, status int) {
	t.Helper()
	if apiErr == nil {
		t.Fatal("expected error")
	}
	if apiErr.Endpoint != strings.TrimPrefix(path, "/") {
		t.Errorf("unexpected error endpoint: %s", apiErr.Endpoint)
	}
	if status != 0 && apiErr.StatusCode != status {
		t.Errorf("expected status %d, got %d", status, apiErr.StatusCode)
	}
}

func TestFetchMemory(t *testing.T) {
	const path = "/api/diagnostics/system/system_resources"
	cases := []struct {
		name      string
		payload   string
		status    int
		want      Memory
		wantError bool
	}{
		{
			// Captured from OPNsense 26.7.9. total is quoted, used is bare.
			name:    "live zfs",
			payload: `{"memory":{"total":"17057345536","total_frmt":"16267","used":2648199402,"used_frmt":"2525","arc":"1366494928","arc_frmt":"1303","arc_txt":"ARC size 1303 MB"}}`,
			want:    Memory{TotalBytes: 17057345536, UsedBytes: 2648199402, ARCBytes: 1366494928, HasARC: true},
		},
		{
			name:    "ufs without arc",
			payload: `{"memory":{"total":"4294967296","total_frmt":"4096","used":1073741824,"used_frmt":"1024"}}`,
			want:    Memory{TotalBytes: 4294967296, UsedBytes: 1073741824},
		},
		{
			name:    "null arc",
			payload: `{"memory":{"total":"4294967296","used":1073741824,"arc":null}}`,
			want:    Memory{TotalBytes: 4294967296, UsedBytes: 1073741824},
		},
		{
			name:    "float used",
			payload: `{"memory":{"total":4294967296,"used":1073741824.0}}`,
			want:    Memory{TotalBytes: 4294967296, UsedBytes: 1073741824},
		},
		{
			name:    "zero arc is kept",
			payload: `{"memory":{"total":"4294967296","used":1,"arc":"0"}}`,
			want:    Memory{TotalBytes: 4294967296, UsedBytes: 1, HasARC: true},
		},
		// OPNsense sends this when the sysctl read fails.
		{name: "used N/A", payload: `{"memory":{"used":"N/A"}}`, wantError: true},
		{name: "missing total", payload: `{"memory":{"used":1}}`, wantError: true},
		{name: "missing used", payload: `{"memory":{"total":"1"}}`, wantError: true},
		{name: "empty", payload: `{}`, wantError: true},
		{name: "null", payload: `null`, wantError: true},
		{name: "php empty array", payload: `[]`, wantError: true},
		{name: "negative used", payload: `{"memory":{"total":"1","used":-1}}`, wantError: true},
		{name: "invalid arc", payload: `{"memory":{"total":"1","used":1,"arc":"x"}}`, wantError: true},
		{name: "overflow", payload: `{"memory":{"total":1e400,"used":1}}`, wantError: true},
		{name: "forbidden", payload: `{"message":"Forbidden"}`, status: http.StatusForbidden, wantError: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, apiErr := newTestClient(t, path, tc.status, tc.payload).FetchMemory()
			if tc.wantError {
				checkAPIError(t, apiErr, path, tc.status)
				if got != (Memory{}) {
					t.Errorf("unexpected partial data on failure: %+v", got)
				}
				return
			}
			if apiErr != nil {
				t.Fatal(apiErr)
			}
			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestFetchSwap(t *testing.T) {
	const path = "/api/diagnostics/system/system_swap"
	cases := []struct {
		name      string
		payload   string
		status    int
		want      []SwapDevice
		wantError bool
	}{
		{
			name:    "live",
			payload: `{"swap":[{"device":"\/dev\/ada0p2","total":"2097152","used":"0"}]}`,
			want:    []SwapDevice{{Device: "/dev/ada0p2", TotalBytes: 2147483648, UsedBytes: 0}},
		},
		{
			name:    "two devices",
			payload: `{"swap":[{"device":"/dev/ada0p2.eli","total":"1024","used":"512"},{"device":"/dev/md0","total":2048,"used":1}]}`,
			want: []SwapDevice{
				{Device: "/dev/ada0p2.eli", TotalBytes: 1048576, UsedBytes: 524288},
				{Device: "/dev/md0", TotalBytes: 2097152, UsedBytes: 1024},
			},
		},
		{
			name:    "duplicate device keeps first",
			payload: `{"swap":[{"device":"/dev/md0","total":"1","used":"0"},{"device":"/dev/md0","total":"2","used":"0"}]}`,
			want:    []SwapDevice{{Device: "/dev/md0", TotalBytes: 1024}},
		},
		{name: "no swap", payload: `{"swap":[]}`, want: []SwapDevice{}},
		{name: "backend failure null", payload: `null`, wantError: true},
		{name: "backend failure empty", payload: `{}`, wantError: true},
		{name: "missing used", payload: `{"swap":[{"device":"/dev/md0","total":"1"}]}`, wantError: true},
		{name: "invalid total", payload: `{"swap":[{"device":"/dev/md0","total":"x","used":"0"}]}`, wantError: true},
		{name: "not found", payload: `{}`, status: http.StatusNotFound, wantError: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, apiErr := newTestClient(t, path, tc.status, tc.payload).FetchSwap()
			if tc.wantError {
				checkAPIError(t, apiErr, path, tc.status)
				if got != nil {
					t.Errorf("unexpected partial data on failure: %+v", got)
				}
				return
			}
			if apiErr != nil {
				t.Fatal(apiErr)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestFetchDisks(t *testing.T) {
	const path = "/api/diagnostics/system/system_disk"
	cases := []struct {
		name      string
		payload   string
		status    int
		want      []Disk
		wantError bool
	}{
		{
			name: "live",
			payload: `{"devices":[` +
				`{"device":"zroot\/ROOT\/default","type":"zfs","blocks":"457G","total":"457G","total_bytes":490887643136,"used":"1.65G","used_bytes":1776963584,"available":"456G","available_bytes":489110679552,"used_pct":0,"mountpoint":"\/"},` +
				`{"device":"zroot\/var\/log","type":"zfs","blocks":"456G","total":"456G","total_bytes":489259085824,"used":"142M","used_bytes":148406272,"available":"456G","available_bytes":489110679552,"used_pct":0,"mountpoint":"\/var\/log"}]}`,
			want: []Disk{
				{Device: "zroot/ROOT/default", Type: "zfs", Mountpoint: "/", TotalBytes: 490887643136, UsedBytes: 1776963584, AvailableBytes: 489110679552},
				{Device: "zroot/var/log", Type: "zfs", Mountpoint: "/var/log", TotalBytes: 489259085824, UsedBytes: 148406272, AvailableBytes: 489110679552},
			},
		},
		{
			name:    "ufs over reserve",
			payload: `{"devices":[{"device":"/dev/gpt/rootfs","type":"ufs","total_bytes":1000,"used_bytes":1050,"available_bytes":-50,"mountpoint":"/"}]}`,
			want:    []Disk{{Device: "/dev/gpt/rootfs", Type: "ufs", Mountpoint: "/", TotalBytes: 1000, UsedBytes: 1050, AvailableBytes: -50}},
		},
		{
			name: "duplicate keeps first",
			payload: `{"devices":[` +
				`{"device":"tmpfs","type":"tmpfs","total_bytes":1,"used_bytes":0,"available_bytes":1,"mountpoint":"/tmp"},` +
				`{"device":"tmpfs","type":"tmpfs","total_bytes":2,"used_bytes":0,"available_bytes":2,"mountpoint":"/tmp"}]}`,
			want: []Disk{{Device: "tmpfs", Type: "tmpfs", Mountpoint: "/tmp", TotalBytes: 1, AvailableBytes: 1}},
		},
		{name: "empty devices", payload: `{"devices":[]}`, want: []Disk{}},
		// Releases before 26.7.5 only send rounded strings.
		{
			name:      "pre 26.7.5 format",
			payload:   `{"devices":[{"device":"zroot/ROOT/default","type":"zfs","blocks":"457G","used":"1.6G","available":"456G","used_pct":"0","mountpoint":"/"}]}`,
			wantError: true,
		},
		{name: "php empty array", payload: `[]`, wantError: true},
		{name: "python empty object", payload: `{}`, wantError: true},
		{name: "missing used", payload: `{"devices":[{"device":"d","type":"zfs","total_bytes":1,"available_bytes":1,"mountpoint":"/"}]}`, wantError: true},
		{name: "missing available", payload: `{"devices":[{"device":"d","type":"zfs","total_bytes":1,"used_bytes":1,"mountpoint":"/"}]}`, wantError: true},
		{name: "negative total", payload: `{"devices":[{"device":"d","type":"zfs","total_bytes":-1,"used_bytes":1,"available_bytes":1,"mountpoint":"/"}]}`, wantError: true},
		{name: "forbidden", payload: `{}`, status: http.StatusForbidden, wantError: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, apiErr := newTestClient(t, path, tc.status, tc.payload).FetchDisks()
			if tc.wantError {
				checkAPIError(t, apiErr, path, tc.status)
				if got != nil {
					t.Errorf("unexpected partial data on failure: %+v", got)
				}
				return
			}
			if apiErr != nil {
				t.Fatal(apiErr)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestFetchSystemTime(t *testing.T) {
	const path = "/api/diagnostics/system/system_time"
	body := func(uptime, load string) string {
		return `{"uptime":"` + uptime + `","datetime":"Fri Dec 4 0:52:16 EET 2026","boottime":"Thu Nov 19 5:44:56 EET 2026","config":"Wed Dec 2 1:11:06 EET 2026","loadavg":"` + load + `"}`
	}
	cases := []struct {
		name      string
		payload   string
		status    int
		want      SystemTime
		wantError bool
	}{
		{
			name:    "live",
			payload: body("14 days, 19:07:20", "0.38, 0.22, 0.18"),
			want:    SystemTime{UptimeSeconds: 14*86400 + 19*3600 + 7*60 + 20, Load1: 0.38, Load5: 0.22, Load15: 0.18},
		},
		{name: "one day", payload: body("1 day, 00:00:05", "1.00, 2.50, 10.75"), want: SystemTime{UptimeSeconds: 86405, Load1: 1, Load5: 2.5, Load15: 10.75}},
		{name: "under a day", payload: body("05:04:03", "0.00, 0.00, 0.00"), want: SystemTime{UptimeSeconds: 5*3600 + 4*60 + 3}},
		{name: "translated day word", payload: body("3 Tage, 01:00:00", "0.1, 0.2, 0.3"), want: SystemTime{UptimeSeconds: 3*86400 + 3600, Load1: 0.1, Load5: 0.2, Load15: 0.3}},
		{name: "load N/A", payload: body("05:04:03", "N/A"), wantError: true},
		{name: "two loads", payload: body("05:04:03", "0.1, 0.2"), wantError: true},
		{name: "negative load", payload: body("05:04:03", "-1, 0.2, 0.3"), wantError: true},
		{name: "empty uptime", payload: body("", "0.1, 0.2, 0.3"), wantError: true},
		{name: "garbage uptime", payload: body("soon", "0.1, 0.2, 0.3"), wantError: true},
		{name: "bad minutes", payload: body("01:61:00", "0.1, 0.2, 0.3"), wantError: true},
		{name: "empty", payload: `{}`, wantError: true},
		{name: "forbidden", payload: `{}`, status: http.StatusForbidden, wantError: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, apiErr := newTestClient(t, path, tc.status, tc.payload).FetchSystemTime()
			if tc.wantError {
				checkAPIError(t, apiErr, path, tc.status)
				if got != (SystemTime{}) {
					t.Errorf("unexpected partial data on failure: %+v", got)
				}
				return
			}
			if apiErr != nil {
				t.Fatal(apiErr)
			}
			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
