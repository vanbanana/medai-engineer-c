package d2audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

// SaveSnapshots freezes successful synthetic audit inputs under their trusted
// scope and case revision. One batch of snapshots commits atomically.
func (p *PGWorkRepository) SaveSnapshots(ctx context.Context, a Actor, items []BatchItem) error {
	if a.ID == "" || a.Scope == "" {
		return ErrScope
	}
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, item := range items {
		if item.Scope != a.Scope || item.Case.Scope != a.Scope {
			return ErrScope
		}
		if item.CaseRef == "" || item.Revision == "" {
			return ErrInvalid
		}
		item.Case.Details = append([]Detail(nil), item.Case.Details...)
		raw, err := json.Marshal(item.Case)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO c_audit_snapshot(scope,case_ref,case_revision,body) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING", a.Scope, item.CaseRef, item.Revision, string(raw)); err != nil {
			return err
		}
		var same bool
		if err = tx.QueryRowContext(ctx, "SELECT body=$4::jsonb FROM c_audit_snapshot WHERE scope=$1 AND case_ref=$2 AND case_revision=$3", a.Scope, item.CaseRef, item.Revision, string(raw)).Scan(&same); err != nil {
			return err
		}
		if !same {
			return ErrConflict
		}
	}
	return tx.Commit()
}

func (p *PGWorkRepository) ResolveDenied(ctx context.Context, a Actor, ref string) (BatchItem, error) {
	if a.ID == "" || a.Scope == "" {
		return BatchItem{}, ErrScope
	}
	if ref == "" {
		return BatchItem{}, ErrInvalid
	}
	var item BatchItem
	var raw []byte
	err := p.DB.QueryRowContext(ctx, "SELECT d.case_ref,d.case_revision,s.body FROM c_denied_reference d JOIN c_audit_snapshot s USING(scope,case_ref,case_revision) WHERE d.scope=$1 AND d.ref=$2", a.Scope, ref).Scan(&item.CaseRef, &item.Revision, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return BatchItem{}, ErrNotFound
	}
	if err != nil {
		return BatchItem{}, err
	}
	item.Scope = a.Scope
	if err = json.Unmarshal(raw, &item.Case); err != nil {
		return BatchItem{}, err
	}
	if item.Case.Scope != a.Scope {
		return BatchItem{}, ErrScope
	}
	return item, nil
}
