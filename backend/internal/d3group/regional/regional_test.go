package regional

import (
	"os"
	"testing"
)

func TestFrozenPublicTables(t *testing.T) {
	f, e := os.Open("../../../config/regional-reference-v023.json")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	c, e := Load(f)
	if e != nil {
		t.Fatal(e)
	}
	cases := []struct {
		region, version, kind, code, known string
		value, mode                        string
		row                                int
	}{
		{"FUZHOU", "DRG-2.0-2025", "DRG", "0000", "2025-06-07", "0.2084", "WEIGHT", 1},
		{"FUZHOU", "DRG-2.0-2025", "DRG", "AA19", "2025-06-07", "", "ACTUAL_COST", 2},
		{"FUZHOU", "DRG-2.0-2025", "DRG", "TR19", "2025-06-07", "", "PER_DAY", 758},
		{"FUZHOU", "DRG-2.0-2025", "DRG", "IB13", "2025-06-07", "4.4266", "WEIGHT", 408},
		{"FUZHOU", "DRG-2.0-2025", "DRG", "ZZ15", "2025-06-07", "0.7934", "WEIGHT", 839},
		{"EZHOU", "DIP-2026", "CORE", "A02.0", "2026-11-19", "579.31", "BASE_POINTS", 4},
		{"EZHOU", "DIP-2026", "COMPREHENSIVE", "A-BSZL", "2026-11-19", "715.08", "BASE_POINTS", 4},
		{"EZHOU", "DIP-2026", "BASIC", "K12.1", "2026-11-19", "211.113", "BASIC_POINTS", 4},
	}
	for _, x := range cases {
		r, e := c.Lookup(x.region, x.version, x.kind, x.code, x.known)
		if e != nil || r.Row == nil {
			t.Fatalf("%+v %v", x, e)
		}
		if r.Row.Ordinal != x.row || r.Row.Measure != x.mode || r.PaymentCents != nil || r.ClinicalValidated {
			t.Fatalf("%+v", r)
		}
		if x.value == "" {
			if r.Row.Value != nil {
				t.Fatal("unknown fabricated")
			}
		} else if r.Row.Value == nil || *r.Row.Value != x.value {
			t.Fatalf("wrong value %+v", r.Row)
		}
	}
	for _, x := range [][5]string{{"EZHOU", "DRG-2.0-2025", "DRG", "AA19", "2026-12-01"}, {"FUZHOU", "NHSA-3.0", "DRG", "AA19", "2026-12-01"}, {"EZHOU", "DIP-2026", "CORE", "A-BSZL", "2026-12-01"}, {"EZHOU", "DIP-2026", "CORE", "A02.0", "2026-11-18"}, {"FUZHOU", "DRG-2.0-2025", "DRG", "AA19", "2025-06-06"}, {"FUZHOU", "DRG-2.0-2025", "DRG", "aa19", "2025-06-07"}} {
		r, e := c.Lookup(x[0], x[1], x[2], x[3], x[4])
		if e == nil && r.Row != nil {
			t.Fatalf("unexpected match %v", x)
		}
	}
}
