package menubar

import (
	"fmt"
	"testing"
	"time"

	"github.com/toniarndt/mac-status/internal/stats"
)

func TestFormatRate(t *testing.T) {
	tests := []struct {
		bytesPerSecond float64
		want           string
	}{
		{0, "0.0K"},
		{400, "0.4K"},
		{9_940, "9.9K"},
		{9_960, "10K"},
		{999_400, "999K"},
		{999_600, "1.0M"},
		{1_500_000, "1.5M"},
		{230_000_000, "230M"},
		{2_000_000_000, "2.0G"},
	}
	for _, test := range tests {
		t.Run(test.want, func(t *testing.T) {
			if got := formatRate(test.bytesPerSecond); got != test.want {
				t.Errorf("formatRate(%v) = %q, want %q", test.bytesPerSecond, got, test.want)
			}
		})
	}
}

func TestFormatCount(t *testing.T) {
	tests := []struct {
		value float64
		want  string
	}{
		{0, "0"},
		{412, "412"},
		{999.4, "999"},
		{999.5, "1.0K"},
		{6815.7, "6.8K"},
		{30_100, "30K"},
		{2_891_739, "2.9M"},
	}
	for _, test := range tests {
		t.Run(test.want, func(t *testing.T) {
			if got := formatCount(test.value); got != test.want {
				t.Errorf("formatCount(%v) = %q, want %q", test.value, got, test.want)
			}
		})
	}
}

func TestBarTextsGPU(t *testing.T) {
	t.Run("shown when reported", func(t *testing.T) {
		if got := barTexts(stats.Snapshot{GPU: 59, GPUOK: true}).GPU; got != "59%" {
			t.Errorf("gpu = %q, want %q", got, "59%")
		}
	})
	t.Run("hidden when missing", func(t *testing.T) {
		if got := barTexts(stats.Snapshot{}).GPU; got != "" {
			t.Errorf("gpu = %q, want empty", got)
		}
	})
}

func TestPressureStatus(t *testing.T) {
	tests := []struct {
		level    int
		wantText string
		wantTone string
	}{
		{1, "", ""},
		{2, "Pressure: Warning", "orange"},
		{4, "Pressure: Critical", "red"},
		{3, "", ""},
	}
	for _, test := range tests {
		t.Run(fmt.Sprint(test.level), func(t *testing.T) {
			text, tone := pressureStatus(test.level)
			if text != test.wantText || tone != test.wantTone {
				t.Errorf("pressureStatus(%d) = %q, %q, want %q, %q", test.level, text, tone, test.wantText, test.wantTone)
			}
		})
	}
}

func TestFormatUptime(t *testing.T) {
	tests := []struct {
		uptime time.Duration
		want   string
	}{
		{12 * time.Minute, "12m"},
		{4*time.Hour + 12*time.Minute, "4h 12m"},
		{3*24*time.Hour + 4*time.Hour + 59*time.Minute, "3d 4h"},
	}
	for _, test := range tests {
		t.Run(test.want, func(t *testing.T) {
			if got := formatUptime(test.uptime); got != test.want {
				t.Errorf("formatUptime(%v) = %q, want %q", test.uptime, got, test.want)
			}
		})
	}
}

func TestLoadTone(t *testing.T) {
	tests := []struct {
		percent float64
		want    string
	}{
		{79, ""},
		{80, "orange"},
		{94, "orange"},
		{95, "red"},
		{100, "red"},
	}
	for _, test := range tests {
		t.Run(fmt.Sprint(test.percent), func(t *testing.T) {
			if got := loadTone(test.percent, 80, 95); got != test.want {
				t.Errorf("loadTone(%v) = %q, want %q", test.percent, got, test.want)
			}
		})
	}
}

func TestMemoryTone(t *testing.T) {
	const total = 100
	tests := []struct {
		name     string
		used     uint64
		pressure int
		want     string
	}{
		{"normal", 70, 1, ""},
		{"full but no pressure", 91, 1, "orange"},
		{"nearly all used", 96, 1, "red"},
		{"pressure warning", 70, 2, "orange"},
		{"pressure critical", 70, 4, "red"},
		{"the stronger one wins", 91, 4, "red"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			memory := stats.MemoryUsage{Used: test.used, Total: total, Pressure: test.pressure}
			if got := memoryTone(memory); got != test.want {
				t.Errorf("memoryTone() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestBarTextsTones(t *testing.T) {
	snapshot := stats.Snapshot{
		CPU:    97,
		GPU:    85,
		GPUOK:  true,
		Memory: stats.MemoryUsage{Used: 50, Total: 100, Pressure: 1},
	}
	texts := barTexts(snapshot)
	if texts.CPUTone != "red" || texts.GPUTone != "orange" || texts.MemoryTone != "" {
		t.Errorf("tones = cpu %q, gpu %q, memory %q, want red, orange, none", texts.CPUTone, texts.GPUTone, texts.MemoryTone)
	}
}
