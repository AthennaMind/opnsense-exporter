package opnsense

import (
	"encoding/json"
	"math"
	"testing"
)

func TestFlexInt(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    flexInt
		wantErr bool
	}{
		{name: "bare number", in: `86400`, want: 86400},
		{name: "quoted number", in: `"86400"`, want: 86400},
		{name: "empty string", in: `""`, want: 0},
		{name: "null", in: `null`, want: 0},
		{name: "zero string", in: `"0"`, want: 0},
		{name: "infinite lease", in: `"4294967295"`, want: 4294967295},
		{name: "non-numeric string", in: `"abc"`, wantErr: true},
		{name: "array", in: `["x"]`, wantErr: true},
		{name: "overflow", in: `"99999999999999999999"`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var f flexInt
			err := json.Unmarshal([]byte(tt.in), &f)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got value %d", tt.in, f)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tt.in, err)
			}
			if f != tt.want {
				t.Errorf("flexInt(%q) = %d, want %d", tt.in, f, tt.want)
			}
		})
	}
}

func TestParseCounter(t *testing.T) {
	tests := []struct {
		in      string
		want    uint64
		wantErr bool
	}{
		{in: "0", want: 0},
		{in: " 86400 ", want: 86400},
		{in: "2972631254", want: 2972631254},
		{in: "18446744073709551615", want: math.MaxUint64},
		// PHP json_decode turns values above 2^63-1 into floats. This is the
		// value from #112: udp delivered-packets about 29.6M below zero.
		{in: "1.8446744073679895e+19", want: 18446744073679894528},
		{in: "1e3", want: 1000},
		{in: "-0", want: 0},
		{in: "18446744073709551616", want: math.MaxUint64},
		{in: "1e30", want: math.MaxUint64},
		{in: "", wantErr: true},
		{in: "-5", wantErr: true},
		{in: "1.5", wantErr: true},
		{in: "N/A", wantErr: true},
		{in: "NaN", wantErr: true},
		{in: "Inf", wantErr: true},
		{in: "-Inf", wantErr: true},
		{in: "0x10", wantErr: true},
	}
	for _, tt := range tests {
		got, err := parseCounter(tt.in)
		if tt.wantErr {
			if err == nil {
				t.Errorf("parseCounter(%q) = %d, want error", tt.in, got)
			}
			continue
		}
		if err != nil || got != tt.want {
			t.Errorf("parseCounter(%q) = %d, %v, want %d", tt.in, got, err, tt.want)
		}
	}
}

func TestFlexUint64(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    uint64
		invalid bool
	}{
		{name: "bare number", in: `86400`, want: 86400},
		{name: "quoted number", in: `"86400"`, want: 86400},
		{name: "empty string", in: `""`, want: 0},
		{name: "blank string", in: `"  "`, want: 0},
		{name: "null", in: `null`, want: 0},
		{name: "above int32", in: `2972631254`, want: 2972631254},
		{name: "underflowed counter", in: `1.8446744073679895e+19`, want: 18446744073679894528},
		{name: "quoted exponent", in: `"1.8446744073679895e+19"`, want: 18446744073679894528},
		{name: "escaped digits", in: `"\u0034\u0032"`, want: 42},
		{name: "negative", in: `-5`, invalid: true},
		{name: "fraction", in: `1.5`, invalid: true},
		{name: "not a number", in: `"N/A"`, invalid: true},
		{name: "infinity", in: `"Inf"`, invalid: true},
		{name: "bool", in: `true`, invalid: true},
		{name: "object", in: `{"value":1}`, invalid: true},
		{name: "array", in: `[1]`, invalid: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// A neighbour field must survive whatever the counter holds.
			var got struct {
				A flexUint64 `json:"a"`
				B flexUint64 `json:"b"`
			}
			if err := json.Unmarshal([]byte(`{"a":`+tt.in+`,"b":7}`), &got); err != nil {
				t.Fatalf("decode failed for %s: %v", tt.in, err)
			}
			if got.A.invalid != tt.invalid {
				t.Errorf("invalid = %v, want %v", got.A.invalid, tt.invalid)
			}
			if tt.invalid && got.A.raw == "" {
				t.Error("invalid value without raw text")
			}
			if !tt.invalid && got.A.value != tt.want {
				t.Errorf("value = %d, want %d", got.A.value, tt.want)
			}
			if got.B.invalid || got.B.value != 7 {
				t.Errorf("neighbour = %+v, want 7", got.B)
			}
		})
	}
}

