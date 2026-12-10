package d4coding

import (
	"testing"
	"time"
)

func TestRemediationGolden(t *testing.T) {
	now := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	s := NewRemediation(func() time.Time { return now })
	a, err := s.Open("case-demo", "defect-1", "diagnosis", "rule-v1", "missing field", "reviewer-a")
	if err != nil || a.State != "OPEN" || a.Revision != 1 {
		t.Fatal(a, err)
	}
	b, err := s.Move(a.ID, 1, "IN_REVIEW", "reviewer-b", "submitted evidence", "evidence-1")
	if err != nil || b.Revision != 2 {
		t.Fatal(b, err)
	}
	if _, err = s.Move(a.ID, 2, "RESOLVED", "reviewer-b", "self approval", "evidence-1"); err == nil {
		t.Fatal("self review accepted")
	}
	if _, err = s.Move(a.ID, 1, "RESOLVED", "reviewer-c", "stale", "evidence-1"); err == nil {
		t.Fatal("stale accepted")
	}
	c, err := s.Move(a.ID, 2, "RESOLVED", "reviewer-c", "verified", "evidence-1")
	if err != nil || c.State != "RESOLVED" || len(c.History) != 3 {
		t.Fatal(c, err)
	}
	c.History[0].Actor = "tampered"
	got, _ := s.Get(a.ID)
	if got.History[0].Actor != "reviewer-a" {
		t.Fatal("mutable history")
	}
	if _, err = s.Move(a.ID, 3, "OPEN", "reviewer-a", "reopen", "evidence-1"); err == nil {
		t.Fatal("terminal reopened")
	}
}
