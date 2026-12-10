package d2audit

import (
	"context"
	"fmt"
	"sync"
)

const MaxBatchCases = 10000
const MaxBatchWorkers = 16

type BatchItem struct {
	Scope, CaseRef, Revision string
	Case                     Case
}
type BatchOutcome struct {
	CaseRef, Revision string
	Result            Result
	Status            string
	Error             string
}
type BatchResult struct {
	Version                               string
	State                                 string
	Processed, Succeeded, Failed, Skipped int
	Outcomes                              []BatchOutcome
}

// Batch evaluates a fixed, authorized cohort against one immutable rule pack.
// It does not persist jobs or work orders. Callers own the supplied snapshots
// until the function returns and must obtain them from a trusted data source.
func (e *Engine) Batch(ctx context.Context, actor Actor, version string, items []BatchItem, workers int) (BatchResult, error) {
	if actor.ID == "" || actor.Scope == "" || len(items) == 0 || len(items) > MaxBatchCases || workers < 1 || workers > MaxBatchWorkers {
		return BatchResult{}, ErrInvalid
	}
	e.mu.Lock()
	s := e.versions[version]
	e.mu.Unlock()
	if s == nil {
		return BatchResult{}, ErrNotFound
	}
	seen := map[[2]string]bool{}
	for _, i := range items {
		if i.Scope != actor.Scope {
			return BatchResult{}, ErrScope
		}
		key := [2]string{i.CaseRef, i.Revision}
		if i.CaseRef == "" || i.Revision == "" || seen[key] {
			return BatchResult{}, ErrInvalid
		}
		seen[key] = true
	}
	out := BatchResult{Version: version, Outcomes: make([]BatchOutcome, len(items))}
	for i, it := range items {
		out.Outcomes[i] = BatchOutcome{CaseRef: it.CaseRef, Revision: it.Revision, Status: "SKIPPED"}
	}
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if ctx.Err() != nil {
					continue
				}
				res, err := checkSnapshot(s, items[i].Case)
				if err != nil {
					out.Outcomes[i].Status = "FAILED"
					out.Outcomes[i].Error = "evaluation failed"
					continue
				}
				out.Outcomes[i].Status = "SUCCEEDED"
				out.Outcomes[i].Result = res
			}
		}()
	}
enqueue:
	for i := range items {
		select {
		case <-ctx.Done():
			break enqueue
		case jobs <- i:
		}
	}
	close(jobs)
	wg.Wait()
	for _, r := range out.Outcomes {
		switch r.Status {
		case "SUCCEEDED":
			out.Succeeded++
		case "FAILED":
			out.Failed++
		case "SKIPPED":
			out.Skipped++
		default:
			return BatchResult{}, fmt.Errorf("unexpected batch state")
		}
	}
	out.Processed = out.Succeeded + out.Failed
	switch {
	case ctx.Err() != nil:
		out.State = "CANCELLED"
	case out.Failed == 0:
		out.State = "SUCCEEDED"
	case out.Succeeded == 0:
		out.State = "FAILED"
	default:
		out.State = "PARTIAL"
	}
	return out, nil
}
