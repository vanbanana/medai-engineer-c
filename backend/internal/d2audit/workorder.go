package d2audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

type WorkState string

const (
	New           WorkState = "NEW"
	Confirmed     WorkState = "CONFIRMED"
	FalsePositive WorkState = "FALSE_POSITIVE"
)

var (
	ErrInvalid  = errors.New("invalid work order")
	ErrNotFound = errors.New("work order not found")
	ErrConflict = errors.New("work order conflict")
	ErrScope    = errors.New("work order scope denied")
)

// Actor is supplied by a trusted authorization adapter, never by a request body.
type Actor struct {
	ID, Scope  string
	Supervisor bool
}
type WorkOrder struct {
	SnapshotSHA256 string    `json:"snapshotSha256"`
	ID             string    `json:"id"`
	Scope          string    `json:"scope"`
	CaseRef        string    `json:"caseRef"`
	CaseRevision   string    `json:"caseRevision"`
	PackVersion    string    `json:"packVersion"`
	DeptID         string    `json:"deptId"`
	Hit            Hit       `json:"hit"`
	State          WorkState `json:"state"`
	Revision       uint64    `json:"revision"`
}
type ReviewEvent struct {
	RequestID string    `json:"requestId"`
	ActorID   string    `json:"actorId"`
	TraceID   string    `json:"traceId"`
	Reason    string    `json:"reason"`
	Before    WorkState `json:"before"`
	After     WorkState `json:"after"`
	Revision  uint64    `json:"revision"`
	At        time.Time `json:"at"`
}
type Review struct {
	ID, RequestID, TraceID, Reason string
	ExpectedRevision               uint64
	Target                         WorkState
}

// Repository implementations must atomically deduplicate creation and commit
// state, event, and replay record. All operations are scoped.
type WorkRepository interface {
	Create(context.Context, WorkOrder) (WorkOrder, error)
	Transition(context.Context, Actor, Review, time.Time) (WorkOrder, error)
	History(context.Context, Actor, string) ([]ReviewEvent, error)
}
type WorkService struct {
	Repo WorkRepository
	Now  func() time.Time
}

func (s WorkService) Create(ctx context.Context, a Actor, caseRef, caseRev string, result Result, hit Hit) (WorkOrder, error) {
	return s.CreateForDepartment(ctx, a, caseRef, caseRev, "", result, hit)
}
func (s WorkService) CreateForDepartment(ctx context.Context, a Actor, caseRef, caseRev, dept string, result Result, hit Hit) (WorkOrder, error) {
	if s.Repo == nil || a.ID == "" || a.Scope == "" || caseRef == "" || caseRev == "" || result.Version == "" || !result.Synthetic || hit.RuleID == "" || hit.RuleVersion < 1 {
		return WorkOrder{}, ErrInvalid
	}
	// Verify membership in evaluated output, not an independently supplied rule.
	raw, _ := json.Marshal(hit)
	found := false
	for _, h := range result.Hits {
		b, _ := json.Marshal(h)
		if string(b) == string(raw) {
			found = true
			break
		}
	}
	if !found {
		return WorkOrder{}, ErrInvalid
	}
	hit.DetailIDs = append([]string(nil), hit.DetailIDs...)
	sort.Strings(hit.DetailIDs)
	hit.EvidenceRows = append([]int(nil), hit.EvidenceRows...)
	sort.Ints(hit.EvidenceRows)
	hit.EvidenceFields = append([]string(nil), hit.EvidenceFields...)
	sort.Strings(hit.EvidenceFields)
	key, _ := json.Marshal([]any{a.Scope, caseRef, caseRev, result.Version, result.SnapshotSHA256, hit.RuleID, hit.RuleVersion, hit.DetailIDs, hit.EvidenceRows, hit.EvidenceFields})
	sum := sha256.Sum256(key)
	return s.Repo.Create(ctx, WorkOrder{ID: hex.EncodeToString(sum[:]), SnapshotSHA256: result.SnapshotSHA256, Scope: a.Scope, CaseRef: caseRef, CaseRevision: caseRev, PackVersion: result.Version, DeptID: dept, Hit: hit, State: New, Revision: 1})
}
func (s WorkService) Review(ctx context.Context, a Actor, r Review) (WorkOrder, error) {
	if s.Repo == nil || a.ID == "" || a.Scope == "" || r.ID == "" || r.RequestID == "" || r.TraceID == "" || strings.TrimSpace(r.Reason) == "" || r.ExpectedRevision < 1 || (r.Target != New && r.Target != Confirmed && r.Target != FalsePositive) {
		return WorkOrder{}, ErrInvalid
	}
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	return s.Repo.Transition(ctx, a, r, now().UTC())
}

type replay struct {
	actor  Actor
	review Review
	row    WorkOrder
}
type MemoryWorkRepository struct {
	mu      sync.Mutex
	rows    map[string]WorkOrder
	events  map[string][]ReviewEvent
	replays map[string]replay
}

func cloneOrder(w WorkOrder) WorkOrder {
	w.Hit.DetailIDs = append([]string(nil), w.Hit.DetailIDs...)
	w.Hit.EvidenceRows = append([]int(nil), w.Hit.EvidenceRows...)
	w.Hit.EvidenceFields = append([]string(nil), w.Hit.EvidenceFields...)
	return w
}
func (m *MemoryWorkRepository) Create(ctx context.Context, w WorkOrder) (WorkOrder, error) {
	if err := ctx.Err(); err != nil {
		return WorkOrder{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.rows == nil {
		m.rows = make(map[string]WorkOrder)
		m.events = make(map[string][]ReviewEvent)
		m.replays = make(map[string]replay)
	}
	if old, ok := m.rows[w.ID]; ok {
		return cloneOrder(old), nil
	}
	m.rows[w.ID] = cloneOrder(w)
	return cloneOrder(w), nil
}
func (m *MemoryWorkRepository) Transition(ctx context.Context, a Actor, r Review, at time.Time) (WorkOrder, error) {
	if err := ctx.Err(); err != nil {
		return WorkOrder{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.rows[r.ID]
	if !ok {
		return WorkOrder{}, ErrNotFound
	}
	if row.Scope != a.Scope {
		return WorkOrder{}, ErrScope
	}
	if prev, ok := m.replays[r.ID+"\x00"+r.RequestID]; ok {
		if prev.actor != a || prev.review != r {
			return WorkOrder{}, ErrConflict
		}
		return cloneOrder(prev.row), nil
	}
	if row.Revision != r.ExpectedRevision {
		return WorkOrder{}, ErrConflict
	}
	if r.Target == New {
		if !a.Supervisor {
			return WorkOrder{}, ErrScope
		}
		if row.State == New {
			return WorkOrder{}, ErrConflict
		}
	} else if row.State != New || (r.Target != Confirmed && r.Target != FalsePositive) {
		return WorkOrder{}, ErrConflict
	}
	before := row.State
	row.State = r.Target
	row.Revision++
	event := ReviewEvent{r.RequestID, a.ID, r.TraceID, r.Reason, before, row.State, row.Revision, at}
	m.rows[r.ID] = row
	m.events[r.ID] = append(m.events[r.ID], event)
	m.replays[r.ID+"\x00"+r.RequestID] = replay{a, r, cloneOrder(row)}
	return cloneOrder(row), nil
}
func (m *MemoryWorkRepository) History(ctx context.Context, a Actor, id string) ([]ReviewEvent, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.rows[id]
	if !ok {
		return nil, ErrNotFound
	}
	if a.ID == "" || a.Scope != row.Scope {
		return nil, ErrScope
	}
	return append([]ReviewEvent(nil), m.events[id]...), nil
}
