package opnsense

// protocolStatisticsResponse holds the fields of
// api/diagnostics/interface/get_protocol_statistics that the exporter
// publishes. The API sends about 170 more. They are left out on purpose:
// a field that is not decoded cannot break the decode.
type protocolStatisticsResponse struct {
	Statistics struct {
		TCP struct {
			SentPackets               flexUint64 `json:"sent-packets"`
			ReceivedPackets           flexUint64 `json:"received-packets"`
			TCPConnectionCountByState struct {
				Closed      flexUint64 `json:"CLOSED"`
				Listen      flexUint64 `json:"LISTEN"`
				SynSent     flexUint64 `json:"SYN_SENT"`
				SynRcvd     flexUint64 `json:"SYN_RCVD"`
				Established flexUint64 `json:"ESTABLISHED"`
				CloseWait   flexUint64 `json:"CLOSE_WAIT"`
				FinWait1    flexUint64 `json:"FIN_WAIT_1"`
				Closing     flexUint64 `json:"CLOSING"`
				LastAck     flexUint64 `json:"LAST_ACK"`
				FinWait2    flexUint64 `json:"FIN_WAIT_2"`
				TimeWait    flexUint64 `json:"TIME_WAIT"`
			} `json:"TCP connection count by state"`
		} `json:"tcp"`
		UDP struct {
			ReceivedDatagrams         flexUint64 `json:"received-datagrams"`
			DroppedIncompleteHeaders  flexUint64 `json:"dropped-incomplete-headers"`
			DroppedBadDataLength      flexUint64 `json:"dropped-bad-data-length"`
			DroppedBadChecksum        flexUint64 `json:"dropped-bad-checksum"`
			DroppedNoChecksum         flexUint64 `json:"dropped-no-checksum"`
			DroppedNoSocket           flexUint64 `json:"dropped-no-socket"`
			DroppedBroadcastMulticast flexUint64 `json:"dropped-broadcast-multicast"`
			DroppedFullSocketBuffer   flexUint64 `json:"dropped-full-socket-buffer"`
			DeliveredPackets          flexUint64 `json:"delivered-packets"`
			OutputPackets             flexUint64 `json:"output-packets"`
		} `json:"udp"`
		Icmp struct {
			IcmpCalls                 flexUint64 `json:"icmp-calls"`
			DroppedBadCode            flexUint64 `json:"dropped-bad-code"`
			DroppedTooShort           flexUint64 `json:"dropped-too-short"`
			DroppedBadChecksum        flexUint64 `json:"dropped-bad-checksum"`
			DroppedBadLength          flexUint64 `json:"dropped-bad-length"`
			DroppedMulticastEcho      flexUint64 `json:"dropped-multicast-echo"`
			DroppedMulticastTimestamp flexUint64 `json:"dropped-multicast-timestamp"`
			SentPackets               flexUint64 `json:"sent-packets"`
		} `json:"icmp"`
		Arp struct {
			SentRequests     flexUint64 `json:"sent-requests"`
			ReceivedRequests flexUint64 `json:"received-requests"`
		} `json:"arp"`
	} `json:"statistics"`
}

// ProtocolStatistics holds the protocol counters the exporter publishes.
// They are uint64 like the FreeBSD counters they come from. A counter the
// API sent no usable value for is not OK.
type ProtocolStatistics struct {
	TCPSentPackets            Counter
	TCPReceivedPackets        Counter
	ARPSentRequests           Counter
	ARPReceivedRequests       Counter
	TCPConnectionCountByState map[string]Counter
	ICMPCalls                 Counter
	ICMPSentPackets           Counter
	ICMPDroppedByReason       map[string]Counter
	UDPDeliveredPackets       Counter
	UDPOutputPackets          Counter
	UDPReceivedDatagrams      Counter
	UDPDroppedByReason        map[string]Counter
}

func (c *Client) FetchProtocolStatistics() (ProtocolStatistics, *APICallError) {
	var resp protocolStatisticsResponse
	url, ok := c.endpoints["protocolStatistics"]
	if !ok {
		return ProtocolStatistics{}, &APICallError{
			Endpoint:   "protocolStatistics",
			StatusCode: 404,
			Message:    "endpoint not found in client endpoints",
		}
	}
	if err := c.do("GET", url, nil, &resp); err != nil {
		return ProtocolStatistics{}, err
	}
	return c.parseProtocolStatistics(url, &resp), nil
}

