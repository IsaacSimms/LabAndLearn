package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"ace-labs/lab-03-compute-mig-lb-failover/app/statusserver"
)

func main() {
	host := flag.String("host", "0.0.0.0", "Listen host")
	port := flag.Int("port", 8080, "Listen TCP port")
	flag.Parse()

	srv := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", *host, *port),
		Handler:           statusserver.NewHandler(nil),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
