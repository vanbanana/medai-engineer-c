package d3group

import "fmt"

// Hierarchy is a synthetic, explicitly partitioned rule snapshot. It is not
// an official reimbursement grouper and is deliberately separate from v1.
type Hierarchy struct {
	Version               string
	Synthetic             bool
	MDC                   map[string]string
	ADRG                  []Branch
	DRG                   []Subgroup
	DIP                   []Disease
	Complications         map[string]string
	RateCents, PointCents int64
}
type Branch struct{ ID, MDC, Diagnosis, Operation, ADRG string }
type Subgroup struct {
	ID, ADRG, Grade, Code string
	MinAge, MaxAge        int
	WeightMilli           int64
}
type Disease struct {
	ID, Diagnosis, Operation, Code string
	Points                         int64
}

func (h Hierarchy) Validate() error {
	if !h.Synthetic || h.Version == "" || len(h.MDC) == 0 || h.RateCents < 0 || h.PointCents < 0 {
		return fmt.Errorf("invalid synthetic hierarchy")
	}
	ids := map[string]bool{}
	branches := map[string]bool{}
	known := map[string]bool{}
	for diagnosis, mdc := range h.MDC {
		if diagnosis == "" || mdc == "" {
			return fmt.Errorf("empty mapping")
		}
	}
	for _, b := range h.ADRG {
		key := b.Diagnosis + "\x00" + b.Operation
		if b.ID == "" || ids[b.ID] || branches[key] || b.ADRG == "" || b.MDC == "" || h.MDC[b.Diagnosis] != b.MDC {
			return fmt.Errorf("invalid branch %s", b.ID)
		}
		ids[b.ID] = true
		branches[key] = true
		known[b.ADRG] = true
	}
	for i, r := range h.DRG {
		if r.ID == "" || ids[r.ID] || !known[r.ADRG] || r.Code == "" || r.WeightMilli < 0 || r.MinAge < 0 || r.MaxAge > 130 || r.MinAge > r.MaxAge || (r.Grade != "NONE" && r.Grade != "CC" && r.Grade != "MCC") {
			return fmt.Errorf("invalid subgroup %s", r.ID)
		}
		ids[r.ID] = true
		for _, p := range h.DRG[:i] {
			if p.ADRG == r.ADRG && p.Grade == r.Grade && p.MinAge <= r.MaxAge && r.MinAge <= p.MaxAge {
				return fmt.Errorf("overlapping subgroups")
			}
		}
	}
	dip := map[string]bool{}
	for _, r := range h.DIP {
		key := r.Diagnosis + "\x00" + r.Operation
		if r.ID == "" || ids[r.ID] || dip[key] || r.Diagnosis == "" || r.Code == "" || r.Points < 0 {
			return fmt.Errorf("invalid DIP group")
		}
		ids[r.ID] = true
		dip[key] = true
	}
	for k, v := range h.Complications {
		if k == "" || (v != "NONE" && v != "CC" && v != "MCC") {
			return fmt.Errorf("invalid complication grade")
		}
	}
	return nil
}

func (h Hierarchy) Calculate(c Case) (Result, error) {
	if err := h.Validate(); err != nil {
		return Result{}, err
	}
	r := Result{Status: "unclassified", Version: h.Version, Synthetic: true, Path: []Step{}}
	if c.PrimaryDiagnosis == "" || c.Age < 0 || c.Age > 130 || c.StayDays < 1 || c.CostCents < 0 {
		r.Reason = "invalid_input"
		return r, nil
	}
	r.Path = append(r.Path, Step{"preprocess", "input", "valid"})
	if c.Mode == "DIP" {
		for _, d := range h.DIP {
			if d.Diagnosis == c.PrimaryDiagnosis && d.Operation == c.PrimaryOperation {
				p, err := product(d.Points, h.PointCents, 1)
				if err != nil {
					return Result{}, err
				}
				r.Status = "matched"
				r.Code = d.Code
				r.Points = d.Points
				r.EstimatedPaymentCents = p
				r.ProfitCents = p - c.CostCents
				r.Path = append(r.Path, Step{"DIP", d.ID, d.Code})
				return r, nil
			}
		}
		r.Reason = "unknown_dip"
		return r, nil
	}
	if c.Mode != "DRG" {
		r.Reason = "invalid_mode"
		return r, nil
	}
	mdc := h.MDC[c.PrimaryDiagnosis]
	if mdc == "" {
		r.Reason = "unknown_mdc"
		return r, nil
	}
	r.Path = append(r.Path, Step{"MDC", c.PrimaryDiagnosis, mdc})
	var branch Branch
	for _, b := range h.ADRG {
		if b.MDC == mdc && b.Diagnosis == c.PrimaryDiagnosis && b.Operation == c.PrimaryOperation {
			branch = b
			break
		}
	}
	if branch.ID == "" {
		r.Reason = "unknown_adrg"
		return r, nil
	}
	r.Path = append(r.Path, Step{"ADRG", branch.ID, branch.ADRG})
	grade := "NONE"
	for _, d := range c.SecondaryDiagnoses {
		if d == c.PrimaryDiagnosis {
			continue
		}
		g, ok := h.Complications[d]
		if !ok {
			r.Reason = "unknown_secondary"
			return r, nil
		}
		if g == "MCC" || g == "CC" && grade == "NONE" {
			grade = g
		}
	}
	r.Path = append(r.Path, Step{"CC/MCC", branch.ID, grade})
	for _, s := range h.DRG {
		if s.ADRG == branch.ADRG && s.Grade == grade && c.Age >= s.MinAge && c.Age <= s.MaxAge {
			p, err := product(s.WeightMilli, h.RateCents, 1000)
			if err != nil {
				return Result{}, err
			}
			r.Status = "matched"
			r.Code = s.Code
			r.WeightMilli = s.WeightMilli
			r.EstimatedPaymentCents = p
			r.ProfitCents = p - c.CostCents
			r.Path = append(r.Path, Step{"DRG", s.ID, s.Code})
			return r, nil
		}
	}
	r.Reason = "unknown_subgroup"
	return r, nil
}
