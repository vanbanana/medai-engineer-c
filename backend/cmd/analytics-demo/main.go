package main

import (
	"encoding/json"
	"log"
	"medai/internal/d3group"
	"os"
)

func main() {
	f := &d3group.Facts{}
	for _, x := range []d3group.Fact{{ID: "a", Dept: "X", Group: "A", Region: "demo", Version: "v1", WeightMilli: 1200, Days: 4, Cost: 1000, BaseDays: 4, BaseCost: 1000}, {ID: "b", Dept: "Y", Group: "A", Region: "demo", Version: "v1", WeightMilli: 1200, Days: 6, Cost: 2000, BaseDays: 4, BaseCost: 1000}, {ID: "c", Dept: "X", Group: "B", Region: "demo", Version: "v1", WeightMilli: 2400, Days: 10, Cost: 10000, BaseDays: 20, BaseCost: 20000}} {
		if err := f.Add(x); err != nil {
			log.Fatal(err)
		}
	}
	out := map[string]d3group.Aggregate{}
	for _, dept := range []string{"", "X", "Y"} {
		a, err := f.Aggregate("demo", "v1", dept)
		if err != nil {
			log.Fatal(err)
		}
		out[dept] = a
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		log.Fatal(err)
	}
}
