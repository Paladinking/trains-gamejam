package lobby

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"trains-server/internal/utils"

	"github.com/Paladinking/trains-gamejam/common/models"
	"github.com/coder/websocket"
	"github.com/google/uuid"
)

type UserConnection struct {
	Username string
	Color models.PlayerColor
	// The connection to the ws
	Connection *websocket.Conn
	// used to kill the listener
	CancelFunc context.CancelFunc
}

func (self *UserConnection) Disconnect() {
	slog.Info("disconnecting player", slog.String("name", self.Username))
	if self.CancelFunc != nil { self.CancelFunc() }
	self.Connection.Close(websocket.StatusNormalClosure, "Disconnected by server")
	self.Connection.CloseNow()
}

func (self *UserConnection) add_listener(ctx context.Context, EventConsumer EventConsumer, on_disconnect func()) {
	go func() {
		for {
			var msg_type, body, err = self.Connection.Read(ctx)

			if err != nil {
				if errors.Is(err, context.Canceled) {
					slog.Info("The user connection closed gracefully")
				} else {
					slog.Error("The user connection was aborted", 
						slog.String("error", err.Error()))
				}
				break
			}

			if msg_type != websocket.MessageText {
				slog.Warn("The ws recieved binary data")
				continue
			}

			handle_connection(self.Username, body, EventConsumer)
		}

		self.Disconnect()
		on_disconnect()
	}()
}

func (self *UserConnection) send_world_state(
	world *models.World, colors map[string]models.PlayerColor, player string,
) error {
	var view = world.ToView()
	var data = models.NewWorldSyncEvent(view, colors, player)

	var serialized, err = json.Marshal(data)
	if err != nil {
		return err
	}

	if err := self.Connection.Write(context.Background(), websocket.MessageText, serialized); err != nil {
		return err
	}

	return nil
}

type Lobby struct {
	Id      uuid.UUID
	Name    string
	Players map[string]UserConnection
	World *models.World

	mutex sync.Mutex
}

func (self *Lobby) GetView() *models.LobbyView {
	return &models.LobbyView {
		Id: self.Id,
		Name: self.Name,
		PlayerCount: len(self.Players),
	}
}

func (self *Lobby) StreamEvent[T any](event T) error {
	var serialized, err = json.Marshal(event)
	if err != nil { return err }

	for _, player := range self.Players {
		var conn = player.Connection

		if err := conn.Write(context.Background(), websocket.MessageText, serialized); err != nil {
			slog.Warn("failed to write the message to the ws",
				slog.String("error", err.Error()))
			defer func() {
				player.Disconnect()
				delete(self.Players, player.Username)
			}()
			continue
		}
	}

	return nil
}

func (self *Lobby) generate_username() string {
	for {
		var generated = utils.GenerateName()
		if _, exists := self.Players[generated]; !exists {
			return generated
		}
	}
}

func (self *Lobby) AddPlayer(conn *websocket.Conn) {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	var username = self.generate_username()

	var ctx, cancel = context.WithCancel(context.Background())

	var color = models.PlayerColor(len(self.Players))

	var connection = UserConnection {
		Username: username,
		Connection: conn,
		CancelFunc: cancel,
		Color: color,
	}
	connection.add_listener(ctx, self, func() {
		delete(self.Players, username)
	})

	slog.Info("Adding a player to the lobby", 
		slog.String("lobby", self.Name),
		slog.String("player", username))

	self.Players[username] = connection

	var colors  = map[string]models.PlayerColor{}

	for _, player := range self.Players {
		colors[player.Username] = player.Color
	}

	if  err := connection.send_world_state(self.World, colors, username); err != nil {
		slog.Error("Error sending world state", slog.String("Error", err.Error()))
	}
	self.StreamEvent(models.NewConnectEvent(username, color))
}

func (self *Lobby) End() {
	slog.Info("closing a lobby", slog.String("name", self.Name))
	// closing all connection
	for _, player := range self.Players {
		player.Disconnect()
		delete(self.Players, player.Username)
	}
	delete(lobbies, self.Id)
}

func (self *Lobby) IsOver() bool {
	var claimed_player = ""
	for _, v := range self.World.Bases {
		if len(v.Player) == 0 {
			return false
		}
		if len(claimed_player) != 0 && claimed_player != v.Player {
			return false
		}
		claimed_player = v.Player
	}
	return len(claimed_player) != 0
}

func (self *Lobby) HandlePlaceRequest(sender string, req *models.PlaceEvent) {
	slog.Info("Placing a new tile", slog.String("location", fmt.Sprintf("%v", req.Location)))
	req.Type.Owner = sender;

	if err := self.World.PlaceAt(&req.Type, req.Location); err != nil {
		slog.Error("Failed to place the the tile",
			slog.String("error", err.Error()))
		return
	}

	self.StreamEvent(models.PlaceEvent {
		EventType: "piece_placement",
		Location: req.Location,
		Type: req.Type,
	})
}
