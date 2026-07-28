package main

import (
	"net/http"
)

func main() {
	mux := setMux()

	err := http.ListenAndServe(`:8080`, mux)
	if err != nil {
		panic(err)
	}
}

func setMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc(`/update/{metricType}/{metricName}/{metricValue}`, updateHandler)

	return mux
}

func updateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST requests are allowed!", http.StatusMethodNotAllowed)
		return
	}

	if r.Header.Get("Content-Type") != `text/plain` {
		http.Error(w, "Only text/plain requests are allowed!", http.StatusUnsupportedMediaType)
		return
	}

	metricType := r.PathValue("metricType")
	if metricType == "" {
		http.Error(w, "MetricType is required!", http.StatusNotFound)
		return
	} else if metricType != "gauge" && metricType != "counter" {
		http.Error(w, "MetricType is invalid!", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}
