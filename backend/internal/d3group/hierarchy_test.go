package d3group

import "testing"

func syntheticHierarchy() Hierarchy {
	return Hierarchy{Version: "demo-hierarchy-v1", Synthetic: true, MDC: map[string]string{"DX": "M"}, ADRG: []Branch{{"b", "M", "DX", "", "A"}}, DRG: []Subgroup{{"n1", "A", "NONE", "Y", 0, 17, 1000}, {"n2", "A", "NONE", "N", 18, 130, 1200}, {"m", "A", "MCC", "MCC", 0, 130, 1600}}, DIP: []Disease{{"dip", "DX", "", "DIP-X", 800}}, Complications: map[string]string{"C": "CC", "M": "MCC", "X": "NONE"}, RateCents: 100000, PointCents: 100}
}
func TestHierarchy(t *testing.T) {
	h := syntheticHierarchy()
	for _, x := range []struct {
		mode         string
		age          int
		ds           []string
		code, reason string
		pay          int64
	}{{"DRG", 17, nil, "Y", "", 100000}, {"DRG", 18, nil, "N", "", 120000}, {"DRG", 18, []string{"C", "M"}, "MCC", "", 160000}, {"DRG", 18, []string{"M", "UNKNOWN"}, "", "unknown_secondary", 0}, {"DIP", 18, []string{"UNKNOWN"}, "DIP-X", "", 80000}} {
		r, e := h.Calculate(Case{Mode: x.mode, PrimaryDiagnosis: "DX", Age: x.age, StayDays: 2, SecondaryDiagnoses: x.ds})
		if e != nil || r.Code != x.code || r.Reason != x.reason || r.EstimatedPaymentCents != x.pay {
			t.Fatalf("%+v %v", r, e)
		}
	}
	h.DRG[0].MaxAge = 18
	if h.Validate() == nil {
		t.Fatal("overlap accepted")
	}
}
