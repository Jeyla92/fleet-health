package devices

import "time"

func Seed(s *Store) {
	now := time.Now()

	s.Add(Device{ID: "cam-01", Name: "Entrance camera", Type: "camera", Location: "Building A", Status: StatusOK, LastSeen: now})
	s.Add(Device{ID: "cam-02", Name: "Parking camera", Type: "camera", Location: "Parking lot", Status: StatusOK, LastSeen: now.Add(-1 * time.Minute)})
	s.Add(Device{ID: "cam-03", Name: "Loading dock camera", Type: "camera", Location: "Building B", Status: StatusOffline, LastSeen: now.Add(-3 * time.Hour)})
	s.Add(Device{ID: "srv-01", Name: "Recording server A", Type: "server", Location: "Server room", Status: StatusWarning, LastSeen: now})
	s.Add(Device{ID: "door-01", Name: "Main door controller", Type: "door", Location: "Building A", Status: StatusOK, LastSeen: now})
	s.Add(Device{ID: "spk-01", Name: "Lobby speaker", Type: "speaker", Location: "Lobby", Status: StatusWarning, LastSeen: now.Add(-20 * time.Minute)})

	s.AddEvent(Event{DeviceID: "cam-03", Time: now.Add(-4 * time.Hour), Severity: SeverityWarning, Message: "High latency"})
	s.AddEvent(Event{DeviceID: "cam-03", Time: now.Add(-3 * time.Hour), Severity: SeverityError, Message: "Connection lost"})
	s.AddEvent(Event{DeviceID: "srv-01", Time: now.Add(-30 * time.Minute), Severity: SeverityWarning, Message: "Disk 85% full"})
	s.AddEvent(Event{DeviceID: "spk-01", Time: now.Add(-20 * time.Minute), Severity: SeverityWarning, Message: "Firmware update available"})
	s.AddEvent(Event{DeviceID: "cam-01", Time: now.Add(-1 * time.Hour), Severity: SeverityInfo, Message: "Restarted"})

}
