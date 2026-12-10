package cintegration

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// ClickHouseReader is a local classroom adapter for an isolated persisted
// ClickHouse 24.8 database. No SQL is accepted from clients.
type ClickHouseReader struct {
	Binary, Path, QueryDir string
	mu                     sync.Mutex
}

func (c *ClickHouseReader) read(ctx context.Context, query, region, version, dept string) ([]map[string]any, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	args := []string{"local", "--path", c.Path, "--max_threads", "2", "--background_pool_size", "16", "--background_schedule_pool_size", "4",
		"--param_region=" + region, "--param_version=" + version, "--param_dept=" + dept, "--queries-file", filepath.Join(c.QueryDir, query)}
	raw, err := exec.CommandContext(ctx, c.Binary, args...).Output()
	if err != nil {
		return nil, fmt.Errorf("clickhouse query unavailable: %w", err)
	}
	rows := []map[string]any{}
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	for scanner.Scan() {
		var row map[string]any
		dec := json.NewDecoder(bytes.NewReader(scanner.Bytes()))
		dec.UseNumber()
		if err := dec.Decode(&row); err != nil {
			return nil, err
		}
		if row["validation"] != json.Number("0") {
			return nil, fmt.Errorf("invalid fact partition")
		}
		delete(row, "validation")
		rows = append(rows, row)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return rows, nil
}
func (c *ClickHouseReader) Aggregate(ctx context.Context, region, version, dept string) (map[string]any, error) {
	rows, err := c.read(ctx, "aggregate.sql", region, version, dept)
	if err != nil {
		return nil, err
	}
	if len(rows) != 1 {
		return nil, fmt.Errorf("expected one aggregate")
	}
	a := rows[0]
	a["source"] = "clickhouse-local-24.8"
	a["synthetic"] = true
	a["region"] = region
	a["version"] = version
	return a, nil
}
