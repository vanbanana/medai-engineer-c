package d3group

import (
	"encoding/json"
	"testing"
)

func TestHierarchyRegistry(t *testing.T) {
	r := &HierarchyRegistry{}
	h := syntheticHierarchy()
	b, _ := json.Marshal(h)
	d, e := r.Stage(b)
	if e != nil || len(d) != 64 {
		t.Fatal(d, e)
	}
	if d2, e := r.Stage(b); e != nil || d2 != d {
		t.Fatal(d2, e)
	}
	h.RateCents = 200000
	changed, _ := json.Marshal(h)
	if _, e := r.Stage(changed); e == nil {
		t.Fatal("overwrite accepted")
	}
	h.Version = "v2"
	v2, _ := json.Marshal(h)
	if _, e := r.Stage(v2); e != nil {
		t.Fatal(e)
	}
	if e := r.Activate("demo-hierarchy-v1", 0); e != nil {
		t.Fatal(e)
	}
	if e := r.Activate("v2", 1); e != nil {
		t.Fatal(e)
	}
	if e := r.Activate("demo-hierarchy-v1", 2); e != nil {
		t.Fatal(e)
	}
	if e := r.Activate("v2", 1); e == nil {
		t.Fatal("ABA accepted")
	}
	c := Case{Mode: "DRG", PrimaryDiagnosis: "DX", Age: 17, StayDays: 1}
	old, e := r.Calculate("", c)
	if e != nil || old.EstimatedPaymentCents != 100000 {
		t.Fatal(old, e)
	}
	next, e := r.Calculate("v2", c)
	if e != nil || next.EstimatedPaymentCents != 200000 {
		t.Fatal(next, e)
	}
}
