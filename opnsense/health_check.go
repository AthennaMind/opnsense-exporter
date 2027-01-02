package opnsense

import (
	"bytes"
	"encoding/json"
	"strconv"
)

type HealthCheckResponse struct {
	System struct {
		Status string `json:"status"`
	} `json:"System"`
	CrashReporter struct {
		Message    string `json:"message"`
		Status     string `json:"status"`
		StatusCode int    `json:"statusCode"`
	} `json:"CrashReporter"`
	Firewall struct {
		Message    string `json:"message"`
		Status     string `json:"status"`
		StatusCode int    `json:"statusCode"`
	} `json:"Firewall"`
	// OPNsense>25.1 has a different structure
	// See https://github.com/AthennaMind/opnsense-exporter/issues/48#issuecomment-2692494735
	Metadata struct {
		System struct {
			Status interface{} `json:"status"`
		} `json:"System"`
		CrashReporter struct {
			Message    string `json:"message"`
			Status     string `json:"status"`
			StatusCode int    `json:"statusCode"`
		} `json:"CrashReporter"`
		Firewall struct {
			Message    string      `json:"message"`
			Status     interface{} `json:"status"`
			StatusCode int         `json:"statusCode"`
		} `json:"Firewall"`
	} `json:"metadata"`
	Subsystems healthCheckSubsystems `json:"subsystems"`
}

// healthCheckSubsystems is the top-level subsystems section of OPNsense>=25.1.
// It only lists subsystems that have something to report.
type healthCheckSubsystems struct {
	Firewall struct {
		Status string `json:"status"`
	} `json:"firewall"`
}

// UnmarshalJSON accepts [] as well as an object, because PHP encodes an empty
// list of subsystems as an array.
func (s *healthCheckSubsystems) UnmarshalJSON(b []byte) error {
	*s = healthCheckSubsystems{}
	if bytes.Equal(b, []byte("[]")) {
		return nil
	}

	type plain healthCheckSubsystems
	return json.Unmarshal(b, (*plain)(s))
}

// GetMetadataSystemStatus converts the Status field to int, handling both string and int types
func (h *HealthCheckResponse) GetMetadataSystemStatus() int {
	switch v := h.Metadata.System.Status.(type) {
	case int:
		return v
	case float64:
		return int(v)
	case string:
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return 0
}

// GetMetadataFirewallStatus converts the Status field to int, handling both string and int types
func (h *HealthCheckResponse) GetMetadataFirewallStatus() int {
	switch v := h.Metadata.Firewall.Status.(type) {
	case int:
		return v
	case float64:
		return int(v)
	case string:
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return 0
}

const (
	HealthCheckStatusOK = "OK"
	// OPNsense>25.1 has a different value
	// See https://github.com/AthennaMind/opnsense-exporter/issues/48#issuecomment-2692494735
	HealthCheckStatusOK_v25_1 = 2
)

// SystemStatusOK reports whether the health check considers the system
// healthy. Besides the legacy top-level section and the numeric 25.1
// metadata code, some releases report the metadata status as the string
// "OK", which GetMetadataSystemStatus cannot convert.
func (h *HealthCheckResponse) SystemStatusOK() bool {
	if h.System.Status == HealthCheckStatusOK {
		return true
	}
	if s, ok := h.Metadata.System.Status.(string); ok && s == HealthCheckStatusOK {
		return true
	}
	return h.GetMetadataSystemStatus() == HealthCheckStatusOK_v25_1
}

// FirewallStatusOK reports whether the health check considers the
// firewall healthy. Newer OPNsense releases omit the firewall section
// entirely when there is nothing to report, so an absent section
// counts as healthy instead of producing a false negative.
func (h *HealthCheckResponse) FirewallStatusOK() bool {
	if h.Firewall.Status != "" {
		return h.Firewall.Status == HealthCheckStatusOK
	}
	if h.Subsystems.Firewall.Status != "" {
		return h.Subsystems.Firewall.Status == HealthCheckStatusOK
	}
	if h.Metadata.Firewall.Status != nil {
		return h.GetMetadataFirewallStatus() == HealthCheckStatusOK_v25_1
	}
	return true
}

// HealthCheck checks if the OPNsense is up and running.
func (c *Client) HealthCheck() (HealthCheckResponse, error) {
	var resp HealthCheckResponse

	path, ok := c.endpoints["healthCheck"]

	if !ok {
		return HealthCheckResponse{}, &APICallError{
			Endpoint:   "healthCheck",
			Message:    "endpoint not found",
			StatusCode: 0,
		}
	}

	if err := c.do("GET", path, nil, &resp); err != nil {
		return HealthCheckResponse{}, err
	}

	return resp, nil
}
