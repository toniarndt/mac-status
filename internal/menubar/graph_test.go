package menubar

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toniarndt/mac-status/internal/stats"
)

func seriesLabels(graph menuGraph) []string {
	labels := make([]string, len(graph.Series))
	for i, series := range graph.Series {
		labels[i] = series.Label
	}
	return labels
}

func TestRateSeries(t *testing.T) {
	t.Run("labels latest value and peak", func(t *testing.T) {
		values := newHistory()
		values.push(2_000_000)
		values.push(1_500_000)
		series := rateSeries("Download", "↓", values)
		if series.Name != "Download" || series.Label != "↓1.5MB/s" {
			t.Errorf("name, label = %q, %q", series.Name, series.Label)
		}
		if series.Peak != 2_000_000 || series.PeakLabel != "2.0MB/s" {
			t.Errorf("peak = %v (%q), want 2000000 (2.0MB/s)", series.Peak, series.PeakLabel)
		}
	})
	t.Run("idle keeps minimum peak", func(t *testing.T) {
		if series := rateSeries("Upload", "↑", newHistory()); series.Peak != minGraphPeak {
			t.Errorf("peak = %v, want %v", series.Peak, minGraphPeak)
		}
	})
}

func TestPercentSeries(t *testing.T) {
	tests := []struct {
		name      string
		highest   float64
		wantPeak  float64
		wantLabel string
	}{
		{"idle", 0, 10, "10%"},
		{"low", 5, 10, "10%"},
		{"at a step", 25, 25, "25%"},
		{"medium", 40, 50, "50%"},
		{"high", 64, 100, "100%"},
		{"full", 100, 100, "100%"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			values := newHistory()
			values.push(test.highest)
			values.push(1)
			series := percentSeries("CPU", values)
			if series.Peak != test.wantPeak || series.PeakLabel != test.wantLabel {
				t.Errorf("peak = %v (%q), want %v (%q)", series.Peak, series.PeakLabel, test.wantPeak, test.wantLabel)
			}
			if series.Label != "CPU 1%" {
				t.Errorf("label = %q, want latest value %q", series.Label, "CPU 1%")
			}
		})
	}
}

// footerTexts flattens footer lines to "part · part" strings, tones as "text(tone)".
func footerTexts(graph menuGraph) []string {
	lines := make([]string, len(graph.Footer))
	for i, line := range graph.Footer {
		parts := make([]string, len(line.Parts))
		for j, part := range line.Parts {
			parts[j] = part.Text
			if part.Tone != "" {
				parts[j] += "(" + part.Tone + ")"
			}
		}
		lines[i] = strings.Join(parts, " · ")
	}
	return lines
}

func TestNewUsageGraph(t *testing.T) {
	cpu, memory, gpu := newHistory(), newHistory(), newHistory()
	cpu.push(5)
	memory.push(64)
	gpu.push(19)
	snapshot := stats.Snapshot{
		CorePercents: []float64{10, 40},
		Memory: stats.MemoryUsage{
			Used: 8 * gibibyte, Total: 16 * gibibyte, SwapTotal: gibibyte, Pressure: 1,
			App: 5 * gibibyte, Wired: 2 * gibibyte, Compressed: gibibyte, Cached: 4 * gibibyte,
		},
	}
	t.Run("without gpu", func(t *testing.T) {
		graph := newUsageGraph(cpu, memory, gpu, snapshot)
		if want := []string{"CPU 5%", "RAM 64%"}; !slices.Equal(seriesLabels(graph), want) {
			t.Errorf("labels = %q, want %q", seriesLabels(graph), want)
		}
		want := []string{
			"RAM 8.0/16.0 GB · Swap 0.0/1.0 GB",
			"App 5.0 · Wired 2.0 · Compr. 1.0 · Cached 4.0 GB",
		}
		if got := footerTexts(graph); !slices.Equal(got, want) {
			t.Errorf("footer =\n%q\nwant\n%q", got, want)
		}
		if !slices.Equal(graph.Bars, snapshot.CorePercents) || graph.BarsLabel != "2 cores" {
			t.Errorf("bars %v (%q)", graph.Bars, graph.BarsLabel)
		}
	})
	t.Run("with gpu and high pressure", func(t *testing.T) {
		busy := snapshot
		busy.GPUOK = true
		busy.Memory.Pressure = 4
		graph := newUsageGraph(cpu, memory, gpu, busy)
		if want := []string{"CPU 5%", "RAM 64%", "GPU 19%"}; !slices.Equal(seriesLabels(graph), want) {
			t.Errorf("labels = %q, want %q", seriesLabels(graph), want)
		}
		footer := footerTexts(graph)
		if !strings.HasSuffix(footer[0], "Pressure: Critical(red)") {
			t.Errorf("footer = %q, want critical pressure", footer)
		}
	})
}

