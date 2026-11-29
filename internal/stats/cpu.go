package stats

/*
#include <mach/mach.h>

// Writes the busy and total ticks since boot for up to capacity cores and
// the number of cores written to *count.
static kern_return_t readCoreTicks(unsigned long long *busy, unsigned long long *total, int capacity, int *count) {
	static mach_port_t host = MACH_PORT_NULL;
	if (host == MACH_PORT_NULL) {
		// Cached because every mach_host_self call adds a port reference.
		host = mach_host_self();
	}
	natural_t coreCount;
	processor_info_array_t info;
	mach_msg_type_number_t infoCount;
	kern_return_t result = host_processor_info(host, PROCESSOR_CPU_LOAD_INFO, &coreCount, &info, &infoCount);
	if (result != KERN_SUCCESS) {
		return result;
	}
	processor_cpu_load_info_t loads = (processor_cpu_load_info_t)info;
	int written = (int)coreCount < capacity ? (int)coreCount : capacity;
	for (int i = 0; i < written; i++) {
		busy[i] = (unsigned long long)loads[i].cpu_ticks[CPU_STATE_USER]
			+ loads[i].cpu_ticks[CPU_STATE_SYSTEM]
			+ loads[i].cpu_ticks[CPU_STATE_NICE];
		total[i] = busy[i] + loads[i].cpu_ticks[CPU_STATE_IDLE];
	}
	*count = written;
	// The kernel maps the array into this process; it must be freed here.
	vm_deallocate(mach_task_self(), (vm_address_t)info, infoCount * sizeof(integer_t));
	return KERN_SUCCESS;
}
*/
import "C"

import "fmt"

const maxCores = 256

type cpuTicks struct {
	busy  uint64
	total uint64
}

// readCPU returns the ticks per core.
func readCPU() ([]cpuTicks, error) {
	var busy, total [maxCores]C.ulonglong
	var count C.int
	if result := C.readCoreTicks(&busy[0], &total[0], maxCores, &count); result != C.KERN_SUCCESS {
		return nil, fmt.Errorf("read cpu ticks: kern_return_t %d", int(result))
	}
	cores := make([]cpuTicks, int(count))
	for i := range cores {
		cores[i] = cpuTicks{busy: uint64(busy[i]), total: uint64(total[i])}
	}
	return cores, nil
}

func sumTicks(cores []cpuTicks) cpuTicks {
	var sum cpuTicks
	for _, core := range cores {
		sum.busy += core.busy
		sum.total += core.total
	}
	return sum
}

// coreUsagePercents compares two readings core by core.
func coreUsagePercents(previous, current []cpuTicks) []float64 {
	count := min(len(previous), len(current))
	percents := make([]float64, count)
	for i := range percents {
		percents[i] = cpuUsagePercent(previous[i], current[i])
	}
	return percents
}

// cpuUsagePercent returns the share of busy ticks between two readings.
func cpuUsagePercent(previous, current cpuTicks) float64 {
	if current.total <= previous.total {
		return 0
	}
	totalDelta := current.total - previous.total
	return float64(current.busy-previous.busy) / float64(totalDelta) * 100
}
