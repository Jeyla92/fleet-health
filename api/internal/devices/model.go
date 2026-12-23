package devices

import "time"

type Status string

const (
	StatusOK      Status = "ok"
	StatusWarning Status = "warning"
	StatusOffline Status = "offline"
)

type Device struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	Location string    `json:"location"`
	Status   Status    `json:"status"`
	LastSeen time.Time `json:"lastSeen"`
}

type Severity string

const (
	SeverityInf     Severity = "info"
	SeverityWarning Severity = "warning"
	SeverityError   Severity = "error"
)

type Event struct {
	DeviceID string    `json:"deviceId"`
	Time     time.Time `json:"time"`
	Severity Severity  `json:"severity"`
	Message  string    `json:"message"`
}
