package models

import "github.com/google/uuid"

type LobbyView struct {
	Id uuid.UUID `json:"id"`
	Name string `json:"name"`
	PlayerCount int `json:"players"`
}

type LobbyConnectionInfo struct {
	WsUrl string `json:"ws_url"`
}
