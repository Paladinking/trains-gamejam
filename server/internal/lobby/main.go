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

func CreateLobby(input ...string) *Lobby {
	name := utils.GenerateName()

	if len(input) > 0 {
		name = input[0]
	}

	lobby := &Lobby{
		id:      uuid.New(),
		name:    name,
		players: []string{},
	}
	lobbies[lobby.id] = lobby

	return lobby
}
