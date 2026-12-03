package options

import "github.com/alecthomas/kingpin/v2"

var (
	arpTableCollectorDisabled = kingpin.Flag(
		"exporter.disable-arp-table",
		"Disable the scraping of the ARP table",
	).Envar("OPNSENSE_EXPORTER_DISABLE_ARP_TABLE").Default("false").Bool()
	cronTableCollectorDisabled = kingpin.Flag(
		"exporter.disable-cron-table",
		"Disable the scraping of the cron table",
	).Envar("OPNSENSE_EXPORTER_DISABLE_CRON_TABLE").Default("false").Bool()
	wireguardCollectorDisabled = kingpin.Flag(
		"exporter.disable-wireguard",
		"Disable the scraping of Wireguard service",
	).Envar("OPNSENSE_EXPORTER_DISABLE_WIREGUARD").Default("false").Bool()
	ipsecCollectorDisabled = kingpin.Flag(
		"exporter.disable-ipsec",
		"Disable the scraping of IPSec service",
	).Envar("OPNSENSE_EXPORTER_DISABLE_IPSEC").Default("false").Bool()
	unboundCollectorDisabled = kingpin.Flag(
		"exporter.disable-unbound",
		"Disable the scraping of Unbound service",
	).Envar("OPNSENSE_EXPORTER_DISABLE_UNBOUND").Default("false").Bool()
	openVPNCollectorDisabled = kingpin.Flag(
		"exporter.disable-openvpn",
		"Disable the scraping of OpenVPN service",
	).Envar("OPNSENSE_EXPORTER_DISABLE_OPENVPN").Default("false").Bool()
	firewallCollectorDisabled = kingpin.Flag(
		"exporter.disable-firewall",
		"Disable the scraping of the firewall (pf) metrics",
	).Envar("OPNSENSE_EXPORTER_DISABLE_FIREWALL").Default("false").Bool()
	firmwareCollectorDisabled = kingpin.Flag(
		"exporter.disable-firmware",
		"Disable the scraping of the firmware metrics",
	).Envar("OPNSENSE_EXPORTER_DISABLE_FIRMWARE").Default("false").Bool()
	keaDhcpv4Disabled = kingpin.Flag(
		"exporter.disable-kea-dhcpv4",
		"Disable the scraping of Kea DHCPv4 leases",
	).Envar("OPNSENSE_EXPORTER_DISABLE_KEADHCPV4").Default("false").Bool()
	keaDhcpv6Disabled = kingpin.Flag(
		"exporter.disable-kea-dhcpv6",
		"Disable the scraping of Kea DHCPv6 leases",
	).Envar("OPNSENSE_EXPORTER_DISABLE_KEADHCPV6").Default("false").Bool()
	temperatureCollectorDisabled = kingpin.Flag(
		"exporter.disable-temperature",
		"Disable the scraping of the temperature sensors",
	).Envar("OPNSENSE_EXPORTER_DISABLE_TEMPERATURE").Default("false").Bool()
	carpCollectorDisabled = kingpin.Flag(
		"exporter.disable-carp",
		"Disable the scraping of the CARP VIP status",
	).Envar("OPNSENSE_EXPORTER_DISABLE_CARP").Default("false").Bool()
	pfStatesCollectorDisabled = kingpin.Flag(
		"exporter.disable-pf-states",
		"Disable PF state table usage metrics",
	).Envar("OPNSENSE_EXPORTER_DISABLE_PF_STATES").Default("false").Bool()
	mbufCollectorDisabled = kingpin.Flag(
		"exporter.disable-mbuf",
		"Disable mbuf cluster usage metrics",
	).Envar("OPNSENSE_EXPORTER_DISABLE_MBUF").Default("false").Bool()
	memoryCollectorDisabled = kingpin.Flag(
		"exporter.disable-memory",
		"Disable memory usage metrics",
	).Envar("OPNSENSE_EXPORTER_DISABLE_MEMORY").Default("false").Bool()
	swapCollectorDisabled = kingpin.Flag(
		"exporter.disable-swap",
		"Disable swap usage metrics",
	).Envar("OPNSENSE_EXPORTER_DISABLE_SWAP").Default("false").Bool()
	diskCollectorDisabled = kingpin.Flag(
		"exporter.disable-disk",
		"Disable filesystem usage metrics",
	).Envar("OPNSENSE_EXPORTER_DISABLE_DISK").Default("false").Bool()
	systemCollectorDisabled = kingpin.Flag(
		"exporter.disable-system",
		"Disable uptime and load average metrics",
	).Envar("OPNSENSE_EXPORTER_DISABLE_SYSTEM").Default("false").Bool()
)

// CollectorsDisableSwitch hold the enabled/disabled state of the collectors
type CollectorsDisableSwitch struct {
	ARP         bool
	Cron        bool
	Wireguard   bool
	IPsec       bool
	Unbound     bool
	OpenVPN     bool
	Firewall    bool
	Firmware    bool
	KeaDHCPv4   bool
	KeaDHCPv6   bool
	Temperature bool
	Carp        bool
	PFStates    bool
	Mbuf        bool
	Memory      bool
	Swap        bool
	Disk        bool
	System      bool
}

// CollectorsSwitches returns configured instances of CollectorsDisableSwitch
func CollectorsSwitches() CollectorsDisableSwitch {
	return CollectorsDisableSwitch{
		ARP:         !*arpTableCollectorDisabled,
		Cron:        !*cronTableCollectorDisabled,
		Wireguard:   !*wireguardCollectorDisabled,
		IPsec:       !*ipsecCollectorDisabled,
		Unbound:     !*unboundCollectorDisabled,
		OpenVPN:     !*openVPNCollectorDisabled,
		Firewall:    !*firewallCollectorDisabled,
		Firmware:    !*firmwareCollectorDisabled,
		KeaDHCPv4:   !*keaDhcpv4Disabled,
		KeaDHCPv6:   !*keaDhcpv6Disabled,
		Temperature: !*temperatureCollectorDisabled,
		Carp:        !*carpCollectorDisabled,
		PFStates:    !*pfStatesCollectorDisabled,
		Mbuf:        !*mbufCollectorDisabled,
		Memory:      !*memoryCollectorDisabled,
		Swap:        !*swapCollectorDisabled,
		Disk:        !*diskCollectorDisabled,
		System:      !*systemCollectorDisabled,
	}
}
