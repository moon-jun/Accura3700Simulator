package scenario

import (
	"context"
	"log"
	"math/rand"
	"time"

	"accura3700-simulator/config"
	"accura3700-simulator/device"
)

// Generator auto-creates fault records at configurable intervals
type Generator struct {
	device     *device.Device
	intervalMs int
	devInfo1   uint16
	devInfo2   uint16
	slots      []config.SlotConfig
	groupSize  int
	next       int
}

// NewGenerator creates an event generator.
//
// slots restricts generated events to (module, channel) pairs that exist in
// 기준정보. Without it every event is discarded by the collector as unmapped.
//
// groupSize emits N events sharing one timestamp per tick, which is what the
// EVENT_SEQ increment rule is for.
func NewGenerator(dev *device.Device, intervalMs int, devInfo1, devInfo2 uint16, slots []config.SlotConfig, groupSize int) *Generator {
	if groupSize < 1 {
		groupSize = 1
	}
	return &Generator{
		device:     dev,
		intervalMs: intervalMs,
		devInfo1:   devInfo1,
		devInfo2:   devInfo2,
		slots:      slots,
		groupSize:  groupSize,
	}
}

// Seed pre-populates the device with count events.
func (g *Generator) Seed(count int) {
	if count <= 0 {
		return
	}
	for i := 0; i < count; i++ {
		g.generate()
	}
	log.Printf("[SCENARIO] Seeded %d initial events", count)
}

// Run starts generating events until context is cancelled
func (g *Generator) Run(ctx context.Context) {
	if g.intervalMs <= 0 {
		return
	}

	ticker := time.NewTicker(time.Duration(g.intervalMs) * time.Millisecond)
	defer ticker.Stop()

	log.Printf("[SCENARIO] Generator started, interval=%dms group=%d slots=%d", g.intervalMs, g.groupSize, len(g.slots))

	for {
		select {
		case <-ctx.Done():
			log.Println("[SCENARIO] Generator stopped")
			return
		case <-ticker.C:
			g.generate()
		}
	}
}

// AddBurst emits count events that all share a single timestamp.
// Exposed so tests and manual scenarios can drive the EVENT_SEQ path directly.
func (g *Generator) AddBurst(count int) {
	if count < 1 {
		return
	}
	at := time.Now()
	for i := 0; i < count; i++ {
		module, channel := g.nextSlot()
		g.device.Store().Add(device.NewFaultRecordAt(
			at, g.devInfo1, g.devInfo2, module, channel, uint16(rand.Intn(2))))
	}
}

// generate adds one group of events. All events in a group share a timestamp.
func (g *Generator) generate() {
	g.AddBurst(g.groupSize)
}

// nextSlot walks the configured slots in order so every registered EQP
// receives events. Falls back to random values when no slots are configured.
func (g *Generator) nextSlot() (uint16, uint16) {
	if len(g.slots) == 0 {
		return uint16(rand.Intn(10) + 1), uint16(rand.Intn(8) + 1)
	}

	slot := g.slots[g.next%len(g.slots)]
	g.next++
	return slot.Module, slot.Channel
}
