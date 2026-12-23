package device

import "testing"

func TestFaultStore_FetchAck(t *testing.T) {
	s := NewFaultStore(100)

	// Empty store returns no record
	_, _, ok := s.Fetch()
	if ok {
		t.Fatal("expected no record from empty store")
	}

	// Add records
	s.Add(FaultRecord{Date: 1, Status: 1})
	s.Add(FaultRecord{Date: 2, Status: 0})
	s.Add(FaultRecord{Date: 3, Status: 1})

	// First fetch → record 0
	rec, idx, ok := s.Fetch()
	if !ok || idx != 0 || rec.Date != 1 {
		t.Fatalf("expected record 0 (Date=1), got idx=%d date=%d ok=%v", idx, rec.Date, ok)
	}

	// Second fetch without ACK → same record
	rec, idx, ok = s.Fetch()
	if !ok || idx != 0 || rec.Date != 1 {
		t.Fatalf("expected same record 0 without ACK, got idx=%d date=%d", idx, rec.Date)
	}

	// ACK → next fetch gives record 1
	s.Ack()
	rec, idx, ok = s.Fetch()
	if !ok || idx != 1 || rec.Date != 2 {
		t.Fatalf("expected record 1 after ACK, got idx=%d date=%d", idx, rec.Date)
	}

	// ACK again → record 2
	s.Ack()
	rec, idx, ok = s.Fetch()
	if !ok || idx != 2 || rec.Date != 3 {
		t.Fatalf("expected record 2, got idx=%d date=%d", idx, rec.Date)
	}

	// ACK → no more records, stays at last
	s.Ack()
	rec, idx, ok = s.Fetch()
	if !ok || idx != 2 || rec.Date != 3 {
		t.Fatalf("expected to stay at last record, got idx=%d", idx)
	}
}

func TestFaultStore_Select(t *testing.T) {
	s := NewFaultStore(100)
	s.Add(FaultRecord{Date: 10})
	s.Add(FaultRecord{Date: 20})
	s.Add(FaultRecord{Date: 30})

	// Select index 2
	actual := s.Select(2)
	if actual != 2 {
		t.Fatalf("expected select to return 2, got %d", actual)
	}

	// Fetch returns selected record
	rec, idx, _ := s.Fetch()
	if idx != 2 || rec.Date != 30 {
		t.Fatalf("expected record at index 2, got idx=%d date=%d", idx, rec.Date)
	}

	// Select out of range → clamped to last
	actual = s.Select(999)
	if actual != 2 {
		t.Fatalf("expected clamped to 2, got %d", actual)
	}

	// Select negative → clamped to 0
	actual = s.Select(-5)
	if actual != 0 {
		t.Fatalf("expected clamped to 0, got %d", actual)
	}
}

func TestFaultStore_UnackedCount(t *testing.T) {
	s := NewFaultStore(100)

	if c := s.UnackedCount(); c != 0 {
		t.Fatalf("expected 0 for empty store, got %d", c)
	}

	s.Add(FaultRecord{Date: 1})
	s.Add(FaultRecord{Date: 2})
	s.Add(FaultRecord{Date: 3})

	// Before any fetch: all 3 are unacked
	if c := s.UnackedCount(); c != 3 {
		t.Fatalf("expected 3 before any fetch, got %d", c)
	}

	// After first fetch: currentIndex=0, acked=false → 3 unacked (0,1,2)
	s.Fetch()
	if c := s.UnackedCount(); c != 3 {
		t.Fatalf("expected 3 after first fetch (record 0 not ACK'd), got %d", c)
	}

	// ACK first → 2 remaining (1,2)
	s.Ack()
	if c := s.UnackedCount(); c != 2 {
		t.Fatalf("expected 2 after ACK, got %d", c)
	}

	// Fetch second → still 2 (includes current unacked: 1,2)
	s.Fetch()
	if c := s.UnackedCount(); c != 2 {
		t.Fatalf("expected 2 after second fetch, got %d", c)
	}

	// ACK second → 1 remaining (2)
	s.Ack()
	if c := s.UnackedCount(); c != 1 {
		t.Fatalf("expected 1 after second ACK, got %d", c)
	}

	// Fetch + ACK last → 0
	s.Fetch()
	s.Ack()
	if c := s.UnackedCount(); c != 0 {
		t.Fatalf("expected 0 after all ACKed, got %d", c)
	}

	// Fetch again after all consumed → still 0
	s.Fetch()
	if c := s.UnackedCount(); c != 0 {
		t.Fatalf("expected 0 after re-fetch on consumed store, got %d", c)
	}
}
