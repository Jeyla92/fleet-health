package devices

import (
	"errors"
	"sort"
	"sync"
)

var ErrNotFound = errors.New("device not found")

type Store struct {
	mu      sync.RWMutex
	devices map[string]Device
	events  map[string][]Event
}

func NewStore() *Store {
	return &Store{
		devices: make(map[string]Device),
		events:  make(map[string][]Event),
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

func (s *Store) List() []Device {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Device, 0, len(s.devices))
	for _, d := range s.devices {
		result = append(result, d)
	}

	sort.Slice(result, func(i, j int) bool {
		return urgency(result[i].Status) > urgency(result[j].Status)
	})
	return result

}

func urgency(status Status) int {
	switch status {
	case StatusOffline:
		return 2
	case StatusWarning:
		return 1
	}
	return 0
}

func (s *Store) AddEvent(e Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events[e.DeviceID] = append(s.events[e.DeviceID], e)
}
func (s *Store) Events(id string) ([]Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.devices[id]; !ok {
		return nil, ErrNotFound
	}

	result := make([]Event, 0, len(s.events[id]))
	for _, e := range s.events[id] {
		result = append(result, e)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Time.After(result[j].Time)
	})
	return result, nil
}
