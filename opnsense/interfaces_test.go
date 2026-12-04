package opnsense

import (
	"log/slog"
	"testing"
)

const interfacesPath = "/api/diagnostics/traffic/interface"

// Interface counters pass 2^31 after 2 GiB of traffic. On the 32-bit
// arm/v6 image they failed to parse as int and the collector stopped (#80).
// An odd value now costs only its own series and is logged.
func TestFetchInterfacesCounters(t *testing.T) {
	const payload = `{"interfaces": {"lan": {
		"name": "LAN", "device": "igc1", "type": "Ethernet", "mtu": "1500",
		"bytes received": "2972631254", "bytes transmitted": 2707193414804,
		"packets received": "4294967296", "packets transmitted": "18446744073709551615",
		"multicasts received": "1.8446744073679895e+19", "multicasts transmitted": "",
		"input errors": "N/A", "output errors": "2", "collisions": "3",
		"line rate": "1000000000 bit/s", "flags": {"unexpected": true}
	}}}`
	rec := &logRecorder{}
	client := newTestClientWithLogger(t, interfacesPath, 200, payload, slog.New(rec))

	data, err := client.FetchInterfaces()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(data.Interfaces) != 1 {
		t.Fatalf("got %d interfaces, want 1", len(data.Interfaces))
	}
	iface := data.Interfaces[0]
	if iface.Name != "LAN" || iface.Device != "igc1" || iface.Type != "Ethernet" {
		t.Errorf("labels = %q/%q/%q", iface.Name, iface.Device, iface.Type)
	}
	for name, tc := range map[string]struct {
		got  Counter
		want Counter
	}{
		"MTU":                   {iface.MTU, Counter{1500, true}},
		"BytesReceived":         {iface.BytesReceived, Counter{2972631254, true}},
		"BytesTransmitted":      {iface.BytesTransmitted, Counter{2707193414804, true}},
		"PacketsReceived":       {iface.PacketsReceived, Counter{4294967296, true}},
		"PacketsTransmitted":    {iface.PacketsTransmitted, Counter{}},
		"MulticastsReceived":    {iface.MulticastsReceived, Counter{}},
		"MulticastsTransmitted": {iface.MulticastsTransmitted, Counter{0, true}},
		"InputErrors":           {iface.InputErrors, Counter{}},
		"OutputErrors":          {iface.OutputErrors, Counter{2, true}},
		"Collisions":            {iface.Collisions, Counter{3, true}},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %+v, want %+v", name, tc.got, tc.want)
		}
	}
	warns := rec.at(slog.LevelWarn)
	if len(warns) != 1 || warns[0].attrs["field"] != "interfaces.lan.input errors" || warns[0].attrs["value"] != "N/A" {
		t.Errorf("warnings = %+v, want one for interfaces.lan.input errors", warns)
	}
}
