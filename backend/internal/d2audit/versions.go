package d2audit

import (
	"fmt"
	"sort"
)

type VersionInfo struct {
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
	Rules   int    `json:"rules"`
	Active  bool   `json:"active"`
}

// Stage compiles an immutable synthetic pack and records its exact-byte digest.
// A version can never be reused for a different payload.
func (e *Engine) Stage(data []byte) (VersionInfo, error) {
	s, err := compilePack(data)
	if err != nil {
		return VersionInfo{}, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.versions == nil {
		e.versions = make(map[string]*snapshot)
	}
	if old, ok := e.versions[s.version]; ok {
		if old.digest != s.digest {
			return VersionInfo{}, fmt.Errorf("%w: immutable rule pack version", ErrConflict)
		}
		s = old
	} else {
		e.versions[s.version] = s
	}
	return e.versionInfo(s), nil
}
func (e *Engine) versionInfo(s *snapshot) VersionInfo {
	return VersionInfo{s.version, s.digest, len(s.rules), e.active.Load() == s}
}
func (e *Engine) Versions() []VersionInfo {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]VersionInfo, 0, len(e.versions))
	for _, s := range e.versions {
		out = append(out, e.versionInfo(s))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out
}

// Activate switches only to a staged version and verifies the caller's expected
// active version. Empty expected is valid only prior to initialization.
// Approval and authorization belong to the API adapter; this is a local demo.
func (e *Engine) Activate(version, expected string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	current := ""
	if c := e.active.Load(); c != nil {
		current = c.version
	}
	if expected != current {
		return ErrConflict
	}
	s, ok := e.versions[version]
	if !ok {
		return ErrNotFound
	}
	e.active.Store(s)
	return nil
}

// Load retains the initial demo loading API. Call Stage/Activate explicitly for
// reviewed publishing; simultaneous publishers cannot silently overwrite.
func (e *Engine) Load(data []byte) error {
	expected := ""
	if s := e.active.Load(); s != nil {
		expected = s.version
	}
	info, err := e.Stage(data)
	if err != nil {
		return err
	}
	return e.Activate(info.Version, expected)
}
func (e *Engine) CheckVersion(version string, c Case) (Result, error) {
	e.mu.Lock()
	s := e.versions[version]
	e.mu.Unlock()
	if s == nil {
		return Result{}, ErrNotFound
	}
	return checkSnapshot(s, c)
}
