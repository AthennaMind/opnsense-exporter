package opnsense

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// flexInt is an integer that tolerates the inconsistent JSON shapes the
// OPNsense MVC API uses for numeric Kea lease fields. Depending on the
// OPNsense release and Kea plugin build, a field such as valid_lifetime,
// expire, state, subnet_id or pool_id may arrive as a bare JSON number
// (86400), a quoted number ("86400"), an empty string ("") or null. All of
// these decode into an int64.
//
// Bounds: the token is parsed at 64 bits on every platform. Lease values
// need that range even on the 32-bit arm/v6 image: valid_lifetime tops out
// at 0xffffffff (4294967295, the "infinite" lease) and expire is a unix
// timestamp. A value that overflows int64, or any non-numeric token, is
// returned as an error rather than silently coerced to 0, so a malformed
// payload surfaces loudly instead of emitting a wrong metric. Empty
// string and null are treated as a legitimate "absent" value and decode
// to 0.
type flexInt int64

func (f *flexInt) UnmarshalJSON(b []byte) error {
	s, err := jsonNumberText(b)
	if err != nil {
		return fmt.Errorf("flexInt: %w", err)
	}
	if s == "" {
		*f = 0
		return nil
	}

	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return fmt.Errorf("flexInt: cannot parse %q as integer: %w", s, err)
	}
	*f = flexInt(n)
	return nil
}

// flexUint64 is a kernel counter in JSON. It accepts a bare or quoted
// number in every form parseCounter accepts. Like flexInt, an empty
// string and null mean absent and decode to 0.
//
// It never fails the decode. A value it cannot read, such as "N/A" or an
// object, is kept in raw with invalid set. So one odd field does not cost
// every other value in the response. Client.counter turns it into a
// Counter and logs the problem.
type flexUint64 struct {
	value   uint64
	invalid bool
	raw     string
}

func (f *flexUint64) UnmarshalJSON(b []byte) error {
	*f = flexUint64{}
	s, err := jsonNumberText(b)
	if err != nil {
		f.invalid, f.raw = true, string(b)
		return nil
	}
	if s == "" {
		return nil
	}

	n, err := parseCounter(s)
	if err != nil {
		f.invalid, f.raw = true, s
		return nil
	}
	f.value = n
	return nil
}

// parseCounter parses a kernel counter. FreeBSD counters are uint64, but
// OPNsense passes them through PHP json_decode, which turns any value
// above 2^63-1 into a float. Such a value arrives in exponent form, for
// example 1.8446744073679895e+19 for a counter that went below zero. So a
// whole, non-negative float is accepted too. It saturates at MaxUint64.
// Anything else is an error.
func parseCounter(s string) (uint64, error) {
	s = strings.TrimSpace(s)
	if n, err := strconv.ParseUint(s, 10, 64); err == nil {
		return n, nil
	}

	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f != math.Trunc(f) {
		return 0, fmt.Errorf("cannot parse %q as counter", s)
	}
	if f >= 0x1p64 {
		return math.MaxUint64, nil
	}
	return uint64(f), nil
}

// jsonNumberText returns the text of a JSON number that may be quoted.
// A quoted value is decoded as a JSON string first, so any escaping is
// handled before it is parsed. null and an empty string give "".
func jsonNumberText(b []byte) (string, error) {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || bytes.Equal(b, []byte("null")) {
		return "", nil
	}
	if b[0] != '"' {
		return string(b), nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return "", err
	}
	return strings.TrimSpace(s), nil
}

// flexStringSlice is a []string that tolerates the OPNsense MVC API
// returning the Kea is_reserved field either as a JSON array (["hwaddr"])
// or as a bare string ("hwaddr" for a reserved lease, "" otherwise). A
// non-empty string becomes a single-element slice; an empty string or null
// becomes an empty slice, so callers can keep using len() to detect whether
// a lease is reserved.
type flexStringSlice []string

func (s *flexStringSlice) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || bytes.Equal(b, []byte("null")) {
		*s = nil
		return nil
	}

	if b[0] == '[' {
		var arr []string
		if err := json.Unmarshal(b, &arr); err != nil {
			return fmt.Errorf("flexStringSlice: %w", err)
		}
		*s = arr
		return nil
	}

	var str string
	if err := json.Unmarshal(b, &str); err != nil {
		return fmt.Errorf("flexStringSlice: %w", err)
	}
	if strings.TrimSpace(str) == "" {
		*s = nil
		return nil
	}
	*s = flexStringSlice{str}
	return nil
}
