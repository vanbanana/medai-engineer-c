package d4coding

import (
	"context"
	"testing"
)

func TestQuality(t *testing.T) {
	if len(Quality(Record{})) != 2 {
		t.Fatal("missing defects")
	}
	if len(Quality(Record{Diagnosis: "DEMO", DischargeSummary: "synthetic", Age: 50})) != 0 {
		t.Fatal("false positive")
	}
}
func TestConfirmation(t *testing.T) {
	s := Service{Repo: &MemoryRepo{}}
	d := Decision{RequestID: "req", PatientRef: "demo", Choice: "ADOPT", Actor: "tester", Reason: "manual review", ModelVersion: "test", PromptVersion: "test"}
	if _, e := s.Adopt(context.Background(), d, false); e == nil {
		t.Fatal("confirmation bypass")
	}
	if v, e := s.Adopt(context.Background(), d, true); e != nil || v.Timestamp.IsZero() {
		t.Fatal(v, e)
	}
	if _, e := s.Adopt(context.Background(), d, true); e == nil {
		t.Fatal("duplicate accepted")
	}
}
