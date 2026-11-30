package opnsense

import (
	"encoding/json"
	"testing"
)

func decodeFirmwareStatus(t *testing.T, payload string) FirmwareStatus {
	t.Helper()
	var resp firmwareStatusResponse
	if err := json.Unmarshal([]byte(payload), &resp); err != nil {
		t.Fatalf("failed to unmarshal firmware status: %v", err)
	}
	return parseFirmwareStatus(resp)
}

// Captured from OPNsense 26.1.11_10 with 26.7 offered, trimmed: a major
// upgrade lists its sets but no upgrade_packages.
func TestParseFirmwareStatusMajorUpgrade(t *testing.T) {
	data := decodeFirmwareStatus(t, `{
		"last_check": "Mon Nov 30 00:29:06 EST 2026",
		"needs_reboot": "0",
		"os_version": "FreeBSD 14.3-RELEASE-p16",
		"product_id": "opnsense",
		"product_version": "26.1.11_10",
		"product_abi": "26.1",
		"new_packages": [],
		"upgrade_packages": [],
		"upgrade_major_version": "26.7",
		"upgrade_sets": [
			{"name": "packages", "current_version": "26.1.2_5", "new_version": "26.7", "repository": "OPNsense"},
			{"name": "kernel", "current_version": "26.1.11", "new_version": "26.7", "repository": "OPNsense"},
			{"name": "base", "current_version": "26.1.11", "new_version": "26.7", "repository": "OPNsense"}
		],
		"status": "upgrade"
	}`)

	if data.UpgradeSets != 3 || data.UpgradeMajorVersion != "26.7" {
		t.Errorf("got %d upgrade sets to %q, want 3 to \"26.7\"", data.UpgradeSets, data.UpgradeMajorVersion)
	}
	if data.UpgradePackages != 0 || data.ProductVersion != "26.1.11_10" {
		t.Errorf("unexpected package status: %+v", data)
	}
}

func TestParseFirmwareStatusPackageUpdates(t *testing.T) {
	data := decodeFirmwareStatus(t, `{
		"last_check": "Mon Nov 30 04:44:41 UTC 2026",
		"product_version": "26.7.9",
		"upgrade_packages": [
			{"name": "opnsense", "current_version": "26.7.9", "new_version": "26.7.10", "repository": "OPNsense"}
		],
		"upgrade_major_version": "",
		"upgrade_sets": [],
		"status": "update"
	}`)

	if data.UpgradePackages != 1 {
		t.Errorf("got %d upgrade packages, want 1", data.UpgradePackages)
	}
	if data.UpgradeSets != 0 || data.UpgradeMajorVersion != "" {
		t.Errorf("got %d upgrade sets to %q, want none", data.UpgradeSets, data.UpgradeMajorVersion)
	}
}

func TestParseFirmwareStatusNeverChecked(t *testing.T) {
	data := decodeFirmwareStatus(t, `{"status": "none"}`)

	if data != NewFirmwareStatus() {
		t.Errorf("expected defaults before the first check, got %+v", data)
	}
}
