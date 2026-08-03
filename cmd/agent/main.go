package main

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"net/http"
	"runtime"
	"strconv"
	"sync"
	"time"
)

type MetricName string

const (
	Alloc         MetricName = "Alloc"
	BuckHashSys   MetricName = "BuckHashSys"
	Frees         MetricName = "Frees"
	GCCPUFraction MetricName = "GCCPUFraction"
	GCSys         MetricName = "GCSys"
	HeapAlloc     MetricName = "HeapAlloc"
	HeapIdle      MetricName = "HeapIdle"
	HeapInuse     MetricName = "HeapInuse"
	HeapObjects   MetricName = "HeapObjects"
	HeapReleased  MetricName = "HeapReleased"
	HeapSys       MetricName = "HeapSys"
	LastGC        MetricName = "LastGC"
	Lookups       MetricName = "Lookups"
	MCacheInuse   MetricName = "MCacheInuse"
	MCacheSys     MetricName = "MCacheSys"
	MSpanInuse    MetricName = "MSpanInuse"
	Mallocs       MetricName = "Mallocs"
	NextGC        MetricName = "NextGC"
	NumForcedGC   MetricName = "NumForcedGC"
	NumGC         MetricName = "NumGC"
	OtherSys      MetricName = "OtherSys"
	PauseTotalNs  MetricName = "PauseTotalNs"
	StackInuse    MetricName = "StackInuse"
	StackSys      MetricName = "StackSys"
	Sys           MetricName = "Sys"
	TotalAlloc    MetricName = "TotalAlloc"
	PollCount     MetricName = "PollCount"
	RandomValue   MetricName = "RandomValue"
)

type StatMap map[MetricName]float64

type Agent struct {
	mu      sync.Mutex
	gauges  StatMap
	counter int64
	baseURL string
}

func main() {
	parseFlags()

	if err := run(); err != nil {
		panic(err)
	}

}

func run() error {
	var a = &Agent{gauges: make(StatMap), baseURL: "http://localhost:8080"}

	// Collect Metrics every two seconds
	go CollectRoutine(a)

	// Convert flags
	reportIntervalInt, err := strconv.Atoi(reportInterval)

	if err != nil {
		fmt.Println("Error message: " + err.Error())
		reportIntervalInt = 10
	}

	// Report Metrics every ten seconds
	tickerReporter := time.NewTicker(time.Duration(reportIntervalInt) * time.Second)
	defer tickerReporter.Stop()
	for range tickerReporter.C {
		err := ReportMetrics(a)
		if err != nil {
			fmt.Println("Error message: " + err.Error())
			return err
		}
	}

	return nil
}

func CollectRoutine(a *Agent) {
	pollIntervalInt, err := strconv.Atoi(pollInterval)

	if err != nil {
		fmt.Println("Error message: " + err.Error())
		pollIntervalInt = 2
	}

	ticker := time.NewTicker(time.Duration(pollIntervalInt) * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		CollectGauges(a)
	}
}

func CollectGauges(a *Agent) {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	a.mu.Lock()
	a.gauges[Alloc] = float64(ms.Alloc)
	a.gauges[BuckHashSys] = float64(ms.BuckHashSys)
	a.gauges[Frees] = float64(ms.Frees)
	a.gauges[GCCPUFraction] = float64(ms.GCCPUFraction)
	a.gauges[GCSys] = float64(ms.GCSys)
	a.gauges[HeapAlloc] = float64(ms.HeapAlloc)
	a.gauges[HeapIdle] = float64(ms.HeapIdle)
	a.gauges[HeapInuse] = float64(ms.HeapInuse)
	a.gauges[HeapObjects] = float64(ms.HeapObjects)
	a.gauges[HeapReleased] = float64(ms.HeapReleased)
	a.gauges[HeapSys] = float64(ms.HeapSys)
	a.gauges[LastGC] = float64(ms.LastGC)
	a.gauges[Lookups] = float64(ms.Lookups)
	a.gauges[MCacheInuse] = float64(ms.MCacheInuse)
	a.gauges[MCacheSys] = float64(ms.MCacheSys)
	a.gauges[MSpanInuse] = float64(ms.MSpanInuse)
	a.gauges[Mallocs] = float64(ms.Mallocs)
	a.gauges[NextGC] = float64(ms.NextGC)
	a.gauges[NumForcedGC] = float64(ms.NumForcedGC)
	a.gauges[NumGC] = float64(ms.NumGC)
	a.gauges[OtherSys] = float64(ms.OtherSys)
	a.gauges[PauseTotalNs] = float64(ms.PauseTotalNs)
	a.gauges[StackInuse] = float64(ms.StackInuse)
	a.gauges[StackSys] = float64(ms.StackSys)
	a.gauges[Sys] = float64(ms.Sys)
	a.gauges[TotalAlloc] = float64(ms.TotalAlloc)
	a.gauges[RandomValue] = rand.Float64()
	a.counter++
	a.mu.Unlock()
}

func ReportMetrics(a *Agent) error {
	var c = &http.Client{
		Timeout: 10 * time.Second,
	}

	a.mu.Lock()
	copyGauge := maps.Clone(a.gauges)
	copyCounter := a.counter
	copyBaseUrl := a.baseURL
	a.mu.Unlock()

	// for gauges
	for name, value := range copyGauge {
		linkGauge := fmt.Sprintf("%s/update/gauge/%s/%s",
			copyBaseUrl, name, strconv.FormatFloat(value, 'f', -1, 64))

		respGauge, err := c.Post(linkGauge, "text/plain", nil)
		if err != nil {
			return err
		}

		err = respGauge.Body.Close()
		if err != nil {
			return err
		}

		if respGauge.StatusCode != 200 {
			return fmt.Errorf("erroneous code %d", respGauge.StatusCode)
		}
	}

	// for counters
	linkCounter := fmt.Sprintf("%s/update/counter/PollCount/%d", copyBaseUrl, copyCounter)
	respCounter, err := c.Post(linkCounter, "text/plain", nil)

	if err != nil {
		return err
	}

	defer respCounter.Body.Close()

	if respCounter.StatusCode != 200 {
		return fmt.Errorf("erroneous code %d", respCounter.StatusCode)
	}

	return nil
}
