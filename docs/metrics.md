## OPNsense Exporter Metrics List

This table represent each metric and it's labels, the subsystem that it belongs, its description and how to disable it. The opnsense_instance label is applied to all metrics.

### General 

![status](assets/status.png)

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_up | Gauge | opnsense_instance | n/a | The current status of OPNsense (1 = up, 0 = down) | n/a |
opnsense_firewall_status | Gauge | opnsense_instance | n/a | Status of the firewall reported by `api/core/system/status` ( 1 = ok, 0 = errors) | n/a |
opnsense_exporter_scrapes_total | Counter | n/a | n/a | Total number of scrapes by the OPNsense exporter | n/a |
opnsense_exporter_endpoint_errors_total | Counter | endpoint | n/a | Total number of errors by endpoint returned by the OPNsense API during data fetching | n/a |
opnsense_cron_job_status | Gauge | command, description, origin, schedule | Cron Table | Cron job status by name and description (1 = enabled, 0 = disabled) | --exporter.disable-cron-table |

### Services 

![services](assets/services.png)

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_services_running_total | Gauge | n/a | Services | Total number of running services | n/a |
opnsense_services_stopped_total | Gauge | n/a | Services | Total number of stopped services | n/a |
opnsense_services_status | Gauge | name, description | Services | Service status by name and description (1 = running, 0 = stopped) | n/a |

### Interfaces

![interfaces](assets/interfaces.png)

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_interfaces_mtu_bytes | Gauge | interface, device, type | Interfaces | MTU of the interface by interface name and device | n/a |
opnsense_interfaces_received_bytes_total | Counter | interface, device, type | Interfaces | Total number of received bytes on this interface by interface name and device | n/a |
opnsense_interfaces_transmitted_bytes_total | Counter | interface, device, type | Interfaces | Total number of transmitted bytes on this interface by interface name and device | n/a |
opnsense_interfaces_received_multicasts_total | Counter | interface, device, type | Interfaces | Total number of received multicast packets on this interface by interface name and device | n/a |
opnsense_interfaces_transmitted_multicasts_total | Counter | interface, device, type | Interfaces | Total number of transmitted multicast packets on this interface by interface name and device | n/a |
opnsense_interfaces_input_errors_total | Counter | interface, device, type | Interfaces | Input errors on this interface by interface name and device | n/a |
opnsense_interfaces_output_errors_total | Counter | interface, device, type | Interfaces | Output errors on this interface by interface name and device | n/a |
opnsense_interfaces_collisions_total | Counter | interface, device, type | Interfaces | Collisions on this interface by interface name and device | n/a |

### Firewall

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_firewall_in_ipv4_block_packets | Gauge | interface | Firewall | The number of IPv4 incoming packets that were blocked by the firewall by interface | --exporter.disable-firewall |
opnsense_firewall_in_ipv4_pass_packets | Gauge | interface | Firewall | The number of IPv4 incoming packets that were passed by the firewall by interface | --exporter.disable-firewall |
opnsense_firewall_out_ipv4_block_packets | Gauge | interface | Firewall | The number of IPv4 outgoing packets that were blocked by the firewall by interface | --exporter.disable-firewall |
opnsense_firewall_out_ipv4_pass_packets | Gauge | interface | Firewall | The number of IPv4 outgoing packets that were passed by the firewall by interface | --exporter.disable-firewall |
opnsense_firewall_in_ipv6_block_packets | Gauge | interface | Firewall | The number of IPv6 incoming packets that were blocked by the firewall by interface | --exporter.disable-firewall |
opnsense_firewall_in_ipv6_pass_packets | Gauge | interface | Firewall | The number of IPv6 incoming packets that were passed by the firewall by interface | --exporter.disable-firewall |
opnsense_firewall_out_ipv6_block_packets | Gauge | interface | Firewall | The number of IPv6 outgoing packets that were blocked by the firewall by interface | --exporter.disable-firewall |
opnsense_firewall_out_ipv6_pass_packets | Gauge | interface | Firewall | The number of IPv6 outgoing packets that were passed by the firewall by interface | --exporter.disable-firewall |

