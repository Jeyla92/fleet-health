package devices

import (
	"errors"
	"sync"
)

var ErrNotFound = errors.New("device not found")

type Store struct {
	mu      sync.RWMutex
	devices map[string]Device
}

func NewStore() *Store {
	return &Store{
		devices: make(map[string]Device),
	}
}

func (s *Store) Add(d Device) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.devices[d.ID] = d
}

func (s *Store) Get(id string) (Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.devices[id]
	if !ok {
		return Device{}, ErrNotFound
	}
	return d, nil
}