// headerTexts flattens header parts like footerTexts does.
func headerTexts(graph menuGraph) string {
	return footerTexts(menuGraph{Footer: []footerLine{{Parts: graph.Header}}})[0]
}

func TestNewBatteryGraph(t *testing.T) {
	onBattery := stats.BatteryInfo{Present: true, Percent: 70, MinutesToEmpty: 438, MinutesToFull: -1}
	tests := []struct {
		name       string
		battery    stats.BatteryInfo
		system     stats.SystemInfo
		wantTitle  string
		wantHeader string
		want       []string
	}{
		{"high power on battery", onBattery, stats.SystemInfo{EnergyMode: "High Power"},
			"Battery", "High Power", []string{"7:18 left"}},
		{"low power wins over pmset", onBattery, stats.SystemInfo{EnergyMode: "Automatic", LowPowerMode: true},
			"Battery", "Low Power(yellow)", []string{"7:18 left"}},
		{"still calculating", stats.BatteryInfo{Present: true, Percent: 70, MinutesToEmpty: -1, MinutesToFull: -1}, stats.SystemInfo{},
			"Battery", "", []string{""}},
		{"no battery", stats.BatteryInfo{}, stats.SystemInfo{EnergyMode: "Automatic"},
			"Power", "Automatic", []string{}},
		{"no battery, no energy modes: hidden", stats.BatteryInfo{}, stats.SystemInfo{},
			"Power", "", []string{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			graph := newBatteryGraph(test.battery, test.system)
			if graph.Title != test.wantTitle || headerTexts(graph) != test.wantHeader || !slices.Equal(footerTexts(graph), test.want) {
				t.Errorf("newBatteryGraph() = %q [%q] %q, want %q [%q] %q",
					graph.Title, headerTexts(graph), footerTexts(graph), test.wantTitle, test.wantHeader, test.want)
			}
			if len(graph.Series) != 0 {
				t.Errorf("battery block has %d series, want none", len(graph.Series))
			}
		})
	}
	if line := newBatteryGraph(onBattery, stats.SystemInfo{}).Footer[0]; line.Fill != 0.7 || line.FillLabel != "70%" {
		t.Errorf("fill = %v (%q), want 0.7 (70%%)", line.Fill, line.FillLabel)
	}
	t.Run("with health", func(t *testing.T) {
		withHealth := onBattery
		withHealth.Health, withHealth.HealthKnown = stats.BatteryHealth{MaximumCapacity: "100%", Cycles: 11, Condition: "Good"}, true
		graph := newBatteryGraph(withHealth, stats.SystemInfo{EnergyMode: "Automatic"})
		want := []string{"7:18 left", "Health 100% · 11 cycles"}
		if got := footerTexts(graph); !slices.Equal(got, want) {
			t.Errorf("footer = %q, want %q", got, want)
		}
	})
}

