package stats

import "testing"

func TestReadDiskIO(t *testing.T) {
	disk, err := readDiskIO()
	if err != nil {
		t.Fatal(err)
	}
	if disk.read == 0 {
		t.Errorf("no bytes read since boot: %+v", disk)
	}
}
