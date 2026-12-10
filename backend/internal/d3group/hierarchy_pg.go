package d3group

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"strings"
	"time"
)

var (
	ErrVersionInvalid  = errors.New("invalid version request")
	ErrVersionConflict = errors.New("version conflict")
	ErrVersionDenied   = errors.New("version approval denied")
	ErrVersionMissing  = errors.New("version not found")
)

type VersionActor struct {
	ID         string
	CanApprove bool
}
type VersionInfo struct {
	Version   string `json:"version"`
	SHA       string `json:"sha256"`
	Submitter string `json:"submitter"`
}
type VersionState struct {
	Active     string        `json:"active"`
	Generation uint64        `json:"generation"`
	Versions   []VersionInfo `json:"versions"`
}
type ActivationRequest struct {
	Version            string `json:"version"`
	RequestID          string `json:"requestId"`
	ExpectedGeneration uint64 `json:"expectedGeneration"`
	Reason             string `json:"reason"`
}
type ActivationResult struct {
	Active     string `json:"active"`
	Generation uint64 `json:"generation"`
}
type PGHierarchyRegistry struct{ DB *sql.DB }

func (p *PGHierarchyRegistry) Stage(ctx context.Context, a VersionActor, data []byte) (VersionInfo, error) {
	var h Hierarchy
	if a.ID == "" || json.Unmarshal(data, &h) != nil || h.Validate() != nil {
		return VersionInfo{}, ErrVersionInvalid
	}
	digest := sha256.Sum256(data)
	sha := hex.EncodeToString(digest[:])
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return VersionInfo{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "INSERT INTO c_hierarchy_pack(version,sha256,content,submitter) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING", h.Version, sha, data, a.ID); err != nil {
		return VersionInfo{}, err
	}
	var old VersionInfo
	if err = tx.QueryRowContext(ctx, "SELECT version,sha256,submitter FROM c_hierarchy_pack WHERE version=$1", h.Version).Scan(&old.Version, &old.SHA, &old.Submitter); err != nil {
		return VersionInfo{}, err
	}
	if old.SHA != sha {
		return VersionInfo{}, ErrVersionConflict
	}
	return old, tx.Commit()
}
func (p *PGHierarchyRegistry) State(ctx context.Context) (VersionState, error) {
	var state VersionState
	state.Versions = []VersionInfo{}
	tx, err := p.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return state, err
	}
	defer tx.Rollback()
	if err = tx.QueryRowContext(ctx, "SELECT coalesce(version,''),generation FROM c_hierarchy_active WHERE singleton").Scan(&state.Active, &state.Generation); err != nil {
		return state, err
	}
	rows, err := tx.QueryContext(ctx, "SELECT version,sha256,submitter FROM c_hierarchy_pack ORDER BY version")
	if err != nil {
		return state, err
	}
	defer rows.Close()
	for rows.Next() {
		var row VersionInfo
		if err = rows.Scan(&row.Version, &row.SHA, &row.Submitter); err != nil {
			return state, err
		}
		state.Versions = append(state.Versions, row)
	}
	if err = rows.Err(); err != nil {
		return state, err
	}
	rows.Close()
	return state, tx.Commit()
}
func (p *PGHierarchyRegistry) Activate(ctx context.Context, a VersionActor, r ActivationRequest) (ActivationResult, error) {
	if a.ID == "" || !a.CanApprove {
		return ActivationResult{}, ErrVersionDenied
	}
	if r.Version == "" || r.RequestID == "" || strings.TrimSpace(r.Reason) == "" {
		return ActivationResult{}, ErrVersionInvalid
	}
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return ActivationResult{}, err
	}
	defer tx.Rollback()
	var current sql.NullString
	var generation uint64
	if err = tx.QueryRowContext(ctx, "SELECT version,generation FROM c_hierarchy_active WHERE singleton FOR UPDATE").Scan(&current, &generation); err != nil {
		return ActivationResult{}, err
	}
	request := struct {
		Actor   VersionActor
		Request ActivationRequest
	}{a, r}
	var previous []byte
	var saved ActivationResult
	err = tx.QueryRowContext(ctx, "SELECT request,after_version,generation FROM c_hierarchy_activation WHERE request_id=$1", r.RequestID).Scan(&previous, &saved.Active, &saved.Generation)
	if err == nil {
		var old struct {
			Actor   VersionActor
			Request ActivationRequest
		}
		if json.Unmarshal(previous, &old) != nil || old != request {
			return ActivationResult{}, ErrVersionConflict
		}
		return saved, tx.Commit()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return ActivationResult{}, err
	}
	if generation != r.ExpectedGeneration || current.String == r.Version {
		return ActivationResult{}, ErrVersionConflict
	}
	var submitter string
	err = tx.QueryRowContext(ctx, "SELECT submitter FROM c_hierarchy_pack WHERE version=$1", r.Version).Scan(&submitter)
	if errors.Is(err, sql.ErrNoRows) {
		return ActivationResult{}, ErrVersionMissing
	}
	if err != nil {
		return ActivationResult{}, err
	}
	if submitter == a.ID {
		return ActivationResult{}, ErrVersionDenied
	}
	generation++
	req, _ := json.Marshal(request)
	if _, err = tx.ExecContext(ctx, "UPDATE c_hierarchy_active SET version=$1,generation=$2 WHERE singleton", r.Version, generation); err != nil {
		return ActivationResult{}, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO c_hierarchy_activation(request_id,request,before_version,after_version,generation,reviewer,at) VALUES($1,$2,$3,$4,$5,$6,$7)", r.RequestID, string(req), current, r.Version, generation, a.ID, time.Now().UTC()); err != nil {
		return ActivationResult{}, err
	}
	return ActivationResult{r.Version, generation}, tx.Commit()
}
func (p *PGHierarchyRegistry) Calculate(ctx context.Context, version string, c Case) (Result, error) {
	var raw []byte
	var sha string
	var err error
	if version == "" {
		err = p.DB.QueryRowContext(ctx, "SELECT content,sha256 FROM c_hierarchy_pack p JOIN c_hierarchy_active a ON a.version=p.version WHERE a.singleton").Scan(&raw, &sha)
	} else {
		err = p.DB.QueryRowContext(ctx, "SELECT content,sha256 FROM c_hierarchy_pack WHERE version=$1", version).Scan(&raw, &sha)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return Result{}, ErrVersionMissing
	}
	if err != nil {
		return Result{}, err
	}
	digest := sha256.Sum256(raw)
	if hex.EncodeToString(digest[:]) != sha {
		return Result{}, ErrVersionConflict
	}
	var h Hierarchy
	if err = json.Unmarshal(raw, &h); err != nil {
		return Result{}, err
	}
	return h.Calculate(c)
}

