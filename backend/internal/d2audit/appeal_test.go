package d2audit

import (
	"context"
	"errors"
	"testing"
)

func TestAppealEvidence(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	a := Actor{ID: "reviewer", Scope: "a"}
	repo := &MemoryWorkRepository{}
	svc := WorkService{Repo: repo}
	c := base()
	c.Details[0].Qty = 0
	res, err := e.Check(c)
	if err != nil {
		t.Fatal(err)
	}
	var h Hit
	for _, x := range res.Hits {
		if x.RuleID == "DEMO-005" {
			h = x
		}
	}
	w, err := svc.Create(ctx, a, "c", "rev", res, h)
	if err != nil {
		t.Fatal(err)
	}
	ap := AppealService{Engine: e, Reader: repo}
	req := AppealRequest{DeniedItemRef: "synthetic-denial", Snapshot: BatchItem{"a", "c", "rev", c}, WorkOrderIDs: []string{w.ID}}
	if _, err = ap.Assemble(ctx, a, req); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if _, err = svc.Review(ctx, a, Review{ID: w.ID, RequestID: "request", TraceID: "trace", Reason: "checked", ExpectedRevision: 1, Target: Confirmed}); err != nil {
		t.Fatal(err)
	}
	bundle, err := ap.Assemble(ctx, a, req)
	if err != nil || len(bundle.Evidence) != 1 || len(bundle.Evidence[0].Rows) != 1 || bundle.Evidence[0].Rows[0] != 0 || len(bundle.Evidence[0].SnapshotSHA256) != 64 {
		t.Fatal(bundle, err)
	}
	req.Snapshot.Case.Current.Sex = "changed unrelated field"
	if _, err = ap.Assemble(ctx, a, req); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
}
