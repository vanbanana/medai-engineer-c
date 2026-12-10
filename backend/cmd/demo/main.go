package main

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"log/slog"
	"medai/internal/cintegration"
	"medai/internal/d2audit"
	"medai/internal/d3group"
	"medai/internal/d4coding"
	"net"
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
	integration := cintegration.Server{Audit: a, Group: g, Hierarchy: registry, Facts: facts}
	if dsn := os.Getenv("DEMO_HIERARCHY_DSN"); dsn != "" {
		host, _, err := net.SplitHostPort(address)
		if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
			fail(fmt.Errorf("hierarchy demo requires loopback"))
		}
		db, err := sql.Open("postgres", dsn)
		if err != nil {
			fail(err)
		}
		defer db.Close()
		if err = db.Ping(); err != nil {
			fail(err)
		}
		integration.HierarchyGovernance = cintegration.HierarchyGovernanceHTTP(&d3group.PGHierarchyRegistry{DB: db}, func(r *http.Request) (d2audit.Actor, bool) {
			role := r.Header.Get("X-Demo-Role")
			return d2audit.Actor{ID: role, Scope: "demo", Supervisor: role == "reviewer"}, role == "author" || role == "reviewer"
		})
	}
	if dsn := os.Getenv("DEMO_WORKORDER_DSN"); dsn != "" {
		host, _, err := net.SplitHostPort(address)
		if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
			fail(fmt.Errorf("workorder demo requires loopback"))
		}
		db, err := sql.Open("postgres", dsn)
		if err != nil {
			fail(err)
		}
		defer db.Close()
		if err = db.Ping(); err != nil {
			fail(err)
		}
		repo := &d2audit.PGWorkRepository{DB: db}
		resolver := func(*http.Request) (d2audit.Actor, bool) {
			return d2audit.Actor{ID: "demo-reviewer", Scope: "demo"}, true
		}
		integration.Workorders = cintegration.WorkorderHTTP(a, repo, resolver)
		integration.Appeal = cintegration.AppealHTTP(a, repo, resolver, cintegration.SyntheticAppealDraft)
	}
	if bin := os.Getenv("DEMO_CLICKHOUSE_BIN"); bin != "" {
		path := os.Getenv("DEMO_CLICKHOUSE_PATH")
		host, _, err := net.SplitHostPort(address)
		if path == "" || err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
			fail(fmt.Errorf("ClickHouse demo requires local path and loopback"))
		}
		integration.ClickHouse = &cintegration.ClickHouseReader{Binary: bin, Path: path, QueryDir: "clickhouse"}
	}
	if os.Getenv("DEMO_CODING_MOCK") == "1" {
		host, _, err := net.SplitHostPort(address)
		if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
			fail(fmt.Errorf("synthetic mock requires a loopback address"))
		}
		// Synthetic-only isolated local demo; no production authentication.
		integration.Coding = d4coding.NewCodingProxy(nil)
		integration.CodingSuggest = d4coding.SyntheticSuggestion
		integration.CodingPrincipal = func(_ *http.Request) (d4coding.Principal, bool) {
			return d4coding.Principal{Tenant: "demo", Actor: "demo-reviewer"}, true
		}
	}
	s := &http.Server{Addr: address, Handler: integration.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}
	fail(s.ListenAndServe())
}
func fail(e error) { slog.Error("demo stopped", "err", e); os.Exit(1) }
