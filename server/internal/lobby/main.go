package lobby

import (
	"trains-server/internal/utils"

	"github.com/google/uuid"
)

type Lobby struct {
	id      uuid.UUID
	name    string
	players []string
}

var lobbies = map[uuid.UUID]*Lobby{}

func GetLobbies() []*Lobby {
	lobbyList := make([]*Lobby, len(lobbies))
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
		id:      uuid.New(),
		name:    name,
		players: []string{},
	}
	lobbies[lobby.id] = lobby

	return lobby
}
