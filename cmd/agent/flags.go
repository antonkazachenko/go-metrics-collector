package main

import (
	"flag"
	"fmt"

	"github.com/caarlos0/env/v6"
)

var flagRunAddr string
var reportInterval int
var pollInterval int

type Config struct {
	Address        string `env:"ADDRESS"`
	ReportInterval int    `env:"REPORT_INTERVAL"`
	PollInterval   int    `env:"POLL_INTERVAL"`
}

func parseFlags() error {
	var cfg Config
	flag.StringVar(&flagRunAddr, "a", "localhost:8080", "address and port to run server")
	flag.IntVar(&reportInterval, "r", 10, "report interval in seconds")
	flag.IntVar(&pollInterval, "p", 2, "poll interval in seconds")
	flag.Parse()

	err := env.Parse(&cfg)
	if err != nil {
		return err
	}

	if cfg.Address != "" {
		flagRunAddr = cfg.Address
	}

	if cfg.PollInterval != 0 {
		pollInterval = cfg.PollInterval
	}

	if cfg.ReportInterval != 0 {
		reportInterval = cfg.ReportInterval
	}

	fmt.Printf("%s", flagRunAddr)

	return nil
}
