package device

import "testing"

func TestReadRegistersUsesZeroBasedFaultAddresses(t *testing.T) {
	d := NewDevice(10)
	d.Store().Add(FaultRecord{
		Date: 10, TimeHigh: 20, TimeLow: 30, DevInfo1: 40,
		DevInfo2: 50, ModuleID: 60, Channel: 70, Status: 1,
	})

	got := d.ReadRegisters(62301, 11)
	want := []uint16{0, 1, 0, 10, 20, 30, 40, 50, 60, 70, 1}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("address %d: got %d, want %d", 62301+i, got[i], want[i])
		}
	}
}
