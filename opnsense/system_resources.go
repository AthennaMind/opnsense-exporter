package opnsense

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// The endpoints in this file back the OPNsense dashboard widgets.
// They are plain MVC API calls since the 24.7 dashboard rework,
// so API key auth works. All of them need the "Lobby: Dashboard"
// privilege.

// Memory is the memory widget data from api/diagnostics/system/system_resources.
type Memory struct {
	TotalBytes float64
	// UsedBytes is what the widget shows as used: all pages that are
	// not free, inactive, cached or laundry. Wired memory, and so the
	// ZFS ARC, counts as used.
	UsedBytes float64
	ARCBytes  float64
	// HasARC is false on systems without ZFS. OPNsense omits the
	// field there, and it must not become a 0 byte ARC sample.
	HasARC bool
}

// SwapDevice is one swap device from api/diagnostics/system/system_swap.
type SwapDevice struct {
	Device     string
	TotalBytes float64
	UsedBytes  float64
}

// Disk is one mounted filesystem from api/diagnostics/system/system_disk.
type Disk struct {
	Device     string
	Type       string
	Mountpoint string
	TotalBytes float64
	UsedBytes  float64
	// AvailableBytes can be negative on UFS when root used the
	// reserved space.
	AvailableBytes float64
}

// SystemTime is the uptime and load data from api/diagnostics/system/system_time.
type SystemTime struct {
	UptimeSeconds float64
	Load1         float64
	Load5         float64
	Load15        float64
}

// uptimeRegex matches the uptime string OPNsense builds in
// SystemController::formatUptime. Examples are "14 days, 19:07:20",
// "1 day, 00:00:05" and "19:07:20". The day word passes through
// gettext and can be translated, so any non digit text is accepted
// between the day count and the comma.
var uptimeRegex = regexp.MustCompile(`^(?:(\d+)\D*,\s*)?(\d+):(\d{2}):(\d{2})$`)

func (c *Client) FetchMemory() (Memory, *APICallError) {
	var resp struct {
		Memory struct {
			Total json.Number `json:"total"`
			Used  json.Number `json:"used"`
			ARC   json.Number `json:"arc"`
		} `json:"memory"`
	}

	path, ok := c.endpoints["systemResources"]
	if !ok {
		return Memory{}, &APICallError{Endpoint: "systemResources", Message: "endpoint not found"}
	}
	if err := c.do("GET", path, nil, &resp); err != nil {
		return Memory{}, err
	}

	// When the sysctl read fails OPNsense sends {"memory":{"used":"N/A"}}.
	// That fails the json.Number decode above. A missing total is
	// caught here, so neither case becomes zero memory.
	total, err := parseNonNegative(resp.Memory.Total)
	if err != nil {
		return Memory{}, &APICallError{Endpoint: string(path), Message: "invalid memory total: " + err.Error()}
	}
	used, err := parseNonNegative(resp.Memory.Used)
	if err != nil {
		return Memory{}, &APICallError{Endpoint: string(path), Message: "invalid memory used: " + err.Error()}
	}

	data := Memory{TotalBytes: total, UsedBytes: used}
	if resp.Memory.ARC != "" {
		arc, err := parseNonNegative(resp.Memory.ARC)
		if err != nil {
			return Memory{}, &APICallError{Endpoint: string(path), Message: "invalid memory arc: " + err.Error()}
		}
		data.ARCBytes = arc
		data.HasARC = true
	}
	return data, nil
}

func (c *Client) FetchSwap() ([]SwapDevice, *APICallError) {
	var resp struct {
		// A pointer tells a box without swap ({"swap":[]})
		// apart from a failed backend call (null or {}).
		Swap *[]struct {
			Device string      `json:"device"`
			Total  json.Number `json:"total"`
			Used   json.Number `json:"used"`
		} `json:"swap"`
	}

	path, ok := c.endpoints["systemSwap"]
	if !ok {
		return nil, &APICallError{Endpoint: "systemSwap", Message: "endpoint not found"}
	}
	if err := c.do("GET", path, nil, &resp); err != nil {
		return nil, err
	}
	if resp.Swap == nil {
		return nil, &APICallError{Endpoint: string(path), Message: "response has no swap list"}
	}

	seen := make(map[string]struct{}, len(*resp.Swap))
	devices := make([]SwapDevice, 0, len(*resp.Swap))
	for _, row := range *resp.Swap {
		if _, dup := seen[row.Device]; dup {
			// Two samples with the same labels fail the whole scrape.
			continue
		}
		seen[row.Device] = struct{}{}

		// swapinfo -k reports 1024 byte blocks.
		total, err := parseNonNegative(row.Total)
		if err != nil {
			return nil, &APICallError{Endpoint: string(path), Message: fmt.Sprintf("invalid swap total for %q: %s", row.Device, err)}
		}
		used, err := parseNonNegative(row.Used)
		if err != nil {
			return nil, &APICallError{Endpoint: string(path), Message: fmt.Sprintf("invalid swap used for %q: %s", row.Device, err)}
		}
		devices = append(devices, SwapDevice{
			Device:     row.Device,
			TotalBytes: total * 1024,
			UsedBytes:  used * 1024,
		})
	}
	return devices, nil
}

