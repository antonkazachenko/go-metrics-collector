package main

import "flag"

var flagRunAddr string
var reportInterval string
var pollInterval string

func parseFlags() {
	flag.StringVar(&flagRunAddr, "a", "localhost:8080", "address and port to run server")
	flag.StringVar(&reportInterval, "r", "10", "address and port to run server")
	flag.StringVar(&pollInterval, "p", "2", "address and port to run server")
	flag.Parse()
}
