// CLI for a course-only national configuration reference; isolated from
// settlement and the existing synthetic group HTTP routes.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"medai/internal/d3group/official"
	"os"
)

func main() {
	file := flag.String("config", "config/nhsa-reference-v3.json", "verified reference file")
	mode := flag.String("mode", "DRG", "DRG or DIP")
	op := flag.String("operation", "", "exact primary-operation code")
	flag.Parse()
	raw, err := os.ReadFile(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	p, err := official.Load(raw)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err = enc.Encode(p.Reference(*mode, *op)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
