package opnsense

// interfaceDetails holds the fields of one interface in
// api/diagnostics/traffic/interface that the exporter publishes. The API
// sends the numbers as strings. flexUint64 also accepts bare numbers, so
// a change of that shape does not break the decode.
type interfaceDetails struct {
	Name                  string     `json:"name"`
	Device                string     `json:"device"`
	Type                  string     `json:"type"`
	MTU                   flexUint64 `json:"mtu"`
	PacketsReceived       flexUint64 `json:"packets received"`
	PacketsTransmitted    flexUint64 `json:"packets transmitted"`
	BytesReceived         flexUint64 `json:"bytes received"`
	BytesTransmitted      flexUint64 `json:"bytes transmitted"`
	OutputErrors          flexUint64 `json:"output errors"`
	InputErrors           flexUint64 `json:"input errors"`
	Collisions            flexUint64 `json:"collisions"`
	MulticastsReceived    flexUint64 `json:"multicasts received"`
	MulticastsTransmitted flexUint64 `json:"multicasts transmitted"`
}

// interfaceResponse is the struct returned by the OPNsense API
// when requesting the interfaces. The response is weird json
// that have the interface name as key and the interfaceDetails struct as value
type interfaceResponse struct {
	Interface map[string]interfaceDetails `json:"interfaces"`
}

// Interface holds the traffic counters of one interface. They are uint64
// like the kernel counters they come from. A counter the API sent no
// usable value for is not OK.
type Interface struct {
	Name                  string
	Device                string
	Type                  string
	MTU                   Counter
	PacketsReceived       Counter
	PacketsTransmitted    Counter
	BytesReceived         Counter
	BytesTransmitted      Counter
	MulticastsReceived    Counter
	MulticastsTransmitted Counter
	InputErrors           Counter
	OutputErrors          Counter
	Collisions            Counter
}

type Interfaces struct {
	Interfaces []Interface
}

func (c *Client) FetchInterfaces() (Interfaces, *APICallError) {
	var resp interfaceResponse
	var data Interfaces

	url, ok := c.endpoints["interfaces"]
	if !ok {
		return data, &APICallError{
			Endpoint:   "interfaces",
			Message:    "endpoint not found in client endpoints",
			StatusCode: 0,
		}
	}

	err := c.do("GET", url, nil, &resp)
	if err != nil {
		return data, err
	}

	return c.parseInterfaces(url, &resp), nil
}

func (c *Client) parseInterfaces(url EndpointPath, resp *interfaceResponse) Interfaces {
	var data Interfaces
	for key, v := range resp.Interface {
		counter := func(field string, value flexUint64) Counter {
			return c.counter(url, "interfaces."+key+"."+field, value)
		}
		data.Interfaces = append(data.Interfaces, Interface{
			Name:                  v.Name,
			Device:                v.Device,
			Type:                  v.Type,
			MTU:                   counter("mtu", v.MTU),
			PacketsReceived:       counter("packets received", v.PacketsReceived),
			PacketsTransmitted:    counter("packets transmitted", v.PacketsTransmitted),
			BytesReceived:         counter("bytes received", v.BytesReceived),
			BytesTransmitted:      counter("bytes transmitted", v.BytesTransmitted),
			MulticastsReceived:    counter("multicasts received", v.MulticastsReceived),
			MulticastsTransmitted: counter("multicasts transmitted", v.MulticastsTransmitted),
			InputErrors:           counter("input errors", v.InputErrors),
			OutputErrors:          counter("output errors", v.OutputErrors),
			Collisions:            counter("collisions", v.Collisions),
		})
	}
	return data
}
