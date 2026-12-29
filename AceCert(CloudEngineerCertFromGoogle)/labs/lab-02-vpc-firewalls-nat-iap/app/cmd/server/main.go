package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"ace-labs/lab-02-vpc-firewalls-nat-iap/app/server"
)

func main() {
	host := flag.String("host", "0.0.0.0", "Listen host")
	port := flag.Int("port", 8080, "Listen TCP port")
	flag.Parse()

	srv := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", *host, *port),
		Handler:           server.NewHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
