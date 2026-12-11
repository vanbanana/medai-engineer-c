// Local-only national workbook catalog, intentionally separate from shared
// clinical APIs and synthetic settlement routes.
package main

import (
	"flag"
	"fmt"
	"log"
	"medai/internal/d3group/catalog"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"
)

func main() {
	file := flag.String("config", "config/nhsa-catalog-v3.json.gz", "source catalog")
	port := flag.Int("port", 18089, "loopback port")
	flag.Parse()
	if *port < 1 || *port > 65535 {
		log.Fatal("invalid port")
	}
	f, e := os.Open(*file)
	if e != nil {
		log.Fatal(e)
	}
	c, e := catalog.Load(f)
	f.Close()
	if e != nil {
		log.Fatal(e)
	}
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(*port))
	fmt.Println("Read-only configuration catalog: http://" + addr + "/catalog")
	srv := &http.Server{Addr: addr, Handler: catalog.Handler(c), ReadHeaderTimeout: 3 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
