package opnsense

import (
	"log/slog"
	"regexp"
	"strconv"
	"strings"
)

// GatewayStatus is the custom type that represents the status of a gateway
type GatewayStatusType int

const (
	GatewayStatusOffline GatewayStatusType = iota
	GatewayStatusOnline
	GatewayStatusUnknown
	GatewayStatusPeding
	GatewayStatusLoss
	GatewayStatusLatency
	GatewayStatusForcedDown
)

// gatewayConfigurationResponse is the response from the OPNsense API that contains the gateways configuration details
type gatewayConfigurationResponse struct {
	Total    int `json:"total"`
	RowCount int `json:"rowCount"`
	Current  int `json:"current"`
	Rows     []struct {
		Disabled             bool        `json:"disabled"`
		Name                 string      `json:"name"`
		Description          string      `json:"descr"`
		HardwareInterface    string      `json:"interface"`
		IPProtocol           string      `json:"ipprotocol"`
		Gateway              string      `json:"gateway"`
		DefaultGateway       bool        `json:"defaultgw"`
		FarGateway           string      `json:"fargw"`
		MonitorDisable       string      `json:"monitor_disable"`
		MonitorNoRoute       string      `json:"monitor_noroute"`
		Monitor              string      `json:"monitor"`
		ForceDown            string      `json:"force_down"`
		Priority             interface{} `json:"priority"`
		Weight               string      `json:"weight"`
		LatencyLow           string      `json:"latencylow"`
		CurrentLatencyLow    string      `json:"current_latencylow"`
		LatencyHigh          string      `json:"latencyhigh"`
		CurrentLatencyHigh   string      `json:"current_latencyhigh"`
		LossLow              string      `json:"losslow"`
		CurrentLossLow       string      `json:"current_losslow"`
		LossHigh             string      `json:"losshigh"`
		CurrentLossHigh      string      `json:"current_losshigh"`
		Interval             string      `json:"interval"`
		CurrentInterval      string      `json:"current_interval"`
		TimePeriod           string      `json:"time_period"`
		CurrentTimePeriod    string      `json:"current_time_period"`
		LossInterval         string      `json:"loss_interval"`
		CurrentLossInterval  string      `json:"current_loss_interval"`
		DataLength           string      `json:"data_length"`
		CurrentDataLength    string      `json:"current_data_length"`
		UUID                 string      `json:"uuid"`
		Interface            string      `json:"if"`
		Attribute            int         `json:"attribute"`
		Dynamic              bool        `json:"dynamic"`
		Virtual              bool        `json:"virtual"`
		Upstream             bool        `json:"upstream"`
		InterfaceDescription string      `json:"interface_descr"`
		Status               string      `json:"status"`
		Delay                string      `json:"delay"`
		StdDev               string      `json:"stddev"`
		Loss                 string      `json:"loss"`
		LabelClass           string      `json:"label_class"`
	} `json:"rows"`
}

type Gateway struct {
	Name                 string
	Description          string
	Enabled              bool
	HardwareInterface    string
	IPProtocol           string
	Gateway              string
	DefaultGateway       bool
	FarGateway           string
	MonitorEnabled       bool
	MonitorNoRoute       bool
	Monitor              string
	ForceDown            bool
	Priority             string
	Weight               string
	LatencyLow           string
	LatencyHigh          string
	LossLow              string
	LossHigh             string
	Interval             string
	TimePeriod           string
	LossInterval         string
	DataLength           string
	UUID                 string
	Interface            string
	Attribute            int
	Dynamic              bool
	Virtual              bool
	Upstream             bool
	InterfaceDescription string
	Status               GatewayStatusType
	Delay                float64
	StdDev               float64
	Loss                 float64
	LabelClass           string
}

type Gateways struct {
	Gateways []Gateway
}

// convertPriorityToString converts priority from interface{} to string
func convertPriorityToString(priority interface{}) string {
	switch v := priority.(type) {
	case string:
		return v
	case int:
		return strconv.Itoa(v)
	case float64:
		return strconv.Itoa(int(v))
	default:
		return ""
	}
}

// parseGatewayStatus parses a string status to a GatewayStatus type.
// OPNsense may report combined statuses such as "Latency, Packetloss";
// the worst component wins (Offline > ForcedDown > Loss > Latency > Pending > Online).
func parseGatewayStatus(statusTranslated string, logger *slog.Logger, originalStatus string) GatewayStatusType {
	worst := GatewayStatusType(-1)
	worstRank := -1
	rank := map[GatewayStatusType]int{
		GatewayStatusOnline:     0,
		GatewayStatusPeding:     1,
		GatewayStatusLatency:    2,
		GatewayStatusLoss:       3,
		GatewayStatusForcedDown: 4,
		GatewayStatusOffline:    5,
	}
	for _, part := range strings.Split(statusTranslated, ",") {
		var s GatewayStatusType
		switch strings.TrimSpace(part) {
		case "Online":
			s = GatewayStatusOnline
		case "Offline":
			s = GatewayStatusOffline
		case "Pending":
			s = GatewayStatusPeding
		case "Packetloss":
			s = GatewayStatusLoss
		case "Latency":
			s = GatewayStatusLatency
		case "Offline (forced)":
			s = GatewayStatusForcedDown
		default:
			logger.Warn("unknown gateway status detected", "status", originalStatus)
			return GatewayStatusUnknown
		}
		if r := rank[s]; r > worstRank {
			worstRank = r
			worst = s
		}
	}
	if worstRank < 0 {
		logger.Warn("unknown gateway status detected", "status", originalStatus)
		return GatewayStatusUnknown
	}
	return worst
}