func TestFlexStringSlice(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		wantLen int
	}{
		{name: "bare string reserved", in: `"hwaddr"`, wantLen: 1},
		{name: "empty string not reserved", in: `""`, wantLen: 0},
		{name: "null", in: `null`, wantLen: 0},
		{name: "array one", in: `["hwaddr"]`, wantLen: 1},
		{name: "array empty", in: `[]`, wantLen: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s flexStringSlice
			if err := json.Unmarshal([]byte(tt.in), &s); err != nil {
				t.Fatalf("unexpected error for %q: %v", tt.in, err)
			}
			if len(s) != tt.wantLen {
				t.Errorf("flexStringSlice(%q) len = %d, want %d", tt.in, len(s), tt.wantLen)
			}
		})
	}
}

// TestKeaDhcpv4RowAllStringsJSON decodes a lease row in the all-strings shape
// that OPNsense 26.1.x returns from api/kea/leases4/search -- every numeric
// field quoted and is_reserved as a bare string. This is the exact payload
// that made the upstream int/[]string structs fail with
// "cannot unmarshal string into Go struct field ... valid_lifetime of type int".
func TestKeaDhcpv4RowAllStringsJSON(t *testing.T) {
	const payload = `{
		"if": "igc0", "address": "10.0.0.1", "hwaddr": "c8:9e:43:4e:9f:f6",
		"client_id": "", "valid_lifetime": "86400", "expire": "1781118374",
		"subnet_id": "1", "fqdn_fwd": "0", "fqdn_rev": "0", "hostname": "ap",
		"state": "0", "user_context": "", "pool_id": "0", "if_descr": "LAN",
		"if_name": "lan", "mac_info": "NETGEAR", "is_reserved": "hwaddr"
	}`

	var row KeaDhcpv4LeasesRow
	if err := json.Unmarshal([]byte(payload), &row); err != nil {
		t.Fatalf("failed to unmarshal all-strings lease row: %v", err)
	}
	if row.ValidLifetime != 86400 {
		t.Errorf("ValidLifetime = %d, want 86400", row.ValidLifetime)
	}
	if row.Expiration != 1781118374 {
		t.Errorf("Expiration = %d, want 1781118374", row.Expiration)
	}
	if row.State != 0 || row.SubnetId != 1 || row.PoolId != 0 {
		t.Errorf("state/subnet/pool = %d/%d/%d, want 0/1/0", row.State, row.SubnetId, row.PoolId)
	}
	if len(row.IsReserved) != 1 {
		t.Errorf("IsReserved len = %d, want 1 (reserved)", len(row.IsReserved))
	}
}

// An infinite Kea lease is 0xffffffff, above the int range of the 32-bit
// arm/v6 image. It must decode and reach the exported lease unchanged.
func TestKeaInfiniteLeaseOn32Bit(t *testing.T) {
	const payload = `{"rows":[{"if_name":"lan","valid_lifetime":"4294967295","expire":"4294967295"}]}`

	var resp KeaDhcpv4LeasesResponse
	if err := json.Unmarshal([]byte(payload), &resp); err != nil {
		t.Fatalf("failed to unmarshal infinite lease: %v", err)
	}
	leases, err := parseDHCPv4Leases(resp)
	if err != nil {
		t.Fatal(err)
	}
	if got := leases.Leases[0].ValidLifetime; got != 4294967295 {
		t.Errorf("ValidLifetime = %d, want 4294967295", got)
	}
	if got := leases.Leases[0].Expiration; got != 4294967295 {
		t.Errorf("Expiration = %d, want 4294967295", got)
	}
}
