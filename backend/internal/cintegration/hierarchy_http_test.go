package cintegration

import (
	"encoding/json"
	"medai/internal/d3group"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHierarchyHTTP(t *testing.T) {
	reg := &d3group.HierarchyRegistry{}
	data, err := os.ReadFile("../../config/hierarchy.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = reg.Stage(data); err != nil {
		t.Fatal(err)
	}
	if err = reg.Activate("demo-hierarchy-v1", 0); err != nil {
		t.Fatal(err)
	}
	h := (Server{Hierarchy: reg}).Handler()
	for _, c := range []struct {
		body   string
		status int
		code   string
	}{{`{"case":{"mode":"DRG","primaryDiagnosis":"DEMO-DX","age":18,"stayDays":1,"secondaryDiagnoses":["DEMO-MCC"],"costCents":50000}}`, 200, "DEMO-M"}, {`{"case":{"mode":"DIP","primaryDiagnosis":"DEMO-DX","age":18,"stayDays":1}}`, 200, "DEMO-DIP"}, {`{"version":"missing","case":{}}`, 422, ""}, {`{"unknown":true}`, 400, ""}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/demo/group/v2", strings.NewReader(c.body)))
		if w.Code != c.status {
			t.Fatal(w.Code, w.Body.String())
		}
		if c.code != "" {
			var r struct{ Data d3group.Result }
			if err = json.Unmarshal(w.Body.Bytes(), &r); err != nil || r.Data.Code != c.code || !r.Data.Synthetic {
				t.Fatal(w.Body.String(), err)
			}
		}
	}
}
