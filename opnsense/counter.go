package opnsense

// Counter is an unsigned value read from the API, usually a kernel
// counter. OK is false when the API sent no usable value. The collector
// then leaves the series out for that scrape, instead of exporting 0 or a
// number near 2^64.
type Counter struct {
	Value uint64
	OK    bool
}

// counterUnderflow is a bound no real count reaches: 2^63 bytes take
// about 23 years at 100 Gbit/s. A FreeBSD counter that goes below zero
// wraps to just under 2^64, so a value at or above this bound is an
// underflow, not a count.
const counterUnderflow uint64 = 1 << 63

// maxLoggedValueLen limits how much of a malformed value is logged.
const maxLoggedValueLen = 64

// counter turns a decoded value into a Counter. Neither problem fails the
// call. A malformed value is logged as a warning. An underflowed value is
// logged at debug level only, because a counter can stay underflowed for
// a long time and would flood the log on every scrape.
func (c *Client) counter(endpoint EndpointPath, field string, v flexUint64) Counter {
	if v.invalid {
		raw := v.raw
		if len(raw) > maxLoggedValueLen {
			raw = raw[:maxLoggedValueLen] + "..."
		}
		c.log.Warn("ignoring malformed counter",
			"endpoint", string(endpoint), "field", field, "value", raw)
		return Counter{}
	}
	if v.value >= counterUnderflow {
		c.log.Debug("ignoring underflowed counter",
			"endpoint", string(endpoint), "field", field, "value", v.value)
		return Counter{}
	}
	return Counter{Value: v.value, OK: true}
}
