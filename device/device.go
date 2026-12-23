package device

import "sync"

const baseAddress = 62301

// Device represents a single Accura3700 simulated device
type Device struct {
	mu    sync.Mutex
	store *FaultStore
}

// NewDevice creates a device with given store capacity
func NewDevice(maxRecords int) *Device {
	return &Device{
		store: NewFaultStore(maxRecords),
	}
}

// Store returns the underlying fault store
func (d *Device) Store() *FaultStore {
	return d.store
}

// ReadRegisters handles FC 0x03 Read Holding Registers
// Returns register values for the requested address range
func (d *Device) ReadRegisters(startAddr, count uint16) []uint16 {
	d.mu.Lock()
	defer d.mu.Unlock()

	result := make([]uint16, count)

	// Fetch record if reading includes 62301
	var rec FaultRecord
	var idx int
	var hasRecord bool

	if addrInRange(startAddr, count, baseAddress) {
		rec, idx, hasRecord = d.store.Fetch()
	} else {
		rec, idx, hasRecord = d.store.CurrentRecord()
	}

	for i := uint16(0); i < count; i++ {
		addr := startAddr + i
		result[i] = d.registerValue(addr, rec, idx, hasRecord)
	}

	return result
}

// WriteSingleRegister handles FC 0x06 Write Single Register
func (d *Device) WriteSingleRegister(addr, value uint16) {
	d.mu.Lock()
	defer d.mu.Unlock()

	switch addr {
	case baseAddress: // 62301: Index Selection
		d.store.Select(int(value))
	case baseAddress + 2: // 62303: Event ACK
		if value == 1 {
			d.store.Ack()
		}
	}
}

// registerValue maps address to register value
func (d *Device) registerValue(addr uint16, rec FaultRecord, idx int, ok bool) uint16 {
	switch addr {
	case baseAddress: // 62301: First Index
		if ok {
			return uint16(idx)
		}
		return 0
	case baseAddress + 1: // 62302: Event Count to ACK
		return d.store.UnackedCount()
	case baseAddress + 2: // 62303: Event ACK (write-only, return 0)
		return 0
	case baseAddress + 3: // 62304: Date
		if ok {
			return rec.Date
		}
	case baseAddress + 4: // 62305: Time High
		if ok {
			return rec.TimeHigh
		}
	case baseAddress + 5: // 62306: Time Low
		if ok {
			return rec.TimeLow
		}
	case baseAddress + 6: // 62307: Device Info 1
		if ok {
			return rec.DevInfo1
		}
	case baseAddress + 7: // 62308: Device Info 2
		if ok {
			return rec.DevInfo2
		}
	case baseAddress + 8: // 62309: Module ID
		if ok {
			return rec.ModuleID
		}
	case baseAddress + 9: // 62310: Channel
		if ok {
			return rec.Channel
		}
	case baseAddress + 10: // 62311: Status
		if ok {
			return rec.Status
		}
	}
	return 0
}

// addrInRange checks if target is within [start, start+count)
func addrInRange(start, count, target uint16) bool {
	return target >= start && target < start+count
}
