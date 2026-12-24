package main

import (
	"fmt"

	"github.com/Jeyla92/fleet-health/api/internal/devices"
)

func main() {
	store := devices.NewStore()
	devices.Seed(store)

	fmt.Println("--- All devices ---")
	for _, d := range store.List() {
		fmt.Println(d.Status, d.Name)
	}

	fmt.Println("--- Events for cam-03 ---")
	events, err := store.Events("cam-03")
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, e := range events {
		fmt.Println(e.Time.Format("15:04"), e.Severity, e.Message)
	}
}
