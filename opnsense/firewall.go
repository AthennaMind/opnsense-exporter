package opnsense

// FirewallPFStat holds the pf packet counters of one interface. They are
// uint64 like the pf counters they come from. A counter the API sent no
// usable value for is not OK.
type FirewallPFStat struct {
	InterfaceName string

	In4PassPackets   Counter
	In4BlockPackets  Counter
	Out4PassPackets  Counter
	Out4BlockPackets Counter

	In6PassPackets   Counter
	In6BlockPackets  Counter
	Out6PassPackets  Counter
	Out6BlockPackets Counter
}

// firewallPFStat holds the fields of one interface in the pf statistics
// response that the exporter publishes.
type firewallPFStat struct {
	In4PassPackets   flexUint64 `json:"in4_pass_packets"`
	In4BlockPackets  flexUint64 `json:"in4_block_packets"`
	Out4PassPackets  flexUint64 `json:"out4_pass_packets"`
	Out4BlockPackets flexUint64 `json:"out4_block_packets"`

	In6PassPackets   flexUint64 `json:"in6_pass_packets"`
	In6BlockPackets  flexUint64 `json:"in6_block_packets"`
	Out6PassPackets  flexUint64 `json:"out6_pass_packets"`
	Out6BlockPackets flexUint64 `json:"out6_block_packets"`
}

// firewallPFStatsResponse is the struct returned by the OPNsense API
// when requesting the firewwall statistics by interface. The response is weird json
// that have the interface name as key and the firewallPFStat struct as value
type firewallPFStatsResponse struct {
	Interface map[string]firewallPFStat `json:"interfaces"`
}

type FirewallPFStats struct {
	Interfaces []FirewallPFStat
}

func (c *Client) FetchPFStatsByInterface() (FirewallPFStats, *APICallError) {
	var resp firewallPFStatsResponse
	var data FirewallPFStats

	url, ok := c.endpoints["pfStatisticsByInterface"]
	if !ok {
		return data, &APICallError{
			Endpoint:   "pfStatisticsByInterface",
			Message:    "endpoint not found in client endpoints",
			StatusCode: 0,
		}
	}

	err := c.do("GET", url, nil, &resp)
	if err != nil {
		return data, err
	}

	return c.parsePFStats(url, &resp), nil
}

func (c *Client) parsePFStats(url EndpointPath, resp *firewallPFStatsResponse) FirewallPFStats {
	var data FirewallPFStats
	for k, v := range resp.Interface {
		counter := func(field string, value flexUint64) Counter {
			return c.counter(url, "interfaces."+k+"."+field, value)
		}
		data.Interfaces = append(data.Interfaces, FirewallPFStat{
			InterfaceName:    k,
			In4PassPackets:   counter("in4_pass_packets", v.In4PassPackets),
			In4BlockPackets:  counter("in4_block_packets", v.In4BlockPackets),
			Out4PassPackets:  counter("out4_pass_packets", v.Out4PassPackets),
			Out4BlockPackets: counter("out4_block_packets", v.Out4BlockPackets),
			In6PassPackets:   counter("in6_pass_packets", v.In6PassPackets),
			In6BlockPackets:  counter("in6_block_packets", v.In6BlockPackets),
			Out6PassPackets:  counter("out6_pass_packets", v.Out6PassPackets),
			Out6BlockPackets: counter("out6_block_packets", v.Out6BlockPackets),
		})
	}
	return data
}