func (c *Client) parseProtocolStatistics(url EndpointPath, resp *protocolStatisticsResponse) ProtocolStatistics {
	tcp, udp, icmp, arp := &resp.Statistics.TCP, &resp.Statistics.UDP, &resp.Statistics.Icmp, &resp.Statistics.Arp
	states := &tcp.TCPConnectionCountByState
	counter := func(field string, v flexUint64) Counter {
		return c.counter(url, "statistics."+field, v)
	}
	state := func(name string, v flexUint64) Counter {
		return counter("tcp.TCP connection count by state."+name, v)
	}

	return ProtocolStatistics{
		TCPSentPackets:      counter("tcp.sent-packets", tcp.SentPackets),
		TCPReceivedPackets:  counter("tcp.received-packets", tcp.ReceivedPackets),
		ARPSentRequests:     counter("arp.sent-requests", arp.SentRequests),
		ARPReceivedRequests: counter("arp.received-requests", arp.ReceivedRequests),
		TCPConnectionCountByState: map[string]Counter{
			"CLOSED":      state("CLOSED", states.Closed),
			"LISTEN":      state("LISTEN", states.Listen),
			"SYN_SENT":    state("SYN_SENT", states.SynSent),
			"SYN_RCVD":    state("SYN_RCVD", states.SynRcvd),
			"ESTABLISHED": state("ESTABLISHED", states.Established),
			"CLOSE_WAIT":  state("CLOSE_WAIT", states.CloseWait),
			"FIN_WAIT_1":  state("FIN_WAIT_1", states.FinWait1),
			"CLOSING":     state("CLOSING", states.Closing),
			"LAST_ACK":    state("LAST_ACK", states.LastAck),
			"FIN_WAIT_2":  state("FIN_WAIT_2", states.FinWait2),
			"TIME_WAIT":   state("TIME_WAIT", states.TimeWait),
		},
		ICMPCalls:       counter("icmp.icmp-calls", icmp.IcmpCalls),
		ICMPSentPackets: counter("icmp.sent-packets", icmp.SentPackets),
		ICMPDroppedByReason: map[string]Counter{
			"BAD_CODE":            counter("icmp.dropped-bad-code", icmp.DroppedBadCode),
			"TOO_SHORT":           counter("icmp.dropped-too-short", icmp.DroppedTooShort),
			"BAD_CHECKSUM":        counter("icmp.dropped-bad-checksum", icmp.DroppedBadChecksum),
			"BAD_LENGTH":          counter("icmp.dropped-bad-length", icmp.DroppedBadLength),
			"MULTICAST_ECHO":      counter("icmp.dropped-multicast-echo", icmp.DroppedMulticastEcho),
			"MULTICAST_TIMESTAMP": counter("icmp.dropped-multicast-timestamp", icmp.DroppedMulticastTimestamp),
		},
		UDPDeliveredPackets:  counter("udp.delivered-packets", udp.DeliveredPackets),
		UDPOutputPackets:     counter("udp.output-packets", udp.OutputPackets),
		UDPReceivedDatagrams: counter("udp.received-datagrams", udp.ReceivedDatagrams),
		UDPDroppedByReason: map[string]Counter{
			"INCOMPLETE_HEADERS":  counter("udp.dropped-incomplete-headers", udp.DroppedIncompleteHeaders),
			"BAD_DATA_LENGTH":     counter("udp.dropped-bad-data-length", udp.DroppedBadDataLength),
			"BAD_CHECKSUM":        counter("udp.dropped-bad-checksum", udp.DroppedBadChecksum),
			"NO_CHECKSUM":         counter("udp.dropped-no-checksum", udp.DroppedNoChecksum),
			"NO_SOCKET":           counter("udp.dropped-no-socket", udp.DroppedNoSocket),
			"BROADCAST_MULTICAST": counter("udp.dropped-broadcast-multicast", udp.DroppedBroadcastMulticast),
			"FULL_SOCKET_BUFFER":  counter("udp.dropped-full-socket-buffer", udp.DroppedFullSocketBuffer),
		},
	}
}
