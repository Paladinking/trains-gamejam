package models

import "math/rand"

type Direction uint8

const (
	NORTH Direction = iota
	EAST
	SOUTH
	WEST
)

// used to check if two pieces can connect
var opposite_direction = map[Direction]Direction{
	NORTH: SOUTH,
	SOUTH: NORTH,
	EAST:  WEST,
	WEST:  EAST,
}

var AllDirections = []Direction{NORTH, EAST, SOUTH, WEST}

// The type of connection on the side of the puzzle
type SideType struct {
	// if true, the connecto is female type; otherwise, male
	IsFemale bool `json:"is_female"`

	// Has rails going to that side
	IsConnected bool `json:"is_connected"`

	// maybe add biomes? idk
	// also should probably make textures procedural, like
	// we can draw to the texture and the shape is known
}

// TODO: maybe move this to the flag array? It's 2026 who tf cares

// The piece that can be placed in the world
type Piece struct {
	Connections map[Direction]SideType `json:"connections"`
}

func NewPiece(n, e, s, w SideType) *Piece {
	return &Piece{
		Connections: map[Direction]SideType{
			NORTH: n,
			EAST:  e,
			SOUTH: s,
			WEST:  w,
		},
	}
}

func RandomPiece() *Piece {
	var r = rand.Intn(16)
	
	var north = (r & 1) != 0
	var east = (r & 2) != 0
	var south = (r & 4) != 0
	var west = (r & 8) != 0

	return NewPiece(
		SideType{IsFemale: north, IsConnected: false},
		SideType{IsFemale: east, IsConnected: false},
		SideType{IsFemale: south, IsConnected: false},
		SideType{IsFemale: west, IsConnected: false},
	)
}

// Checks if the other piece can connect. The shared side is from a
// perspective of the title the function is invoked onto
func (self *Piece) CanConnect(other *Piece, shared_side Direction) bool {
	// TODO: check validity
	var self_side = self.Connections[shared_side]
	var other_side = other.Connections[opposite_direction[shared_side]]

	return self_side.IsFemale != other_side.IsFemale &&
		self_side.IsConnected == other_side.IsConnected
}
