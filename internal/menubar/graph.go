package menubar

import (
	"fmt"

	"github.com/toniarndt/mac-status/internal/stats"
)

// minGraphPeak keeps idle noise near the bottom instead of filling the graph.
const minGraphPeak = 10_000

// menuGraph is one graph block in the menu, sent to AppKit as JSON. Series
// colors follow their order (blue, orange, green).
type menuGraph struct {
	Title     string        `json:"title"`
	Series    []graphSeries `json:"series,omitempty"`
	Bars      []float64     `json:"bars,omitempty"`      // 0–100 each, drawn below the plot
	BarsLabel string        `json:"barsLabel,omitempty"` // drawn left of the bars
	Header    []footerPart  `json:"header,omitempty"`    // right side of the header row, for blocks without series
	Footer    []footerLine  `json:"footer,omitempty"`    // small lines at the bottom
}

// footerLine is drawn as its parts joined by " · ", shrunk to fit the width.
type footerLine struct {
	Parts     []footerPart `json:"parts"`
	Fill      float64      `json:"fill,omitempty"`      // 0–1 capacity bar at the right edge; 0 hides it
	FillLabel string       `json:"fillLabel,omitempty"` // shown right of the bar, e.g. "24%"
}

type footerPart struct {
	Text string `json:"text"`
	Tone string `json:"tone,omitempty"` // "" (grey), "green", "yellow", "orange" or "red"
}

// plainLine is a footer line of grey parts.
func plainLine(texts ...string) footerLine {
	parts := make([]footerPart, len(texts))
	for i, text := range texts {
		parts[i] = footerPart{Text: text}
	}
	return footerLine{Parts: parts}
}

// graphSeries is one line; the menu scales the plot to the largest Peak among
// the visible series, so hiding a big one zooms in on the rest.
type graphSeries struct {
	Name      string    `json:"name"`  // stable key for hiding, e.g. "RAM"
	Label     string    `json:"label"` // legend text with the latest value, e.g. "RAM 64%"
	Values    []float64 `json:"values"`
	Peak      float64   `json:"peak"`
	PeakLabel string    `json:"peakLabel"`
}

// percentScaleSteps keep the usage scale steady: it only changes when a value
// crosses one of these limits.
var percentScaleSteps = []float64{10, 25, 50, 100}

// percentSeries scales to the smallest step that fits the highest value, so low
// load (e.g. CPU at 5%) is still visible when shown alone.
func percentSeries(name string, values history) graphSeries {
	highest := 0.0
	for _, value := range values.values {
		highest = max(highest, value)
	}
	peak := percentScaleSteps[len(percentScaleSteps)-1]
	for _, step := range percentScaleSteps {
		if highest <= step {
			peak = step
			break
		}
	}
	return graphSeries{
		Name:      name,
		Label:     name + " " + formatPercent(values.latest()),
		Values:    values.values,
		Peak:      peak,
		PeakLabel: formatPercent(peak),
	}
}

// rateSeries labels a byte rate like "↓1.2MB/s" (prefix "↓").
func rateSeries(name, prefix string, values history) graphSeries {
	peak := float64(minGraphPeak)
	for _, value := range values.values {
		peak = max(peak, value)
	}
	return graphSeries{
		Name:      name,
		Label:     prefix + formatRate(values.latest()) + "B/s",
		Values:    values.values,
		Peak:      peak,
		PeakLabel: formatRate(peak) + "B/s",
	}
}

// newUsageGraph shows CPU, RAM and GPU in the order of the menu bar, with
// per-core bars and two footer lines (RAM and its breakdown); GPU is
// left out when the Mac does not report it.
func newUsageGraph(cpu, memory, gpu history, snapshot stats.Snapshot) menuGraph {
	graph := menuGraph{
		Title:     "Usage",
		Series:    []graphSeries{percentSeries("CPU", cpu), percentSeries("RAM", memory)},
		Bars:      snapshot.CorePercents,
		BarsLabel: fmt.Sprintf("%d cores", len(snapshot.CorePercents)),
		Footer:    []footerLine{memoryLine(snapshot.Memory), memoryBreakdownLine(snapshot.Memory)},
	}
	if snapshot.GPUOK {
		graph.Series = append(graph.Series, percentSeries("GPU", gpu))
	}
	return graph
}

// memoryLine: "RAM 16.9/24.0 GB · Swap 0.9/2.0 GB", plus the pressure when it is elevated.
func memoryLine(memory stats.MemoryUsage) footerLine {
	line := plainLine(
		"RAM "+formatAmount(memory.Used, memory.Total, gibibyte),
		"Swap "+formatAmount(memory.SwapUsed, memory.SwapTotal, gibibyte),
	)
	if text, tone := pressureStatus(memory.Pressure); text != "" {
		line.Parts = append(line.Parts, footerPart{Text: text, Tone: tone})
	}
	return line
}

