package d3group

import (
	"encoding/json"
	"fmt"
	"math/big"
	"sync/atomic"
)

type Row struct {
	ID          string `json:"id"`
	Diagnosis   string `json:"diagnosis"`
	Operation   string `json:"operation"`
	MDC         string `json:"mdc"`
	ADRG        string `json:"adrg"`
	Grade       string `json:"grade"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	WeightMilli int64  `json:"weightMilli"`
	Points      int64  `json:"points"`
}
type Pack struct {
	Version       string            `json:"version"`
	Synthetic     bool              `json:"synthetic"`
	Rows          []Row             `json:"rows"`
	Complications map[string]string `json:"complications"`
	RateCents     int64             `json:"rateCents"`
	PointCents    int64             `json:"pointCents"`
}
type Case struct {
	Mode               string   `json:"mode"`
	PrimaryDiagnosis   string   `json:"primaryDiagnosis"`
	PrimaryOperation   string   `json:"primaryOperation"`
	SecondaryDiagnoses []string `json:"secondaryDiagnoses"`
	CostCents          int64    `json:"costCents"`
	StayDays           int      `json:"stayDays"`
	Age                int      `json:"age"`
}
type Step struct {
	Stage  string `json:"stage"`
	RowID  string `json:"rowId"`
	Result string `json:"result"`
}
type Result struct {
	Status                string `json:"status"`
	Reason                string `json:"reason"`
	Version               string `json:"version"`
	Synthetic             bool   `json:"synthetic"`
	Code                  string `json:"code"`
	Name                  string `json:"name"`
	WeightMilli           int64  `json:"weightMilli"`
	Points                int64  `json:"points"`
	EstimatedPaymentCents int64  `json:"estimatedPaymentCents"`
	ProfitCents           int64  `json:"profitCents"`
	Path                  []Step `json:"path"`
}
type Engine struct{ active atomic.Pointer[Pack] }

func (e *Engine) Load(data []byte) error {
	var p Pack
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	if !p.Synthetic || p.Version == "" || p.RateCents < 0 || p.PointCents < 0 || len(p.Rows) == 0 {
		return fmt.Errorf("invalid synthetic group pack")
	}
	seen := map[string]bool{}
	keys := map[string]bool{}
	for _, r := range p.Rows {
		k := r.Diagnosis + "|" + r.Operation + "|" + r.Grade
		if r.ID == "" || seen[r.ID] || keys[k] || r.Diagnosis == "" || r.MDC == "" || r.ADRG == "" || r.Code == "" || r.WeightMilli < 0 || r.Points < 0 {
			return fmt.Errorf("invalid/ambiguous row %s", r.ID)
		}
		seen[r.ID] = true
		keys[k] = true
	}
	e.active.Store(&p)
	return nil
}
func product(a, b, divisor int64) (int64, error) {
	v := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	v.Quo(v, big.NewInt(divisor))
	if !v.IsInt64() {
		return 0, fmt.Errorf("payment overflow")
	}
	return v.Int64(), nil
}
func (e *Engine) Calc(c Case) (Result, error) {
	p := e.active.Load()
	if p == nil {
		return Result{}, fmt.Errorf("group table unavailable")
	}
	res := Result{Status: "unclassified", Version: p.Version, Synthetic: p.Synthetic, Path: []Step{}}
	if c.PrimaryDiagnosis == "" || c.StayDays < 1 || c.CostCents < 0 || c.Age < 0 || c.Age > 130 || (c.Mode != "DRG" && c.Mode != "DIP") {
		res.Reason = "输入缺失或无效"
		return res, nil
	}
	res.Path = append(res.Path, Step{"preprocess", "input", "valid"})
	grade := "NONE"
	for _, d := range c.SecondaryDiagnoses {
		if d == c.PrimaryDiagnosis {
			continue
		}
		g := p.Complications[d]
		if g == "MCC" {
			grade = "MCC"
			break
		}
		if g == "CC" {
			grade = "CC"
		}
	}
	for _, r := range p.Rows {
		if r.Diagnosis != c.PrimaryDiagnosis || r.Operation != c.PrimaryOperation || r.Grade != grade {
			continue
		}
		res.Path = append(res.Path, Step{"MDC", r.ID, r.MDC}, Step{"ADRG", r.ID, r.ADRG}, Step{"CC/MCC", r.ID, grade}, Step{"subgroup", r.ID, r.Code})
		var err error
		if c.Mode == "DRG" {
			res.EstimatedPaymentCents, err = product(r.WeightMilli, p.RateCents, 1000)
		} else {
			res.EstimatedPaymentCents, err = product(r.Points, p.PointCents, 1)
		}
		if err != nil {
			return Result{}, err
		}
		res.Status = "matched"
		res.Code = r.Code
		res.Name = r.Name
		res.WeightMilli = r.WeightMilli
		res.Points = r.Points
		res.ProfitCents = res.EstimatedPaymentCents - c.CostCents
		res.Path = append(res.Path, Step{"output", r.ID, r.Code})
		return res, nil
	}
	res.Reason = "演示规则表无精确匹配"
	return res, nil
}
