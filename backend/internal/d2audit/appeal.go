package d2audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
)

type WorkReader interface {
	Get(context.Context, Actor, string) (WorkOrder, error)
}

func (m *MemoryWorkRepository) Get(ctx context.Context, a Actor, id string) (WorkOrder, error) {
	if err := ctx.Err(); err != nil {
		return WorkOrder{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	w, ok := m.rows[id]
	if !ok {
		return WorkOrder{}, ErrNotFound
	}
	if a.ID == "" || a.Scope != w.Scope {
		return WorkOrder{}, ErrScope
	}
	return cloneOrder(w), nil
}

// AppealRequest contains only references to a trusted denied item and
// an authorized immutable case snapshot; the adapter must resolve both.
type AppealRequest struct {
	DeniedItemRef string
	Snapshot      BatchItem
	WorkOrderIDs  []string
}
type AppealEvidence struct {
	WorkOrderID    string   `json:"workOrderId"`
	RuleID         string   `json:"ruleId"`
	Basis          string   `json:"basis"`
	PackVersion    string   `json:"packVersion"`
	CaseRevision   string   `json:"caseRevision"`
	SnapshotSHA256 string   `json:"snapshotSha256"`
	RuleVersion    int      `json:"ruleVersion"`
	Rows           []int    `json:"rows"`
	Fields         []string `json:"fields"`
}
type AppealBundle struct {
	DeniedItemRef string           `json:"deniedItemRef"`
	CaseRef       string           `json:"caseRef"`
	CaseRevision  string           `json:"caseRevision"`
	Synthetic     bool             `json:"synthetic"`
	Evidence      []AppealEvidence `json:"evidence"`
}
type AppealService struct {
	Engine *Engine
	Reader WorkReader
}

func (s AppealService) Assemble(ctx context.Context, a Actor, r AppealRequest) (AppealBundle, error) {
	if s.Engine == nil || s.Reader == nil || a.ID == "" || a.Scope == "" || r.DeniedItemRef == "" || r.Snapshot.CaseRef == "" || r.Snapshot.Revision == "" || len(r.WorkOrderIDs) == 0 || len(r.WorkOrderIDs) > 1000 {
		return AppealBundle{}, ErrInvalid
	}
	if a.Scope != r.Snapshot.Scope {
		return AppealBundle{}, ErrScope
	}
	snap := r.Snapshot
	raw, err := json.Marshal(snap.Case)
	if err != nil {
		return AppealBundle{}, err
	}
	sum := sha256.Sum256(raw)
	out := AppealBundle{DeniedItemRef: r.DeniedItemRef, CaseRef: snap.CaseRef, CaseRevision: snap.Revision, Synthetic: true, Evidence: []AppealEvidence{}}
	seen := map[string]bool{}
	versions := map[string]Result{}
	for _, id := range r.WorkOrderIDs {
		if seen[id] {
			return AppealBundle{}, ErrInvalid
		}
		seen[id] = true
		w, err := s.Reader.Get(ctx, a, id)
		if err != nil {
			return AppealBundle{}, err
		}
		if w.Scope != a.Scope {
			return AppealBundle{}, ErrScope
		}
		if w.State != Confirmed || w.CaseRef != snap.CaseRef || w.CaseRevision != snap.Revision || w.SnapshotSHA256 != hex.EncodeToString(sum[:]) {
			return AppealBundle{}, ErrConflict
		}
		res, ok := versions[w.PackVersion]
		if !ok {
			res, err = s.Engine.CheckVersion(w.PackVersion, snap.Case)
			if err != nil {
				return AppealBundle{}, err
			}
			versions[w.PackVersion] = res
		}
		match := false
		for _, h := range res.Hits {
			if h.RuleID != w.Hit.RuleID || h.RuleVersion != w.Hit.RuleVersion {
				continue
			}
			sort.Strings(h.DetailIDs)
			sort.Ints(h.EvidenceRows)
			sort.Strings(h.EvidenceFields)
			x, _ := json.Marshal(h)
			y, _ := json.Marshal(w.Hit)
			// Normalize empty slices because stored work orders may use nil.
			if string(x) != string(y) {
				h.DetailIDs = append([]string(nil), h.DetailIDs...)
				h.EvidenceRows = append([]int(nil), h.EvidenceRows...)
				h.EvidenceFields = append([]string(nil), h.EvidenceFields...)
				x, _ = json.Marshal(h)
			}
			if string(x) == string(y) {
				match = true
				break
			}
		}
		if !match || len(w.Hit.EvidenceRows)+len(w.Hit.EvidenceFields) == 0 {
			return AppealBundle{}, ErrConflict
		}
		out.Evidence = append(out.Evidence, AppealEvidence{WorkOrderID: id, RuleID: w.Hit.RuleID, Basis: w.Hit.Basis, PackVersion: w.PackVersion, CaseRevision: w.CaseRevision, SnapshotSHA256: hex.EncodeToString(sum[:]), RuleVersion: w.Hit.RuleVersion, Rows: w.Hit.EvidenceRows, Fields: w.Hit.EvidenceFields})
	}
	return out, nil
}
