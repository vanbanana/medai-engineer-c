package d2audit

import (
	"context"
	"errors"
	"os"
	"strconv"
	"testing"
)

func TestEvidenceCoordinates(t *testing.T) {
	e := setup(t)
	c := base()
	c.Details = []Detail{{ID: "dup", Qty: 1}, {ID: "dup", Qty: 0}, {ID: "", Qty: 1}, {ID: "", Qty: 0}}
	c.Current.DiagCodes = nil
	r, err := e.Check(c)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range r.Hits {
		switch h.RuleID {
		case "DEMO-001":
			if len(h.EvidenceRows) != 2 || h.EvidenceRows[0] != 2 || h.EvidenceRows[1] != 3 {
				t.Fatal(h)
			}
		case "DEMO-005":
			if len(h.EvidenceRows) != 2 || h.EvidenceRows[0] != 1 || h.EvidenceRows[1] != 3 {
				t.Fatal(h)
			}
		case "DEMO-025":
			if len(h.EvidenceRows) != 0 || len(h.EvidenceFields) != 1 || h.EvidenceFields[0] != "current.diagCodes" {
				t.Fatal(h)
			}
		}
	}
	if !contains(r, "DEMO-001") || !contains(r, "DEMO-005") || !contains(r, "DEMO-025") {
		t.Fatal(r)
	}
	if c.Details[1].RowIndex != 0 {
		t.Fatal("caller data mutated")
	}
	old, err := os.ReadFile("../../config/history/demo-v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.Stage(old); err != nil {
		t.Fatal(err)
	}
	if _, err = e.CheckVersion("demo-v1", c); err == nil {
		t.Fatal("ambiguous legacy evidence accepted")
	}
}
func TestBatch(t *testing.T) {
	e := setup(t)
	a := Actor{ID: "reviewer", Scope: "a"}
	items := []BatchItem{{"a", "c1", "1", base()}, {"a", "c2", "1", Case{}}, {"a", "c3", "1", base()}}
	r, err := e.Batch(context.Background(), a, "demo-v2", items, 2)
	if err != nil || r.State != "PARTIAL" || r.Succeeded != 2 || r.Failed != 1 || r.Processed != 3 || r.Outcomes[2].CaseRef != "c3" {
		t.Fatal(r, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r, err = e.Batch(ctx, a, "demo-v2", items, 2)
	if err != nil || r.State != "CANCELLED" || r.Skipped != 3 {
		t.Fatal(r, err)
	}
	items[1].Scope = "b"
	if _, err = e.Batch(context.Background(), a, "demo-v2", items, 2); !errors.Is(err, ErrScope) {
		t.Fatal(err)
	}
}

func BenchmarkSyntheticBatch10000(b *testing.B) {
	data, err := os.ReadFile("../../config/rules.yaml")
	if err != nil {
		b.Fatal(err)
	}
	e := &Engine{}
	if err = e.Load(data); err != nil {
		b.Fatal(err)
	}
	items := make([]BatchItem, 10000)
	for i := range items {
		items[i] = BatchItem{"demo", strconv.Itoa(i), "1", base()}
	}
	a := Actor{ID: "demo", Scope: "demo"}
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		r, err := e.Batch(context.Background(), a, "demo-v2", items, 4)
		if err != nil || r.Succeeded != 10000 {
			b.Fatal(err, r.Succeeded)
		}
	}
}
