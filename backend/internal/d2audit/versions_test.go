package d2audit

import (
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestVersionRegistry(t *testing.T) {
	data, err := os.ReadFile("../../config/rules.yaml")
	if err != nil {
		t.Fatal(err)
	}
	e := &Engine{}
	v1, err := e.Stage(data)
	if err != nil || v1.Active || v1.Rules != 30 || len(v1.SHA256) != 64 {
		t.Fatal(v1, err)
	}
	if err = e.Activate(v1.Version, ""); err != nil {
		t.Fatal(err)
	}
	again, err := e.Stage(data)
	if err != nil || again.SHA256 != v1.SHA256 || !again.Active {
		t.Fatal(again, err)
	}
	if _, err = e.Stage(append(append([]byte{}, data...), []byte("\n# changed bytes\n")...)); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	v2Data := strings.Replace(string(data), "version: "+v1.Version, "version: demo-next", 1)
	v2, err := e.Stage([]byte(v2Data))
	if err != nil || v2.Version == v1.Version {
		t.Fatal(v2, err)
	}
	if err = e.Activate(v2.Version, "stale"); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if err = e.Activate(v2.Version, v1.Version); err != nil {
		t.Fatal(err)
	}
	pinned, err := e.CheckVersion(v1.Version, base())
	if err != nil || pinned.Version != v1.Version {
		t.Fatal(pinned, err)
	}
	active, err := e.Check(base())
	if err != nil || active.Version != v2.Version {
		t.Fatal(active, err)
	}
	if err = e.Activate(v1.Version, v2.Version); err != nil {
		t.Fatal(err)
	}
	if _, err = e.CheckVersion("missing", base()); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if err = e.Activate("missing", v1.Version); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if len(e.Versions()) != 2 {
		t.Fatal(e.Versions())
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, e2 := e.CheckVersion(v2.Version, base())
			if e2 != nil || v.Version != v2.Version {
				t.Error(v, e2)
			}
		}()
	}
	if err = e.Activate(v2.Version, v1.Version); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
}
