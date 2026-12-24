package testserver

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed public/*
var publicFS embed.FS

// PublicFS returns an http.FileSystem containing the embedded public test files.
func PublicFS() (http.FileSystem, error) {
	sub, err := fs.Sub(publicFS, "public")
	if err != nil {
		return nil, err
	}
	return http.FS(sub), nil
}
