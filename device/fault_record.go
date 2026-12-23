package device

import (
	"time"
)

// Epoch is the Accura3700 reference date (1990-01-01)
var Epoch = time.Date(1990, 1, 1, 0, 0, 0, 0, time.Local)

// FaultRecord holds a single fault event data
type FaultRecord struct {
	Date     uint16 // days since 1990-01-01
	TimeHigh uint16 // msec of day, upper 16 bits
	TimeLow  uint16 // msec of day, lower 16 bits
	DevInfo1 uint16 // IP 3rd byte
	DevInfo2 uint16 // IP 4th byte
	ModuleID uint16
	Channel  uint16
	Status   uint16 // 0=Off, 1=On
}

// NewFaultRecord creates a record stamped with the current local wall clock.
//
// The real Accura3700 reports site-local time, not UTC. Using UTC here would
// hide time-zone handling defects in the collector, so this must stay local.
//
// Timestamps are NOT made artificially unique: two events in the same
// millisecond are legitimate and must exercise the EVENT_SEQ increment rule.
func NewFaultRecord(devInfo1, devInfo2, moduleID, channel, status uint16) FaultRecord {
	return NewFaultRecordAt(time.Now(), devInfo1, devInfo2, moduleID, channel, status)
}

// NewFaultRecordAt builds a record for an explicit local timestamp,
// which lets callers emit several events sharing one instant.
func NewFaultRecordAt(at time.Time, devInfo1, devInfo2, moduleID, channel, status uint16) FaultRecord {
	local := at.Local()
	days := uint16(local.Sub(Epoch).Hours() / 24)
	msOfDay := uint32(local.Hour())*3600000 +
		uint32(local.Minute())*60000 +
		uint32(local.Second())*1000 +
		uint32(local.Nanosecond()/1_000_000)

	return FaultRecord{
		Date:     days,
		TimeHigh: uint16(msOfDay >> 16),
		TimeLow:  uint16(msOfDay & 0xFFFF),
		DevInfo1: devInfo1,
		DevInfo2: devInfo2,
		ModuleID: moduleID,
		Channel:  channel,
		Status:   status,
	}
}