### PF state table usage

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_pf_states_current | Gauge | n/a | PF States | Current PF state table entries | --exporter.disable-pf-states |
opnsense_pf_states_limit | Gauge | n/a | PF States | PF state table entry limit | --exporter.disable-pf-states |

State table usage percentage: `100 * opnsense_pf_states_current / opnsense_pf_states_limit`.

### Mbuf cluster usage

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_mbuf_clusters_current | Gauge | n/a | Mbuf | Current allocated mbuf clusters | --exporter.disable-mbuf |
opnsense_mbuf_clusters_limit | Gauge | n/a | Mbuf | Mbuf cluster allocation limit | --exporter.disable-mbuf |

Cluster usage percentage: `100 * opnsense_mbuf_clusters_current / opnsense_mbuf_clusters_limit`.

Mbuf metrics use `mbuf-statistics.cluster-total` and `cluster-max`, matching OPNsense's Mbuf dashboard widget. These are allocated cluster counts, including cached clusters, rather than bytes or individual mbuf counts. [Upstream widget](https://github.com/opnsense/core/blob/master/src/opnsense/www/js/widgets/Mbuf.js).

Both usage collectors require `Lobby: Dashboard` and run independently of firewall packet statistics. HTTP errors, including missing endpoints, and malformed or incomplete responses emit no usage metrics and increment `opnsense_exporter_endpoint_errors_total` for affected endpoint.

### Firmware

![firmware](assets/firmware.png)

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_firmware_last_check | Gauge | last_check | firmware | Last upgrade check for OPNsense | --exporter.disable-firmware |
opnsense_firmware_needs_reboot | Gauge | needs_reboot | Firmware | Wether the OPNsense has a pending reboot | --exporter.disable-firmware |
opnsense_firmware_new_packages | Gauge | new_packages | Firmware | Amount of packages that will be newly installed during upgrade | --exporter.disable-firmware |
opnsense_firmware_os_version | Gauge | os_version | Firmware | OS Version of OPNsense | --exporter.disable-firmware |
opnsense_firmware_product_abi | Gauge | product_api | Firmware | Product ABI of OPNsense | --exporter.disable-firmware |
opnsense_firmware_product_id | Gauge | product_id | Firmware | Product ID (community or business) of OPNsense | --exporter.disable-firmware |
opnsense_firmware_product_version | Gauge | product_version | Firmware | Product version of OPNsense | --exporter.disable-firmware |
opnsense_firmware_upgrade_needs_reboot | Gauge | upgrade_needs_reboot | Firmware | Wether the upgrade will involve a reboot | --exporter.disable-firmware |
opnsense_firmware_upgrade_packages | Gauge | upgrade_packages | Firmware | Amount of packages that will be upgraded during upgrade | --exporter.disable-firmware |
opnsense_firmware_upgrade_sets | Gauge | upgrade_major_version | Firmware | Amount of sets (packages, kernel, base) a major upgrade replaces, labeled with the series it upgrades to; 0 when none is offered | --exporter.disable-firmware |

### ARP

![arp](assets/arp.png)

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_arp_table_entries | Gauge | expired, hostname, interface_description, ip, mac, permanent, type | ARP Table | Arp entries by ip, mac, hostname, interface description, type, expired and permanent | --exporter.disable-arp-table |
opnsense_protocol_arp_sent_requests_total | Counter | n/a | Protocol Statistics | Total Number of sent ARP requests  | n/a |
opnsense_protocol_arp_received_requests_total | Counter | n/a | Protocol Statistics | Total Number of received ARP requests  | n/a |

### Gateways

