package catalog

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func official(t *testing.T) *Catalog {
	t.Helper()
	f, e := os.Open("../../../config/nhsa-catalog-v3.json.gz")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	c, e := Load(f)
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func TestFrozenCountsAndRows(t *testing.T) {
	c := official(t)
	want := map[string]int{"DRG": 137234, "DIP": 14177}
	for mode, count := range want {
		var n int
		for _, s := range c.Sheets(mode) {
			n += s.NonemptyRows
		}
		if n != count {
			t.Fatalf("%s got %d want %d", mode, n, count)
		}
	}
	if len(c.Sheets("DRG")) != 6 || len(c.Sheets("DIP")) != 10 {
		t.Fatal("sheet count")
	}
	tests := []struct {
		mode, sheet, q string
		rows           []int
		first          []any
	}{
		{"DRG", "集合", "G43.000", []int{1499, 7564}, []any{"DI_B00", "G43.000", "偏头痛不伴有先兆［普通偏头痛］", "DI"}},
		{"DRG", "DRG", "AA19", []int{3}, []any{"AA19", "心肺移植", nil, "AA1", "MDCA", json.Number("1")}},
		{"DIP", "四、基础规则下的核心病种", "A01.0", []int{3}, []any{"JC", json.Number("1858"), "A01.0", "伤寒", nil, "     "}},
		{"DIP", "一、先期分组", "37.5100x001", []int{5}, []any{"XQ", json.Number("2"), "心脏移植", "所有诊断", "所有诊断", "37.5100|37.5100x001", "心脏移植术|自体心脏移植", nil}},
		{"DIP", "一、先期分组", "37.5100x00", []int{}, nil},
	}
	for _, tc := range tests {
		p, e := c.Query(tc.mode, tc.sheet, tc.q, 0, 20)
		if e != nil {
			t.Fatal(e)
		}
		if p.Total != len(tc.rows) || len(p.Rows) != len(tc.rows) {
			t.Fatalf("%s %s count %+v", tc.sheet, tc.q, p)
		}
		for i, n := range tc.rows {
			if p.Rows[i].Number != n {
				t.Fatalf("row mismatch %d", p.Rows[i].Number)
			}
		}
		if tc.first != nil {
			got, _ := json.Marshal(p.Rows[0].Cells)
			want, _ := json.Marshal(tc.first)
			if string(got) != string(want) {
				t.Fatalf("cells %s vs %s", got, want)
			}
		}
		if p.ClinicalValidated || p.PaymentCents != nil {
			t.Fatal("clinical/financial claim")
		}
	}
	a, e := c.Query("DRG", "集合", "G43.000", 0, 1)
	if e != nil || a.Total != 2 || a.Rows[0].Number != 1499 || a.NextOffset == nil || *a.NextOffset != 1 {
		t.Fatal(a, e)
	}
	b, e := c.Query("DRG", "集合", "G43.000", 1, 1)
	if e != nil || b.Rows[0].Number != 7564 || b.NextOffset != nil {
		t.Fatal(b, e)
	}
}

func TestActualHTTPAndHTML(t *testing.T) {
	c := official(t)
	srv := httptest.NewServer(Handler(c))
	defer srv.Close()
	query := "?mode=DRG&sheet=" + url.QueryEscape("集合") + "&q=G43.000&limit=1"
	resp, e := http.Get(srv.URL + "/api/catalog" + query)
	if e != nil {
		t.Fatal(e)
	}
	var p Page
	if e = json.NewDecoder(resp.Body).Decode(&p); e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 || p.Total != 2 || p.Rows[0].Number != 1499 {
		t.Fatal(resp.StatusCode, p)
	}
	resp, e = http.Get(srv.URL + "/catalog" + query)
	if e != nil {
		t.Fatal(e)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	for _, s := range []string{"国家医保", "G43.000", "1499", "DI_B00", "只读", "临床"} {
		if !strings.Contains(string(raw), s) {
			t.Fatalf("missing %q", s)
		}
	}
	for _, q := range []string{"?mode=OTHER", "?mode=DRG&sheet=bad", "?mode=DRG&sheet=MDC&limit=0", "?mode=DRG&sheet=MDC&offset=-1"} {
		resp, e = http.Get(srv.URL + "/api/catalog" + q)
		if e != nil {
			t.Fatal(e)
		}
		resp.Body.Close()
		if resp.StatusCode != 400 {
			t.Fatal(q, resp.StatusCode)
		}
	}
}
