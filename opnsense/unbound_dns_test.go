package opnsense

import (
	"encoding/json"
	"testing"
)

const unboundStatsFixture = `{
  "status": "ok",
  "data": {
    "thread0": {"num": {"queries": "10"}},
    "total": {
      "num": {"queries": "56421", "cachehits": "41966", "cachemiss": "14455", "recursivereplies": "3"},
      "recursion": {"time": {"avg": "0.5", "median": "0.25"}}
    },
    "time": {"now": "1796238524.520717", "up": "71854.852438", "elapsed": "71854.852438"},
    "mem": {"cache": {"rrset": "1184214"}},
    "histogram": [
      {"from": [0, 524288], "to": [1, 0], "value": "1"},
      {"from": [0, 0], "to": [0, 1], "value": "2"},
      {"from": [1, 0], "to": [2, 0], "value": 0}
    ],
    "num": {
      "query": {
        "type": {"A": "25565", "TYPE65": "7"},
        "tls": {"__value__": "4", "resume": "1"}
      },
      "answer": {"rcode": {"NOERROR": "34650", "nodata": "11904"}, "secure": "1617", "bogus": "0"}
    },
    "msg": {"cache": {"count": "3153"}},
    "garbage": {"value": "n/a"}
  }
}`

func TestParseUnboundStats(t *testing.T) {
	const endpoint EndpointPath = "/api/unbound/diagnostics/stats"

	decode := func(t *testing.T, payload string) *unboundDNSStatsResponse {
		t.Helper()
		var resp unboundDNSStatsResponse
		if err := json.Unmarshal([]byte(payload), &resp); err != nil {
			t.Fatalf("decode fixture: %v", err)
		}
		return &resp
	}

	t.Run("flattens stats into unbound names", func(t *testing.T) {
		got, err := parseUnboundStats(decode(t, unboundStatsFixture), endpoint)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.UptimeSeconds != 71854.852438 {
			t.Errorf("UptimeSeconds = %v, want 71854.852438", got.UptimeSeconds)
		}
		want := map[string]float64{
			"total.num.queries":        56421,
			"total.recursion.time.avg": 0.5,
			"thread0.num.queries":      10,
			"mem.cache.rrset":          1184214,
			"num.query.type.A":         25565,
			"num.query.type.TYPE65":    7,
			"num.query.tls":            4,
			"num.query.tls.resume":     1,
			"num.answer.rcode.nodata":  11904,
			"num.answer.bogus":         0,
			"msg.cache.count":          3153,
			"time.up":                  71854.852438,
		}
		for key, value := range want {
			if got.Values[key] != value {
				t.Errorf("Values[%q] = %v, want %v", key, got.Values[key], value)
			}
		}
		for _, key := range []string{"num.query.tls.__value__", "garbage.value"} {
			if _, ok := got.Values[key]; ok {
				t.Errorf("Values[%q] must not be set", key)
			}
		}
	})

	t.Run("histogram sorted with second and microsecond bounds", func(t *testing.T) {
		got, err := parseUnboundStats(decode(t, unboundStatsFixture), endpoint)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []UnboundDNSHistogramBucket{
			{UpperBound: 0.000001, Count: 2},
			{UpperBound: 1, Count: 1},
			{UpperBound: 2, Count: 0},
		}
		if len(got.Histogram) != len(want) {
			t.Fatalf("got %d buckets, want %d", len(got.Histogram), len(want))
		}
		for i := range want {
			if got.Histogram[i] != want[i] {
				t.Errorf("bucket %d = %+v, want %+v", i, got.Histogram[i], want[i])
			}
		}
	})

	t.Run("missing uptime returns error", func(t *testing.T) {
		_, err := parseUnboundStats(decode(t, `{"status":"ok","data":{"total":{"num":{"queries":"1"}}}}`), endpoint)
		if err == nil {
			t.Fatal("expected error for missing time.up, got nil")
		}
		if err.Endpoint != string(endpoint) {
			t.Errorf("error endpoint = %q, want %q", err.Endpoint, string(endpoint))
		}
	})

	t.Run("failed status returns error", func(t *testing.T) {
		_, err := parseUnboundStats(decode(t, `{"status":"failed","data":{"time":{"up":"1"}}}`), endpoint)
		if err == nil {
			t.Fatal("expected error for failed status, got nil")
		}
	})

	t.Run("malformed histogram returns error", func(t *testing.T) {
		payload := `{"status":"ok","data":{"time":{"up":"1"},"histogram":[{"from":[0,0],"to":[1],"value":"1"}]}}`
		_, err := parseUnboundStats(decode(t, payload), endpoint)
		if err == nil {
			t.Fatal("expected error for malformed histogram bound, got nil")
		}
	})

	t.Run("basic stats without extended data", func(t *testing.T) {
		got, err := parseUnboundStats(decode(t, `{"status":"ok","data":{"time":{"up":"5"},"total":{"num":{"queries":"9"}}}}`), endpoint)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got.Histogram) != 0 {
			t.Errorf("expected empty histogram, got %v", got.Histogram)
		}
		if got.Values["total.num.queries"] != 9 {
			t.Errorf("total.num.queries = %v, want 9", got.Values["total.num.queries"])
		}
	})
}
