package devices

type Status string

const (
	StatusOK      Status = "ok"
	StatusWarning Status = "warning"
	StatusOffline Status = "offline"
)

type Device struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Location string `json:"location"`
	Status   string `json:"status"`
	LastSeen string `json:"lastSeen"`
}
