// Package regional reads public preassigned-group measures. It does not classify cases or calculate payments.
package regional

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"time"
)

type Row struct {
	Kind     string  `json:"kind"`
	Code     string  `json:"code"`
	Ordinal  int     `json:"ordinal"`
	Page     *int    `json:"page"`
	Sheet    *string `json:"sheet"`
	Measure  string  `json:"measure"`
	Value    *string `json:"value"`
	Category string  `json:"category"`
}
type Pack struct {
	Region    string `json:"region"`
	Version   string `json:"version"`
	Effective string `json:"effective"`
	Published string `json:"published"`
	Issued    string `json:"issued"`
	SHA256    string `json:"sha256"`
	URL       string `json:"url"`
	Rows      []Row  `json:"rows"`
}
type Catalog struct {
	Packs []Pack `json:"packs"`
}
type Result struct {
	Region            string `json:"region"`
	Version           string `json:"version"`
	KnownOn           string `json:"knownOn"`
	Effective         string `json:"effective"`
	Published         string `json:"published"`
	Issued            string `json:"issued"`
	SourceSHA256      string `json:"sourceSha256"`
	SourceURL         string `json:"sourceUrl"`
	Row               *Row   `json:"row"`
	PaymentCents      *int64 `json:"paymentCents"`
	ClinicalValidated bool   `json:"clinicalValidated"`
}

const dateLayout = "2006-01-02"

func date(s string) bool {
	t, e := time.Parse(dateLayout, s)
	return e == nil && t.Format(dateLayout) == s
}
func Load(r io.Reader) (*Catalog, error) {
	d := json.NewDecoder(io.LimitReader(r, 2<<20))
	d.DisallowUnknownFields()
	var c Catalog
	if e := d.Decode(&c); e != nil {
		return nil, e
	}
	if d.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("trailing data")
	}
	if len(c.Packs) != 2 {
		return nil, fmt.Errorf("expected two regional packs")
	}
	seen := map[string]bool{}
	for _, p := range c.Packs {
		if !date(p.Effective) || !date(p.Published) || !date(p.Issued) || p.Issued > p.Published {
			return nil, fmt.Errorf("invalid dates")
		}
		h, e := hex.DecodeString(p.SHA256)
		if e != nil || len(h) != sha256.Size {
			return nil, fmt.Errorf("invalid source hash")
		}
		key := p.Region + "/" + p.Version
		if seen[key] {
			return nil, fmt.Errorf("duplicate pack")
		}
		seen[key] = true
		counts := map[string]int{}
		keys := map[string]bool{}
		for _, row := range p.Rows {
			k := row.Kind + "/" + row.Code
			if keys[k] || row.Code == "" || row.Ordinal < 1 {
				return nil, fmt.Errorf("invalid or duplicate row")
			}
			keys[k] = true
			counts[row.Measure]++
			if row.Measure == "ACTUAL_COST" || row.Measure == "PER_DAY" {
				if row.Value != nil {
					return nil, fmt.Errorf("non-numeric mode with value")
				}
			} else {
				if row.Value == nil {
					return nil, fmt.Errorf("missing number")
				}
				v, ok := new(big.Rat).SetString(*row.Value)
				if !ok || v.Sign() <= 0 {
					return nil, fmt.Errorf("invalid number")
				}
			}
			if p.Region == "FUZHOU" && (row.Kind != "DRG" || row.Page == nil || *row.Page < 1 || *row.Page > 23 || row.Sheet != nil) {
				return nil, fmt.Errorf("invalid PDF location")
			}
			if p.Region == "EZHOU" && (row.Page != nil || row.Sheet == nil || row.Ordinal < 4) {
				return nil, fmt.Errorf("invalid XLSX location")
			}
		}
		switch key {
		case "FUZHOU/DRG-2.0-2025":
			if p.SHA256 != "19fea123d84ca3d28bcb7babc31aeba6f769665c165b64b1d64c882a6575fe4b" || len(p.Rows) != 839 || counts["WEIGHT"] != 774 || counts["ACTUAL_COST"] != 50 || counts["PER_DAY"] != 15 {
				return nil, fmt.Errorf("Fuzhou count/source mismatch")
			}
		case "EZHOU/DIP-2026":
			if p.SHA256 != "ad4f0de10fdf78050bad984cc97fea68acdd4ce02778d35c0536d8c367d72a38" || len(p.Rows) != 3589 || counts["BASE_POINTS"] != 3529 || counts["BASIC_POINTS"] != 60 {
				return nil, fmt.Errorf("Ezhou count/source mismatch")
			}
		default:
			return nil, fmt.Errorf("unknown region/version")
		}
	}
	return &c, nil
}
func (c *Catalog) Lookup(region, version, kind, code, knownOn string) (Result, error) {
	if !date(knownOn) || region == "" || version == "" || kind == "" || code == "" {
		return Result{}, fmt.Errorf("required region/version/kind/code and ISO date")
	}
	for _, p := range c.Packs {
		if p.Region != region || p.Version != version {
			continue
		}
		res := Result{Region: region, Version: version, KnownOn: knownOn, Effective: p.Effective, Published: p.Published, Issued: p.Issued, SourceSHA256: p.SHA256, SourceURL: p.URL}
		// Date-only public availability is conservative; retroactive effective dates are not publication evidence.
		if knownOn <= p.Published || knownOn < p.Effective {
			return res, nil
		}
		for _, row := range p.Rows {
			if row.Kind == kind && row.Code == code {
				copy := row
				res.Row = &copy
				break
			}
		}
		return res, nil
	}
	return Result{Region: region, Version: version, KnownOn: knownOn}, nil
}
func Handler(c *Catalog) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/regional", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "GET required", http.StatusMethodNotAllowed)
			return
		}
		q := r.URL.Query()
		res, e := c.Lookup(q.Get("region"), q.Get("version"), q.Get("kind"), q.Get("code"), q.Get("knownOn"))
		if e != nil {
			http.Error(w, e.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if res.Row == nil {
			w.WriteHeader(http.StatusNotFound)
		}
		_ = json.NewEncoder(w).Encode(res)
	})
	return mux
}
