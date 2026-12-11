// Read-only loopback public catalogue; not a clinical or settlement API.
package main

import (
	"flag"
	"log"
	"medai/internal/d3group/regional"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"
)

func main() {
	file := flag.String("config", "config/regional-reference-v023.json", "compiled public regional measures")
	port := flag.Int("port", 18090, "loopback port")
	flag.Parse()
	if *port < 1 || *port > 65535 {
		log.Fatal("invalid port")
	}
	f, e := os.Open(*file)
	if e != nil {
		log.Fatal(e)
	}
	c, e := regional.Load(f)
	f.Close()
	if e != nil {
		log.Fatal(e)
	}
	srv := &http.Server{Addr: net.JoinHostPort("127.0.0.1", strconv.Itoa(*port)), Handler: regional.Handler(c), ReadHeaderTimeout: 3 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
