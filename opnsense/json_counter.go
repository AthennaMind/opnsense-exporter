package opnsense

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

// counter is an unsigned 64-bit counter that tolerates every shape the OPNsense
// API emits for interface statistics.
//
// The wire value is normally a bare integer. It is not always: a FreeBSD
// counter that underflows is reported by the API as a float in exponent form
// (1.8446744073679895e+19 for a udp.delivered-packets that went negative), and
// encoding/json refuses exponent notation for any integer type, so one such
// counter failed the whole protocol collector on every scrape. A uint64 alone
// does not fix that; the exponent form is what has to be accepted.
//
// A counter is decoded in this order: null or empty is 0; a quoted number is
// unwrapped; an integer is parsed at 64 bits; a fractional or exponent form is
// parsed as a float and converted, saturating at MaxUint64 and never going
// below 0. A token that is none of those becomes 0 rather than an error: one
// unreadable counter must not take the collector down with it.
type counter uint64

func (c *counter) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	*c = 0
	if len(b) == 0 || bytes.Equal(b, []byte("null")) {
		return nil
	}

	// Unwrap a quoted value ("86400" -> 86400) before parsing it.
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return nil
		}
		b = []byte(strings.TrimSpace(s))
		if len(b) == 0 {
			return nil
		}
	}

	if n, err := strconv.ParseUint(string(b), 10, 64); err == nil {
		*c = counter(n)
		return nil
	}

	f, err := strconv.ParseFloat(string(b), 64)
	if err != nil || math.IsNaN(f) || f <= 0 {
		return nil
	}
	if f >= math.MaxUint64 {
		*c = counter(math.MaxUint64)
		return nil
	}
	*c = counter(f)
	return nil
}
