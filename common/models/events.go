package models


type TrainEvent struct {
	EventType string `json:"event_type"` // awlays "trains"
	Trains []*Train `json:"trains"`
}

func NewTrainEvent(trains []*Train) *TrainEvent {
	return &TrainEvent {
		EventType: "trains",
		Trains: trains,
	}
}

type ConnectEvent struct {
	EventType string `json:"event_type"` // always "connection"
	Name string `json:"name"`
}

func NewConnectEvent(username string) *ConnectEvent {
	return &ConnectEvent {
		EventType: "connection",
		Name: username,
	}
}

type PlaceEvent struct {
	EventType string `json:"event_type"` // always "placement_request"
	Location Vec2 `json:"location"`
	Type Piece `json:"type"`
}

func NewPlaceRequest(location Vec2, piece *Piece) *PlaceEvent {
	return &PlaceEvent {
		EventType: "placement_request",
		Location: location,
		Type: *piece,
	}
}

type WorldSyncEvent struct {
	EventType string `json:"event_type"` // alwaays "world_sync"
	PlacedTiles *WorldView `json:"placed_tiles"`
}

func NewWorldSyncEvent(world *WorldView) *WorldSyncEvent {
	return &WorldSyncEvent {
		EventType: "world_sync",
		PlacedTiles: world,
	} 
}
