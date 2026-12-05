package lobby

import (
	"log/slog"
	"sync"
	"time"
	"trains-server/internal/utils"

	"github.com/Paladinking/trains-gamejam/common/models"
	"github.com/google/uuid"
)

var lobbies = map[uuid.UUID]*Lobby{}

func GetLobbies() []*Lobby {
	lobbyList := make([]*Lobby, 0, len(lobbies))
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

func CreateNamedLobby() *Lobby {
	return CreateLobby(utils.GenerateName())
}

func CreateLobby(name string) *Lobby {
	lobby := &Lobby{
		Id:      uuid.New(),
		Name:    name,
		Players: map[string]UserConnection{},

		mutex: sync.Mutex{},
	}
	lobbies[lobby.Id] = lobby

	go func() {
		for range 5 {
			lobby.StreamEvent(models.NewConnectEvent("test"))
			slog.Info("tick", slog.String("lobby name", lobby.Name))
			time.Sleep(1 * time.Second)
		}
	}()

	go func() {
		time.Sleep(5 * time.Second)
		lobby.End()
	}()

	return lobby
}

func GetLobby(id string) *Lobby {
	for _, lobby := range lobbies {
		if lobby.Id.String() == id {
			return lobby
		}
	}
	return nil
}
