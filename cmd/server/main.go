package main

import (
	"net/http"

	"github.com/antonkazachenko/go-metrics-collector/internal/handler"
	"github.com/antonkazachenko/go-metrics-collector/internal/repository"
	"github.com/go-chi/chi/v5"
)

func main() {
	parseFlags()

	if err := run(); err != nil {
		panic(err)
	}

}

func run() error {
	r := chi.NewRouter()
	m := repository.NewMemStorage()

	r.Get("/", handler.GetAllHandler(m))
	r.Get("/value/{metricType}/{metricName}", handler.GetMetricHandler(m))
	r.Post("/update/{metricType}/{metricName}/{metricValue}", handler.UpdateHandler(m))
	return http.ListenAndServe(flagRunAddr, r)
}
