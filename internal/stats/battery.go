package stats

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation
#include <string.h>
#include <IOKit/ps/IOPowerSources.h>
#include <IOKit/ps/IOPSKeys.h>
#include <CoreFoundation/CoreFoundation.h>

typedef struct {
	int present;
	int percent;
	int charging;
	int charged;
	int onPower;        // connected to a power adapter
	int minutesToEmpty; // -1 while macOS is still calculating
	int minutesToFull;  // -1 while macOS is still calculating
} batteryState;

static int intForKey(CFDictionaryRef dictionary, CFStringRef key, int fallback) {
	CFTypeRef value = CFDictionaryGetValue(dictionary, key);
	int number = fallback;
	if (value != NULL && CFGetTypeID(value) == CFNumberGetTypeID()) {
		CFNumberGetValue((CFNumberRef)value, kCFNumberIntType, &number);
	}
	return number;
}

static int boolForKey(CFDictionaryRef dictionary, CFStringRef key) {
	CFTypeRef value = CFDictionaryGetValue(dictionary, key);
	return value != NULL && CFGetTypeID(value) == CFBooleanGetTypeID() && CFBooleanGetValue((CFBooleanRef)value);
}

// Fills state from the internal battery; present stays 0 on Macs without one.
static void readBatteryState(batteryState *state) {
	memset(state, 0, sizeof(*state));
	state->minutesToEmpty = -1;
	state->minutesToFull = -1;
	CFTypeRef info = IOPSCopyPowerSourcesInfo();
	if (info == NULL) {
		return;
	}
	CFArrayRef sources = IOPSCopyPowerSourcesList(info);
	if (sources == NULL) {
		CFRelease(info);
		return;
	}
	for (CFIndex i = 0; i < CFArrayGetCount(sources); i++) {
		CFDictionaryRef source = IOPSGetPowerSourceDescription(info, CFArrayGetValueAtIndex(sources, i));
		if (source == NULL) {
			continue;
		}
		CFTypeRef type = CFDictionaryGetValue(source, CFSTR(kIOPSTypeKey));
		if (type == NULL || !CFEqual(type, CFSTR(kIOPSInternalBatteryType))) {
			continue;
		}
		int current = intForKey(source, CFSTR(kIOPSCurrentCapacityKey), 0);
		int max = intForKey(source, CFSTR(kIOPSMaxCapacityKey), 0);
		state->present = 1;
		state->percent = max > 0 ? current * 100 / max : current;
		state->charging = boolForKey(source, CFSTR(kIOPSIsChargingKey));
		state->charged = boolForKey(source, CFSTR(kIOPSIsChargedKey));
		CFTypeRef powerState = CFDictionaryGetValue(source, CFSTR(kIOPSPowerSourceStateKey));
		state->onPower = powerState != NULL && CFEqual(powerState, CFSTR(kIOPSACPowerValue));
		state->minutesToEmpty = intForKey(source, CFSTR(kIOPSTimeToEmptyKey), -1);
		state->minutesToFull = intForKey(source, CFSTR(kIOPSTimeToFullChargeKey), -1);
		break;
	}
	CFRelease(sources);
	CFRelease(info);
}
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// BatteryInfo is the internal battery's state; Present is false on Macs without one.
type BatteryInfo struct {
	Present        bool
	Percent        int
	Charging       bool
	Charged        bool
	OnPower        bool
	MinutesToEmpty int // -1 while macOS is still calculating
	MinutesToFull  int // -1 while macOS is still calculating
	Health         BatteryHealth
	HealthKnown    bool // set by the Sampler, see readBatteryHealth
}

// readBattery uses the public IOKit power source API; Macs without a battery
// report present = false.
func readBattery() BatteryInfo {
	var state C.batteryState
	C.readBatteryState(&state)
	return BatteryInfo{
		Present:        state.present != 0,
		Percent:        int(state.percent),
		Charging:       state.charging != 0,
		Charged:        state.charged != 0,
		OnPower:        state.onPower != 0,
		MinutesToEmpty: int(state.minutesToEmpty),
		MinutesToFull:  int(state.minutesToFull),
	}
}

// BatteryHealth is what System Settings shows under Battery Health.
type BatteryHealth struct {
	MaximumCapacity string // e.g. "100%"
	Cycles          int
	Condition       string // "Good" when healthy, else e.g. "Service Recommended"
}

// readBatteryHealth asks system_profiler, which reports Apple's own values
// (the IOKit power source API leaves health empty on Apple Silicon). found is
// false on Macs without a battery.
func readBatteryHealth() (health BatteryHealth, found bool, err error) {
	output, err := exec.Command("/usr/sbin/system_profiler", "-json", "SPPowerDataType").Output()
	if err != nil {
		return BatteryHealth{}, false, fmt.Errorf("run system_profiler SPPowerDataType: %w", err)
	}
	return parseBatteryHealth(output)
}

func parseBatteryHealth(output []byte) (health BatteryHealth, found bool, err error) {
	var report struct {
		PowerData []struct {
			HealthInfo *struct {
				Cycles          int    `json:"sppower_battery_cycle_count"`
				Condition       string `json:"sppower_battery_health"`
				MaximumCapacity string `json:"sppower_battery_health_maximum_capacity"`
			} `json:"sppower_battery_health_info"`
		} `json:"SPPowerDataType"`
	}
	if err := json.Unmarshal(output, &report); err != nil {
		return BatteryHealth{}, false, fmt.Errorf("parse system_profiler SPPowerDataType: %w", err)
	}
	for _, item := range report.PowerData {
		if item.HealthInfo == nil {
			continue
		}
		return BatteryHealth{
			// system_profiler writes "100 %" with a non-breaking space.
			MaximumCapacity: strings.ReplaceAll(item.HealthInfo.MaximumCapacity, " ", ""),
			Cycles:          item.HealthInfo.Cycles,
			Condition:       item.HealthInfo.Condition,
		}, true, nil
	}
	return BatteryHealth{}, false, nil
}
