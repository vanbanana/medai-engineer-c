package d3group

import (
	"fmt"
	"math/big"
	"sort"
	"sync"
)

// Fact is a synthetic DRG-only fact. The source adapter must establish the
// snapshot and regional baseline version before constructing a fact.
type Fact struct {
	ID, Dept, Group, Region, Version            string
	WeightMilli, Days, Cost, BaseDays, BaseCost int64
}
type Facts struct {
	mu   sync.RWMutex
	rows map[[3]string]Fact
}

func (s *Facts) Add(f Fact) error {
	if f.ID == "" || f.Dept == "" || f.Group == "" || f.Region == "" || f.Version == "" || f.WeightMilli <= 0 || f.Days <= 0 || f.Cost < 0 || f.BaseDays < 0 || f.BaseCost < 0 {
		return fmt.Errorf("invalid analytic fact")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rows == nil {
		s.rows = map[[3]string]Fact{}
	}
	key := [3]string{f.Region, f.Version, f.ID}
	if prev, ok := s.rows[key]; ok && prev != f {
		return fmt.Errorf("immutable fact conflict")
	}
	s.rows[key] = f
	return nil
}

type Aggregate struct {
	Count, Groups, TimeCovered, CostCovered int
	Cost                                    int64
	CMI, TimeIndex, CostIndex               *string
	Rows                                    []Fact
}

func rational(r *big.Rat, n int) *string {
	if n == 0 {
		return nil
	}
	v := new(big.Rat).Quo(r, big.NewRat(int64(n), 1)).RatString()
	return &v
}
func (s *Facts) Aggregate(region, version, dept string) (Aggregate, error) {
	if region == "" || version == "" {
		return Aggregate{}, fmt.Errorf("explicit partition required")
	}
	a := Aggregate{Rows: []Fact{}}
	groups := map[string]bool{}
	baseline := map[string][2]int64{}
	weights, ti, ci := new(big.Rat), new(big.Rat), new(big.Rat)
	cost := new(big.Int)
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, f := range s.rows {
		if f.Region != region || f.Version != version || (dept != "" && f.Dept != dept) {
			continue
		}
		b := baseline[f.Group]
		if (b[0] > 0 && f.BaseDays > 0 && b[0] != f.BaseDays) || (b[1] > 0 && f.BaseCost > 0 && b[1] != f.BaseCost) {
			return Aggregate{}, fmt.Errorf("inconsistent group baseline")
		}
		if f.BaseDays > 0 {
			b[0] = f.BaseDays
		}
		if f.BaseCost > 0 {
			b[1] = f.BaseCost
		}
		baseline[f.Group] = b
		a.Rows = append(a.Rows, f)
		groups[f.Group] = true
		weights.Add(weights, big.NewRat(f.WeightMilli, 1000))
		cost.Add(cost, big.NewInt(f.Cost))
		if f.BaseDays > 0 {
			ti.Add(ti, big.NewRat(f.Days, f.BaseDays))
			a.TimeCovered++
		}
		if f.BaseCost > 0 {
			ci.Add(ci, big.NewRat(f.Cost, f.BaseCost))
			a.CostCovered++
		}
	}
	if !cost.IsInt64() {
		return Aggregate{}, fmt.Errorf("cost overflow")
	}
	a.Cost = cost.Int64()
	a.Count = len(a.Rows)
	a.Groups = len(groups)
	a.CMI = rational(weights, a.Count)
	if a.TimeCovered == a.Count {
		a.TimeIndex = rational(ti, a.Count)
	}
	if a.CostCovered == a.Count {
		a.CostIndex = rational(ci, a.Count)
	}
	sort.Slice(a.Rows, func(i, j int) bool { return a.Rows[i].ID < a.Rows[j].ID })
	return a, nil
}
