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
	address := os.Getenv("DEMO_ADDR")
	if address == "" {
		address = "127.0.0.1:8081"
	}
	slog.Info("synthetic demo", "address", address)
	s := &http.Server{Addr: address, Handler: (cintegration.Server{Audit: a, Group: g, Hierarchy: registry}).Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}
	fail(s.ListenAndServe())
}
func fail(e error) { slog.Error("demo stopped", "err", e); os.Exit(1) }
