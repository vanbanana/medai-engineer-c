package d2audit

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
	"gopkg.in/yaml.v3"
	"io"
	"sync"
	"sync/atomic"
)

type Current struct {
	PatientRef    string   `json:"patientRef" expr:"patientRef"`
	DeptID        string   `json:"deptId" expr:"deptId"`
	AdmitDate     string   `json:"admitDate" expr:"admitDate"`
	DischargeDate string   `json:"dischargeDate" expr:"dischargeDate"`
	DiagCodes     []string `json:"diagCodes" expr:"diagCodes"`
	Sex           string   `json:"sex" expr:"sex"`
	Age           int      `json:"age" expr:"age"`
}
type Detail struct {
	RowIndex    int    `json:"-" expr:"rowIndex"`
	ID          string `json:"id" expr:"id"`
	ItemCode    string `json:"itemCode" expr:"itemCode"`
	ItemName    string `json:"itemName" expr:"itemName"`
	ItemType    string `json:"itemType" expr:"itemType"`
	Qty         int64  `json:"qty" expr:"qty"`
	Amount      int64  `json:"amount" expr:"amount"`
	ServiceDate string `json:"serviceDate" expr:"serviceDate"`
	Repeatable  bool   `json:"repeatable" expr:"repeatable"`
}
type Case struct {
	Current Current  `json:"current" expr:"current"`
	Details []Detail `json:"details" expr:"details"`
	Scope   string   `json:"scope" expr:"scope"`
}
type Rule struct {
	ID             string   `yaml:"id" json:"id"`
	Name           string   `yaml:"name" json:"name"`
	Level          string   `yaml:"level" json:"level"`
	Category       string   `yaml:"category" json:"category"`
	Basis          string   `yaml:"basis" json:"basis"`
	Scope          string   `yaml:"scope" json:"scope"`
	When           string   `yaml:"when" json:"when"`
	Evidence       string   `yaml:"evidence" json:"evidence"`
	EvidenceFields []string `yaml:"evidenceFields,omitempty" json:"evidenceFields,omitempty"`
	Message        string   `yaml:"message" json:"message"`
	Suggest        string   `yaml:"suggest" json:"suggest"`
	Version        int      `yaml:"version" json:"version"`
	Enabled        bool     `yaml:"enabled" json:"enabled"`
}
type Pack struct {
	Version   string `yaml:"version"`
	Synthetic bool   `yaml:"synthetic"`
	Rules     []Rule `yaml:"rules"`
}
type compiled struct {
	rule                Rule
	condition, evidence *vm.Program
}
type snapshot struct {
	version   string
	digest    string
	synthetic bool
	rules     []compiled
}

// Engine is safe for concurrent checks and version publication. Do not copy.
type Engine struct {
	active   atomic.Pointer[snapshot]
	mu       sync.Mutex
	versions map[string]*snapshot
}
type Hit struct {
	RuleID         string   `json:"ruleId"`
	RuleVersion    int      `json:"ruleVersion"`
	Condition      string   `json:"condition"`
	DetailIDs      []string `json:"detailIds"`
	EvidenceRows   []int    `json:"evidenceRows"`
	EvidenceFields []string `json:"evidenceFields"`
	Basis          string   `json:"basis"`
	Level          string   `json:"level"`
	Message        string   `json:"message"`
	Suggest        string   `json:"suggest"`
}
type Result struct {
	SnapshotSHA256 string `json:"snapshotSha256"`
	Version        string `json:"version"`
	Synthetic      bool   `json:"synthetic"`
	Hits           []Hit  `json:"hits"`
}

func compilePack(data []byte) (*snapshot, error) {
	var p Pack
	d := yaml.NewDecoder(bytes.NewReader(data))
	d.KnownFields(true)
	if err := d.Decode(&p); err != nil {
		return nil, fmt.Errorf("decode pack: %w", err)
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing YAML")
	}
	if p.Version == "" || !p.Synthetic || len(p.Rules) == 0 {
		return nil, fmt.Errorf("only explicit synthetic demo packs accepted")
	}
	hash := sha256.Sum256(data)
	s := &snapshot{version: p.Version, digest: hex.EncodeToString(hash[:]), synthetic: p.Synthetic}
	seen := map[string]bool{}
	for _, r := range p.Rules {
		if r.ID == "" || seen[r.ID] || r.Basis == "" || r.Version < 1 || r.When == "" || r.Evidence == "" || (r.Level != "red" && r.Level != "yellow" && r.Level != "blue") {
			return nil, fmt.Errorf("invalid rule %q", r.ID)
		}
		seen[r.ID] = true
		if err := validateFields(r.EvidenceFields); err != nil {
			return nil, fmt.Errorf("rule %s: %w", r.ID, err)
		}
		cond, err := expr.Compile(r.When, expr.Env(Case{}), expr.AsBool())
		if err != nil {
			return nil, fmt.Errorf("rule %s condition: %w", r.ID, err)
		}
		ev, err := expr.Compile(r.Evidence, expr.Env(Case{}))
		if err != nil {
			return nil, fmt.Errorf("rule %s evidence: %w", r.ID, err)
		}
		s.rules = append(s.rules, compiled{r, cond, ev})
	}
	return s, nil
}
func (e *Engine) Rules() []Rule {
	s := e.active.Load()
	out := []Rule{}
	if s != nil {
		for _, r := range s.rules {
			rule := r.rule
			rule.EvidenceFields = append([]string(nil), rule.EvidenceFields...)
			out = append(out, rule)
		}
	}
	return out
}
func (e *Engine) Check(c Case) (Result, error) {
	return checkSnapshot(e.active.Load(), c)
}
func checkSnapshot(s *snapshot, c Case) (Result, error) {
	if s == nil {
		return Result{}, fmt.Errorf("rule pack unavailable")
	}
	if c.Current.PatientRef == "" || c.Current.DeptID == "" || len(c.Details) > 1000 {
		return Result{}, fmt.Errorf("invalid case")
	}
	// Own the detail slice; caller-provided rowIndex is ignored.
	c.Details = append([]Detail(nil), c.Details...)
	for i := range c.Details {
		c.Details[i].RowIndex = i
	}
	rawCase, err := json.Marshal(c)
	if err != nil {
		return Result{}, err
	}
	sum := sha256.Sum256(rawCase)
	res := Result{Version: s.version, Synthetic: s.synthetic, Hits: []Hit{}, SnapshotSHA256: hex.EncodeToString(sum[:])}
	for _, r := range s.rules {
		if !r.rule.Enabled || (r.rule.Scope != "" && r.rule.Scope != c.Scope) {
			continue
		}
		v, err := expr.Run(r.condition, c)
		if err != nil {
			return Result{}, fmt.Errorf("rule evaluation: %w", err)
		}
		if !v.(bool) {
			continue
		}
		raw, err := expr.Run(r.evidence, c)
		if err != nil {
			return Result{}, fmt.Errorf("rule evidence: %w", err)
		}
		ids, rows, err := resolveEvidence(raw, c.Details)
		if err != nil {
			return Result{}, fmt.Errorf("rule %s: %w", r.rule.ID, err)
		}
		res.Hits = append(res.Hits, Hit{RuleID: r.rule.ID, RuleVersion: r.rule.Version, Condition: r.rule.When, DetailIDs: ids, EvidenceRows: rows, EvidenceFields: append([]string{}, r.rule.EvidenceFields...), Basis: r.rule.Basis, Level: r.rule.Level, Message: r.rule.Message, Suggest: r.rule.Suggest})

	}
	return res, nil
}