![gateways](assets/gateways.png)

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_gateways_info | Gauge | name, description, device, protocol, enabled, weight, interface, upstream | Gateways | Configuration details of the gateway | n/a |
opnsense_gateways_monitor_info | Gauge | name, enabled, no_route, address | Gateways | Configuration details of the gateway monitoring | n/a |
opnsense_gateways_status | Gauge | address, name | Gateways | Status of the gateway by name and address (0 = offline, 1 = online, 2 = unknown, 3 = pending, 4 = packetloss, 5 = latency, 6 = offline forced) | n/a |
opnsense_gateways_loss_percentage | Gauge | address, name | Gateways | The current gateway loss percentage by name and address | n/a |
opnsense_gateways_rtt_milliseconds | Gauge | address, name | Gateways | RTT is the average (mean) of the round trip time in milliseconds by name and address | n/a |
opnsense_gateways_rttd_milliseconds | Gauge | address, name | Gateways | RTTd is the standard deviation of the round trip time in milliseconds by name and address | n/a |
opnsense_gateways_rtt_low_milliseconds | Gauge | address, name | Gateways | Lower threshold for the round trip time in milliseconds by name and address | n/a |
opnsense_gateways_rtt_high_milliseconds | Gauge | address, name | Gateways | Upper threshold for the round trip time in milliseconds by name and address | n/a |
opnsense_gateways_loss_low_percentage | Gauge | address, name | Gateways | Lower threshold for the packet loss ratio by name and address | n/a |
opnsense_gateways_loss_high_percentage | Gauge | address, name | Gateways | Upper threshold for the packet loss ratio by name and address | n/a |
opnsense_gateways_probe_interval_seconds | Gauge | address, name | Gateways | Monitoring probe interval duration by name and address | n/a |
opnsense_gateways_probe_period_seconds | Gauge | address, name | Gateways | Monitoring probe period over which results are averaged by name and address | n/a |
opnsense_gateways_probe_timeout_seconds | Gauge | address, name | Gateways | Monitoring probe timeout by name and address | n/a |

### Protocol Statistics

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_protocol_tcp_sent_packets_total | Counter | n/a | Protocol Statistics | Total Number of sent TCP packets  | n/a |
opnsense_protocol_tcp_received_packets_total | Counter | n/a | Protocol Statistics | Total Number of received TCP packets | n/a |
opnsense_protocol_tcp_connection_count_by_state | Gauge | state | Protocol Statistics | Number of TCP connections by state | n/a |
opnsense_protocol_udp_delivered_packets_total | Counter | n/a | Protocol Statistics | Total Number of delivered UDP packets | n/a |
opnsense_protocol_udp_output_packets_total | Counter | n/a | Protocol Statistics | Total Number of output UDP packets  | n/a |
opnsense_protocol_udp_received_datagrams_total | Counter | n/a | Protocol Statistics | Total Number of received UDP Datagrams | n/a |
opnsense_protocol_udp_dropped_by_reason_total | CounterVector | reason | Protocol Statistics | Total Number of dropped UDP packets by reason | n/a |
opnsense_protocol_icmp_calls_total | Counter | n/a | Protocol Statistics | Total Number of ICMP calls | n/a |
opnsense_protocol_icmp_sent_packets_total | Counter | n/a | Protocol Statistics | Total Number of sent ICMP packets | n/a |
opnsense_protocol_icmp_dropped_by_reason_total | CounterVector | reason | Protocol Statistics | Total Number of dropped ICMP packets by reason | n/a |

### Unbound DNS

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_unbound_dns_uptime_seconds | Gauge | n/a | Unbound | Uptime of the unbound DNS service in seconds | --exporter.disable-unbound |
opnsense_unbound_dns_answer_bogus_total | Counter | n/a | Unbound | Total number of responses that failed DNSSEC validation | --exporter.disable-unbound |
opnsense_unbound_dns_answer_secure_total | Counter | n/a | Unbound | Total number of responses that successfully passed DNSSEC validation | --exporter.disable-unbound |

