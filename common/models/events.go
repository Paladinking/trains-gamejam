package models

type ClaimedBase struct {
	Player string `json:"player"`
	Position Vec2 `json:"position"`
}

type TrainEvent struct {
	EventType string `json:"event_type"` // awlays "trains"
	Trains []*Train `json:"trains"`
	ClaimedBases []*ClaimedBase `jons:"bases"`
}

func NewTrainEvent(trains []*Train, bases []*ClaimedBase) *TrainEvent {
	return &TrainEvent {
		EventType: "trains",
		Trains: trains,
		ClaimedBases: bases,
	}
}

type PlayerColor uint8
const (
	RED PlayerColor = iota
	GREEN
	BLUE
	YELLOW
	NONE
)


type ConnectEvent struct {
	EventType string `json:"event_type"` // always "connection"
	Name string `json:"name"`
	Color PlayerColor `json:"color"`
}

func NewConnectEvent(username string, color PlayerColor) *ConnectEvent {
	return &ConnectEvent {
		EventType: "connection",
		Name: username,
		Color: color,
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
	Players map[string]PlayerColor `json:"players"`
	Name string `json:"name"`
}

func NewWorldSyncEvent(world *WorldView, players map[string]PlayerColor, 
					   name string) *WorldSyncEvent {
	return &WorldSyncEvent {
		EventType: "world_sync",
		PlacedTiles: world,
		Players: players,
		Name: name,
	} 
}