func (c *Client) FetchDisks() ([]Disk, *APICallError) {
	var resp struct {
		Devices *[]struct {
			Device         string      `json:"device"`
			Type           string      `json:"type"`
			Mountpoint     string      `json:"mountpoint"`
			TotalBytes     json.Number `json:"total_bytes"`
			UsedBytes      json.Number `json:"used_bytes"`
			AvailableBytes json.Number `json:"available_bytes"`
		} `json:"devices"`
	}

	path, ok := c.endpoints["systemDisk"]
	if !ok {
		return nil, &APICallError{Endpoint: "systemDisk", Message: "endpoint not found"}
	}
	if err := c.do("GET", path, nil, &resp); err != nil {
		return nil, err
	}
	if resp.Devices == nil {
		return nil, &APICallError{Endpoint: string(path), Message: "response has no devices list"}
	}

	type diskKey struct{ device, fsType, mountpoint string }
	seen := make(map[diskKey]struct{}, len(*resp.Devices))
	disks := make([]Disk, 0, len(*resp.Devices))
	for _, row := range *resp.Devices {
		key := diskKey{row.Device, row.Type, row.Mountpoint}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}

		// The byte fields exist since OPNsense 26.7.5. Older releases
		// only send rounded strings like "1.65G".
		if row.TotalBytes == "" {
			return nil, &APICallError{
				Endpoint: string(path),
				Message:  "devices have no total_bytes field; disk metrics need OPNsense 26.7.5 or newer",
			}
		}
		total, err := parseNonNegative(row.TotalBytes)
		if err != nil {
			return nil, &APICallError{Endpoint: string(path), Message: fmt.Sprintf("invalid total_bytes for %q: %s", row.Mountpoint, err)}
		}
		used, err := parseNonNegative(row.UsedBytes)
		if err != nil {
			return nil, &APICallError{Endpoint: string(path), Message: fmt.Sprintf("invalid used_bytes for %q: %s", row.Mountpoint, err)}
		}
		available, err := parseFinite(row.AvailableBytes)
		if err != nil {
			return nil, &APICallError{Endpoint: string(path), Message: fmt.Sprintf("invalid available_bytes for %q: %s", row.Mountpoint, err)}
		}
		disks = append(disks, Disk{
			Device:         row.Device,
			Type:           row.Type,
			Mountpoint:     row.Mountpoint,
			TotalBytes:     total,
			UsedBytes:      used,
			AvailableBytes: available,
		})
	}
	return disks, nil
}

func (c *Client) FetchSystemTime() (SystemTime, *APICallError) {
	var resp struct {
		Uptime  string `json:"uptime"`
		LoadAvg string `json:"loadavg"`
	}

	path, ok := c.endpoints["systemTime"]
	if !ok {
		return SystemTime{}, &APICallError{Endpoint: "systemTime", Message: "endpoint not found"}
	}
	if err := c.do("GET", path, nil, &resp); err != nil {
		return SystemTime{}, err
	}

	uptime, err := parseUptime(resp.Uptime)
	if err != nil {
		return SystemTime{}, &APICallError{Endpoint: string(path), Message: err.Error()}
	}
	load, err := parseLoadAvg(resp.LoadAvg)
	if err != nil {
		return SystemTime{}, &APICallError{Endpoint: string(path), Message: err.Error()}
	}
	return SystemTime{
		UptimeSeconds: uptime,
		Load1:         load[0],
		Load5:         load[1],
		Load15:        load[2],
	}, nil
}

func parseUptime(value string) (float64, error) {
	m := uptimeRegex.FindStringSubmatch(strings.TrimSpace(value))
	if m == nil {
		return 0, fmt.Errorf("invalid uptime %q", value)
	}
	var days float64
	if m[1] != "" {
		d, err := strconv.ParseUint(m[1], 10, 32)
		if err != nil {
			return 0, fmt.Errorf("invalid uptime %q: %w", value, err)
		}
		days = float64(d)
	}
	hours, err := strconv.ParseUint(m[2], 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid uptime %q: %w", value, err)
	}
	// The regex guarantees two digits, so these cannot fail.
	minutes, _ := strconv.ParseUint(m[3], 10, 8)
	seconds, _ := strconv.ParseUint(m[4], 10, 8)
	if minutes > 59 || seconds > 59 {
		return 0, fmt.Errorf("invalid uptime %q", value)
	}
	return days*86400 + float64(hours*3600+minutes*60+seconds), nil
}

// parseLoadAvg parses "0.38, 0.22, 0.18". OPNsense sends a translated
// "N/A" when the sysctl output is unexpected, and that is an error.
func parseLoadAvg(value string) ([3]float64, error) {
	var load [3]float64
	parts := strings.Split(value, ",")
	if len(parts) != 3 {
		return load, fmt.Errorf("invalid load average %q", value)
	}
	for i, part := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return load, fmt.Errorf("invalid load average %q", value)
		}
		load[i] = v
	}
	return load, nil
}

// parseFinite parses a JSON number that may arrive quoted or bare.
// An empty value means the field was missing or null.
func parseFinite(value json.Number) (float64, error) {
	if value == "" {
		return 0, fmt.Errorf("missing value")
	}
	v, err := strconv.ParseFloat(value.String(), 64)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("value %q is not finite", value)
	}
	return v, nil
}

func parseNonNegative(value json.Number) (float64, error) {
	v, err := parseFinite(value)
	if err != nil {
		return 0, err
	}
	if v < 0 {
		return 0, fmt.Errorf("value %q is negative", value)
	}
	return v, nil
}
