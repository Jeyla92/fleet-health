package devices

import (
	"errors"
	"testing"
)

func TestGetReturnDevice(t *testing.T) {
	s := NewStore()
	s.Add(Device{ID: "cam-01", Name: "Entrance camera"})

	d, err := s.Get("cam-01")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if d.Name != "Entrance camera" {
		t.Errorf("expected name %q, got %q", "Entrance camera", d.Name)
	}
}

func TestGetUnknownDevice(t *testing.T) {
	s := NewStore()

	_, err := s.Get("cam-99")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
