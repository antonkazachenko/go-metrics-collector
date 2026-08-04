package main

import (
	"net/http"

	"github.com/antonkazachenko/go-metrics-collector/internal/handler"
	"github.com/antonkazachenko/go-metrics-collector/internal/repository"
	"github.com/go-chi/chi/v5"
)

func main() {
	err := parseFlags()
	if err != nil {
		panic(err)
	}

	if err := run(); err != nil {
		panic(err)
	}

}

func run() error {
	r := setMux()

	return http.ListenAndServe(flagRunAddr, r)
}

func setMux() *chi.Mux {
	m := repository.NewMemStorage()

	r := chi.NewRouter()

	r.Get("/", handler.GetAllHandler(m))
	r.Get("/value/{metricType}/{metricName}", handler.GetMetricHandler(m))
	r.Post("/update/{metricType}/{metricName}/{metricValue}", handler.UpdateHandler(m))

	return r
}
