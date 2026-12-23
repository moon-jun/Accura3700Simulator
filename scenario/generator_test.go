package scenario

import (
	"testing"

	"accura3700-simulator/config"
	"accura3700-simulator/device"
)

// 기준정보에 등록된 슬롯만 내보내야 한다. 무작위 값이면 수집기가 전부 폐기한다.
func TestGeneratorEmitsOnlyConfiguredSlots(t *testing.T) {
	dev := device.NewDevice(100)
	slots := []config.SlotConfig{
		{Module: 1, Channel: 1},
		{Module: 1, Channel: 8},
	}
	g := NewGenerator(dev, 0, 1, 100, slots, 1)

	g.Seed(6)

	for i := 0; i < 6; i++ {
		rec, _, ok := dev.Store().Fetch()
		if !ok {
			t.Fatalf("record %d missing", i)
		}
		if !isKnownSlot(slots, rec.ModuleID, rec.Channel) {
			t.Fatalf("record %d: unexpected slot module=%d channel=%d", i, rec.ModuleID, rec.Channel)
		}
		dev.Store().Ack()
	}
}

// 슬롯을 순환해야 등록된 EQP가 모두 이벤트를 받는다.
func TestGeneratorRotatesThroughSlots(t *testing.T) {
	dev := device.NewDevice(100)
	slots := []config.SlotConfig{
		{Module: 1, Channel: 1},
		{Module: 1, Channel: 2},
		{Module: 2, Channel: 5},
	}
	g := NewGenerator(dev, 0, 1, 100, slots, 1)

	g.Seed(3)

	seen := map[[2]uint16]bool{}
	for i := 0; i < 3; i++ {
		rec, _, _ := dev.Store().Fetch()
		seen[[2]uint16{rec.ModuleID, rec.Channel}] = true
		dev.Store().Ack()
	}

	if len(seen) != 3 {
		t.Fatalf("expected all 3 slots, got %d: %v", len(seen), seen)
	}
}

// 같은 시각 이벤트가 나와야 EVENT_SEQ 증가 규칙을 검증할 수 있다.
func TestAddBurstSharesOneTimestamp(t *testing.T) {
	dev := device.NewDevice(100)
	slots := []config.SlotConfig{
		{Module: 1, Channel: 1},
		{Module: 1, Channel: 2},
		{Module: 1, Channel: 3},
	}
	g := NewGenerator(dev, 0, 1, 100, slots, 1)

	g.AddBurst(3)

	var first device.FaultRecord
	for i := 0; i < 3; i++ {
		rec, _, ok := dev.Store().Fetch()
		if !ok {
			t.Fatalf("record %d missing", i)
		}
		if i == 0 {
			first = rec
		} else if rec.Date != first.Date || rec.TimeHigh != first.TimeHigh || rec.TimeLow != first.TimeLow {
			t.Fatalf("record %d has a different timestamp: %+v vs %+v", i, rec, first)
		}
		dev.Store().Ack()
	}
}

// 설정한 장비 IP의 3·4번째 옥텟이 Device Info로 나가야 한다.
func TestGeneratorUsesConfiguredDeviceInfo(t *testing.T) {
	dev := device.NewDevice(10)
	g := NewGenerator(dev, 0, 10, 20, []config.SlotConfig{{Module: 1, Channel: 1}}, 1)

	g.Seed(1)

	rec, _, ok := dev.Store().Fetch()
	if !ok {
		t.Fatal("no record")
	}
	if rec.DevInfo1 != 10 || rec.DevInfo2 != 20 {
		t.Fatalf("Device Info: got %d/%d, want 10/20", rec.DevInfo1, rec.DevInfo2)
	}
}

func isKnownSlot(slots []config.SlotConfig, module, channel uint16) bool {
	for _, s := range slots {
		if s.Module == module && s.Channel == channel {
			return true
		}
	}
	return false
}
