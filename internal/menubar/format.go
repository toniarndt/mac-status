package menubar

import (
	"fmt"
	"time"

	"github.com/toniarndt/mac-status/internal/stats"
)

const (
	gibibyte = 1 << 30 // RAM and swap, counted like Activity Monitor
	gigabyte = 1e9     // disk, counted like Finder
)

// llmColumn is an LLM column of the menu bar: a model's name over what it does.
type llmColumn struct {
	Label string `json:"label"` // "Qwen3.8-27B", or "LLM" when no model works
	Value string `json:"value"` // "PP 41% 31K/77K", "GEN 2.5K 65t/s", "idle"…
	Tone  string `json:"tone,omitempty"`
	// Reserve lists the widest texts the column can show; it keeps the width of
	// the widest, so it does not jump while the numbers change.
	Reserve []string `json:"reserve"`
}

// statusBarTexts is the menu bar item, sent to AppKit as JSON. A tone marks its
// value: "orange" or "red" draws high load as a badge, "green" colors LLM
// activity and "yellow" a model that is loading or stalled.
type statusBarTexts struct {
	CPU        string      `json:"cpu"`
	CPUTone    string      `json:"cpuTone,omitempty"`
	Memory     string      `json:"memory"`
	MemoryTone string      `json:"memoryTone,omitempty"`
	GPU        string      `json:"gpu,omitempty"` // empty hides the GPU column
	GPUTone    string      `json:"gpuTone,omitempty"`
	LLM        []llmColumn `json:"llm,omitempty"` // up to two working models, or "LLM/idle"; none without a server
	Sent       string      `json:"sent"`
	Received   string      `json:"received"`
}

var unknownStatus = statusBarTexts{CPU: "?", Memory: "?", GPU: "?", Sent: "?", Received: "?"}

func barTexts(snapshot stats.Snapshot) statusBarTexts {
	texts := statusBarTexts{
		CPU:        formatPercent(snapshot.CPU),
		CPUTone:    loadTone(snapshot.CPU, 80, 95),
		Memory:     formatPercent(snapshot.Memory.Percent()),
		MemoryTone: memoryTone(snapshot.Memory),
		Sent:       formatRate(snapshot.SendRate),
		Received:   formatRate(snapshot.ReceiveRate),
	}
	if snapshot.GPUOK {
		texts.GPU = formatPercent(snapshot.GPU)
		texts.GPUTone = loadTone(snapshot.GPU, 80, 95)
	}
	return texts
}

// loadTone is "orange" from the warning percentage and "red" from the critical one.
func loadTone(percent, warning, critical float64) string {
	switch {
	case percent >= critical:
		return "red"
	case percent >= warning:
		return "orange"
	default:
		return ""
	}
}

// memoryTone takes the stronger of the RAM share (90 % / 95 %) and the memory
// pressure: macOS keeps RAM full on purpose, so pressure is the better signal.
func memoryTone(memory stats.MemoryUsage) string {
	shareTone := loadTone(memory.Percent(), 90, 95)
	_, pressureTone := pressureStatus(memory.Pressure)
	if shareTone == "red" || pressureTone == "red" {
		return "red"
	}
	if shareTone == "orange" || pressureTone == "orange" {
		return "orange"
	}
	return ""
}

func formatPercent(value float64) string {
	return fmt.Sprintf("%.0f%%", value)
}

// formatRate keeps rates to at most three digits: 0.4K, 12K, 1.5M, 230M.
func formatRate(bytesPerSecond float64) string {
	units := []string{"K", "M", "G"}
	value := bytesPerSecond / 1000
	unit := 0
	// 999.5 and 9.95 are the points where rounding would add a digit.
	for value >= 999.5 && unit < len(units)-1 {
		value /= 1000
		unit++
	}
	if value < 9.95 {
		return fmt.Sprintf("%.1f%s", value, units[unit])
	}
	return fmt.Sprintf("%.0f%s", value, units[unit])
}

// formatCount keeps counts to at most three digits: 412, 6.8K, 30K, 2.9M.
func formatCount(value float64) string {
	if value < 999.5 {
		return fmt.Sprintf("%.0f", value)
	}
	return formatRate(value)
}

func formatGB(bytes uint64) string {
	return fmt.Sprintf("%.1f GB", float64(bytes)/gibibyte)
}

// formatSeconds: "8s", "2m 5s".
func formatSeconds(seconds float64) string {
	total := int(seconds + 0.5)
	if total < 60 {
		return fmt.Sprintf("%ds", total)
	}
	return fmt.Sprintf("%dm %ds", total/60, total%60)
}

func formatAmount(part, total uint64, unit float64) string {
	return fmt.Sprintf("%.1f/%.1f GB", float64(part)/unit, float64(total)/unit)
}

// pressureStatus returns the memory pressure for the footer and its tone;
// normal pressure shows nothing.
func pressureStatus(level int) (text, tone string) {
	switch level {
	case 2:
		return "Pressure: Warning", "orange"
	case 4:
		return "Pressure: Critical", "red"
	default:
		return "", ""
	}
}

// formatUptime keeps the two largest units: "3d 4h", "4h 12m", "12m".
func formatUptime(uptime time.Duration) string {
	minutes := int(uptime.Minutes())
	days, hours := minutes/(24*60), minutes/60%24
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh", days, hours)
	case hours > 0:
		return fmt.Sprintf("%dh %dm", hours, minutes%60)
	default:
		return fmt.Sprintf("%dm", minutes)
	}
}

// formatMinutes gives hours and minutes like a clock: 438 → "7:18".
func formatMinutes(minutes int) string {
	return fmt.Sprintf("%d:%02d", minutes/60, minutes%60)
}
