package d4coding

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Record struct {
	Ref              string `json:"patientRef"`
	Diagnosis        string `json:"diagnosis"`
	Operation        string `json:"operation"`
	DischargeSummary string `json:"dischargeSummary"`
	Age              int    `json:"age"`
}
type Defect struct {
	Field  string `json:"field"`
	Level  string `json:"level"`
	Reason string `json:"reason"`
}

func Quality(r Record) []Defect {
	out := []Defect{}
	if r.Diagnosis == "" {
		out = append(out, Defect{"diagnosis", "HIGH", "主诊断字段缺失"})
	}
	if r.DischargeSummary == "" {
		out = append(out, Defect{"dischargeSummary", "MEDIUM", "出院小结缺失"})
	}
	if r.Age < 0 || r.Age > 130 {
		out = append(out, Defect{"age", "HIGH", "年龄字段超出演示校验范围"})
	}
	return out
}

type SuggestRequest struct {
	PatientRef string `json:"patientRef"`
	TraceID    string `json:"traceId"`
	Input      Record `json:"input"`
}
type AIClient interface {
	Suggest(context.Context, SuggestRequest) ([]byte, error)
}
type Decision struct {
	RequestID     string    `json:"requestId"`
	PatientRef    string    `json:"patientRef"`
	Choice        string    `json:"choice"`
	Reason        string    `json:"reason"`
	ModelVersion  string    `json:"modelVersion"`
	PromptVersion string    `json:"promptVersion"`
	Actor         string    `json:"actor"`
	Timestamp     time.Time `json:"timestamp"`
}
type Repository interface {
	Save(context.Context, Decision) error
}
type Service struct {
	Repo Repository
	AI   AIClient
	Now  func() time.Time
}

func (s Service) Adopt(ctx context.Context, d Decision, confirmed bool) (Decision, error) {
	if !confirmed || d.Actor == "" || d.RequestID == "" || d.PatientRef == "" || d.Reason == "" || d.ModelVersion == "" || d.PromptVersion == "" || (d.Choice != "ADOPT" && d.Choice != "REJECT") {
		return Decision{}, fmt.Errorf("invalid or unconfirmed decision")
	}
	if s.Repo == nil {
		return Decision{}, fmt.Errorf("repository unavailable")
	}
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	d.Timestamp = now().UTC()
	return d, s.Repo.Save(ctx, d)
}

type MemoryRepo struct {
	mu   sync.Mutex
	rows map[string]Decision
}

func (m *MemoryRepo) Save(_ context.Context, d Decision) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.rows == nil {
		m.rows = map[string]Decision{}
	}
	if _, ok := m.rows[d.RequestID]; ok {
		return fmt.Errorf("already recorded")
	}
	m.rows[d.RequestID] = d
	return nil
}
