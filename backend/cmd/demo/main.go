package main

import (
	"log/slog"
	"medai/internal/cintegration"
	"medai/internal/d2audit"
	"medai/internal/d3group"
	"net/http"
	"os"
	"time"
)

func main() {
	a := &d2audit.Engine{}
	g := &d3group.Engine{}
	rules, e := os.ReadFile("config/rules.yaml")
	if e != nil {
		fail(e)
	}
	if e = a.Load(rules); e != nil {
		fail(e)
	}
	groups, e := os.ReadFile("config/groups.json")
	if e != nil {
		fail(e)
	}
	if e = g.Load(groups); e != nil {
		fail(e)
	}
	registry := &d3group.HierarchyRegistry{}
	hierarchy, e := os.ReadFile("config/hierarchy.json")
	if e != nil {
		fail(e)
	}
	if _, e = registry.Stage(hierarchy); e != nil {
		fail(e)
	}
	if e = registry.Activate("demo-hierarchy-v1", 0); e != nil {
		fail(e)
	}
	facts := &d3group.Facts{}
	for _, f := range []d3group.Fact{
		{ID: "a", Dept: "X", Group: "A", Region: "demo", Version: "v1", WeightMilli: 1200, Days: 4, Cost: 1000, BaseDays: 4, BaseCost: 1000},
		{ID: "b", Dept: "Y", Group: "A", Region: "demo", Version: "v1", WeightMilli: 1200, Days: 6, Cost: 2000, BaseDays: 4, BaseCost: 1000},
		{ID: "c", Dept: "X", Group: "B", Region: "demo", Version: "v1", WeightMilli: 2400, Days: 10, Cost: 10000, BaseDays: 20, BaseCost: 20000},
	} {
		if e = facts.Add(f); e != nil {
			fail(e)
		}
	}
	address := os.Getenv("DEMO_ADDR")
	if address == "" {
		address = "127.0.0.1:8081"
	}
	slog.Info("synthetic demo", "address", address)
	s := &http.Server{Addr: address, Handler: (cintegration.Server{Audit: a, Group: g, Hierarchy: registry, Facts: facts}).Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}
	fail(s.ListenAndServe())
}
func fail(e error) { slog.Error("demo stopped", "err", e); os.Exit(1) }
