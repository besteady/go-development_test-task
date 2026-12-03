package main

import (
	"cmp"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"rainport/internal/handlers"
	"rainport/internal/repo/inmem"
)

func main() {
	addr := cmp.Or(os.Getenv("RAINPORT_ADDR"), ":8080")
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Handler:           handlers.New(inmem.NewStore(), time.Now),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Listening on %s", listener.Addr())
	log.Fatal(server.Serve(listener))
}
