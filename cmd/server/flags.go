package main

import (
	"flag"

	"github.com/caarlos0/env/v6"
)

var flagRunAddr string

type Config struct {
	Address string `env:"ADDRESS"`
}

func parseFlags() error {
	var cfg Config
	flag.StringVar(&flagRunAddr, "a", "localhost:8080", "address and port to run server")
	flag.Parse()

	err := env.Parse(&cfg)
	if err != nil {
		return err
	}

	if cfg.Address != "" {
		flagRunAddr = cfg.Address
	}

	return nil
}
