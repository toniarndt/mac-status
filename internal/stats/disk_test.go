package stats

import "testing"

func TestReadDisk(t *testing.T) {
	disk, err := readDisk()
	if err != nil {
		t.Fatal(err)
	}
	if disk.Total == 0 || disk.Free > disk.Total {
		t.Errorf("implausible disk: %+v", disk)
	}
}
