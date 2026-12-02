package opnsense

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strconv"
	"strings"
)

// unboundValueKey is the key OPNsense uses when a stat name is both a value
// and a prefix of other stats. Example: "num.query.tls" and
// "num.query.tls.resume" become {"tls": {"__value__": "0", "resume": "0"}}.
const unboundValueKey = "__value__"

// unboundHistogramKey holds the recursion time histogram. It is a list,
// not a nested object, so it is decoded on its own.
const unboundHistogramKey = "histogram"

// unboundDNSStatsResponse is the payload of api/unbound/diagnostics/stats.
// OPNsense runs "unbound-control stats_noreset" and turns the flat
// "key=value" lines into nested JSON. The set of keys depends on the
// unbound version and on the Extended Statistics setting. Query types and
// rcodes only show up once seen. So the data is kept raw here and
// flattened back into the original unbound stat names.
type unboundDNSStatsResponse struct {
	Status string                     `json:"status"`
	Data   map[string]json.RawMessage `json:"data"`
}

// unboundDNSHistogramEntry is one histogram bucket as sent by OPNsense.
// From and To are [seconds, microseconds] pairs.
type unboundDNSHistogramEntry struct {
	From  []float64   `json:"from"`
	To    []float64   `json:"to"`
	Value json.Number `json:"value"`
}

// UnboundDNSHistogramBucket is one recursion time bucket. Count is not
// cumulative. It holds the replies that took less than UpperBound seconds
// and at least the upper bound of the previous bucket.
type UnboundDNSHistogramBucket struct {
	UpperBound float64
	Count      uint64
}

// UnboundDNSStats holds the unbound resolver statistics.
type UnboundDNSStats struct {
	UptimeSeconds float64
	// Values maps unbound stat names such as "total.num.queries" or
	// "num.query.type.A" to their value. Stats missing from the response
	// are missing here too. Values that are not a finite number >= 0 are
	// dropped, since every unbound stat is a count, a size or a duration.
	Values map[string]float64
	// Histogram is the recursion time histogram sorted by upper bound.
	// Empty when Extended Statistics is disabled or the histogram is
	// malformed.
	Histogram []UnboundDNSHistogramBucket
}

func (c *Client) FetchUnboundStats() (UnboundDNSStats, *APICallError) {
	var response unboundDNSStatsResponse

	url, ok := c.endpoints["unboundDNSStatus"]
	if !ok {
		return UnboundDNSStats{}, &APICallError{
			Endpoint:   "unboundDNSStatus",
			Message:    "endpoint not found in client endpoints",
			StatusCode: 0,
		}
	}
	if err := c.do("GET", url, nil, &response); err != nil {
		return UnboundDNSStats{}, err
	}

	return parseUnboundStats(&response, url, c.log)
}

// parseUnboundStats transforms the raw API response into the
// collector facing stats. It is split from FetchUnboundStats so the
// parsing logic can be exercised by unit tests without an HTTP round trip.
func parseUnboundStats(response *unboundDNSStatsResponse, url EndpointPath, log *slog.Logger) (UnboundDNSStats, *APICallError) {
	stats := UnboundDNSStats{Values: make(map[string]float64)}

	newError := func(format string, args ...any) *APICallError {
		return &APICallError{
			Endpoint:   string(url),
			Message:    fmt.Sprintf(format, args...),
			StatusCode: 0,
		}
	}

	if response.Status != "" && !strings.EqualFold(response.Status, "ok") {
		return stats, newError("unbound stats returned status %q", response.Status)
	}

	for name, raw := range response.Data {
		if name == unboundHistogramKey {
			// A broken histogram must not take the other stats down with it.
			// A partial histogram would be wrong, so it is dropped whole.
			buckets, err := parseUnboundHistogram(raw)
			if err != nil {
				log.Warn("dropping malformed unbound recursion time histogram",
					"component", "opnsense-client",
					"endpoint", string(url),
					"err", err.Error())
				continue
			}
			stats.Histogram = buckets
			continue
		}

		var node any
		if err := json.Unmarshal(raw, &node); err != nil {
			return stats, newError("unable to decode %q: %s", name, err)
		}
		flattenUnboundStats(name, node, stats.Values)
	}

	uptime, ok := stats.Values["time.up"]
	if !ok {
		return stats, newError("time.up missing from unbound stats. Check that unbound is running")
	}
	stats.UptimeSeconds = uptime

	return stats, nil
}

// flattenUnboundStats walks the nested JSON and writes each numeric leaf
// into out under its dotted unbound stat name.
func flattenUnboundStats(key string, node any, out map[string]float64) {
	switch v := node.(type) {
	case map[string]any:
		for name, child := range v {
			childKey := key
			if name != unboundValueKey {
				childKey = key + "." + name
			}
			flattenUnboundStats(childKey, child, out)
		}
	case string:
		// ParseFloat also accepts "NaN" and "Inf". validUnboundValue drops them.
		if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil && validUnboundValue(f) {
			out[key] = f
		}
	case float64:
		if validUnboundValue(v) {
			out[key] = v
		}
	}
}

// validUnboundValue reports whether v can be a real unbound stat.
func validUnboundValue(v float64) bool {
	return v >= 0 && !math.IsInf(v, 0)
}

func parseUnboundHistogram(raw json.RawMessage) ([]UnboundDNSHistogramBucket, error) {
	var entries []unboundDNSHistogramEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, err
	}

	buckets := make([]UnboundDNSHistogramBucket, 0, len(entries))
	for _, entry := range entries {
		if len(entry.To) != 2 || entry.To[0] < 0 || entry.To[1] < 0 {
			return nil, fmt.Errorf("bucket upper bound %v is not [seconds, microseconds]", entry.To)
		}
		count, err := strconv.ParseUint(entry.Value.String(), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("bucket count %q: %w", entry.Value, err)
		}
		buckets = append(buckets, UnboundDNSHistogramBucket{
			UpperBound: entry.To[0] + entry.To[1]/1e6,
			Count:      count,
		})
	}

	sort.Slice(buckets, func(i, j int) bool {
		return buckets[i].UpperBound < buckets[j].UpperBound
	})
	return buckets, nil
}
