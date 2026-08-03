package main

import "flag"

var flagRunAddr string
var reportInterval int
var pollInterval int

func parseFlags() {
	flag.StringVar(&flagRunAddr, "a", "localhost:8080", "address and port to run server")
	flag.IntVar(&reportInterval, "r", 10, "address and port to run server")
	flag.IntVar(&pollInterval, "p", 2, "address and port to run server")
	flag.Parse()
}
