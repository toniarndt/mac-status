package stats

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation
#include <IOKit/IOKitLib.h>
#include <CoreFoundation/CoreFoundation.h>

// Reads "Device Utilization %" from the first GPU that reports it. The property
// is undocumented (Activity Monitor style tools rely on it); returns 0 if missing.
static int readGPUUtilization(long long *percent) {
	io_iterator_t iterator;
	if (IOServiceGetMatchingServices(kIOMainPortDefault, IOServiceMatching("IOAccelerator"), &iterator) != KERN_SUCCESS) {
		return 0;
	}
	int found = 0;
	io_registry_entry_t service;
	while (!found && (service = IOIteratorNext(iterator)) != 0) {
		CFTypeRef stats = IORegistryEntryCreateCFProperty(service, CFSTR("PerformanceStatistics"), kCFAllocatorDefault, 0);
		if (stats != NULL) {
			if (CFGetTypeID(stats) == CFDictionaryGetTypeID()) {
				CFTypeRef value = CFDictionaryGetValue((CFDictionaryRef)stats, CFSTR("Device Utilization %"));
				if (value != NULL && CFGetTypeID(value) == CFNumberGetTypeID()) {
					found = CFNumberGetValue((CFNumberRef)value, kCFNumberSInt64Type, percent) ? 1 : 0;
				}
			}
			CFRelease(stats);
		}
		IOObjectRelease(service);
	}
	IOObjectRelease(iterator);
	return found;
}
*/
import "C"

// readGPU returns false when no GPU reports its utilization; that is expected
// on some Macs, not an error.
func readGPU() (float64, bool) {
	var percent C.longlong
	if C.readGPUUtilization(&percent) == 0 {
		return 0, false
	}
	return float64(percent), true
}
