package handler

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Storage interface {
	UpdateGauge(name string, value float64)
	UpdateCounter(name string, value int64)
	GetGauge(name string) (float64, bool)
	GetCounter(name string) (int64, bool)
	GetAll() (map[string]float64, map[string]int64)
}

type PageData struct {
	Gauges   map[string]float64
	Counters map[string]int64
}

func GetMetricHandler(s Storage) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		metricType := chi.URLParam(r, "metricType")
		metricName := chi.URLParam(r, "metricName")
		if metricType == "gauge" {
			gauge, ok := s.GetGauge(metricName)
			if !ok {
				http.Error(rw, "Metric type does not exist", http.StatusNotFound)
				return
			}

			_, err := io.WriteString(rw, fmt.Sprintf("%s", strconv.FormatFloat(gauge, 'f', -1, 64)))
			if err != nil {
				http.Error(rw, "Error writing the response", http.StatusInternalServerError)
			}

		} else if metricType == "counter" {
			counter, ok := s.GetCounter(metricName)
			if !ok {
				http.Error(rw, "Metric type does not exist", http.StatusNotFound)
				return
			}

			_, err := io.WriteString(rw, fmt.Sprintf("%d", counter))
			if err != nil {
				http.Error(rw, "Error writing the response", http.StatusInternalServerError)
			}

		} else {
			http.Error(rw, "Metric type does not exist", http.StatusNotFound)
		}
	}
}

func UpdateHandler(s Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Only POST requests are allowed!", http.StatusMethodNotAllowed)
			return
		}

		//if r.Header.Get("Content-Type") != `text/plain` {
		//	http.Error(w, "Only text/plain requests are allowed!", http.StatusUnsupportedMediaType)
		//	return
		//}

		metricType := chi.URLParam(r, "metricType")
		if metricType == "" {
			http.Error(w, "MetricType is required!", http.StatusNotFound)
			return
		} else if metricType != "gauge" && metricType != "counter" {
			http.Error(w, "MetricType is invalid!", http.StatusBadRequest)
			return
		}

		metricName := chi.URLParam(r, "metricName")

		if metricName == "" {
			http.Error(w, "Metric name can't be empty", http.StatusNotFound)
			return
		}

		if metricType == "gauge" {
			metricValueString := chi.URLParam(r, "metricValue")
			metricValue, err := strconv.ParseFloat(metricValueString, 64)
			if err != nil {
				http.Error(w, "Error converting the value to float64", http.StatusBadRequest)
				return
			}
			s.UpdateGauge(metricName, metricValue)
		} else if metricType == "counter" {
			metricValueString := chi.URLParam(r, "metricValue")
			metricValue, err := strconv.ParseInt(metricValueString, 10, 64)
			if err != nil {
				http.Error(w, "Error converting the value to int64", http.StatusBadRequest)
				return
			}
			s.UpdateCounter(metricName, metricValue)
		}
		w.WriteHeader(http.StatusOK)
	}
}

func GetAllHandler(s Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		gaugeMap, counterMap := s.GetAll()

		tmpl, err := template.ParseFiles("web/templates/index.html")

		if err != nil {
			http.Error(w, "Error reading HTML template", http.StatusInternalServerError)
			return
		}

		err = tmpl.Execute(w, PageData{Gauges: gaugeMap, Counters: counterMap})
		if err != nil {
			http.Error(w, "Error generating HTML template", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}
