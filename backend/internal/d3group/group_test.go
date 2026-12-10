package d3group

import (
	"os"
	"testing"
)

func setup(t *testing.T) *Engine {
	t.Helper()
	b, e := os.ReadFile("../../config/groups.json")
	if e != nil {
		t.Fatal(e)
	}
	x := &Engine{}
	if e = x.Load(b); e != nil {
		t.Fatal(e)
	}
	return x
}
func TestGroup(t *testing.T) {
	e := setup(t)
	c := Case{Mode: "DRG", PrimaryDiagnosis: "DEMO-DX", StayDays: 2, CostCents: 50000, Age: 60}
	for _, v := range []struct {
		ds   []string
		code string
		pay  int64
	}{{nil, "DEMO-N", 100000}, {[]string{"DEMO-CC"}, "DEMO-C", 120000}, {[]string{"DEMO-CC", "DEMO-MCC"}, "DEMO-M", 160000}} {
		c.SecondaryDiagnoses = v.ds
		r, err := e.Calc(c)
		if err != nil || r.Code != v.code || r.EstimatedPaymentCents != v.pay || r.ProfitCents != v.pay-50000 || len(r.Path) != 6 {
			t.Fatalf("%+v %v", r, err)
		}
	}
	c.Mode = "DIP"
	r, _ := e.Calc(c)
	if r.EstimatedPaymentCents != 160000 {
		t.Fatal(r)
	}
	c.PrimaryDiagnosis = "not-mapped"
	r, _ = e.Calc(c)
	if r.Status != "unclassified" {
		t.Fatal(r)
	}
}
