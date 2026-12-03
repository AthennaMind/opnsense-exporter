package opnsense

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AthennaMind/opnsense-exporter/internal/options"
)

func newLimitTestClient(t *testing.T, url string, limit int) *Client {
	t.Helper()
	client, err := NewClient(options.OPNSenseConfig{
		Protocol:              "http",
		Host:                  strings.TrimPrefix(url, "http://"),
		MaxConcurrentRequests: limit,
	}, "test", slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return &client
}

func TestRequestLimit(t *testing.T) {
	for _, tc := range []struct {
		name  string
		limit int
		want  int
	}{
		{name: "configured", limit: 3, want: 3},
		{name: "zero uses default", limit: 0, want: options.DefaultMaxConcurrentRequests},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var inFlight, peak atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n := inFlight.Add(1)
				defer inFlight.Add(-1)
				for {
					p := peak.Load()
					if n <= p || peak.CompareAndSwap(p, n) {
						break
					}
				}
				time.Sleep(50 * time.Millisecond)
				_, _ = io.WriteString(w, `{"memory":{"total":"1024","used":512}}`)
			}))
			defer server.Close()
			client := newLimitTestClient(t, server.URL, tc.limit)

			var wg sync.WaitGroup
			for i := 0; i < 20; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					if _, err := client.FetchMemory(); err != nil {
						t.Error(err)
					}
				}()
			}
			wg.Wait()

			if got := int(peak.Load()); got != tc.want {
				t.Errorf("peak requests in flight %d, want %d", got, tc.want)
			}
		})
	}
}

// A failed send must give its slot back. With a limit of 1 a leaked
// slot blocks every later request.
func TestRequestLimitReleasesSlotOnSendError(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) <= MaxRetries {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Error(err)
				return
			}
			_ = conn.Close()
			return
		}
		_, _ = io.WriteString(w, `{"memory":{"total":"1024","used":512}}`)
	}))
	defer server.Close()
	client := newLimitTestClient(t, server.URL, 1)

	done := make(chan struct{})
	go func() {
		defer close(done)
		if _, err := client.FetchMemory(); err == nil {
			t.Error("expected error after all retries failed")
		}
		if _, err := client.FetchMemory(); err != nil {
			t.Errorf("request after failed send: %v", err)
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("request blocked, a slot leaked on send error")
	}
}
