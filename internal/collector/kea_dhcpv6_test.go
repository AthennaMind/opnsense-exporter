package collector

import (
	"slices"
	"testing"
)

// Some OPNsense versions leave pref_lifetime out of the lease rows. A 0 would
// claim the address is deprecated, so the metric is only exported for leases
// that have the field.
func TestKeaDHCPv6CollectorPreferredLifetime(t *testing.T) {
	const metric = "opnsense_kea_dhcpv6_lease_preferred_lifetime"
	tests := []struct {
		name  string
		field string
		want  []float64
	}{
		{"missing", ``, nil},
		{"null", `"pref_lifetime":null,`, nil},
		{"set", `"pref_lifetime":2500,`, []float64{2500}},
		{"zero", `"pref_lifetime":0,`, []float64{0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := `{"total":1,"rowCount":1,"current":1,"rows":[{` + tt.field +
				`"address":"2001:db8::1","prefix_len":128,"hwaddr":"00:00:5e:00:53:01",` +
				`"duid":"00:03:00:01:00:00:5e:00:53:01","iaid":1,"valid_lifetime":4000,` +
				`"expire":1797638418,"hostname":"host1.","state":0,"if":"igb0",` +
				`"if_descr":"LAN","is_reserved":["duid"],"if_name":"lan"}]}`

			got, err := gatherCollector(t, &keaDhcpv6Collector{subsystem: KeaDHCPv6Subsystem}, payload)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got[metric], tt.want) {
				t.Errorf("%s = %v, want %v", metric, got[metric], tt.want)
			}
			if lifetime := got["opnsense_kea_dhcpv6_lease_lifetime"]; !slices.Equal(lifetime, []float64{4000}) {
				t.Errorf("lease_lifetime = %v, want [4000]", lifetime)
			}
		})
	}
}
