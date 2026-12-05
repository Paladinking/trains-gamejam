package models

type ConnectEvent struct {
	EventType string `json:"event_type"` // always "connection"
	Name string `json:"name"`
}

func NewConnectEvent(username string) *ConnectEvent {
	return &ConnectEvent {
		EventType: "connection",
		Name: username,
	}
}
