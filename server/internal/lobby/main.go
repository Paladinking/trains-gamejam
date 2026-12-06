package lobby

import (
	"log/slog"
	"sync"
	"time"
	"trains-server/internal/utils"

	"github.com/Paladinking/trains-gamejam/common/models"
	"github.com/google/uuid"
)

var world_size models.Vec2 = models.Vec2{ X: 32, Y: 32 }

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
		World: models.NewWorld(world_size),

		mutex: sync.Mutex{},
	}
	lobbies[lobby.Id] = lobby

	var piece = models.RandomPiece()
	for key, con := range piece.Connections {
		con.IsConnected = true
		piece.Connections[key] = con
	}
	lobby.World.PlacedPieces[models.Vec2{X: 16, Y: 16}] = piece

	lobby.World.Trains = append(lobby.World.Trains, models.NewTrain(models.Vec2{X: 16, Y: 16}, models.SOUTH, 3, "none"))

	go func() {
		for len(lobby.Players) == 0 {
			time.Sleep(time.Millisecond * 10)
		}
		slog.Info("Players connected")

		for len(lobby.Players) > 0 {
			if lobby.World.UpdateTrains() {
				slog.Info("Moving trains")
				var evt = models.NewTrainEvent(lobby.World.Trains)
				lobby.StreamEvent(evt)
			}
			time.Sleep(time.Millisecond * 10)
		}
		slog.Info("Closing empty lobby", slog.String("Name", name))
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