### Kea DHCPv4
| Metric Name | Type | Labels                                                                                     | Subsystem | Description                                          | Disable Flag                  |
| --- | --- |--------------------------------------------------------------------------------------------| --- |------------------------------------------------------|-------------------------------|
opnsense_kea_dhcpv4_lease_count | Gauge | interface_name                                                                             | Kea DHCPv4 | Number of active leases for the given interface      | --exporter.disable-kea-dhcpv4 |
opnsense_kea_dhcpv4_lease_expiration | Gauge | hostname, ip_address, mac, mac_info, client_id, if, interface_name, interface_description  | Kea DHCPv4 | Lease's expiration in Unix time formatted in seconds | --exporter.disable-kea-dhcpv4 |
opnsense_kea_dhcpv4_lease_lifetime | Gauge | hostname, ip_address, mac, mac_info, client_id, if, interface_name, interface_description  | Kea DHCPv4 | Lease's lifetime in seconds                          | --exporter.disable-kea-dhcpv4 |
opnsense_kea_dhcpv4_leases_reserved | Gauge | interface_name                                                                             | Kea DHCPv4 | Number of reservations for the given interface | --exporter.disable-kea-dhcpv4 |

### Kea DHCPv6
| Metric Name | Type | Labels                                                                                     | Subsystem  | Description                                          | Disable Flag                  |
| --- | --- |--------------------------------------------------------------------------------------------|------------|------------------------------------------------------|-------------------------------|
opnsense_kea_dhcpv6_lease_count | Gauge | interface_name                                                                             | Kea DHCPv6 | Number of active leases for the given interface      | --exporter.disable-kea-dhcpv6 |
opnsense_kea_dhcpv6_lease_expiration | Gauge | hostname, ip_address, prefix_len, hwaddr, duid, if, interface_name, interface_description  | Kea DHCPv6 | Lease's expiration in Unix time formatted in seconds | --exporter.disable-kea-dhcpv6 |
opnsense_kea_dhcpv6_lease_lifetime | Gauge | hostname, ip_address, prefix_len, hwaddr, duid, if, interface_name, interface_description  | Kea DHCPv6 | Lease's lifetime in seconds                          | --exporter.disable-kea-dhcpv6 |
opnsense_kea_dhcpv6_preferred_lifetime | Gauge | hostname, ip_address, prefix_len, hwaddr, duid, if, interface_name, interface_description  | Kea DHCPv6 | Preferred lifetime of the lease in seconds                | --exporter.disable-kea-dhcpv6 |
opnsense_kea_dhcpv6_leases_reserved | Gauge | interface_name                                                                             | Kea DHCPv6 | Number of reservations for the given interface       | --exporter.disable-kea-dhcpv6 |

### Wireguard 

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_wireguard_interfaces_status | Gauge | name, description, public_key | Wireguard | Wireguard interfaces status by name, description and public key (1 = up, 0 = down) | --exporter.disable-wireguard  |
| opnsense_wireguard_peer_status | Gauge | device, device_type, device_name, peer_name | Wireguard | Wireguard peer status (1 = up, 0 = down, 2 = unknown) | --exporter.disable-wireguard  |
opnsense_wireguard_peer_received_bytes_total | Counter | device, device_type, device_name, peer_name | Wireguard | Bytes received by this wireguard peer | --exporter.disable-wireguard  |
opnsense_wireguard_peer_transmitted_bytes_total | Counter | device, device_type, device_name, peer_name | Wireguard | Bytes transmitted by this wireguard peer | --exporter.disable-wireguard  |
opnsense_wireguard_peer_last_handshake_seconds | Gauge | device, device_type, device_name, peer_name | Wireguard | Last handshake time in seconds by this wireguard peer | --exporter.disable-wireguard  |

### OpenVPN

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_openvpn_instances | Gauge | description, device_type, role, uuid | OpenVPN | OpenVPN instances (1 = enabled, 0 = disabled) by role (server, client) | --exporter.disable-openvpn |


