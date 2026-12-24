package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	tarpit "github.com/angelk/yes-tarpit"
)

//go:embed public/*
var publicFS embed.FS

func main() {
	sub, err := fs.Sub(publicFS, "public")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(sub)))

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	delay := 3 * time.Second
	log.Printf("listening on %s (tarpit delay: %s)", addr, delay)
	if err := http.ListenAndServe(addr, tarpit.HTTPMiddleware(tarpit.WithDelay(delay))(mux)); err != nil {
		log.Fatal(err)
	}
}
