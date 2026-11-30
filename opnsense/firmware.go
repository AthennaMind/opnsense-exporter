package opnsense

type firmwareStatusResponse struct {
	LastCheck      string `json:"last_check"`
	NeedsReboot    string `json:"needs_reboot"`
	OsVersion      string `json:"os_version"`
	ProductID      string `json:"product_id"`
	ProductVersion string `json:"product_version"`
	ProductAbi     string `json:"product_abi"`
	NewPackages    []struct {
		Name       string `json:"name"`
		Repository string `json:"repository"`
		Version    string `json:"version"`
	} `json:"new_packages"`
	UpgradePackages []struct {
		Name           string `json:"name"`
		Repository     string `json:"repository"`
		CurrentVersion string `json:"current_version"`
		NewVersion     string `json:"new_version"`
		Size           string `json:"size,omitempty"`
	} `json:"upgrade_packages"`
	UpgradeMajorVersion string `json:"upgrade_major_version"`
	UpgradeSets         []struct {
		Name           string `json:"name"`
		Repository     string `json:"repository"`
		CurrentVersion string `json:"current_version"`
		NewVersion     string `json:"new_version"`
		Size           string `json:"size,omitempty"`
	} `json:"upgrade_sets"`
	Product struct {
		ProductCheck struct {
			UpgradeNeedsReboot string `json:"upgrade_needs_reboot"`
		} `json:"product_check"`
	} `json:"product"`
	Status string `json:"status"`
}

type FirmwareStatus struct {
	LastCheck          string
	NeedsReboot        string
	NewPackages        int
	OsVersion          string
	ProductABI         string
	ProductId          string
	ProductVersion     string
	UpgradePackages    int
	UpgradeNeedsReboot string
	// UpgradeSets counts the sets (packages, kernel, base) a major upgrade
	// replaces, and UpgradeMajorVersion names its series, such as "26.7".
	// A major upgrade lists no upgrade_packages, so these are the only
	// fields that report one.
	UpgradeSets         int
	UpgradeMajorVersion string
}

// GetNeedsReboot converts NeedsReboot field to bool, handling empty strings and integers
func (f *FirmwareStatus) GetNeedsReboot() bool {
	return f.NeedsReboot == "1"
}

// GetUpgradeNeedsReboot converts UpgradeNeedsReboot field to bool, handling empty strings and integers
func (f *FirmwareStatus) GetUpgradeNeedsReboot() bool {
	return f.UpgradeNeedsReboot == "1"
}

func NewFirmwareStatus() FirmwareStatus {
	return FirmwareStatus{
		LastCheck:           "undefined",
		NeedsReboot:         "undefined",
		NewPackages:         0,
		OsVersion:           "undefined",
		ProductABI:          "undefined",
		ProductId:           "undefined",
		ProductVersion:      "undefined",
		UpgradePackages:     0,
		UpgradeNeedsReboot:  "undefined",
		UpgradeSets:         0,
		UpgradeMajorVersion: "",
	}
}

func (c *Client) FetchFirmwareStatus() (FirmwareStatus, *APICallError) {
	var resp firmwareStatusResponse
	data := NewFirmwareStatus()

	url, ok := c.endpoints["firmware"]

	if !ok {
		return data, &APICallError{
			Endpoint:   "firmware",
			Message:    "Missing endpoint 'firmwareStatus'",
			StatusCode: 0,
		}
	}

	if err := c.do("GET", url, nil, &resp); err != nil {
		return data, err
	}

	return parseFirmwareStatus(resp), nil
}

func parseFirmwareStatus(resp firmwareStatusResponse) FirmwareStatus {
	data := NewFirmwareStatus()
	if resp.LastCheck != "" {
		data.OsVersion = resp.OsVersion
		data.ProductABI = resp.ProductAbi
		data.ProductId = resp.ProductID
		data.ProductVersion = resp.ProductVersion
		data.LastCheck = resp.LastCheck
		data.NeedsReboot = resp.NeedsReboot
		data.UpgradeNeedsReboot = resp.Product.ProductCheck.UpgradeNeedsReboot
		data.NewPackages = len(resp.NewPackages)
		data.UpgradePackages = len(resp.UpgradePackages)
		data.UpgradeSets = len(resp.UpgradeSets)
		data.UpgradeMajorVersion = resp.UpgradeMajorVersion
	}
	return data
}
