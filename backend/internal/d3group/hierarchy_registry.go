package d3group

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
)

type hierarchySnapshot struct {
	digest string
	data   []byte
}

// HierarchyRegistry holds immutable, explicitly synthetic snapshots in memory.
// Activation is revision-CAS protected, including A→B→A changes.
type HierarchyRegistry struct {
	mu         sync.RWMutex
	snapshots  map[string]hierarchySnapshot
	active     string
	generation uint64
}

func (r *HierarchyRegistry) Stage(data []byte) (string, error) {
	var h Hierarchy
	if err := json.Unmarshal(data, &h); err != nil {
		return "", err
	}
	if err := h.Validate(); err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	digest := hex.EncodeToString(sum[:])
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.snapshots == nil {
		r.snapshots = map[string]hierarchySnapshot{}
	}
	if old, ok := r.snapshots[h.Version]; ok {
		if old.digest != digest {
			return "", fmt.Errorf("immutable version conflict")
		}
		return digest, nil
	}
	r.snapshots[h.Version] = hierarchySnapshot{digest, append([]byte(nil), data...)}
	return digest, nil
}
func (r *HierarchyRegistry) Active() (string, uint64) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.active, r.generation
}
func (r *HierarchyRegistry) Activate(version string, expected uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if expected != r.generation {
		return fmt.Errorf("stale generation")
	}
	if _, ok := r.snapshots[version]; !ok {
		return fmt.Errorf("unknown version")
	}
	if r.active != version {
		r.active = version
		r.generation++
	}
	return nil
}
func (r *HierarchyRegistry) Calculate(version string, c Case) (Result, error) {
	r.mu.RLock()
	if version == "" {
		version = r.active
	}
	s, ok := r.snapshots[version]
	r.mu.RUnlock()
	if !ok {
		return Result{}, fmt.Errorf("unknown hierarchy version")
	}
	var h Hierarchy
	if err := json.Unmarshal(s.data, &h); err != nil {
		return Result{}, err
	}
	return h.Calculate(c)
}
