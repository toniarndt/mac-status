// Package stats reads CPU, GPU, memory, disk, network, battery and system
// values from macOS. Sampler turns them into one Snapshot per update.
package stats

import (
	"time"

	"github.com/toniarndt/mac-status/internal/errlog"
)

// energyModeInterval limits how often pmset runs; the energy mode rarely changes.
const energyModeInterval = 30 * time.Second

// batteryHealthInterval limits how often system_profiler runs; health changes over months.
const batteryHealthInterval = 10 * time.Minute

// Snapshot holds all values of one update.
type Snapshot struct {
	CPU          float64
	CorePercents []float64
	GPU          float64
	GPUOK        bool
	Memory       MemoryUsage
	Disk         DiskUsage
	ReceiveRate  float64 // bytes per second
	SendRate     float64 // bytes per second
	ReadRate     float64 // bytes per second
	WriteRate    float64 // bytes per second
	System       SystemInfo
	Battery      BatteryInfo
}

// Sampler keeps the previous counters, since CPU, network and disk I/O usage are
// deltas, and the slowly changing values that are only read now and then.
type Sampler struct {
	cores           []cpuTicks
	network         networkBytes
	diskIO          diskBytes
	time            time.Time
	lastEnergyMode  string
	energyErrors    errlog.Logger
	energyChecked   time.Time
	lastHealth      BatteryHealth
	lastHealthKnown bool
	healthErrors    errlog.Logger
	healthChecked   time.Time
}

// Sample reads all values. CPU, network and disk rates are deltas since the
// previous call, so the first result only sets the baseline.
func (s *Sampler) Sample() (Snapshot, error) {
	cores, err := readCPU()
	if err != nil {
		return Snapshot{}, err
	}
	memory, err := readMemory()
	if err != nil {
		return Snapshot{}, err
	}
	disk, err := readDisk()
	if err != nil {
		return Snapshot{}, err
	}
	network, err := readNetwork()
	if err != nil {
		return Snapshot{}, err
	}
	diskIO, err := readDiskIO()
	if err != nil {
		return Snapshot{}, err
	}
	system, err := readSystem()
	if err != nil {
		return Snapshot{}, err
	}
	now := time.Now()
	seconds := now.Sub(s.time).Seconds()
	if now.Sub(s.energyChecked) >= energyModeInterval {
		// Not worth failing the whole sample: the mode is only a hint in the menu.
		energyMode, err := readEnergyMode()
		s.energyErrors.Report(err)
		s.lastEnergyMode = energyMode
		s.energyChecked = now
	}
	system.EnergyMode = s.lastEnergyMode
	if now.Sub(s.healthChecked) >= batteryHealthInterval {
		health, found, err := readBatteryHealth()
		s.healthErrors.Report(err)
		s.lastHealth, s.lastHealthKnown = health, found
		s.healthChecked = now
	}
	battery := readBattery()
	battery.Health, battery.HealthKnown = s.lastHealth, s.lastHealthKnown
	gpu, gpuOK := readGPU()

	result := Snapshot{
		CPU:          cpuUsagePercent(sumTicks(s.cores), sumTicks(cores)),
		CorePercents: coreUsagePercents(s.cores, cores),
		GPU:          gpu,
		GPUOK:        gpuOK,
		Memory:       memory,
		Disk:         disk,
		ReceiveRate:  bytesPerSecond(s.network.received, network.received, seconds),
		SendRate:     bytesPerSecond(s.network.sent, network.sent, seconds),
		ReadRate:     bytesPerSecond(s.diskIO.read, diskIO.read, seconds),
		WriteRate:    bytesPerSecond(s.diskIO.written, diskIO.written, seconds),
		System:       system,
		Battery:      battery,
	}
	s.cores = cores
	s.network = network
	s.diskIO = diskIO
	s.time = now
	return result, nil
}
