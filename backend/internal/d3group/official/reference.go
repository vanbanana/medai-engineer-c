// Package official is a bounded configuration-reference tool, not a clinical
// grouper. It never estimates payment or executes unverified rule expressions.
package official

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

const (
	drgSHA  = "aae8c10f7a5bb5317898c5ef763b7beeec1d7f863da286269d4dc4dd186e2e1f"
	dipSHA  = "dec2b17b8f277bec8153d8d8922380e8145ca420dc90758bcb45ad2a98a5dc7d"
	version = "NHSA-3.0-corrected-2026-09-12-reference-prefix"
)

type Evidence struct {
	Sheet  string            `json:"sheet"`
	Row    int               `json:"row"`
	Fields map[string]string `json:"fields"`
}

type Row struct {
	MDC        string     `json:"mdc,omitempty"`
	ADRG       string     `json:"adrg,omitempty"`
	DRGCode    string     `json:"drgCode,omitempty"`
	Category   string     `json:"category,omitempty"`
	Serial     int        `json:"serial,omitempty"`
	Name       string     `json:"name"`
	Operations []string   `json:"operations"`
	Evidence   []Evidence `json:"evidence"`
}

type Pack struct {
	Version              string                    `json:"version"`
	SourceDRG            string                    `json:"sourceDrg"`
	SourceDIP            string                    `json:"sourceDip"`
	ClinicalValidated    bool                      `json:"clinicalValidated"`
	WorkbookPhysicalRows map[string]map[string]int `json:"workbookPhysicalRows"`
	DRG                  []Row                     `json:"drg"`
	DIP                  []Row                     `json:"dip"`
}

type Result struct {
	Status            string     `json:"status"`
	Reason            string     `json:"reason"`
	Version           string     `json:"version"`
	SourceSHA         string     `json:"sourceSha256"`
	Mode              string     `json:"mode"`
	PrimaryOperation  string     `json:"primaryOperation"`
	MDC               string     `json:"mdc,omitempty"`
	ADRG              string     `json:"adrg,omitempty"`
	DRGCode           string     `json:"drgCode,omitempty"`
	Category          string     `json:"category,omitempty"`
	Serial            int        `json:"serial,omitempty"`
	Name              string     `json:"name,omitempty"`
	Evidence          []Evidence `json:"evidence"`
	ClinicalValidated bool       `json:"clinicalValidated"`
	PaymentCents      *int64     `json:"paymentCents"`
	WeightMilli       *int64     `json:"weightMilli"`
	Points            *int64     `json:"points"`
}

func Load(data []byte) (*Pack, error) {
	var p Pack
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil {
		return nil, err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing JSON")
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	return &p, nil
}

func (p *Pack) Validate() error {
	if p.Version != version || p.SourceDRG != drgSHA || p.SourceDIP != dipSHA || p.ClinicalValidated || len(p.DRG) != 5 || len(p.DIP) != 10 {
		return fmt.Errorf("invalid reference version or scope")
	}
	for mode, rows := range map[string][]Row{"DRG": p.DRG, "DIP": p.DIP} {
		seen := map[string]bool{}
		for i, r := range rows {
			if r.Name == "" || len(r.Operations) == 0 || len(r.Evidence) == 0 {
				return fmt.Errorf("missing rule provenance")
			}
			if mode == "DRG" {
				if r.MDC != "MDCA" || r.ADRG == "" || r.DRGCode == "" || r.Category != "" || r.Serial != 0 ||
					r.Evidence[0].Sheet != "MDC" || r.Evidence[len(r.Evidence)-1].Sheet != "DRG" {
					return fmt.Errorf("invalid DRG reference")
				}
			} else if r.Category != "XQ" || r.Serial != i+1 || r.MDC != "" || r.ADRG != "" || r.DRGCode != "" ||
				r.Evidence[0].Sheet != "一、先期分组" {
				return fmt.Errorf("invalid DIP reference")
			}
			for _, ev := range r.Evidence {
				if ev.Row < 1 || ev.Row > p.WorkbookPhysicalRows[mode][ev.Sheet] || len(ev.Fields) == 0 {
					return fmt.Errorf("invalid evidence coordinate")
				}
			}
			for _, op := range r.Operations {
				if op == "" || seen[op] {
					return fmt.Errorf("ambiguous operation %q", op)
				}
				seen[op] = true
			}
		}
	}
	return nil
}

// Reference only matches literal primary operation codes in the verified
// leading simple rows. An unmatched code has no negative clinical meaning.
func (p *Pack) Reference(mode, operation string) Result {
	r := Result{Status: "REVIEW_REQUIRED", Reason: "outside_verified_prefix", Version: p.Version, Mode: mode, PrimaryOperation: operation, Evidence: []Evidence{}}
	if err := p.Validate(); err != nil {
		r.Reason = "invalid_reference_pack"
		return r
	}
	var rows []Row
	switch mode {
	case "DRG":
		rows = p.DRG
		r.SourceSHA = p.SourceDRG
	case "DIP":
		rows = p.DIP
		r.SourceSHA = p.SourceDIP
	default:
		r.Reason = "unsupported_mode"
		return r
	}
	for _, row := range rows {
		for _, op := range row.Operations {
			if operation == op {
				r.Status = "REFERENCE_MATCH"
				r.Reason = "official_configuration_only"
				r.MDC = row.MDC
				r.ADRG = row.ADRG
				r.DRGCode = row.DRGCode
				r.Category = row.Category
				r.Serial = row.Serial
				r.Name = row.Name
				r.Evidence = row.Evidence
				return r
			}
		}
	}
	return r
}