### IPsec

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_ipsec_phase1_status | Gauge | description, name | IPsec | IPsec phase1 (1 = connected, 0 = down) | --exporter.disable-ipsec |
opnsense_ipsec_phase1_install_time | Gauge | description, name | IPsec | IPsec phase1 install time (in seconds) | --exporter.disable-ipsec |
opnsense_ipsec_phase1_bytes_in | Counter | description, name | IPsec | IPsec phase1 bytes coming in | --exporter.disable-ipsec |
opnsense_ipsec_phase1_bytes_out | Counter | description, name | IPsec | IPsec phase1 bytes going out | --exporter.disable-ipsec |
opnsense_ipsec_phase1_packets_in | Counter | description, name | IPsec | IPsec phase1 packets coming in | --exporter.disable-ipsec |
opnsense_ipsec_phase1_packets_out | Counter | description, name | IPsec | IPsec phase1 packets going out | --exporter.disable-ipsec |
opnsense_ipsec_phase2_install_time | Gauge | description, name, spi_in, spi_out, phase1_name | IPsec | IPsec phase2 install time (in seconds) | --exporter.disable-ipsec |
opnsense_ipsec_phase2_rekey_time | Gauge | description, name, spi_in, spi_out, phase1_name | IPsec | IPsec phase2 rekey time (in seconds) | --exporter.disable-ipsec |
opnsense_ipsec_phase2_life_time | Gauge | description, name, spi_in, spi_out, phase1_name | IPsec | IPsec phase2 life time (in seconds) | --exporter.disable-ipsec |
opnsense_ipsec_phase2_bytes_in | Gauge | description, name, spi_in, spi_out, phase1_name | IPsec | IPsec phase2 bytes coming in | --exporter.disable-ipsec |
opnsense_ipsec_phase2_bytes_out | Gauge | description, name, spi_in, spi_out, phase1_name | IPsec | IPsec phase2 bytes going out | --exporter.disable-ipsec |
opnsense_ipsec_phase2_packets_in | Gauge | description, name, spi_in, spi_out, phase1_name | IPsec | IPsec phase2 packets coming in | --exporter.disable-ipsec |
opnsense_ipsec_phase2_packets_out | Gauge | description, name, spi_in, spi_out, phase1_name | IPsec | IPsec phase2 packets going out | --exporter.disable-ipsec |

### Temperature

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_temperature_celsius | Gauge | device, device_seq, type | Temperature | Temperature sensor reading in degrees Celsius by device and sensor type | --exporter.disable-temperature |

Sensors without a reading are skipped instead of being reported as 0. Boxes without thermal sensors (most VMs) and OPNsense releases without the `system_temperature` endpoint report no temperature metrics and no errors.

### CARP

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
opnsense_carp_vip_status | Gauge | interface, vhid, vip | CARP | CARP VIP status (1 = MASTER, 0 = BACKUP, 2 = INIT, 3 = DISABLED, 4 = unknown) | --exporter.disable-carp |
opnsense_carp_vip_advbase | Gauge | interface, vhid, vip | CARP | CARP VIP advertisement base in seconds | --exporter.disable-carp |
opnsense_carp_vip_advskew | Gauge | interface, vhid, vip | CARP | CARP VIP advertisement skew | --exporter.disable-carp |
opnsense_carp_demotion | Gauge | | CARP | CARP demotion factor (net.inet.carp.demotion), 0 when healthy and 240 in maintenance mode | --exporter.disable-carp |
opnsense_carp_allowed | Gauge | | CARP | Whether CARP is allowed on this node (1 = allowed, 0 = temporarily disabled) | --exporter.disable-carp |
opnsense_carp_maintenance_mode | Gauge | | CARP | Whether CARP maintenance mode is enabled (1 = enabled, 0 = disabled) | --exporter.disable-carp |

Only VIPs in `carp` mode are exported; IP aliases stacked on a CARP VHID are skipped. To alert when an HA pair has no master or more than one master for a VIP, use `sum by (vip) (opnsense_carp_vip_status == bool 1) != 1` across both instances. Group by `vip` rather than `interface`, since the interface label is the node's own interface description.
