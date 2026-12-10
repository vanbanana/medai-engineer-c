package d2audit

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestWorkLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := &MemoryWorkRepository{}
	svc := WorkService{Repo: repo, Now: func() time.Time { return time.Unix(123, 0) }}
	a := Actor{ID: "reviewer", Scope: "hospital-a"}
	hit := Hit{RuleID: "R1", RuleVersion: 1, DetailIDs: []string{"b", "a"}}
	res := Result{Version: "demo", Synthetic: true, Hits: []Hit{hit}}
	w, err := svc.Create(ctx, a, "case-1", "rev-1", res, hit)
	if err != nil || w.State != New || w.Revision != 1 {
		t.Fatal(w, err)
	}
	again, err := svc.Create(ctx, a, "case-1", "rev-1", res, hit)
	if err != nil || again.ID != w.ID {
		t.Fatal(again, err)
	}
	r := Review{ID: w.ID, RequestID: "request-1", TraceID: "trace", Reason: "checked", ExpectedRevision: 1, Target: Confirmed}
	if _, err := svc.Review(ctx, Actor{ID: "other", Scope: "hospital-b"}, r); !errors.Is(err, ErrScope) {
		t.Fatal(err)
	}
	result, err := svc.Review(ctx, a, r)
	if err != nil || result.Revision != 2 {
		t.Fatal(result, err)
	}
	result, err = svc.Review(ctx, a, r)
	if err != nil || result.Revision != 2 {
		t.Fatal(result, err)
	}
	r.Reason = "different"
	if _, err := svc.Review(ctx, a, r); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	r.RequestID = "request-2"
	r.ExpectedRevision = 2
	r.Target = New
	if _, err := svc.Review(ctx, a, r); !errors.Is(err, ErrScope) {
		t.Fatal(err)
	}
	a.Supervisor = true
	result, err = svc.Review(ctx, a, r)
	if err != nil || result.State != New || result.Revision != 3 {
		t.Fatal(result, err)
	}
	hist, err := repo.History(ctx, a, w.ID)
	if err != nil || len(hist) != 2 || hist[0].At.Unix() != 123 {
		t.Fatal(hist, err)
	}
}
func TestConcurrentReview(t *testing.T) {
	ctx := context.Background()
	repo := &MemoryWorkRepository{}
	svc := WorkService{Repo: repo}
	a := Actor{ID: "a", Scope: "scope"}
	h := Hit{RuleID: "R", RuleVersion: 1}
	w, err := svc.Create(ctx, a, "case", "rev", Result{Version: "demo", Synthetic: true, Hits: []Hit{h}}, h)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, id := range []string{"first", "second"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			_, e := svc.Review(ctx, a, Review{ID: w.ID, RequestID: id, TraceID: id, Reason: "review", ExpectedRevision: 1, Target: Confirmed})
			results <- e
		}(id)
	}
	wg.Wait()
	close(results)
	success, conflict := 0, 0
	for e := range results {
		if e == nil {
			success++
		} else if errors.Is(e, ErrConflict) {
			conflict++
		} else {
			t.Fatal(e)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatal(success, conflict)
	}
}