func TestNewSystemGraph(t *testing.T) {
	tests := []struct {
		name      string
		modelYear string
		want      string
	}{
		{"known model", "2026", "Apple M5 Pro (2026) · macOS 27.2.1 · Up 19d 5h"},
		{"unknown model", "", "Apple M5 Pro · macOS 27.2.1 · Up 19d 5h"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			system := stats.SystemInfo{ModelYear: test.modelYear, Chip: "Apple M5 Pro", OSVersion: "27.2.1", Uptime: 19*24*time.Hour + 5*time.Hour}
			graph := newSystemGraph(system)
			if graph.Title != "" || !slices.Equal(footerTexts(graph), []string{test.want}) {
				t.Errorf("newSystemGraph() = %q %q, want no title and %q", graph.Title, footerTexts(graph), test.want)
			}
		})
	}
}

func TestNewVersionGraph(t *testing.T) {
	graph := newVersionGraph("v0.3.0")
	if graph.Title != "" || !slices.Equal(footerTexts(graph), []string{"mac-status v0.3.0"}) {
		t.Errorf("newVersionGraph() = %q %q, want no title and [mac-status v0.3.0]", graph.Title, footerTexts(graph))
	}
}

func TestHealthLine(t *testing.T) {
	tests := []struct {
		condition string
		want      string
	}{
		{"Good", "Health 84% · 812 cycles"},
		{"Normal", "Health 84% · 812 cycles"},
		{"Service Recommended", "Health 84% · 812 cycles · Service Recommended(orange)"},
	}
	for _, test := range tests {
		t.Run(test.condition, func(t *testing.T) {
			line := healthLine(stats.BatteryHealth{MaximumCapacity: "84%", Cycles: 812, Condition: test.condition})
			if got := footerTexts(menuGraph{Footer: []footerLine{line}}); !slices.Equal(got, []string{test.want}) {
				t.Errorf("healthLine() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestBatteryParts(t *testing.T) {
	tests := []struct {
		name    string
		battery stats.BatteryInfo
		want    []string
	}{
		{"on battery", stats.BatteryInfo{Present: true, Percent: 70, MinutesToEmpty: 438}, []string{"7:18 left"}},
		{"calculating", stats.BatteryInfo{Present: true, Percent: 70, MinutesToEmpty: -1}, nil},
		{"charging", stats.BatteryInfo{Present: true, Percent: 40, Charging: true, OnPower: true, MinutesToFull: 65}, []string{"1:05 to full"}},
		{"charging, calculating", stats.BatteryInfo{Present: true, Percent: 40, Charging: true, OnPower: true, MinutesToFull: -1}, []string{"Charging"}},
		{"charged", stats.BatteryInfo{Present: true, Percent: 100, OnPower: true, Charged: true}, []string{"Charged"}},
		{"held at 80%", stats.BatteryInfo{Present: true, Percent: 80, OnPower: true}, []string{"On power"}},
		{"no battery", stats.BatteryInfo{}, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := batteryParts(test.battery); !slices.Equal(got, test.want) {
				t.Errorf("batteryParts() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestNewNetworkGraph(t *testing.T) {
	graph := newNetworkGraph(newHistory(), newHistory())
	if want := []string{"↓0.0KB/s", "↑0.0KB/s"}; !slices.Equal(seriesLabels(graph), want) {
		t.Errorf("labels = %q, want %q", seriesLabels(graph), want)
	}
}

func TestNewDiskGraph(t *testing.T) {
	graph := newDiskGraph(newHistory(), newHistory(), stats.DiskUsage{Free: 250e9, Total: 1000e9})
	if want := []string{"250 GB free of 1000 GB"}; !slices.Equal(footerTexts(graph), want) {
		t.Errorf("footer = %q, want %q", footerTexts(graph), want)
	}
	if line := graph.Footer[0]; line.Fill != 0.75 || line.FillLabel != "75%" {
		t.Errorf("fill = %v (%q), want 0.75 (75%%)", line.Fill, line.FillLabel)
	}
}
