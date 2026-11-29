package stats

import (
	"fmt"
	"syscall"
)

// DiskUsage is the free and total space of the startup volume in bytes.
type DiskUsage struct {
	Free  uint64
	Total uint64
}

// readDisk reads the startup volume.
// shortcut: purgeable space is not counted as free, so Finder may show more; use NSURL's
// volumeAvailableCapacityForImportantUsage if the numbers must match Finder.
func readDisk() (DiskUsage, error) {
	var stats syscall.Statfs_t
	if err := syscall.Statfs("/", &stats); err != nil {
		return DiskUsage{}, fmt.Errorf("statfs /: %w", err)
	}
	blockSize := uint64(stats.Bsize)
	return DiskUsage{Free: stats.Bavail * blockSize, Total: stats.Blocks * blockSize}, nil
}
