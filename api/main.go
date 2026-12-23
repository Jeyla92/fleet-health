package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/Jeyla92/fleet-health/api/internal/devices"
)

func main() {
	store := devices.NewStore()

	store.Add(devices.Device{ID: "cam-01", Name: "Entrance camera", Status: devices.StatusOK, LastSeen: time.Now()})
	store.Add(devices.Device{ID: "cam-03", Name: "Loading dock camera", Status: devices.StatusOffline})
	store.Add(devices.Device{ID: "srv-01", Name: "Recording server A", Status: devices.StatusWarning})

	d, err := store.Get("cam-01")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Found:", d.Name, "-", d.Status)

	_, err = store.Get("cam-99")
	if errors.Is(err, devices.ErrNotFound) {
		fmt.Println("cam-99 does not exist")
	}

	fmt.Println("--- All devices ---")
	for _, d := range store.List() {
		fmt.Println(d.Status, d.Name)
	}
}
