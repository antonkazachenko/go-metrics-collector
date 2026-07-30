package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCollectGauges(t *testing.T) {
	tests := []struct {
		name string
		a    *Agent
	}{
		{
			name: "All metrics are collected correctly",
			a:    &Agent{gauges: make(StatMap)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			CollectGauges(tt.a)
			assert.Contains(t, tt.a.gauges, Alloc)
			assert.Contains(t, tt.a.gauges, BuckHashSys)
			assert.Contains(t, tt.a.gauges, Frees)
			assert.Contains(t, tt.a.gauges, GCCPUFraction)
			assert.Contains(t, tt.a.gauges, HeapAlloc)
			assert.Contains(t, tt.a.gauges, GCSys)
			assert.Contains(t, tt.a.gauges, HeapIdle)
			assert.Contains(t, tt.a.gauges, HeapObjects)
			assert.Contains(t, tt.a.gauges, HeapReleased)
			assert.Contains(t, tt.a.gauges, HeapSys)
			assert.Contains(t, tt.a.gauges, LastGC)
			assert.Contains(t, tt.a.gauges, Lookups)
			assert.Contains(t, tt.a.gauges, MCacheInuse)
			assert.Contains(t, tt.a.gauges, MCacheSys)
			assert.Contains(t, tt.a.gauges, MSpanInuse)
			assert.Contains(t, tt.a.gauges, Mallocs)
			assert.Contains(t, tt.a.gauges, NextGC)
			assert.Contains(t, tt.a.gauges, NumForcedGC)
			assert.Contains(t, tt.a.gauges, NumGC)
			assert.Contains(t, tt.a.gauges, OtherSys)
			assert.Contains(t, tt.a.gauges, PauseTotalNs)
			assert.Contains(t, tt.a.gauges, StackInuse)
			assert.Contains(t, tt.a.gauges, StackSys)
			assert.Contains(t, tt.a.gauges, Sys)
			assert.Contains(t, tt.a.gauges, TotalAlloc)
			assert.Contains(t, tt.a.gauges, RandomValue)
			assert.Equal(t, tt.a.counter, int64(1))
			CollectGauges(tt.a)
			assert.Equal(t, tt.a.counter, int64(2))
		})
	}
}

func TestReportMetrics(t *testing.T) {
	type args struct {
		a *Agent
	}
	tests := []struct {
		name    string
		args    args
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wantErr(t, ReportMetrics(tt.args.a), fmt.Sprintf("ReportMetrics(%v)", tt.args.a))
		})
	}
}
