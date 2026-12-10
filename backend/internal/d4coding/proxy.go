package d4coding

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// Principal is supplied by the trusted B integration, never by a request body.
var ErrSuggestionNotFound = errors.New("suggestion not found")

type Principal struct{ Tenant, Actor string }
type Suggestion struct {
	ID            string `json:"suggestionId"`
	PatientRef    string `json:"patientRef"`
	ModelVersion  string `json:"modelVersion"`
	PromptVersion string `json:"promptVersion"`
	Code          string `json:"code"`
	EvidenceRef   string `json:"evidenceRef"`
}
type suggestionKey struct{ tenant, id string }

// CodingProxy is an in-memory reference for the D response and human decision contract.
// It never modifies the medical record.
type CodingProxy struct {
	mu          sync.Mutex
	suggestions map[suggestionKey]Suggestion
	decisions   map[suggestionKey]Decision
	now         func() time.Time
}

func NewCodingProxy(now func() time.Time) *CodingProxy {
	if now == nil {
		now = time.Now
	}
	return &CodingProxy{suggestions: make(map[suggestionKey]Suggestion), decisions: make(map[suggestionKey]Decision), now: now}
}

// Register is an internal adapter entrypoint after B/D authorization and response validation.
func (p *CodingProxy) Register(principal Principal, s Suggestion) error {
	if !validFields(principal.Tenant, principal.Actor, s.ID, s.PatientRef, s.ModelVersion, s.PromptVersion, s.Code, s.EvidenceRef) {
		return fmt.Errorf("incomplete suggestion")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	k := suggestionKey{principal.Tenant, s.ID}
	if old, ok := p.suggestions[k]; ok {
		if old != s {
			return fmt.Errorf("conflicting suggestion")
		}
		return nil
	}
	p.suggestions[k] = s
	return nil
}
func (p *CodingProxy) Decide(principal Principal, id, choice, reason string, confirmed bool) (Decision, error) {
	if !confirmed || !validFields(principal.Tenant, principal.Actor, id, reason) || choice != "ADOPT" && choice != "REJECT" {
		return Decision{}, fmt.Errorf("unconfirmed or invalid decision")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	k := suggestionKey{principal.Tenant, id}
	s, ok := p.suggestions[k]
	if !ok {
		return Decision{}, ErrSuggestionNotFound
	}
	if old, ok := p.decisions[k]; ok {
		if old.Choice == choice && old.Reason == reason && old.Actor == principal.Actor {
			return old, nil
		}
		return Decision{}, fmt.Errorf("conflicting decision")
	}
	d := Decision{RequestID: s.ID, PatientRef: s.PatientRef, ModelVersion: s.ModelVersion, PromptVersion: s.PromptVersion, Choice: choice, Reason: reason, Actor: principal.Actor, Timestamp: p.now().UTC()}
	p.decisions[k] = d
	return d, nil
}
