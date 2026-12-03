package opnsense

type protocolStatisticsResponse struct {
	Statistics struct {
		TCP struct {
			SentPackets                           counter `json:"sent-packets"`
			SentDataPackets                       counter `json:"sent-data-packets"`
			SentDataBytes                         counter `json:"sent-data-bytes"`
			SentRetransmittedPackets              counter `json:"sent-retransmitted-packets"`
			SentRetransmittedBytes                counter `json:"sent-retransmitted-bytes"`
			SentUnnecessaryRetransmittedPackets   counter `json:"sent-unnecessary-retransmitted-packets"`
			SentResendsByMtuDiscovery             counter `json:"sent-resends-by-mtu-discovery"`
			SentAckOnlyPackets                    counter `json:"sent-ack-only-packets"`
			SentPacketsDelayed                    counter `json:"sent-packets-delayed"`
			SentUrgOnlyPackets                    counter `json:"sent-urg-only-packets"`
			SentWindowProbePackets                counter `json:"sent-window-probe-packets"`
			SentWindowUpdatePackets               counter `json:"sent-window-update-packets"`
			SentControlPackets                    counter `json:"sent-control-packets"`
			ReceivedPackets                       counter `json:"received-packets"`
			ReceivedAckPackets                    counter `json:"received-ack-packets"`
			ReceivedAckBytes                      counter `json:"received-ack-bytes"`
			ReceivedDuplicateAcks                 counter `json:"received-duplicate-acks"`
			ReceivedUDPTunneledPkts               counter `json:"received-udp-tunneled-pkts"`
			ReceivedBadUDPTunneledPkts            counter `json:"received-bad-udp-tunneled-pkts"`
			ReceivedAcksForUnsentData             counter `json:"received-acks-for-unsent-data"`
			ReceivedInSequencePackets             counter `json:"received-in-sequence-packets"`
			ReceivedInSequenceBytes               counter `json:"received-in-sequence-bytes"`
			ReceivedCompletelyDuplicatePackets    counter `json:"received-completely-duplicate-packets"`
			ReceivedCompletelyDuplicateBytes      counter `json:"received-completely-duplicate-bytes"`
			ReceivedOldDuplicatePackets           counter `json:"received-old-duplicate-packets"`
			ReceivedSomeDuplicatePackets          counter `json:"received-some-duplicate-packets"`
			ReceivedSomeDuplicateBytes            counter `json:"received-some-duplicate-bytes"`
			ReceivedOutOfOrder                    counter `json:"received-out-of-order"`
			ReceivedOutOfOrderBytes               counter `json:"received-out-of-order-bytes"`
			ReceivedAfterWindowPackets            counter `json:"received-after-window-packets"`
			ReceivedAfterWindowBytes              counter `json:"received-after-window-bytes"`
			ReceivedWindowProbes                  counter `json:"received-window-probes"`
			ReceiveWindowUpdatePackets            counter `json:"receive-window-update-packets"`
			ReceivedAfterClosePackets             counter `json:"received-after-close-packets"`
			DiscardBadChecksum                    counter `json:"discard-bad-checksum"`
			DiscardBadHeaderOffset                counter `json:"discard-bad-header-offset"`
			DiscardTooShort                       counter `json:"discard-too-short"`
			DiscardReassemblyQueueFull            counter `json:"discard-reassembly-queue-full"`
			ConnectionRequests                    counter `json:"connection-requests"`
			ConnectionsAccepts                    counter `json:"connections-accepts"`
			BadConnectionAttempts                 counter `json:"bad-connection-attempts"`
			ListenQueueOverflows                  counter `json:"listen-queue-overflows"`
			IgnoredInWindowResets                 counter `json:"ignored-in-window-resets"`
			ConnectionsEstablished                counter `json:"connections-established"`
			ConnectionsHostcacheRtt               counter `json:"connections-hostcache-rtt"`
			ConnectionsHostcacheRttvar            counter `json:"connections-hostcache-rttvar"`
			ConnectionsHostcacheSsthresh          counter `json:"connections-hostcache-ssthresh"`
			ConnectionsClosed                     counter `json:"connections-closed"`
			ConnectionDrops                       counter `json:"connection-drops"`
			ConnectionsUpdatedRttOnClose          counter `json:"connections-updated-rtt-on-close"`
			ConnectionsUpdatedVarianceOnClose     counter `json:"connections-updated-variance-on-close"`
			ConnectionsUpdatedSsthreshOnClose     counter `json:"connections-updated-ssthresh-on-close"`
			EmbryonicConnectionsDropped           counter `json:"embryonic-connections-dropped"`
			SegmentsUpdatedRtt                    counter `json:"segments-updated-rtt"`
			SegmentUpdateAttempts                 counter `json:"segment-update-attempts"`
			RetransmitTimeouts                    counter `json:"retransmit-timeouts"`
			ConnectionsDroppedByRetransmitTimeout counter `json:"connections-dropped-by-retransmit-timeout"`
			PersistTimeout                        counter `json:"persist-timeout"`
			ConnectionsDroppedByPersistTimeout    counter `json:"connections-dropped-by-persist-timeout"`
			ConnectionsDroppedByFinwait2Timeout   counter `json:"connections-dropped-by-finwait2-timeout"`
			KeepaliveTimeout                      counter `json:"keepalive-timeout"`
			KeepaliveProbes                       counter `json:"keepalive-probes"`
			ConnectionsDroppedByKeepalives        counter `json:"connections-dropped-by-keepalives"`
			AckHeaderPredictions                  counter `json:"ack-header-predictions"`
			DataPacketHeaderPredictions           counter `json:"data-packet-header-predictions"`
			Syncache                              struct {
				EntriesAdded   counter `json:"entries-added"`
				Retransmitted  counter `json:"retransmitted"`
				Duplicates     counter `json:"duplicates"`
				Dropped        counter `json:"dropped"`
				Completed      counter `json:"completed"`
				BucketOverflow counter `json:"bucket-overflow"`
				CacheOverflow  counter `json:"cache-overflow"`
				Reset          counter `json:"reset"`
				Stale          counter `json:"stale"`
				Aborted        counter `json:"aborted"`
				BadAck         counter `json:"bad-ack"`
				Unreachable    counter `json:"unreachable"`
				ZoneFailures   counter `json:"zone-failures"`
				SentCookies    counter `json:"sent-cookies"`
				ReceivdCookies counter `json:"receivd-cookies"`
			} `json:"syncache"`
			Hostcache struct {
				EntriesAdded    counter `json:"entries-added"`
				BufferOverflows counter `json:"buffer-overflows"`
			} `json:"hostcache"`
			Sack struct {
				RecoveryEpisodes    counter `json:"recovery-episodes"`
				SegmentRetransmits  counter `json:"segment-retransmits"`
				ByteRetransmits     counter `json:"byte-retransmits"`
				ReceivedBlocks      counter `json:"received-blocks"`
				SentOptionBlocks    counter `json:"sent-option-blocks"`
				ScoreboardOverflows counter `json:"scoreboard-overflows"`
			} `json:"sack"`
			Ecn struct {
				CePackets            counter `json:"ce-packets"`
				Ect0Packets          counter `json:"ect0-packets"`
				Ect1Packets          counter `json:"ect1-packets"`
				Handshakes           counter `json:"handshakes"`
				CongestionReductions counter `json:"congestion-reductions"`
			} `json:"ecn"`
			TCPSignature struct {
				ReceivedGoodSignature counter `json:"received-good-signature"`
				ReceivedBadSignature  counter `json:"received-bad-signature"`
				FailedMakeSignature   counter `json:"failed-make-signature"`
				NoSignatureExpected   counter `json:"no-signature-expected"`
				NoSignatureProvided   counter `json:"no-signature-provided"`
			} `json:"tcp-signature"`
			Pmtud struct {
				PmtudActivated       counter `json:"pmtud-activated"`
				PmtudActivatedMinMss counter `json:"pmtud-activated-min-mss"`
				PmtudFailed          counter `json:"pmtud-failed"`
			} `json:"pmtud"`
			Tw struct {
				TwResponds counter `json:"tw_responds"`
				TwRecycles counter `json:"tw_recycles"`
				TwResets   counter `json:"tw_resets"`
			} `json:"tw"`
			TCPConnectionCountByState struct {
				Closed      counter `json:"CLOSED"`
				Listen      counter `json:"LISTEN"`
				SynSent     counter `json:"SYN_SENT"`
				SynRcvd     counter `json:"SYN_RCVD"`
				Established counter `json:"ESTABLISHED"`
				CloseWait   counter `json:"CLOSE_WAIT"`
				FinWait1    counter `json:"FIN_WAIT_1"`
				Closing     counter `json:"CLOSING"`
				LastAck     counter `json:"LAST_ACK"`
				FinWait2    counter `json:"FIN_WAIT_2"`
				TimeWait    counter `json:"TIME_WAIT"`
			} `json:"TCP connection count by state"`
		} `json:"tcp"`
		UDP struct {
			ReceivedDatagrams            counter `json:"received-datagrams"`
			DroppedIncompleteHeaders     counter `json:"dropped-incomplete-headers"`
			DroppedBadDataLength         counter `json:"dropped-bad-data-length"`
			DroppedBadChecksum           counter `json:"dropped-bad-checksum"`
			DroppedNoChecksum            counter `json:"dropped-no-checksum"`
			DroppedNoSocket              counter `json:"dropped-no-socket"`
			DroppedBroadcastMulticast    counter `json:"dropped-broadcast-multicast"`
			DroppedFullSocketBuffer      counter `json:"dropped-full-socket-buffer"`
			NotForHashedPcb              counter `json:"not-for-hashed-pcb"`
			DeliveredPackets             counter `json:"delivered-packets"`
			OutputPackets                counter `json:"output-packets"`
			MulticastSourceFilterMatches counter `json:"multicast-source-filter-matches"`
		} `json:"udp"`
		IP struct {
			ReceivedPackets               counter `json:"received-packets"`
			DroppedBadChecksum            counter `json:"dropped-bad-checksum"`
			DroppedBelowMinimumSize       counter `json:"dropped-below-minimum-size"`
			DroppedShortPackets           counter `json:"dropped-short-packets"`
			DroppedTooLong                counter `json:"dropped-too-long"`
			DroppedShortHeaderLength      counter `json:"dropped-short-header-length"`
			DroppedShortData              counter `json:"dropped-short-data"`
			DroppedBadOptions             counter `json:"dropped-bad-options"`
			DroppedBadVersion             counter `json:"dropped-bad-version"`
			ReceivedFragments             counter `json:"received-fragments"`
			DroppedFragments              counter `json:"dropped-fragments"`
			DroppedFragmentsAfterTimeout  counter `json:"dropped-fragments-after-timeout"`
			ReassembledPackets            counter `json:"reassembled-packets"`
			ReceivedLocalPackets          counter `json:"received-local-packets"`
			DroppedUnknownProtocol        counter `json:"dropped-unknown-protocol"`
			ForwardedPackets              counter `json:"forwarded-packets"`
			FastForwardedPackets          counter `json:"fast-forwarded-packets"`
			PacketsCannotForward          counter `json:"packets-cannot-forward"`
			ReceivedUnknownMulticastGroup counter `json:"received-unknown-multicast-group"`
			RedirectsSent                 counter `json:"redirects-sent"`
			SentPackets                   counter `json:"sent-packets"`
			SendPacketsFabricatedHeader   counter `json:"send-packets-fabricated-header"`
			DiscardNoMbufs                counter `json:"discard-no-mbufs"`
			DiscardNoRoute                counter `json:"discard-no-route"`
			SentFragments                 counter `json:"sent-fragments"`
			FragmentsCreated              counter `json:"fragments-created"`
			DiscardCannotFragment         counter `json:"discard-cannot-fragment"`
			DiscardTunnelNoGif            counter `json:"discard-tunnel-no-gif"`
			DiscardBadAddress             counter `json:"discard-bad-address"`
		} `json:"ip"`
		Icmp struct {
			IcmpCalls                   int    `json:"icmp-calls"`
			ErrorsNotFromMessage        int    `json:"errors-not-from-message"`
			DroppedBadCode              int    `json:"dropped-bad-code"`
			DroppedTooShort             int    `json:"dropped-too-short"`
			DroppedBadChecksum          int    `json:"dropped-bad-checksum"`
			DroppedBadLength            int    `json:"dropped-bad-length"`
			DroppedMulticastEcho        int    `json:"dropped-multicast-echo"`
			DroppedMulticastTimestamp   int    `json:"dropped-multicast-timestamp"`
			SentPackets                 int    `json:"sent-packets"`
			DiscardInvalidReturnAddress int    `json:"discard-invalid-return-address"`
			DiscardNoRoute              int    `json:"discard-no-route"`
			IcmpAddressResponses        string `json:"icmp-address-responses"`
		} `json:"icmp"`
		Carp struct {
			ReceivedInetPackets      counter `json:"received-inet-packets"`
			ReceivedInet6Packets     counter `json:"received-inet6-packets"`
			DroppedWrongTTL          counter `json:"dropped-wrong-ttl"`
			DroppedShortHeader       counter `json:"dropped-short-header"`
			DroppedBadChecksum       counter `json:"dropped-bad-checksum"`
			DroppedBadVersion        counter `json:"dropped-bad-version"`
			DroppedShortPacket       counter `json:"dropped-short-packet"`
			DroppedBadAuthentication counter `json:"dropped-bad-authentication"`
			DroppedBadVhid           counter `json:"dropped-bad-vhid"`
			DroppedBadAddressList    counter `json:"dropped-bad-address-list"`
			SentInetPackets          counter `json:"sent-inet-packets"`
			SentInet6Packets         counter `json:"sent-inet6-packets"`
			SendFailedMemoryError    counter `json:"send-failed-memory-error"`
		} `json:"carp"`
		Pfsync struct {
			ReceivedInetPackets  counter `json:"received-inet-packets"`
			ReceivedInet6Packets counter `json:"received-inet6-packets"`
			InputHistogram       []struct {
				Name  string `json:"name"`
				Count int    `json:"count"`
			} `json:"input-histogram"`
			DroppedBadInterface counter `json:"dropped-bad-interface"`
			DroppedBadTTL       counter `json:"dropped-bad-ttl"`
			DroppedShortHeader  counter `json:"dropped-short-header"`
			DroppedBadVersion   counter `json:"dropped-bad-version"`
			DroppedBadAuth      counter `json:"dropped-bad-auth"`
			DroppedBadAction    counter `json:"dropped-bad-action"`
			DroppedShort        counter `json:"dropped-short"`
			DroppedBadValues    counter `json:"dropped-bad-values"`
			DroppedStaleState   counter `json:"dropped-stale-state"`
			DroppedFailedLookup counter `json:"dropped-failed-lookup"`
			SentInetPackets     counter `json:"sent-inet-packets"`
			SendInet6Packets    counter `json:"send-inet6-packets"`
			OutputHistogram     []struct {
				Name  string `json:"name"`
				Count int    `json:"count"`
			} `json:"output-histogram"`
			DiscardedNoMemory counter `json:"discarded-no-memory"`
			SendErrors        counter `json:"send-errors"`
		} `json:"pfsync"`
		Arp struct {
			SentRequests            counter `json:"sent-requests"`
			SentFailures            counter `json:"sent-failures"`
			SentReplies             counter `json:"sent-replies"`
			ReceivedRequests        counter `json:"received-requests"`
			ReceivedReplies         counter `json:"received-replies"`
			ReceivedPackets         counter `json:"received-packets"`
			DroppedNoEntry          counter `json:"dropped-no-entry"`
			EntriesTimeout          counter `json:"entries-timeout"`
			DroppedDuplicateAddress counter `json:"dropped-duplicate-address"`
		} `json:"arp"`
	} `json:"statistics"`
}

