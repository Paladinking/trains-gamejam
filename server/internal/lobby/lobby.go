package lobby

import (
	"context"
	"encoding/json"
	"log/slog"
	"slices"

	"github.com/Paladinking/trains-gamejam/common/models"
	"github.com/coder/websocket"
	"github.com/google/uuid"
)

type Lobby struct {
	Id      uuid.UUID
	Name    string
	Players []string

	Connecitions []*websocket.Conn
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

	var shouldClear = false
	for _, conn := range self.Connecitions {
		if conn == nil {
			shouldClear = true
			continue
		}

		if err := conn.Write(context.Background(), websocket.MessageText, serialized); err != nil {
			slog.Warn("failed to write the message to the ws",
				slog.String("error", err.Error()))
			continue
		}
	}

	if shouldClear {
		self.clearConnections()
	}

	return nil
}

// deletes all closed connection
func (self *Lobby) clearConnections() {
	slices.DeleteFunc(self.Connecitions, func(conn *websocket.Conn) bool {
		return conn == nil
	})
}

func (self *Lobby) End() {
	// closing all connection
	for _, conn := range self.Connecitions {
		if conn == nil {
			continue
		}
		conn.Close(websocket.StatusNormalClosure, "The lobby was closed")
		conn.CloseNow()
	}
}
