package repository

import (
	"maps"
	"sync"
)

type MemStorage struct {
	gauge   map[string]float64
	counter map[string]int64
	mu      sync.RWMutex
}

func NewMemStorage() *MemStorage {
	return &MemStorage{
		gauge:   make(map[string]float64),
		counter: make(map[string]int64),
	}
}

func (m *MemStorage) UpdateGauge(name string, value float64) {
	m.mu.Lock()
	m.gauge[name] = value
	m.mu.Unlock()
}

func (m *MemStorage) UpdateCounter(name string, value int64) {
	m.mu.Lock()
	m.counter[name] += value
	m.mu.Unlock()
}

func (m *MemStorage) GetGauge(name string) (float64, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	val, ok := m.gauge[name]
	return val, ok
}

func (m *MemStorage) GetCounter(name string) (int64, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	val, ok := m.counter[name]
	return val, ok
}

func (m *MemStorage) GetAll() (map[string]float64, map[string]int64) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return maps.Clone(m.gauge), maps.Clone(m.counter)
}