// ProtocolStatistics is the protocol counters the exporter publishes. The
// counters are unsigned 64-bit, because that is the range the API can emit: a
// FreeBSD counter that underflows comes back as a value near 2^64, and an int
// field failed the whole decode on it (see counter).
type ProtocolStatistics struct {
	TCPSentPackets            uint64
	TCPReceivedPackets        uint64
	ARPSentRequests           uint64
	ARPReceivedRequests       uint64
	TCPConnectionCountByState map[string]uint64
	ICMPCalls                 uint64
	ICMPSentPackets           uint64
	ICMPDroppedByReason       map[string]uint64
	UDPDeliveredPackets       uint64
	UDPOutputPackets          uint64
	UDPReceivedDatagrams      uint64
	UDPDroppedByReason        map[string]uint64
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

	out := ProtocolStatistics{
		TCPSentPackets:      uint64(resp.Statistics.TCP.SentPackets),
		TCPReceivedPackets:  uint64(resp.Statistics.TCP.ReceivedPackets),
		ARPSentRequests:     uint64(resp.Statistics.Arp.SentRequests),
		ARPReceivedRequests: uint64(resp.Statistics.Arp.ReceivedRequests),
		TCPConnectionCountByState: map[string]uint64{
			"CLOSED":      uint64(resp.Statistics.TCP.TCPConnectionCountByState.Closed),
			"LISTEN":      uint64(resp.Statistics.TCP.TCPConnectionCountByState.Listen),
			"SYN_SENT":    uint64(resp.Statistics.TCP.TCPConnectionCountByState.SynSent),
			"SYN_RCVD":    uint64(resp.Statistics.TCP.TCPConnectionCountByState.SynRcvd),
			"ESTABLISHED": uint64(resp.Statistics.TCP.TCPConnectionCountByState.Established),
			"CLOSE_WAIT":  uint64(resp.Statistics.TCP.TCPConnectionCountByState.CloseWait),
			"FIN_WAIT_1":  uint64(resp.Statistics.TCP.TCPConnectionCountByState.FinWait1),
			"CLOSING":     uint64(resp.Statistics.TCP.TCPConnectionCountByState.Closing),
			"LAST_ACK":    uint64(resp.Statistics.TCP.TCPConnectionCountByState.LastAck),
			"FIN_WAIT_2":  uint64(resp.Statistics.TCP.TCPConnectionCountByState.FinWait2),
			"TIME_WAIT":   uint64(resp.Statistics.TCP.TCPConnectionCountByState.TimeWait),
		},
		ICMPCalls:       uint64(resp.Statistics.Icmp.IcmpCalls),
		ICMPSentPackets: uint64(resp.Statistics.Icmp.SentPackets),
		ICMPDroppedByReason: map[string]uint64{
			"BAD_CODE":            uint64(resp.Statistics.Icmp.DroppedBadCode),
			"TOO_SHORT":           uint64(resp.Statistics.Icmp.DroppedTooShort),
			"BAD_CHECKSUM":        uint64(resp.Statistics.Icmp.DroppedBadChecksum),
			"BAD_LENGTH":          uint64(resp.Statistics.Icmp.DroppedBadLength),
			"MULTICAST_ECHO":      uint64(resp.Statistics.Icmp.DroppedMulticastEcho),
			"MULTICAST_TIMESTAMP": uint64(resp.Statistics.Icmp.DroppedMulticastTimestamp),
		},
		UDPDeliveredPackets:  uint64(resp.Statistics.UDP.DeliveredPackets),
		UDPOutputPackets:     uint64(resp.Statistics.UDP.OutputPackets),
		UDPReceivedDatagrams: uint64(resp.Statistics.UDP.ReceivedDatagrams),
		UDPDroppedByReason: map[string]uint64{
			"INCOMPLETE_HEADERS":  uint64(resp.Statistics.UDP.DroppedIncompleteHeaders),
			"BAD_DATA_LENGTH":     uint64(resp.Statistics.UDP.DroppedBadDataLength),
			"BAD_CHECKSUM":        uint64(resp.Statistics.UDP.DroppedBadChecksum),
			"NO_CHECKSUM":         uint64(resp.Statistics.UDP.DroppedNoChecksum),
			"NO_SOCKET":           uint64(resp.Statistics.UDP.DroppedNoSocket),
			"BROADCAST_MULTICAST": uint64(resp.Statistics.UDP.DroppedBroadcastMulticast),
			"FULL_SOCKET_BUFFER":  uint64(resp.Statistics.UDP.DroppedFullSocketBuffer),
		},
	}

	return out, nil
}
