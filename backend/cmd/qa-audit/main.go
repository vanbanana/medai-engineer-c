// Redacted synthetic classroom QA runner. Expected labels are intentionally
// absent from its inputs and are evaluated afterward by a separate tool.
package main

import (
	"encoding/json"
	"fmt"
	"medai/internal/d2audit"
	"os"
	"sort"
)

type Input struct {
	ID   string       `json:"id"`
	Case d2audit.Case `json:"case"`
}
type Output struct {
	ID           string   `json:"id"`
	ObservedHits []string `json:"observedHits"`
	SnapshotSHA  string   `json:"snapshotSha256"`
	Version      string   `json:"version"`
	Synthetic    bool     `json:"synthetic"`
}

func run() error {
	raw, err := os.ReadFile("config/rules.yaml")
	if err != nil {
		return err
	}
	e := &d2audit.Engine{}
	if err = e.Load(raw); err != nil {
		return err
	}
	d := json.NewDecoder(os.Stdin)
	d.DisallowUnknownFields()
	var cases []Input
	if err = d.Decode(&cases); err != nil {
		return err
	}
	ids := map[string]bool{}
	rows := []Output{}
	for _, input := range cases {
		if input.ID == "" || ids[input.ID] || input.Case.Current.PatientRef != "synthetic-gold" {
			return fmt.Errorf("invalid or non-synthetic fixture")
		}
		ids[input.ID] = true
		r, err := e.Check(input.Case)
		if err != nil {
			return err
		}
		if !r.Synthetic {
			return fmt.Errorf("non-synthetic rules not accepted")
		}
		hits := []string{}
		for _, h := range r.Hits {
			hits = append(hits, h.RuleID)
		}
		sort.Strings(hits)
		rows = append(rows, Output{input.ID, hits, r.SnapshotSHA256, r.Version, r.Synthetic})
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(rows)
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
