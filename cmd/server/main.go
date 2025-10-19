package main

import (
	"log"

	"go-rest-api/internal/app"
	"go-rest-api/internal/config"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	a := app.New(cfg)
	a.Run()
}
