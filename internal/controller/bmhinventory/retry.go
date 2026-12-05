package bmhinventory

import (
	"strings"
	"time"

	bmov1alpha1 "github.com/metal3-io/baremetal-operator/apis/metal3.io/v1alpha1"
)

const (
	// retryDelay is the short retry used while a serial is still expected: a
	// BMC that answers Redfish before it has populated its inventory, or a
	// transient network/5xx failure, is retried in seconds rather than at the
	// 10-minute resync. It is not bounded: a host that reports a DPU but whose
	// BMH is late to expose the serial keeps retrying until it matches.
	retryDelay = 30 * time.Second

	// PCI IDs from DPF (internal/provisioning/utils/pci/pci.go). Keep this set
	// in sync with DPF's detector when a new DPU generation appears.
	nvidiaVendorID     = "15b3"
	blueField2DeviceID = "a2d6"
	blueField3DeviceID = "a2dc"
	blueField4DeviceID = "a2df"
	// ConnectX-9 is how BlueField-4 CMX presents its two cards; a plain
	// ConnectX-9 NIC also matches, which costs 30-second retries for as long as
	// the card is present. The DPUDevice intersection filters its serial out.
	connectX9DeviceID = "1025"
)

var dpuPCIDeviceIDs = map[string]struct{}{
	blueField2DeviceID: {},
	blueField3DeviceID: {},
	blueField4DeviceID: {},
	connectX9DeviceID:  {},
}

// expectsDPUSerial decides whether an empty match is a transient condition
// worth the short retry. The only positive signal is the BMH's own hardware
// inventory: when it lists a DPU-class PCI function, the BMC may simply not
// have exposed the serial yet. Nothing here depends on time: inspection
// populating hardware is itself a BMH update, which wakes the controller
// without a timer, and a host that never gets inspected has nothing to find
// until the resync.
func expectsDPUSerial(bmh *bmov1alpha1.BareMetalHost) (bool, string) {
	if hasDPUHardware(bmh) {
		return true, "BareMetalHost hardware reports a BlueField"
	}
	return false, ""
}

// hasDPUHardware reports whether the BMH inventory lists a DPU-class PCI
// function (BlueField-2/3/4 or the ConnectX-9 cards of a BlueField-4 CMX).
func hasDPUHardware(bmh *bmov1alpha1.BareMetalHost) bool {
	if bmh.Status.HardwareDetails == nil {
		return false
	}
	for _, nic := range bmh.Status.HardwareDetails.NIC {
		if isDPUModel(nic.Model) {
			return true
		}
	}
	return false
}

// hardwareKnown distinguishes "inspected, no DPU" from "not inspected yet".
// Only the NIC list is a reliable inspection marker: SystemVendor can be set
// while the PCIe/NIC walk is still in progress.
func hardwareKnown(bmh *bmov1alpha1.BareMetalHost) bool {
	return bmh.Status.HardwareDetails != nil && len(bmh.Status.HardwareDetails.NIC) > 0
}

// isDPUModel parses the "0x15b3 0xa2dc" model form used by the hardware
// inventory and accepts "15b3:a2dc" too.
func isDPUModel(model string) bool {
	fields := strings.Fields(strings.ToLower(strings.ReplaceAll(model, ":", " ")))
	if len(fields) < 2 {
		return false
	}
	vendor := strings.TrimPrefix(fields[0], "0x")
	device := strings.TrimPrefix(fields[1], "0x")
	if vendor != nvidiaVendorID {
		return false
	}
	_, ok := dpuPCIDeviceIDs[device]
	return ok
}
