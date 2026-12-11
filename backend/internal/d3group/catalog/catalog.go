// Package catalog exposes raw, source-located national configuration rows.
// It never interprets a worksheet rule or returns a clinical group/payment.
package catalog

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

const version = "NHSA-3.0-corrected-2026-09-12-catalog"

var hashes = map[string]string{
	"DRG": "aae8c10f7a5bb5317898c5ef763b7beeec1d7f863da286269d4dc4dd186e2e1f",
	"DIP": "dec2b17b8f277bec8153d8d8922380e8145ca420dc90758bcb45ad2a98a5dc7d",
}

type Row struct {
	Number int   `json:"number"`
	Cells  []any `json:"cells"`
}
type Sheet struct {
	Name         string `json:"name"`
	PhysicalRows int    `json:"physicalRows"`
	MaxColumn    int    `json:"maxColumn"`
	NonemptyRows int    `json:"nonemptyRows"`
	Rows         []Row  `json:"rows"`
}
type SheetInfo struct {
	Name         string `json:"name"`
	PhysicalRows int    `json:"physicalRows"`
	MaxColumn    int    `json:"maxColumn"`
	NonemptyRows int    `json:"nonemptyRows"`
}
type Workbook struct {
	Mode   string  `json:"mode"`
	SHA256 string  `json:"sha256"`
	Sheets []Sheet `json:"sheets"`
}
type Catalog struct {
	Version   string     `json:"version"`
	Workbooks []Workbook `json:"workbooks"`
}
type Page struct {
	Version           string `json:"version"`
	Mode              string `json:"mode"`
	SourceSHA256      string `json:"sourceSha256"`
	Sheet             string `json:"sheet"`
	Query             string `json:"query"`
	MaxColumn         int    `json:"maxColumn"`
	PhysicalRows      int    `json:"physicalRows"`
	NonemptyRows      int    `json:"nonemptyRows"`
	Offset            int    `json:"offset"`
	Limit             int    `json:"limit"`
	Total             int    `json:"total"`
	NextOffset        *int   `json:"nextOffset"`
	Rows              []Row  `json:"rows"`
	ClinicalValidated bool   `json:"clinicalValidated"`
	PaymentCents      *int64 `json:"paymentCents"`
}

func Load(r io.Reader) (*Catalog, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	d := json.NewDecoder(io.LimitReader(gz, 64<<20))
	d.UseNumber()
	d.DisallowUnknownFields()
	var c Catalog
	if err = d.Decode(&c); err != nil {
		return nil, err
	}
	if err = d.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("trailing or invalid catalog")
	}
	if c.Version != version || len(c.Workbooks) != 2 {
		return nil, fmt.Errorf("invalid catalog version")
	}
	seen := map[string]bool{}
	for _, w := range c.Workbooks {
		expected, ok := hashes[w.Mode]
		if !ok || seen[w.Mode] || w.SHA256 != expected {
			return nil, fmt.Errorf("invalid workbook")
		}
		seen[w.Mode] = true
		n := 0
		names := map[string]bool{}
		for _, s := range w.Sheets {
			if s.Name == "" || names[s.Name] || s.PhysicalRows < 1 || s.MaxColumn < 1 || s.MaxColumn > 32 || s.NonemptyRows != len(s.Rows) {
				return nil, fmt.Errorf("invalid sheet")
			}
			names[s.Name] = true
			last := 0
			for _, row := range s.Rows {
				if row.Number <= last || row.Number > s.PhysicalRows || len(row.Cells) != s.MaxColumn {
					return nil, fmt.Errorf("invalid source row")
				}
				last = row.Number
				has := false
				for _, cell := range row.Cells {
					switch v := cell.(type) {
					case nil:
					case string:
						has = has || v != ""
					case json.Number:
						has = true
					default:
						return nil, fmt.Errorf("unsupported source cell")
					}
				}
				if !has {
					return nil, fmt.Errorf("empty source row")
				}
			}
			n += s.NonemptyRows
		}
		if (w.Mode == "DRG" && (len(w.Sheets) != 6 || n != 137234)) || (w.Mode == "DIP" && (len(w.Sheets) != 10 || n != 14177)) {
			return nil, fmt.Errorf("unexpected source counts")
		}
	}
	return &c, nil
}
func (c *Catalog) Sheets(mode string) []SheetInfo {
	out := []SheetInfo{}
	for _, w := range c.Workbooks {
		if w.Mode != mode {
			continue
		}
		for _, s := range w.Sheets {
			out = append(out, SheetInfo{s.Name, s.PhysicalRows, s.MaxColumn, s.NonemptyRows})
		}
	}
	return out
}
func match(row Row, q string) bool {
	if q == "" {
		return true
	}
	for _, cell := range row.Cells {
		// Numeric cell is searchable only by its raw JSON number, never padded.
		if n, ok := cell.(json.Number); ok && n.String() == q {
			return true
		}
		if value, ok := cell.(string); ok {
			if value == q {
				return true
			}
			if strings.Contains(value, "|") {
				for _, token := range strings.Split(value, "|") {
					if token == q {
						return true
					}
				}
			}
		}
	}
	return false
}

func (c *Catalog) Query(mode, sheet, q string, offset, limit int) (Page, error) {
	if offset < 0 || limit < 1 || limit > 100 || len(q) > 256 {
		return Page{}, fmt.Errorf("invalid query bounds")
	}
	for _, w := range c.Workbooks {
		if w.Mode != mode {
			continue
		}
		for _, s := range w.Sheets {
			if s.Name != sheet {
				continue
			}
			p := Page{Version: c.Version, Mode: mode, SourceSHA256: w.SHA256, Sheet: sheet, Query: q, MaxColumn: s.MaxColumn,
				PhysicalRows: s.PhysicalRows, NonemptyRows: s.NonemptyRows, Offset: offset, Limit: limit, Rows: []Row{}}
			for _, row := range s.Rows {
				if !match(row, q) {
					continue
				}
				if p.Total >= offset && len(p.Rows) < limit {
					p.Rows = append(p.Rows, row)
				}
				p.Total++
			}
			if len(p.Rows) > 0 && offset+len(p.Rows) < p.Total {
				next := offset + len(p.Rows)
				p.NextOffset = &next
			}
			return p, nil
		}
	}
	return Page{}, fmt.Errorf("unknown workbook or sheet")
}
