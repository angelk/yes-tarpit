package main

import (
	"log"
	"os"
	"time"

	tarpit "github.com/angelk/yes-tarpit"
	"github.com/angelk/yes-tarpit/testserver"
	"github.com/gin-gonic/gin"
)

func main() {
	fsys, err := testserver.PublicFS()
	if err != nil {
		log.Fatal(err)
	}

	delay := 3 * time.Second
	r := gin.Default()
	r.Use(tarpit.GinMiddleware(tarpit.WithDelay(delay)))
	r.NoRoute(tarpit.GinMiddleware(tarpit.WithDelay(delay)))
	r.StaticFS("/", fsys)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("gin testserver listening on %s (tarpit delay: %s)", addr, delay)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
