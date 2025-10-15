package main

import (
	"log"

	"go-hello/internal/config"
	"go-hello/internal/database"
	"go-hello/internal/router"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DSN)
	if err != nil { log.Fatal(err) }

	r := router.New(db)
	addr := ":" + cfg.Port
	log.Printf("server listening on %s", addr)
	if err := r.Run(addr); err != nil { log.Fatal(err) }
}
