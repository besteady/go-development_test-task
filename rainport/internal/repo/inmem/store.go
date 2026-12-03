package inmem

import (
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"rainport/internal/domain"
)

type Store struct {
	mu        sync.RWMutex
	reports   map[string]domain.Report
	usedNames map[string]struct{}
}

func NewStore() *Store {
	return &Store{
		reports:   make(map[string]domain.Report),
		usedNames: make(map[string]struct{}),
	}
}

func (s *Store) Create(name string, userID uuid.UUID, latitude, longitude float64, at time.Time) (domain.Report, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, used := s.usedNames[name]; used {
		return domain.Report{}, false
	}

	report := domain.Report{
		Name:       name,
		UserID:     userID,
		Latitude:   latitude,
		Longitude:  longitude,
		CreateTime: at.UTC(),
	}
	s.usedNames[name] = struct{}{}
	s.reports[name] = report
	return report, true
}

func (s *Store) Get(name string) (domain.Report, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	report, exists := s.reports[name]
	return report, exists
}

func (s *Store) Delete(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.reports[name]
	delete(s.reports, name)
	return exists
}

func (s *Store) All() []domain.Report {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return slices.Collect(maps.Values(s.reports))
}
