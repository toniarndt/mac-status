package stats

/*
#include <mach/mach.h>
#include <sys/sysctl.h>

// Memory in bytes, grouped like Activity Monitor.
typedef struct {
	unsigned long long total;
	unsigned long long free;       // free pages, as vm_stat counts them (without speculative pages)
	unsigned long long fileBacked; // file cache that macOS can drop at once
	unsigned long long app;        // anonymous pages minus purgeable ones
	unsigned long long wired;
	unsigned long long compressed; // pages occupied by the compressor
	unsigned long long cached;     // file-backed plus purgeable pages
} memoryBytes;

static kern_return_t readMemoryBytes(memoryBytes *bytes) {
	static mach_port_t host = MACH_PORT_NULL;
	if (host == MACH_PORT_NULL) {
		host = mach_host_self();
	}
	vm_statistics64_data_t vm;
	mach_msg_type_number_t count = HOST_VM_INFO64_COUNT;
	kern_return_t result = host_statistics64(host, HOST_VM_INFO64, (host_info64_t)&vm, &count);
	if (result != KERN_SUCCESS) {
		return result;
	}
	unsigned long long page = vm_page_size;
	bytes->free = (unsigned long long)(vm.free_count - vm.speculative_count) * page;
	bytes->fileBacked = (unsigned long long)vm.external_page_count * page;
	bytes->app = ((unsigned long long)vm.internal_page_count - vm.purgeable_count) * page;
	bytes->wired = (unsigned long long)vm.wire_count * page;
	bytes->compressed = (unsigned long long)vm.compressor_page_count * page;
	bytes->cached = ((unsigned long long)vm.external_page_count + vm.purgeable_count) * page;

	size_t size = sizeof(bytes->total);
	if (sysctlbyname("hw.memsize", &bytes->total, &size, NULL, 0) != 0) {
		return KERN_FAILURE;
	}
	return KERN_SUCCESS;
}

static int readSwapBytes(unsigned long long *used, unsigned long long *total) {
	struct xsw_usage swap;
	size_t size = sizeof(swap);
	if (sysctlbyname("vm.swapusage", &swap, &size, NULL, 0) != 0) {
		return -1;
	}
	*used = swap.xsu_used;
	*total = swap.xsu_total;
	return 0;
}

// Level 1 = normal, 2 = warning, 4 = critical, as in Activity Monitor.
static int readPressureLevel(int *level) {
	size_t size = sizeof(*level);
	return sysctlbyname("kern.memorystatus_vm_pressure_level", level, &size, NULL, 0);
}
*/
import "C"

import "fmt"

// MemoryUsage is RAM and swap in bytes, grouped like Activity Monitor.
type MemoryUsage struct {
	Used       uint64
	Total      uint64
	App        uint64
	Wired      uint64
	Compressed uint64
	Cached     uint64
	SwapUsed   uint64
	SwapTotal  uint64
	Pressure   int
}

func readMemory() (MemoryUsage, error) {
	var bytes C.memoryBytes
	var swapUsed, swapTotal C.ulonglong
	var pressure C.int
	if result := C.readMemoryBytes(&bytes); result != C.KERN_SUCCESS {
		return MemoryUsage{}, fmt.Errorf("read memory: kern_return_t %d", int(result))
	}
	if C.readSwapBytes(&swapUsed, &swapTotal) != 0 {
		return MemoryUsage{}, fmt.Errorf("read swap: sysctl vm.swapusage failed")
	}
	if C.readPressureLevel(&pressure) != 0 {
		return MemoryUsage{}, fmt.Errorf("read memory pressure: sysctl kern.memorystatus_vm_pressure_level failed")
	}
	return MemoryUsage{
		Used:       memoryUsed(uint64(bytes.total), uint64(bytes.free), uint64(bytes.fileBacked)),
		Total:      uint64(bytes.total),
		App:        uint64(bytes.app),
		Wired:      uint64(bytes.wired),
		Compressed: uint64(bytes.compressed),
		Cached:     uint64(bytes.cached),
		SwapUsed:   uint64(swapUsed),
		SwapTotal:  uint64(swapTotal),
		Pressure:   int(pressure),
	}, nil
}

// memoryUsed follows Activity Monitor's "Memory Used": installed RAM minus free
// pages and file cache. It is more than app + wired + compressed, because it also
// counts memory Activity Monitor puts in none of those groups (checked on
// macOS 27.2: 16.91 GB here against 16.93 GB there).
func memoryUsed(total, free, fileBacked uint64) uint64 {
	if free+fileBacked >= total {
		return 0
	}
	return total - free - fileBacked
}

// Percent is the used share of installed RAM.
func (memory MemoryUsage) Percent() float64 {
	if memory.Total == 0 {
		return 0
	}
	return float64(memory.Used) / float64(memory.Total) * 100
}
