package models

import "github.com/google/uuid"

type Lobby struct {
	Id      uuid.UUID
	Name    string
	Players []string
}

type LobbyView struct {
	Id uuid.UUID `json:"id"`
	Name string `json:"name"`
	PlayerCount int `json:"players"`
}

func (self *Lobby) GetView() *LobbyView {
	return &LobbyView {
		Id: self.Id,
		Name: self.Name,
		PlayerCount: len(self.Players),
	}
}
