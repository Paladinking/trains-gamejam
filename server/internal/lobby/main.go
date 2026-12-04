package lobby

import (
	"trains-server/internal/utils"

	"github.com/google/uuid"
)

type Lobby struct {
	Id      uuid.UUID
	Name    string
	Players []string
}

var lobbies = map[uuid.UUID]*Lobby{}

func GetLobbies() []*Lobby {
	lobbyList := make([]*Lobby, 0, len(lobbies))
	for _, lobby := range lobbies {
		lobbyList = append(lobbyList, lobby)
	}
	return lobbyList
}

func CreateNamedLobby() *Lobby {
	return CreateLobby(utils.GenerateName())
}

func CreateLobby(name string) *Lobby {
	lobby := &Lobby{
		Id:      uuid.New(),
		Name:    name,
		Players: []string{},
	}
	lobbies[lobby.Id] = lobby

	return lobby
}
