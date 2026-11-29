package stats

import "testing"

func TestReadGPU(t *testing.T) {
	percent, ok := readGPU()
	if !ok {
		t.Skip("no GPU reports its utilization on this machine")
	}
	if percent < 0 || percent > 100 {
		t.Errorf("implausible gpu utilization: %v", percent)
	}
}
