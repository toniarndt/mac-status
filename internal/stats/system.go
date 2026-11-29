package stats

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation
#include <sys/sysctl.h>
#include <sys/time.h>
#import <Foundation/Foundation.h>

static int readBootTime(long long *seconds) {
	int mib[2] = {CTL_KERN, KERN_BOOTTIME};
	struct timeval boot;
	size_t size = sizeof(boot);
	if (sysctl(mib, 2, &boot, &size, NULL, 0) != 0) {
		return -1;
	}
	*seconds = boot.tv_sec;
	return 0;
}

static int lowPowerModeEnabled(void) {
	return NSProcessInfo.processInfo.lowPowerModeEnabled ? 1 : 0;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// SystemInfo describes the Mac as a whole.
type SystemInfo struct {
	ModelYear    string // e.g. "2026"; "" for Macs not in macBookYears
	Chip         string // e.g. "Apple M5 Pro"
	OSVersion    string // e.g. "27.2.1"
	Uptime       time.Duration
	LowPowerMode bool
	EnergyMode   string // set by the Sampler, see readEnergyMode
}

func readSystem() (SystemInfo, error) {
	var bootSeconds C.longlong
	if C.readBootTime(&bootSeconds) != 0 {
		return SystemInfo{}, errors.New("read boot time: sysctl kern.boottime failed")
	}
	chip, err := syscall.Sysctl("machdep.cpu.brand_string")
	if err != nil {
		return SystemInfo{}, fmt.Errorf("read chip: sysctl machdep.cpu.brand_string: %w", err)
	}
	model, err := syscall.Sysctl("hw.model")
	if err != nil {
		return SystemInfo{}, fmt.Errorf("read model: sysctl hw.model: %w", err)
	}
	osVersion, err := syscall.Sysctl("kern.osproductversion")
	if err != nil {
		return SystemInfo{}, fmt.Errorf("read macOS version: sysctl kern.osproductversion: %w", err)
	}
	return SystemInfo{
		ModelYear:    modelYear(model),
		Chip:         chip,
		OSVersion:    osVersion,
		Uptime:       time.Since(time.Unix(int64(bootSeconds), 0)),
		LowPowerMode: C.lowPowerModeEnabled() != 0,
	}, nil
}

// readEnergyMode asks pmset for the energy mode of the current power source:
// "Automatic", "Low Power" or "High Power", or "" on Macs without energy modes.
// macOS has no public API for it (only for Low Power Mode), and pmset's
// powermode values are undocumented: 0 Automatic, 1 Low Power, 2 High Power.
func readEnergyMode() (string, error) {
	output, err := exec.Command("/usr/bin/pmset", "-g").Output()
	if err != nil {
		return "", fmt.Errorf("run pmset -g: %w", err)
	}
	mode, found, err := parsePowerMode(string(output))
	if err != nil || !found {
		return "", err
	}
	switch mode {
	case 0:
		return "Automatic", nil
	case 1:
		return "Low Power", nil
	case 2:
		return "High Power", nil
	default:
		return "", fmt.Errorf("unknown pmset powermode %d", mode)
	}
}

// parsePowerMode finds the line " powermode  2" in pmset -g output.
func parsePowerMode(output string) (mode int, found bool, err error) {
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || fields[0] != "powermode" {
			continue
		}
		mode, err := strconv.Atoi(fields[1])
		if err != nil {
			return 0, false, fmt.Errorf("parse pmset powermode %q: %w", fields[1], err)
		}
		return mode, true, nil
	}
	return 0, false, nil
}
