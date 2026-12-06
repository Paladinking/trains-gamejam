package lobby

import (
	"log/slog"
	"math/rand"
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

func (self *Lobby)trainDirection(pos models.Vec2) models.Direction {

	var directions = []models.Direction{}

	for _, dir := range []models.Direction{models.NORTH, models.SOUTH,
										models.EAST, models.WEST} {
		var p = pos.MoveDirection(dir)
		if self.World.GetAt(p) != nil {
			directions = append(directions, dir)
		}
	}
	if len(directions) == 0 {
		directions = []models.Direction{models.NORTH, models.EAST,
									    models.SOUTH, models.WEST}
	}
	var r = rand.Intn(len(directions))
	return directions[r]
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


	lobby.World.AddBase(models.Vec2{X: 7, Y: 7}, "")
	lobby.World.AddBase(models.Vec2{X: 18, Y: 7}, "")
	lobby.World.AddBase(models.Vec2{X: 18, Y: 18}, "")
	lobby.World.AddBase(models.Vec2{X: 7, Y: 18}, "")

	go func() {
		for len(lobby.Players) == 0 {
			time.Sleep(time.Millisecond * 10)
		}
		slog.Info("Players connected")

		for len(lobby.Players) > 0 && !lobby.IsOver() {
			if lobby.World.ShouldUpdateTrains() {
				var has_train = map[string]bool{}
				for _, p := range lobby.Players {
					has_train[p.Username] = false
					for _, train := range lobby.World.Trains {
						if train.Player == p.Username {
							has_train[train.Player] = true
							break
						}
					}
				}

				lobby.World.UpdateTrains()
				slog.Info("Moving trains")

				var new_bases = []*models.ClaimedBase{}

				for pos, v := range lobby.World.Bases {
					if len(v.Player) == 0 { continue }
					if _, ex := lobby.Players[v.Player]; !ex {
						v.Player = ""
						new_bases = append(new_bases, &models.ClaimedBase{
							Player: v.Player,
							Position: pos,
						})
					}
				}

				for _, train := range lobby.World.Trains {
					base, exist := lobby.World.Bases[train.Parts[0]]
					if !exist {
						continue
					}
					if base.Player != train.Player {
						base.Player = train.Player
						new_bases = append(new_bases, &models.ClaimedBase{
							Player: base.Player, Position: train.Parts[0],
						})
						slog.Info("Claiming base for", slog.String("player", base.Player))
					}
				}

				for p, has_train := range has_train {
					if has_train {
						continue
					}
					for pos, base := range lobby.World.Bases {
						if base.Player != p {
							continue
						}
						slog.Info("Respawning train for", slog.String("player", base.Player))
						has_train = true
						var dir = lobby.trainDirection(pos)
						var train = models.NewTrain(pos, dir, 3, p)
						lobby.World.Trains = append(lobby.World.Trains, train)
						break
					}
					if has_train {
						continue
					}

					for pos, base := range lobby.World.Bases {
						if base.Player != "" {
							continue
						}
						new_bases = append(new_bases, &models.ClaimedBase{
							Player: p, Position: pos,
						})
						base.Player = p
						slog.Info("Claiming base for", slog.String("player", base.Player))
						var dir = lobby.trainDirection(pos)
						var train = models.NewTrain(pos, dir, 3, p)
						lobby.World.Trains = append(lobby.World.Trains, train)
						break
					}
				}

				var evt = models.NewTrainEvent(lobby.World.Trains, new_bases)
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
