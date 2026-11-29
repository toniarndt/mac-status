package stats

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation
#include <IOKit/IOKitLib.h>
#include <IOKit/storage/IOBlockStorageDriver.h>
#include <CoreFoundation/CoreFoundation.h>

static unsigned long long numberForKey(CFDictionaryRef dictionary, CFStringRef key) {
	CFTypeRef value = CFDictionaryGetValue(dictionary, key);
	long long number = 0;
	if (value != NULL && CFGetTypeID(value) == CFNumberGetTypeID()) {
		CFNumberGetValue((CFNumberRef)value, kCFNumberSInt64Type, &number);
	}
	return (unsigned long long)number;
}

// Writes bytes read and written since boot, summed over all block storage
// drivers (internal disk, external drives, disk images).
static int readDiskBytes(unsigned long long *read, unsigned long long *written) {
	io_iterator_t iterator;
	if (IOServiceGetMatchingServices(kIOMainPortDefault, IOServiceMatching(kIOBlockStorageDriverClass), &iterator) != KERN_SUCCESS) {
		return -1;
	}
	*read = 0;
	*written = 0;
	io_registry_entry_t driver;
	while ((driver = IOIteratorNext(iterator)) != 0) {
		CFTypeRef stats = IORegistryEntryCreateCFProperty(driver, CFSTR(kIOBlockStorageDriverStatisticsKey), kCFAllocatorDefault, 0);
		if (stats != NULL) {
			if (CFGetTypeID(stats) == CFDictionaryGetTypeID()) {
				*read += numberForKey((CFDictionaryRef)stats, CFSTR(kIOBlockStorageDriverStatisticsBytesReadKey));
				*written += numberForKey((CFDictionaryRef)stats, CFSTR(kIOBlockStorageDriverStatisticsBytesWrittenKey));
			}
			CFRelease(stats);
		}
		IOObjectRelease(driver);
	}
	IOObjectRelease(iterator);
	return 0;
}
*/
import "C"

import "errors"

type diskBytes struct {
	read    uint64
	written uint64
}

func readDiskIO() (diskBytes, error) {
	var read, written C.ulonglong
	if C.readDiskBytes(&read, &written) != 0 {
		return diskBytes{}, errors.New("read disk bytes: no block storage drivers matched")
	}
	return diskBytes{read: uint64(read), written: uint64(written)}, nil
}
