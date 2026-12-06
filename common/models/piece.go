package models

import (
	"math/bits"
	"math/rand"
)

type Direction uint8

const (
	NORTH Direction = iota
	EAST
	SOUTH
	WEST
	UP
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

// the map-addressable key
type PieceKey struct {
	sides uint8
}

// The piece that can be placed in the world
type Piece struct {
	Owner string `json:"owner"`
	Connections map[Direction]SideType `json:"connections"`
}

func (self *Piece) Dupe() *Piece {
	return &Piece {
		Owner: self.Owner,
		Connections: map[Direction]SideType{
			NORTH: self.Connections[NORTH],
			EAST:  self.Connections[EAST],
			SOUTH: self.Connections[SOUTH],
			WEST:  self.Connections[WEST],
		},
	}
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

func (self *Piece) getKey() PieceKey {
	var sides uint8 = 0
	var bit = func(data bool) uint8 {
		if data { return 1 } 
		return 0
	}

	for i, v := range AllDirections {
		var side = self.Connections[v]
		sides = sides | bit(side.IsConnected) << (i * 2)
		sides = sides | bit(side.IsFemale) << ((i * 2) + 1)
	}

	return PieceKey{
		sides: sides,
	}
}

func RandomPiece() *Piece {
	var r = uint16(rand.Intn(0x100))
	for bits.OnesCount16(r & 0xf0) == 1 {
		r = uint16(rand.Intn(0x100))
	}
	if bits.OnesCount16(r & 0xf0) != 2 {
		// Make peices with not 2 connections a bit rarer
	 	r = uint16(rand.Intn(0x100))
		for bits.OnesCount16(r & 0xf0) == 1 {
			r = uint16(rand.Intn(0x100))
		}
	}

	return NewPiece(
		SideType{IsFemale: (r & 1) != 0, IsConnected: (r & 16) != 0},
		SideType{IsFemale: (r & 2) != 0, IsConnected: (r & 32) != 0},
		SideType{IsFemale: (r & 4) != 0, IsConnected: (r & 64) != 0},
		SideType{IsFemale: (r & 8) != 0, IsConnected: (r & 128) != 0},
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

func (self *Piece) RandomConnected(moving Direction) Direction {
	var from = opposite_direction[moving]
	var count = 0
	for dir, c := range self.Connections {
		if c.IsConnected && dir != from {
			count += 1
		}
	}
	if count == 0 {
		panic("Piece has no connections")
	}
	var r = rand.Intn(count)
	count = 0
	for dir, c := range self.Connections {
		if !c.IsConnected || dir == from {
			continue
		}
		if count == r {
			return dir
		}
		count += 1
	}
	panic("Unreachable")
}


func (self *Piece) Rotate(clockwise bool) {
	var new_connections map[Direction]SideType
	if (clockwise) {
		new_connections = map[Direction]SideType{
			NORTH: self.Connections[WEST],
			EAST:  self.Connections[NORTH],
			SOUTH: self.Connections[EAST],
			WEST:  self.Connections[SOUTH],
		}
	} else {
		new_connections = map[Direction]SideType{
			NORTH: self.Connections[EAST],
			EAST:  self.Connections[SOUTH],
			SOUTH: self.Connections[WEST],
			WEST:  self.Connections[NORTH],
		}
	}
	self.Connections = new_connections
}
