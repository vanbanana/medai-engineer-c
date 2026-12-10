package d4coding

import (
	"testing"
	"time"
)

func TestCodingProxyGate(t *testing.T) {
	p := NewCodingProxy(func() time.Time { return time.Unix(10, 0) })
	actor := Principal{"hospital-a", "coder-a"}
	suggestion := Suggestion{ID: "s1", PatientRef: "demo1", ModelVersion: "m1", PromptVersion: "p1", Code: "SYNTHETIC", EvidenceRef: "source-1"}
	if err := p.Register(actor, suggestion); err != nil {
		t.Fatal(err)
	}
	if err := p.Register(actor, suggestion); err != nil {
		t.Fatal("replay", err)
	}
	wrong := suggestion
	wrong.ModelVersion = "fake"
	if err := p.Register(actor, wrong); err == nil {
		t.Fatal("mutable suggestion accepted")
	}
	if _, err := p.Decide(Principal{"hospital-b", "coder-b"}, "s1", "ADOPT", "why", true); err == nil {
		t.Fatal("cross tenant accepted")
	}
	if _, err := p.Decide(actor, "s1", "ADOPT", "why", false); err == nil {
		t.Fatal("unconfirmed accepted")
	}
	a, err := p.Decide(actor, "s1", "ADOPT", "why", true)
	if err != nil || a.ModelVersion != "m1" || a.PromptVersion != "p1" || a.Actor != "coder-a" || a.PatientRef != "demo1" || !a.Timestamp.Equal(time.Unix(10, 0)) {
		t.Fatal(a, err)
	}
	b, err := p.Decide(actor, "s1", "ADOPT", "why", true)
	if err != nil || a != b {
		t.Fatal("not idempotent", b, err)
	}
	if _, err := p.Decide(actor, "s1", "REJECT", "why", true); err == nil {
		t.Fatal("conflicting decision accepted")
	}
}
