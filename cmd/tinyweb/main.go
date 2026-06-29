package main

import (
	"log"

	"TINY_WEB/internal/app"
	"TINY_WEB/internal/config"
)

func main() {
	cfg := config.Load()

	if err := app.Run(cfg); err != nil {
		log.Fatal(err)
	}
}
