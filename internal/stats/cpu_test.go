package stats

import "testing"

func TestCPUUsagePercent(t *testing.T) {
	tests := []struct {
		name     string
		previous cpuTicks
		current  cpuTicks
		want     float64
	}{
		{"quarter busy", cpuTicks{busy: 100, total: 400}, cpuTicks{busy: 125, total: 500}, 25},
		{"fully busy", cpuTicks{busy: 0, total: 0}, cpuTicks{busy: 50, total: 50}, 100},
		{"no ticks elapsed", cpuTicks{busy: 10, total: 20}, cpuTicks{busy: 10, total: 20}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := cpuUsagePercent(test.previous, test.current); got != test.want {
				t.Errorf("cpuUsagePercent() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestReadCPU(t *testing.T) {
	cores, err := readCPU()
	if err != nil {
		t.Fatal(err)
	}
	if len(cores) == 0 {
		t.Fatal("no cores")
	}
	for i, core := range cores {
		if core.total == 0 || core.busy > core.total {
			t.Errorf("core %d: implausible ticks: %+v", i, core)
		}
	}
}

func TestSumTicks(t *testing.T) {
	got := sumTicks([]cpuTicks{{busy: 1, total: 4}, {busy: 2, total: 6}})
	if want := (cpuTicks{busy: 3, total: 10}); got != want {
		t.Errorf("sumTicks() = %+v, want %+v", got, want)
	}
}

func TestCoreUsagePercents(t *testing.T) {
	previous := []cpuTicks{{busy: 0, total: 0}, {busy: 0, total: 0}}
	current := []cpuTicks{{busy: 50, total: 100}, {busy: 10, total: 100}, {busy: 1, total: 1}}
	got := coreUsagePercents(previous, current)
	// The third core is skipped: it has no previous reading.
	if len(got) != 2 || got[0] != 50 || got[1] != 10 {
		t.Errorf("coreUsagePercents() = %v, want [50 10]", got)
	}
}
