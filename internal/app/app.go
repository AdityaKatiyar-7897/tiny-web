package app

import (
	"fmt"

	"TINY_WEB/internal/config"
	"TINY_WEB/internal/httpserver"
)

func Run(cfg config.Config) error {

	fmt.Println("TinyWeb")
	fmt.Println("Listening on", cfg.HTTPAddr)

	server := httpserver.New(cfg.HTTPAddr)

	return server.Start()
}
