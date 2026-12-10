package d2audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

type PGWorkRepository struct{ DB *sql.DB }

func readOrder(scanner interface{ Scan(...any) error }) (WorkOrder, error) {
	var raw []byte
	if err := scanner.Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return WorkOrder{}, ErrNotFound
		}
		return WorkOrder{}, err
	}
	var row WorkOrder
	err := json.Unmarshal(raw, &row)
	return row, err
}
func (p *PGWorkRepository) Create(ctx context.Context, w WorkOrder) (WorkOrder, error) {
	raw, err := json.Marshal(w)
	if err != nil {
		return WorkOrder{}, err
	}
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return WorkOrder{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "INSERT INTO c_workorder(scope,id,dept_id,body) VALUES($1,$2,$3,$4) ON CONFLICT(scope,id) DO NOTHING", w.Scope, w.ID, w.DeptID, string(raw)); err != nil {
		return WorkOrder{}, err
	}
	old, err := readOrder(tx.QueryRowContext(ctx, "SELECT body FROM c_workorder WHERE scope=$1 AND id=$2", w.Scope, w.ID))
	if err != nil {
		return WorkOrder{}, err
	}
	if old.DeptID != w.DeptID {
		return WorkOrder{}, ErrConflict
	}
	return old, tx.Commit()
}
func (p *PGWorkRepository) Get(ctx context.Context, a Actor, id string) (WorkOrder, error) {
	if a.ID == "" || a.Scope == "" {
		return WorkOrder{}, ErrScope
	}
	return readOrder(p.DB.QueryRowContext(ctx, "SELECT body FROM c_workorder WHERE scope=$1 AND id=$2", a.Scope, id))
}
func (p *PGWorkRepository) List(ctx context.Context, a Actor, dept string) ([]WorkOrder, error) {
	if a.ID == "" || a.Scope == "" {
		return nil, ErrScope
	}
	rows, err := p.DB.QueryContext(ctx, "SELECT body FROM c_workorder WHERE scope=$1 AND ($2='' OR dept_id=$2) ORDER BY id LIMIT 200", a.Scope, dept)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []WorkOrder{}
	for rows.Next() {
		w, err := readOrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}
func (p *PGWorkRepository) Transition(ctx context.Context, a Actor, r Review, at time.Time) (WorkOrder, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return WorkOrder{}, err
	}
	defer tx.Rollback()
	row, err := readOrder(tx.QueryRowContext(ctx, "SELECT body FROM c_workorder WHERE scope=$1 AND id=$2 FOR UPDATE", a.Scope, r.ID))
	if err != nil {
		return WorkOrder{}, err
	}
	request := struct {
		Actor  Actor
		Review Review
	}{a, r}
	var oldRequest, oldResult []byte
	err = tx.QueryRowContext(ctx, "SELECT request,result FROM c_workorder_review WHERE scope=$1 AND id=$2 AND request_id=$3", a.Scope, r.ID, r.RequestID).Scan(&oldRequest, &oldResult)
	if err == nil {
		var previous struct {
			Actor  Actor
			Review Review
		}
		if json.Unmarshal(oldRequest, &previous) != nil || previous != request {
			return WorkOrder{}, ErrConflict
		}
		var saved WorkOrder
		if err = json.Unmarshal(oldResult, &saved); err != nil {
			return WorkOrder{}, err
		}
		return saved, tx.Commit()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return WorkOrder{}, err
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
	req, _ := json.Marshal(request)
	ev, _ := json.Marshal(event)
	raw, _ := json.Marshal(row)
	if _, err = tx.ExecContext(ctx, "UPDATE c_workorder SET body=$1 WHERE scope=$2 AND id=$3", string(raw), a.Scope, r.ID); err != nil {
		return WorkOrder{}, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO c_workorder_review(scope,id,request_id,revision,request,event,result) VALUES($1,$2,$3,$4,$5,$6,$7)", a.Scope, r.ID, r.RequestID, row.Revision, string(req), string(ev), string(raw)); err != nil {
		return WorkOrder{}, err
	}
	return row, tx.Commit()
}
func (p *PGWorkRepository) History(ctx context.Context, a Actor, id string) ([]ReviewEvent, error) {
	if _, err := p.Get(ctx, a, id); err != nil {
		return nil, err
	}
	rows, err := p.DB.QueryContext(ctx, "SELECT event FROM c_workorder_review WHERE scope=$1 AND id=$2 ORDER BY revision", a.Scope, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ReviewEvent{}
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		var ev ReviewEvent
		if err = json.Unmarshal(raw, &ev); err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}