// memoryBreakdownLine groups RAM like Activity Monitor: "App 9.6 · Wired 2.9 · Compr. 3.0 · Cached 7.2 GB".
func memoryBreakdownLine(memory stats.MemoryUsage) footerLine {
	return plainLine(
		fmt.Sprintf("App %.1f", float64(memory.App)/gibibyte),
		fmt.Sprintf("Wired %.1f", float64(memory.Wired)/gibibyte),
		fmt.Sprintf("Compr. %.1f", float64(memory.Compressed)/gibibyte),
		fmt.Sprintf("Cached %.1f GB", float64(memory.Cached)/gibibyte),
	)
}

// newBatteryGraph is a block without a plot: the energy mode in the header,
// then "7:18 left" with a charge bar and "70%", then "Health 100% · 11 cycles".
// Macs without a battery get a "Power" block with the energy mode only, or no
// block when that is unknown too.
func newBatteryGraph(battery stats.BatteryInfo, system stats.SystemInfo) menuGraph {
	graph := menuGraph{Title: "Battery"}
	if mode := energyModePart(system); mode.Text != "" {
		graph.Header = []footerPart{mode}
	}
	if !battery.Present {
		// Without header, footer and series the menu hides the block.
		graph.Title = "Power"
		return graph
	}
	line := plainLine(batteryParts(battery)...)
	line.Fill = float64(battery.Percent) / 100
	line.FillLabel = formatPercent(float64(battery.Percent))
	graph.Footer = []footerLine{line}
	if battery.HealthKnown {
		graph.Footer = append(graph.Footer, healthLine(battery.Health))
	}
	return graph
}

// energyModePart: "Low Power" in yellow, else pmset's mode in grey. The public
// Low Power Mode flag wins over pmset, which is only polled every 30 seconds.
func energyModePart(system stats.SystemInfo) footerPart {
	if system.LowPowerMode {
		return footerPart{Text: "Low Power", Tone: "yellow"}
	}
	return footerPart{Text: system.EnergyMode}
}

// healthLine: "Health 100% · 11 cycles", plus the condition in orange when it
// is not "Good" (older macOS versions say "Normal").
func healthLine(health stats.BatteryHealth) footerLine {
	line := plainLine("Health "+health.MaximumCapacity, fmt.Sprintf("%d cycles", health.Cycles))
	if health.Condition != "" && health.Condition != "Good" && health.Condition != "Normal" {
		line.Parts = append(line.Parts, footerPart{Text: health.Condition, Tone: "orange"})
	}
	return line
}

// newSystemGraph is a single grey line without a heading at the bottom of the
// menu: "Apple M5 Pro (2026) · macOS 27.2.1 · Up 19d 5h". It belongs to the
// whole Mac, not to one of the blocks; the year is left out for unknown models.
func newSystemGraph(system stats.SystemInfo) menuGraph {
	chip := system.Chip
	if system.ModelYear != "" {
		chip += " (" + system.ModelYear + ")"
	}
	line := plainLine(chip, "macOS "+system.OSVersion, "Up "+formatUptime(system.Uptime))
	return menuGraph{Footer: []footerLine{line}}
}

// newVersionGraph is the last grey line of the menu: "mac-status v0.3.0". A block
// of its own, so it keeps the same distance as the blocks above it.
func newVersionGraph(version string) menuGraph {
	return menuGraph{Footer: []footerLine{plainLine("mac-status " + version)}}
}

// batteryParts: "7:18 left", "1:05 to full", "Charging", "Charged" or "On power";
// the charge itself is shown next to the bar.
func batteryParts(battery stats.BatteryInfo) []string {
	if !battery.Present {
		return nil
	}
	switch {
	case battery.Charging && battery.MinutesToFull > 0:
		return []string{formatMinutes(battery.MinutesToFull) + " to full"}
	case battery.Charging:
		return []string{"Charging"}
	case battery.OnPower && (battery.Charged || battery.Percent >= 100):
		return []string{"Charged"}
	case battery.OnPower:
		return []string{"On power"}
	case battery.MinutesToEmpty > 0:
		return []string{formatMinutes(battery.MinutesToEmpty) + " left"}
	default:
		// macOS is still calculating the time left.
		return nil
	}
}

func newNetworkGraph(received, sent history) menuGraph {
	return menuGraph{
		Title:  "Network",
		Series: []graphSeries{rateSeries("Download", "↓", received), rateSeries("Upload", "↑", sent)},
	}
}

// newDiskGraph shows read/write rates with free space and a fill bar of the startup volume.
func newDiskGraph(read, written history, disk stats.DiskUsage) menuGraph {
	graph := menuGraph{
		Title:  "Disk",
		Series: []graphSeries{rateSeries("Read", "R ", read), rateSeries("Write", "W ", written)},
	}
	line := plainLine(fmt.Sprintf("%.0f GB free of %.0f GB", float64(disk.Free)/gigabyte, float64(disk.Total)/gigabyte))
	if disk.Total > 0 {
		line.Fill = 1 - float64(disk.Free)/float64(disk.Total)
		line.FillLabel = formatPercent(line.Fill * 100)
	}
	graph.Footer = []footerLine{line}
	return graph
}
