package connection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"

	"github.com/Paladinking/trains-gamejam/common/models"
	"github.com/coder/websocket"
)

type PiecePlacementRequest struct {
	Location *models.Vec2 `json:"location"`
	Type *models.Piece `json:"type"`
}

// The comands that can come from teh 
var known_events = []string {
	"connection",
	"piece_placement",
	"world_sync",
	"trains",
}

type WorldStruct struct {
	World *models.World
	Players map[string]models.PlayerColor
	Name string
}

type NewConnection struct {
	Name string
	Color models.PlayerColor
}

type ServerConnection struct {
	Mutex sync.Mutex
	CancelFunc context.CancelFunc

	Connection *websocket.Conn

	// The events that need to be handled that frame
	PiecePlacements []*PiecePlacementRequest

	TrainMovements [][]*models.Train

	ClaimedBasees []*models.ClaimedBase
	
	// The text messages the server sent
	Connections []NewConnection

	// The world state that was passed
	WorldSync []*WorldStruct

	ToPlace chan *PiecePlacementRequest
}

func NewServerConnection() *ServerConnection {
	return &ServerConnection {
		Mutex: sync.Mutex{},
		CancelFunc: nil,
		PiecePlacements: make([]*PiecePlacementRequest, 0, 10),
		WorldSync: make([]*WorldStruct, 0, 10),
		Connections: make([]NewConnection, 0, 1),
		ToPlace: nil,
	}
}

func (self *ServerConnection) Connect(path string) {
	self.ToPlace = make(chan *PiecePlacementRequest, 30)
	var ctx, cancel = context.WithCancel(context.Background())
	var c, _, err = websocket.Dial(ctx, path, nil)

	if err != nil {
		cancel()
		return
	}

	go func() {
		for req := range self.ToPlace {
			var data = models.PlaceEvent {
				EventType: "placement_request",
				Location: *req.Location,
				Type: *req.Type,
			}
			var body, err = json.Marshal(data)
			if err != nil {
				slog.Error("Failed to serialize the place request",
					slog.String("error", err.Error()))	
				continue
			}

			if err := c.Write(ctx, websocket.MessageText, body); err != nil {
				if errors.Is(err, context.Canceled) {
					// the connection was aboretd
					return
				}
				slog.Error("Failed to send the place request",
					slog.String("error", err.Error()))	
				continue
			}
		}
	}()

	go func() {
		defer func() {
			self.Mutex.Lock()
			defer self.Mutex.Unlock()

			self.Connection.Close(websocket.StatusNormalClosure, "Disconnected")
			self.Connection.CloseNow()
			self.Connection = nil
			close(self.ToPlace)
		}()

		for {
			var msg_type, body, err = c.Read(ctx)

			if err != nil {
				if errors.Is(err, context.Canceled) {
					slog.Info("The connection closed gracefully")
					return
				}
				slog.Error("The connection was aborted", 
					slog.String("error", err.Error()))
				return
			}

			if msg_type != websocket.MessageText {
				slog.Warn("The ws recieved binary data")
				continue
			}
			slog.Info("ws message", slog.String("message", string(body)))

			var ev_type, jsonErr = get_event_type(body)
			if jsonErr != nil {
				slog.Warn("Failed to parse the event type",
					slog.String("error", jsonErr.Error()))
				continue
			}

			switch ev_type {
				case "connection":
					slog.Info("Got a new player connected")
					handle_connection_msg(body, func(s *models.ConnectEvent) {
						self.Mutex.Lock()
						defer self.Mutex.Unlock()

						self.Connections = append(self.Connections, 
							NewConnection{Name: s.Name, Color: s.Color,
						})
					})
				case "piece_placement":
					slog.Info("Got a new piece placement request")
					handle_placement_event(body, func(ppr *PiecePlacementRequest) {
						self.Mutex.Lock()
						defer self.Mutex.Unlock()

						self.PiecePlacements = append(self.PiecePlacements, ppr)
					})
				case "world_sync":
					slog.Info("Got a new world sync request")
					handle_world_sync(body, func(wse *models.WorldSyncEvent) {
						self.Mutex.Lock()
						defer self.Mutex.Unlock()

						var world = wse.PlacedTiles.ToWorld()
						var sync = &WorldStruct{World: world, 
											   Players: wse.Players,
										   	   Name: wse.Name}

						self.WorldSync = append(self.WorldSync, sync)
					})
				case "trains":
					slog.Info("Got a new train update")
					handle_trains(body, func(evt *models.TrainEvent) {
						self.Mutex.Lock()
						defer self.Mutex.Unlock()
						self.TrainMovements = append(self.TrainMovements, evt.Trains)

						if len(evt.ClaimedBases) > 0 {
							for _, base := range evt.ClaimedBases {
								self.ClaimedBasees = append(self.ClaimedBasees, base)
							}
						}
					})
			}
		}
	}()

	self.CancelFunc = cancel
	self.Connection = c
}

func get_event_type(data []byte) (string, error) {
	var descriptor = struct {
		EventType string `json:"event_type"`
	}{}

	if err := json.Unmarshal(data, &descriptor); err != nil {
		return "", err
	}

	if !slices.Contains(known_events, descriptor.EventType) {
		return "", fmt.Errorf("Unknown event type %s", descriptor.EventType)
	}

	return descriptor.EventType, nil
}

func handle_connection_msg(data []byte, add_msg func(*models.ConnectEvent)) {
	var parsed = models.ConnectEvent{}

	if err := json.Unmarshal(data, &parsed); err != nil {
		slog.Warn("Failed to parse the connection message",
			slog.String("error", err.Error()))
		return
	}

	add_msg(&parsed)
}

func handle_placement_event(data []byte, add_ev func(*PiecePlacementRequest)) {
	var parsed = PiecePlacementRequest{}

	if err := json.Unmarshal(data, &parsed); err != nil {
		slog.Warn("Failed to parse the piece placement request",
			slog.String("error", err.Error()))
		return
	}

	add_ev(&parsed)
}

func handle_world_sync(data []byte, add_ev func(*models.WorldSyncEvent)) {
	var parsed = models.WorldSyncEvent{}

	if err := json.Unmarshal(data, &parsed); err != nil {
		slog.Warn("Failed to parse the world sync request",
			slog.String("error", err.Error()))
		return
	}

	add_ev(&parsed)
}

func handle_trains(data []byte, add_ev func(*models.TrainEvent)) {
	var parsed = models.TrainEvent{}

	if err := json.Unmarshal(data, &parsed); err != nil {
		slog.Warn("Failed to parse the train update",
			slog.String("error", err.Error()))
		return
	}

	add_ev(&parsed)
}