type VersionComparison struct {
	Before        Result `json:"before"`
	After         Result `json:"after"`
	PaymentDelta  int64  `json:"paymentDeltaCents"`
	ProfitDelta   int64  `json:"profitDeltaCents"`
	ChangedCode   bool   `json:"changedCode"`
	ChangedStatus bool   `json:"changedStatus"`
}

func (p *PGHierarchyRegistry) Compare(ctx context.Context, from, to string, c Case) (VersionComparison, error) {
	if from == "" || to == "" {
		return VersionComparison{}, ErrVersionInvalid
	}
	before, err := p.Calculate(ctx, from, c)
	if err != nil {
		return VersionComparison{}, err
	}
	after, err := p.Calculate(ctx, to, c)
	if err != nil {
		return VersionComparison{}, err
	}
	payment := new(big.Int).Sub(big.NewInt(after.EstimatedPaymentCents), big.NewInt(before.EstimatedPaymentCents))
	profit := new(big.Int).Sub(big.NewInt(after.ProfitCents), big.NewInt(before.ProfitCents))
	if !payment.IsInt64() || !profit.IsInt64() {
		return VersionComparison{}, ErrVersionInvalid
	}
	return VersionComparison{before, after, payment.Int64(), profit.Int64(), before.Code != after.Code, before.Status != after.Status}, nil
}
