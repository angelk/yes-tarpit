package main

import (
	"log"
	"net/http"
	"os"
	"time"

	tarpit "github.com/angelk/yes-tarpit"
	"github.com/angelk/yes-tarpit/testserver"
)

func main() {
	fsys, err := testserver.PublicFS()
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(fsys))

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	delay := 3 * time.Second
	log.Printf("net/http testserver listening on %s (tarpit delay: %s)", addr, delay)
	if err := http.ListenAndServe(addr, tarpit.HTTPMiddleware(tarpit.WithDelay(delay))(mux)); err != nil {
		log.Fatal(err)
	}
}
