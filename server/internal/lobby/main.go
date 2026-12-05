package lobby

import (
	"trains-server/internal/utils"

	"github.com/Paladinking/trains-gamejam/common/models"
	"github.com/google/uuid"
)

var lobbies = map[uuid.UUID]*models.Lobby{}

func GetLobbies() []*models.Lobby {
	lobbyList := make([]*models.Lobby, 0, len(lobbies))
	for _, lobby := range lobbies {
		lobbyList = append(lobbyList, lobby)
	}
	return lobbyList
}

func GetLobbyViews() []*models.LobbyView {
	lobbyList := make([]*models.LobbyView, 0, len(lobbies))
	for _, lobby := range lobbies {
		lobbyList = append(lobbyList, lobby.GetView())
	}
	return lobbyList
}

func CreateNamedLobby() *models.Lobby {
	return CreateLobby(utils.GenerateName())
}

func CreateLobby(name string) *models.Lobby {
	lobby := &models.Lobby{
		Id:      uuid.New(),
		Name:    name,
		Players: []string{},
	}
	lobbies[lobby.Id] = lobby

	return lobby
}

func GetLobby(id string) *models.Lobby {
	for _, lobby := range lobbies {
		if lobby.Id.String() == id {
			return lobby
		}
	}
	return nil
}
