package d3group

import "testing"

func TestAnalyticsGolden(t *testing.T) {
	s := &Facts{}
	rows := []Fact{{"a", "X", "A", "region", "v1", 1200, 4, 1000, 4, 1000}, {"b", "Y", "A", "region", "v1", 1200, 6, 2000, 4, 1000}, {"c", "X", "B", "region", "v1", 2400, 10, 10000, 20, 20000}}
	for _, f := range rows {
		if e := s.Add(f); e != nil {
			t.Fatal(e)
		}
	}
	if e := s.Add(rows[0]); e != nil {
		t.Fatal(e)
	}
	changed := rows[0]
	changed.Cost = 123
	if e := s.Add(changed); e == nil {
		t.Fatal("conflict accepted")
	}
	for _, x := range []struct {
		dept        string
		n, groups   int
		cost        int64
		cmi, ti, ci string
	}{{"", 3, 2, 13000, "8/5", "1", "7/6"}, {"X", 2, 2, 11000, "9/5", "3/4", "3/4"}, {"Y", 1, 1, 2000, "6/5", "3/2", "2"}} {
		a, e := s.Aggregate("region", "v1", x.dept)
		if e != nil || a.Count != x.n || a.Groups != x.groups || a.Cost != x.cost || a.CMI == nil || *a.CMI != x.cmi || a.TimeIndex == nil || *a.TimeIndex != x.ti || a.CostIndex == nil || *a.CostIndex != x.ci || len(a.Rows) != x.n {
			t.Fatal(a, e)
		}
	}
	a, e := s.Aggregate("region", "missing", "")
	if e != nil || a.Count != 0 || a.CMI != nil {
		t.Fatal(a, e)
	}
	f := Fact{"d", "X", "A", "region", "v1", 1200, 4, 1000, 0, 0}
	if e = s.Add(f); e != nil {
		t.Fatal(e)
	}
	a, _ = s.Aggregate("region", "v1", "")
	if a.TimeIndex != nil || a.CostIndex != nil || a.TimeCovered != 3 || a.CostCovered != 3 {
		t.Fatal(a)
	}
}
func TestPartitionAndBaseline(t *testing.T) {
	s := &Facts{}
	for _, f := range []Fact{{"a", "X", "A", "r", "v1", 1200, 4, 1000, 4, 1000}, {"a", "X", "A", "r", "v2", 2000, 4, 1000, 4, 1000}, {"b", "X", "A", "r", "v1", 1200, 4, 1000, 5, 1000}} {
		if e := s.Add(f); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := s.Aggregate("r", "v1", ""); e == nil {
		t.Fatal("mixed baseline accepted")
	}
	a, e := s.Aggregate("r", "v2", "")
	if e != nil || a.Count != 1 || *a.CMI != "2" {
		t.Fatal(a, e)
	}
}
