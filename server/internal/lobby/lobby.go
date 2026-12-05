package lobby

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"trains-server/internal/utils"

	"github.com/Paladinking/trains-gamejam/common/models"
	"github.com/coder/websocket"
	"github.com/google/uuid"
)

type UserConnection struct {
	Username string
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

type Lobby struct {
	Id      uuid.UUID
	Name    string
	Players map[string]UserConnection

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

func (self *Lobby) AddPlayer(conn *websocket.Conn, cancel_func context.CancelFunc) {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	var username = self.generate_username()

	slog.Info("Adding a player to the lobby", 
		slog.String("lobby", self.Name),
		slog.String("player", username))

	self.Players[username] = UserConnection {
		Username: username,
		Connection: conn,
		CancelFunc: cancel_func,
	}
}

func (self *Lobby) End() {
	slog.Info("closing a lobby", slog.String("name", self.Name))
	// closing all connection
	for _, player := range self.Players {
		player.Disconnect()
		delete(self.Players, player.Username)
	}
}
