package cache

import (
	"strings"
	"sync"
	"time"
)

// Store defines a minimal cache interface so the in-memory TTL store can be
// swapped for Redis or another distributed backend later without changing callers.
type Store interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{}, ttl time.Duration)
	Delete(key string)
	InvalidatePrefix(prefix string)
}

type entry struct {
	value     interface{}
	expiresAt time.Time
}

// MemoryStore is a thread-safe in-memory TTL cache.
type MemoryStore struct {
	mu    sync.RWMutex
	items map[string]entry
}

// NewMemoryStore creates an initialized MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		items: make(map[string]entry),
	}
}

var (
	defaultOnce  sync.Once
	defaultStore Store
)

// Default returns the shared process-wide cache store.
func Default() Store {
	defaultOnce.Do(func() {
		defaultStore = NewMemoryStore()
	})
	return defaultStore
}

func (m *MemoryStore) Get(key string) (interface{}, bool) {
	m.mu.RLock()
	item, ok := m.items[key]
	m.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if time.Now().After(item.expiresAt) {
		m.Delete(key)
		return nil, false
	}
	return item.value, true
}

func (m *MemoryStore) Set(key string, value interface{}, ttl time.Duration) {
	if ttl <= 0 {
		return
	}
	m.mu.Lock()
	m.items[key] = entry{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	}
	m.mu.Unlock()
}

func (m *MemoryStore) Delete(key string) {
	m.mu.Lock()
	delete(m.items, key)
	m.mu.Unlock()
}

func (m *MemoryStore) InvalidatePrefix(prefix string) {
	m.mu.Lock()
	for k := range m.items {
		if strings.HasPrefix(k, prefix) {
			delete(m.items, k)
		}
	}
	m.mu.Unlock()
}
