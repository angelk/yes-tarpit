package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"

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

	log.Printf("listening on %s (tarpit delay: %s)", addr, tarpit.DefaultDelay)
	if err := http.ListenAndServe(addr, tarpit.HTTPMiddleware()(mux)); err != nil {
		log.Fatal(err)
	}
}
