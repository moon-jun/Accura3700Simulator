package device

import "sync"

// FaultStore manages fault records with fetch/ACK state machine
//
// Register map (Test program basis):
//
//	62301 - First Index / Selection (RW)
//	62302 - Event Count to ACK (R)
//	62303 - Event ACK (W, 1=ACK)
//	62304 - Date
//	62305 - Time High
//	62306 - Time Low
//	62307 - Device Info 1
//	62308 - Device Info 2
//	62309 - Module ID
//	62310 - Channel
//	62311 - Status
type FaultStore struct {
	mu           sync.Mutex
	records      []FaultRecord
	currentIndex int  // currently fetched record index
	acked        bool // whether current record has been ACK'd
	maxRecords   int
}

// NewFaultStore creates a store with given capacity
func NewFaultStore(maxRecords int) *FaultStore {
	return &FaultStore{
		currentIndex: -1,
		acked:        true,
		maxRecords:   maxRecords,
	}
}

// Add appends a new fault record
func (s *FaultStore) Add(r FaultRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.records = append(s.records, r)

	// trim oldest if exceeding capacity
	if s.maxRecords > 0 && len(s.records) > s.maxRecords {
		excess := len(s.records) - s.maxRecords
		s.records = s.records[excess:]
		s.currentIndex -= excess
		if s.currentIndex < 0 {
			s.currentIndex = 0
			s.acked = true
		}
	}
}

// UnackedCount returns number of un-ACK'd records
func (s *FaultStore) UnackedCount() uint16 {
	s.mu.Lock()
	defer s.mu.Unlock()

	total := len(s.records)
	if total == 0 {
		return 0
	}

	// how many records are fully processed (fetched + ACK'd)?
	var processed int
	if s.currentIndex < 0 {
		// never fetched anything yet
		processed = 0
	} else if s.acked {
		// current record is ACK'd
		processed = s.currentIndex + 1
	} else {
		// current record is fetched but not ACK'd
		processed = s.currentIndex
	}

	remaining := total - processed
	if remaining < 0 {
		return 0
	}
	return uint16(remaining)
}

// Fetch retrieves the current record for reading (triggered by 62301 read)
//
// Rules:
//   - If acked, fetch next record → set acked=false
//   - If not acked, return same record (no additional fetch)
//   - If current index is out of valid range, snap to nearest valid index
func (s *FaultStore) Fetch() (FaultRecord, int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.records) == 0 {
		return FaultRecord{}, 0, false
	}

	if s.acked {
		nextIndex := s.currentIndex + 1
		if nextIndex >= len(s.records) {
			// all records consumed, stay at last with acked=true
			s.currentIndex = s.clampIndex(s.currentIndex)
			return s.records[s.currentIndex], s.currentIndex, true
		}
		s.currentIndex = nextIndex
		s.acked = false
	} else {
		// not ACK'd - return same unless out of range
		s.currentIndex = s.clampIndex(s.currentIndex)
	}

	return s.records[s.currentIndex], s.currentIndex, true
}

// Select sets the fetch index (triggered by 62301 write)
//
// Rules:
//   - Set index to given value, mark as un-ACK'd
//   - If out of range, snap to nearest valid index
func (s *FaultStore) Select(index int) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.records) == 0 {
		s.currentIndex = 0
		s.acked = false
		return 0
	}

	s.currentIndex = s.clampIndex(index)
	s.acked = false
	return s.currentIndex
}

// Ack acknowledges the currently fetched record (triggered by 62303 write with value 1)
func (s *FaultStore) Ack() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.acked = true
}

// CurrentRecord returns the currently fetched record without state change
func (s *FaultStore) CurrentRecord() (FaultRecord, int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.records) == 0 || s.currentIndex < 0 {
		return FaultRecord{}, 0, false
	}

	idx := s.clampIndex(s.currentIndex)
	return s.records[idx], idx, true
}

// clampIndex snaps index to nearest valid range [0, len-1]
func (s *FaultStore) clampIndex(idx int) int {
	if idx < 0 {
		return 0
	}
	if idx >= len(s.records) {
		return len(s.records) - 1
	}
	return idx
}
