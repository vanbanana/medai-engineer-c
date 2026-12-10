package d4coding

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type AuditEvent struct {
	From        string    `json:"from"`
	To          string    `json:"to"`
	Actor       string    `json:"actor"`
	Reason      string    `json:"reason"`
	EvidenceRef string    `json:"evidenceRef"`
	At          time.Time `json:"at"`
	Revision    uint64    `json:"revision"`
}
type Remediation struct {
	ID          string       `json:"id"`
	PatientRef  string       `json:"patientRef"`
	Field       string       `json:"field"`
	RuleVersion string       `json:"ruleVersion"`
	State       string       `json:"state"`
	Revision    uint64       `json:"revision"`
	History     []AuditEvent `json:"history"`
}

// RemediationStore is a local synthetic reference; production identity and storage belong to B.
type RemediationStore struct {
	mu   sync.Mutex
	rows map[string]Remediation
	now  func() time.Time
}

func NewRemediation(now func() time.Time) *RemediationStore {
	if now == nil {
		now = time.Now
	}
	return &RemediationStore{rows: make(map[string]Remediation), now: now}
}
func validFields(values ...string) bool {
	for _, v := range values {
		if strings.TrimSpace(v) == "" {
			return false
		}
	}
	return true
}
func copyRemediation(r Remediation) Remediation {
	r.History = append([]AuditEvent(nil), r.History...)
	return r
}
func (s *RemediationStore) Open(ref, id, field, version, reason, actor string) (Remediation, error) {
	if !validFields(ref, id, field, version, reason, actor) {
		return Remediation{}, fmt.Errorf("missing remediation fields")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.rows[id]; ok {
		return Remediation{}, fmt.Errorf("duplicate defect")
	}
	r := Remediation{ID: id, PatientRef: ref, Field: field, RuleVersion: version, State: "OPEN", Revision: 1,
		History: []AuditEvent{{To: "OPEN", Actor: actor, Reason: reason, At: s.now().UTC(), Revision: 1}}}
	s.rows[id] = r
	return copyRemediation(r), nil
}
func (s *RemediationStore) Get(id string) (Remediation, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.rows[id]
	return copyRemediation(r), ok
}
func (s *RemediationStore) Move(id string, expected uint64, next, actor, reason, evidence string) (Remediation, error) {
	if !validFields(id, next, actor, reason, evidence) {
		return Remediation{}, fmt.Errorf("missing transition evidence")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.rows[id]
	if !ok || r.Revision != expected {
		return Remediation{}, fmt.Errorf("unknown or stale revision")
	}
	allowed := r.State == "OPEN" && next == "IN_REVIEW" || r.State == "IN_REVIEW" && (next == "RESOLVED" || next == "DISMISSED")
	if !allowed {
		return Remediation{}, fmt.Errorf("invalid transition")
	}
	if r.State == "IN_REVIEW" && r.History[len(r.History)-1].Actor == actor {
		return Remediation{}, fmt.Errorf("independent review required")
	}
	r.Revision++
	r.History = append(r.History, AuditEvent{From: r.State, To: next, Actor: actor, Reason: reason, EvidenceRef: evidence, At: s.now().UTC(), Revision: r.Revision})
	r.State = next
	s.rows[id] = r
	return copyRemediation(r), nil
}
