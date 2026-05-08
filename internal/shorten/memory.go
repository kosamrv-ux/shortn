package shorten

import (
	"sort"
	"sync"
	"time"
)

// MemoryStore is an in-memory Store implementation. It is handy for tests and
// for running the service without a database.
type MemoryStore struct {
	mu     sync.RWMutex
	byCode map[string]*Link
	nextID uint
}

// NewMemoryStore returns an empty in-memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{byCode: make(map[string]*Link)}
}

func (m *MemoryStore) Create(link *Link) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.byCode[link.Code]; exists {
		return ErrCodeTaken
	}
	m.nextID++
	link.ID = m.nextID
	link.CreatedAt = time.Now()
	// store a copy so callers can't mutate our state by reference
	clone := *link
	m.byCode[link.Code] = &clone
	return nil
}

func (m *MemoryStore) GetByCode(code string) (*Link, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	link, ok := m.byCode[code]
	if !ok {
		return nil, ErrNotFound
	}
	clone := *link
	return &clone, nil
}

func (m *MemoryStore) IncrementVisits(code string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	link, ok := m.byCode[code]
	if !ok {
		return ErrNotFound
	}
	link.Visits++
	return nil
}

func (m *MemoryStore) List(limit, offset int) ([]Link, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	links := make([]Link, 0, len(m.byCode))
	for _, l := range m.byCode {
		links = append(links, *l)
	}
	// newest first
	sort.Slice(links, func(i, j int) bool { return links[i].ID > links[j].ID })
	if offset >= len(links) {
		return []Link{}, nil
	}
	end := offset + limit
	if end > len(links) {
		end = len(links)
	}
	return links[offset:end], nil
}

func (m *MemoryStore) Delete(code string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.byCode[code]; !ok {
		return ErrNotFound
	}
	delete(m.byCode, code)
	return nil
}
