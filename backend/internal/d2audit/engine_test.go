package d2audit

import (
	"os"
	"strings"
	"testing"
)

func setup(t *testing.T) *Engine {
	t.Helper()
	b, e := os.ReadFile("../../config/rules.yaml")
	if e != nil {
		t.Fatal(e)
	}
	x := &Engine{}
	if e = x.Load(b); e != nil {
		t.Fatal(e)
	}
	return x
}
func base() Case {
	return Case{Current: Current{PatientRef: "demo-p", DeptID: "demo-d", AdmitDate: "2026-01-01", DischargeDate: "2026-01-05", DiagCodes: []string{"DEMO-DX"}, Age: 54}, Details: []Detail{{ID: "line-1", ItemCode: "DEMO-X", ItemName: "演示项目", ItemType: "SERVICE", Qty: 1, Amount: 100, ServiceDate: "2026-01-02"}}}
}
func contains(r Result, id string) bool {
	for _, h := range r.Hits {
		if h.RuleID == id {
			return true
		}
	}
	return false
}
func TestAllThirty(t *testing.T) {
	e := setup(t)
	if len(e.Rules()) != 30 {
		t.Fatal("count")
	}
	clean, err := e.Check(base())
	if err != nil || len(clean.Hits) != 0 {
		t.Fatalf("clean %+v %v", clean, err)
	}
	mutations := []func(*Case){
		func(c *Case) { c.Details[0].ID = "" }, func(c *Case) { c.Details[0].ItemCode = "" }, func(c *Case) { c.Details[0].ItemName = "" }, func(c *Case) { c.Details[0].ItemType = "" }, func(c *Case) { c.Details[0].Qty = 0 }, func(c *Case) { c.Details[0].Qty = -1 }, func(c *Case) { c.Details[0].Amount = -1 }, func(c *Case) { c.Details[0].ServiceDate = "" }, func(c *Case) { c.Details[0].ItemCode = "A B" }, func(c *Case) { c.Details[0].ID = "A B" }, func(c *Case) { c.Details[0].ItemName = " " }, func(c *Case) { c.Details[0].Qty = 100001 }, func(c *Case) { c.Details[0].Amount = 100000001 }, func(c *Case) { c.Details[0].ServiceDate = "2025-12-31" }, func(c *Case) { c.Details[0].ServiceDate = "2026-01-06" }, func(c *Case) { c.Details[0].ServiceDate = "x" }, func(c *Case) { c.Details[0].ItemCode = strings.Repeat("A", 65) }, func(c *Case) { c.Details[0].ID = strings.Repeat("A", 65) }, func(c *Case) { c.Details[0].ItemName = strings.Repeat("A", 201) }, func(c *Case) { c.Details[0].ItemType = strings.Repeat("X", 33) }, func(c *Case) { c.Details[0].Qty = 0 }, func(c *Case) { c.Details[0].ItemType = "UNKNOWN" }, func(c *Case) { c.Details[0].ID = "a\tb" }, func(c *Case) { c.Details[0].ItemCode = "a\tb" }, func(c *Case) { c.Current.DiagCodes = nil }, func(c *Case) { c.Current.AdmitDate = "" }, func(c *Case) { c.Current.DischargeDate = "" }, func(c *Case) { c.Current.DischargeDate = "2025-12-31" }, func(c *Case) { c.Current.Age = 131 }, func(c *Case) { c.Details = nil }}
	for i, mut := range mutations {
		c := base()
		mut(&c)
		r, err := e.Check(c)
		if err != nil {
			t.Fatalf("rule %d: %v", i+1, err)
		}
		id := e.Rules()[i].ID
		if !contains(r, id) {
			t.Errorf("missing %s", id)
		}
	}
}
func TestBadReloadPreservesSnapshot(t *testing.T) {
	e := setup(t)
	if e.Load([]byte("bad")) == nil {
		t.Fatal("invalid pack accepted")
	}
	if len(e.Rules()) != 30 {
		t.Fatal("snapshot lost")
	}
}
func BenchmarkCheck(b *testing.B) {
	data, _ := os.ReadFile("../../config/rules.yaml")
	e := &Engine{}
	if err := e.Load(data); err != nil {
		b.Fatal(err)
	}
	c := base()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := e.Check(c); err != nil {
			b.Fatal(err)
		}
	}
}
func TestValidationAndDisabled(t *testing.T) {
	e := &Engine{}
	if _, err := e.Check(base()); err == nil {
		t.Fatal("missing pack")
	}
	for _, p := range []string{"version: v\nsynthetic: false\nrules: []\n", "version: v\nsynthetic: true\nrules: [{}]\n", "version: v\nsynthetic: true\nrules:\n- id: x\n  level: red\n  version: 1\n  basis: demo\n  when: invalidField\n  evidence: '[]'\n"} {
		if e.Load([]byte(p)) == nil {
			t.Fatal("invalid accepted")
		}
	}
	e = setup(t)
	c := base()
	c.Current.PatientRef = ""
	if _, err := e.Check(c); err == nil {
		t.Fatal("invalid case")
	}
	p := `version: v
synthetic: true
rules:
- id: disabled
  level: red
  version: 1
  basis: demo
  when: 'true'
  evidence: '[]'
  enabled: false
- id: scoped
  level: red
  version: 1
  basis: demo
  when: 'true'
  evidence: '[]'
  scope: outpatient
  enabled: true
`
	if err := e.Load([]byte(p)); err != nil {
		t.Fatal(err)
	}
	r, err := e.Check(base())
	if err != nil || len(r.Hits) != 0 {
		t.Fatal(r, err)
	}
}