// gatewayValueUnavailable is what OPNsense sends for delay, stddev and
// loss when dpinger has no data for a gateway, for example while it is
// pending or has no address yet. See SettingsController::searchGatewayAction
// and scripts/routes/gateway_status.php in opnsense/core.
const gatewayValueUnavailable = "~"

// parseGatewayMonitorValue parses a dpinger value like "1.2 ms" or
// "0.0 %". Unavailable values return -1 like disabled gateways do,
// without the warning a malformed value gets.
func (c *Client) parseGatewayMonitorValue(value string, regex *regexp.Regexp, suffix, name string) float64 {
	if strings.TrimSpace(value) == gatewayValueUnavailable {
		return -1.0
	}
	return parseStringToFloatWithReplace(value, regex, suffix, name, c.log)
}

// FetchGateways fetches the gateways status details from the OPNsense API
// and returns a safe wrapper Gateways struct.
func (c *Client) FetchGateways() (Gateways, *APICallError) {
	var resp gatewayConfigurationResponse
	var data Gateways

	url, ok := c.endpoints["gatewaysStatus"]
	if !ok {
		return data, &APICallError{
			Endpoint:   "gateways",
			Message:    "endpoint not found in client endpoints",
			StatusCode: 0,
		}
	}
	err := c.do("GET", url, nil, &resp)
	if err != nil {
		return data, err
	}

	for _, v := range resp.Rows {
		delay := -1.0
		stdDev := -1.0
		loss := -1.0
		if !v.Disabled && !parseStringToBool(v.MonitorDisable) {
			delay = c.parseGatewayMonitorValue(v.Delay, c.gatewayRTTRegex, " ms", "rtt")
			stdDev = c.parseGatewayMonitorValue(v.StdDev, c.gatewayRTTRegex, " ms", "rttd")
			loss = c.parseGatewayMonitorValue(v.Loss, c.gatewayLossRegex, " %", "loss")
		}

		g := Gateway{
			Name:                 v.Name,
			Description:          v.Description,
			Enabled:              !v.Disabled,
			HardwareInterface:    v.HardwareInterface,
			IPProtocol:           v.IPProtocol,
			Gateway:              v.Gateway,
			DefaultGateway:       v.DefaultGateway,
			FarGateway:           v.FarGateway,
			MonitorEnabled:       !parseStringToBool(v.MonitorDisable),
			MonitorNoRoute:       parseStringToBool(v.MonitorNoRoute),
			Monitor:              v.Monitor,
			ForceDown:            parseStringToBool(v.ForceDown),
			Priority:             convertPriorityToString(v.Priority),
			Weight:               v.Weight,
			LatencyLow:           v.LatencyLow,
			LatencyHigh:          v.LatencyHigh,
			LossLow:              v.LossLow,
			LossHigh:             v.LossHigh,
			Interval:             v.Interval,
			TimePeriod:           v.TimePeriod,
			LossInterval:         v.LossInterval,
			DataLength:           v.DataLength,
			UUID:                 v.UUID,
			Interface:            v.Interface,
			Attribute:            v.Attribute,
			Dynamic:              v.Dynamic,
			Virtual:              v.Virtual,
			Upstream:             v.Upstream,
			InterfaceDescription: v.InterfaceDescription,
			Status:               parseGatewayStatus(v.Status, c.log, v.Status),
			Delay:                delay,
			StdDev:               stdDev,
			Loss:                 loss,
			LabelClass:           v.LabelClass,
		}

		// A setting left empty uses the OPNsense default, which the API
		// reports in the matching current_* field. Each field falls
		// back on its own. A switch here only filled the first one.
		for _, f := range []struct {
			value   *string
			current string
		}{
			{&g.LatencyLow, v.CurrentLatencyLow},
			{&g.LatencyHigh, v.CurrentLatencyHigh},
			{&g.LossLow, v.CurrentLossLow},
			{&g.LossHigh, v.CurrentLossHigh},
			{&g.Interval, v.CurrentInterval},
			{&g.TimePeriod, v.CurrentTimePeriod},
			{&g.LossInterval, v.CurrentLossInterval},
			{&g.DataLength, v.CurrentDataLength},
		} {
			if *f.value == "" {
				*f.value = f.current
			}
		}

		data.Gateways = append(data.Gateways, g)
	}

	return data, nil
}
