package opnsense

import (
	"encoding/json"
	"io"
	"log/slog"
	"math"
	"sort"
	"testing"
)

var nopLog = slog.New(slog.NewTextHandler(io.Discard, nil))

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
		got, err := parseUnboundStats(decode(t, unboundStatsFixture), endpoint, nopLog)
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
		got, err := parseUnboundStats(decode(t, unboundStatsFixture), endpoint, nopLog)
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
		_, err := parseUnboundStats(decode(t, `{"status":"ok","data":{"total":{"num":{"queries":"1"}}}}`), endpoint, nopLog)
		if err == nil {
			t.Fatal("expected error for missing time.up, got nil")
		}
		if err.Endpoint != string(endpoint) {
			t.Errorf("error endpoint = %q, want %q", err.Endpoint, string(endpoint))
		}
	})

	t.Run("failed status returns error", func(t *testing.T) {
		_, err := parseUnboundStats(decode(t, `{"status":"failed","data":{"time":{"up":"1"}}}`), endpoint, nopLog)
		if err == nil {
			t.Fatal("expected error for failed status, got nil")
		}
	})

	t.Run("malformed histogram is dropped and other stats kept", func(t *testing.T) {
		for name, histogram := range map[string]string{
			"short bound":    `[{"from":[0,0],"to":[1],"value":"1"}]`,
			"negative bound": `[{"from":[0,0],"to":[-1,0],"value":"1"}]`,
			"empty value":    `[{"from":[0,0],"to":[0,1],"value":""}]`,
			"null value":     `[{"from":[0,0],"to":[0,1],"value":null}]`,
			"negative value": `[{"from":[0,0],"to":[0,1],"value":"-1"}]`,
			"float value":    `[{"from":[0,0],"to":[0,1],"value":"1.5"}]`,
			"text bound":     `[{"from":[0,0],"to":["0","1"],"value":"1"}]`,
			"object":         `{}`,
			"string":         `"x"`,
			"one bad bucket": `[{"to":[0,1],"value":"5"},{"to":[0,2],"value":"x"}]`,
		} {
			payload := `{"status":"ok","data":{"time":{"up":"1"},"total":{"num":{"queries":"9"}},"histogram":` + histogram + `}}`
			got, err := parseUnboundStats(decode(t, payload), endpoint, nopLog)
			if err != nil {
				t.Errorf("%s: unexpected error: %v", name, err)
				continue
			}
			if len(got.Histogram) != 0 {
				t.Errorf("%s: histogram must be dropped, got %v", name, got.Histogram)
			}
			if got.Values["total.num.queries"] != 9 {
				t.Errorf("%s: other stats must be kept, got %v", name, got.Values)
			}
		}
	})

	t.Run("null histogram is empty", func(t *testing.T) {
		got, err := parseUnboundStats(decode(t, `{"status":"ok","data":{"time":{"up":"1"},"histogram":null}}`), endpoint, nopLog)
		if err != nil || len(got.Histogram) != 0 {
			t.Fatalf("got histogram=%v err=%v, want empty and nil", got.Histogram, err)
		}
	})

	t.Run("bogus values are dropped", func(t *testing.T) {
		payload := `{"status":"ok","data":{"time":{"up":"1"},"total":{"num":{
			"empty":"", "space":"  ", "null":null, "bool":true, "text":"abc", "array":[1,2],
			"nan":"NaN", "nan_lower":"nan", "inf":"Inf", "neg_inf":"-inf", "infinity":"infinity",
			"overflow":"1e400", "negative":"-5", "negative_number":-5,
			"padded":" 7 ", "number":8, "zero":"0"
		}}}}`
		got, err := parseUnboundStats(decode(t, payload), endpoint, nopLog)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := map[string]float64{"time.up": 1, "total.num.padded": 7, "total.num.number": 8, "total.num.zero": 0}
		if len(got.Values) != len(want) {
			keys := make([]string, 0, len(got.Values))
			for k := range got.Values {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			t.Fatalf("got keys %v, want only %v", keys, want)
		}
		for key, value := range want {
			if got.Values[key] != value {
				t.Errorf("Values[%q] = %v, want %v", key, got.Values[key], value)
			}
		}
	})

	t.Run("bogus uptime returns error", func(t *testing.T) {
		for _, up := range []string{`""`, `null`, `"nan"`, `"inf"`, `"-1"`, `"x"`, `{}`} {
			_, err := parseUnboundStats(decode(t, `{"status":"ok","data":{"time":{"up":`+up+`}}}`), endpoint, nopLog)
			if err == nil {
				t.Errorf("up=%s: expected error, got nil", up)
			}
		}
	})

	t.Run("empty or missing data returns error", func(t *testing.T) {
		for _, payload := range []string{`{}`, `{"status":"ok"}`, `{"status":"ok","data":null}`, `{"status":"ok","data":{}}`} {
			if _, err := parseUnboundStats(decode(t, payload), endpoint, nopLog); err == nil {
				t.Errorf("%s: expected error, got nil", payload)
			}
		}
	})

	t.Run("basic stats without extended data", func(t *testing.T) {
		got, err := parseUnboundStats(decode(t, `{"status":"ok","data":{"time":{"up":"5"},"total":{"num":{"queries":"9"}}}}`), endpoint, nopLog)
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

// FuzzParseUnboundStats feeds arbitrary JSON through the parser. It must
// never panic, and every value it returns must be safe to export.
func FuzzParseUnboundStats(f *testing.F) {
	f.Add([]byte(unboundStatsFixture))
	f.Add([]byte(`{"status":"ok","data":{"time":{"up":"nan"}}}`))
	f.Add([]byte(`{"status":"ok","data":{"time":{"up":"1"},"histogram":[{"to":[0,1],"value":"1"}]}}`))
	f.Add([]byte(`{"status":"ok","data":{"time":{"up":"1"},"num":{"query":{"tls":{"__value__":"1"}}}}}`))
	f.Fuzz(func(t *testing.T, payload []byte) {
		var resp unboundDNSStatsResponse
		if err := json.Unmarshal(payload, &resp); err != nil {
			return
		}
		got, err := parseUnboundStats(&resp, "fuzz", nopLog)
		if err != nil {
			return
		}
		for key, value := range got.Values {
			if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
				t.Fatalf("Values[%q] = %v is not exportable", key, value)
			}
		}
		for i, b := range got.Histogram {
			if math.IsNaN(b.UpperBound) || math.IsInf(b.UpperBound, 0) || b.UpperBound < 0 {
				t.Fatalf("bucket %d upper bound %v is not exportable", i, b.UpperBound)
			}
			if i > 0 && got.Histogram[i-1].UpperBound > b.UpperBound {
				t.Fatalf("histogram not sorted at %d", i)
			}
		}
	})
}
