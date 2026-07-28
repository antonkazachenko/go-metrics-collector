package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_updateHandler(t *testing.T) {
	type Tester struct {
		method     string
		textType   string
		metricType string
	}

	tests := []struct {
		name   string
		want   int
		tester Tester
	}{
		// Non Post
		{
			name:   "Non POST request",
			want:   http.StatusMethodNotAllowed,
			tester: Tester{method: "GET", textType: "text/plain", metricType: "counter"},
		},
		// Wrong text type
		{
			name:   "Wrong text type",
			want:   http.StatusUnsupportedMediaType,
			tester: Tester{method: "POST", textType: "application/json", metricType: "counter"},
		},
		// Missing metric type
		{
			name:   "Missing metric type",
			want:   http.StatusTemporaryRedirect,
			tester: Tester{method: "POST", textType: "text/plain", metricType: ""},
		},
		// Invalid metric type
		{
			name:   "Invalid metric type",
			want:   http.StatusBadRequest,
			tester: Tester{method: "POST", textType: "text/plain", metricType: "invalid"},
		},
		// Correct request
		{
			name:   "Correct Request",
			want:   http.StatusOK,
			tester: Tester{method: "POST", textType: "text/plain", metricType: "gauge"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := setMux()
			recorder := httptest.NewRecorder()
			target := fmt.Sprintf("http://localhost:8080/update/%s/RandomValue/44", tt.tester.metricType)
			log.Printf("http://localhost:8080/update/%s/RandomValue/44", tt.tester.metricType)
			request := httptest.NewRequest(tt.tester.method, target, nil)
			request.Header.Add("Content-Type", tt.tester.textType)
			router.ServeHTTP(recorder, request)
			assert.Equal(t, tt.want, recorder.Code)
		})
	}
}
