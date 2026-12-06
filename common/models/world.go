package models

import (
	"fmt"
	"math"
	"slices"
	"time"
)

type Vec2 struct {
	X uint32 `json:"x"`
	Y uint32 `json:"y"`
}

func PosToDir(p1, p2 Vec2) Direction {
	var dx = int32(p1.X) - int32(p2.X)
	var dy = int32(p1.Y) - int32(p2.Y)
	if dx > 0 {
		return WEST
	}
	if dx < 0 {
		return EAST
	}
	if dy > 0 {
		return NORTH
	}
	if dy < 0 {
		return SOUTH
	}
	panic("Positions are equal")
}

func (self *Vec2) MoveDirection(dir Direction) Vec2 {
	switch dir {
	case NORTH:
		return Vec2{ X: self.X, Y: self.Y - 1 }
	case SOUTH:
		return Vec2{ X: self.X, Y: self.Y + 1 }
	case WEST:
		return Vec2{ X: self.X - 1, Y: self.Y }
	case EAST:
		return Vec2{ X: self.X + 1, Y: self.Y }
	}
	return Vec2{self.X, self.Y}
}

func (self *Vec2) MoveDirectionSafe(dir Direction) (Vec2, error) {
	switch dir {
	case NORTH:
		if self.Y == 0 { return Vec2{}, fmt.Errorf("Out of bounds") }
		return Vec2{ X: self.X, Y: self.Y - 1 }, nil
	case SOUTH:
		if self.Y == math.MaxUint32 { return Vec2{}, fmt.Errorf("Out of bounds") }
		return Vec2{ X: self.X, Y: self.Y + 1 }, nil
	case WEST:
		if self.X == 0 { return Vec2{}, fmt.Errorf("Out of bounds") }
		return Vec2{ X: self.X - 1, Y: self.Y }, nil
	case EAST:
		if self.X == math.MaxUint32 { return Vec2{}, fmt.Errorf("Out of bounds") }
		return Vec2{ X: self.X + 1, Y: self.Y }, nil
	}

	return Vec2{}, fmt.Errorf("unexpected direction")
}

const TRAIN_MOVE_TIME = time.Millisecond * 3600

type World struct {
	Size Vec2 `json:"size"`
	PlacedPieces map[Vec2]*Piece `json:"placed_pieces"`
	Trains []*Train `json:"trains"`

	LastTrainMove time.Time `json:"-"`
}

type PlacedPiece struct {
	Position Vec2 `json:"position"`
	Piece *Piece `json:"piece"`
}

type WorldView struct {
	Size Vec2 `json:"size"`
	PlacedPieces []PlacedPiece `json:"placed_pieces"`
	Trains []*Train `json:"trains"`
}

func (self* WorldView) ToWorld() *World {
	var placed = map[Vec2]*Piece{}
	for _, piece := range self.PlacedPieces {
		placed[piece.Position] = piece.Piece
	}
	return &World {
		Size: self.Size,
		PlacedPieces: placed,
		Trains: self.Trains,
		LastTrainMove: time.Now(),
	}
}

func (self* World) ToView() *WorldView {
	var placed = []PlacedPiece{}
	for pos, piece := range self.PlacedPieces {
		placed = append(placed, PlacedPiece{Position: pos, Piece: piece})
	}
	return &WorldView {
		Size: self.Size,
		PlacedPieces: placed,
		Trains: self.Trains,
	}
}

func NewWorld(size Vec2) *World {
	return &World {
		Size: size,
		PlacedPieces: make(map[Vec2]*Piece),
		Trains: []*Train{},
		LastTrainMove: time.Now(),
	}
}

func (self* World) UpdateTrains() bool {
	if (time.Since(self.LastTrainMove) > TRAIN_MOVE_TIME) {
		var ix = 0
		for ix < len(self.Trains) {
			var train = self.Trains[ix]

			var head = train.Parts[0]
			var new_head = head.MoveDirection(train.HeadDirection)
			var head_piece = self.GetAt(new_head)
			if head_piece == nil {
				// Train died
				self.Trains = slices.Delete(self.Trains, ix, ix + 1)
				ix--;
			} else {
				if head_piece.Connections[train.HeadDirection].IsConnected {
					train.MoveTrain(train.HeadDirection)
				} else {
					train.MoveTrain(head_piece.RandomConnected(train.HeadDirection))
				}
			}
			ix++
		}
		self.LastTrainMove = time.Now()
		return true
	}
	return false
}

func (self *World) GetAt(position Vec2) *Piece {
	if position.X > self.Size.X || position.Y > self.Size.Y {
		return nil
	}
	return self.PlacedPieces[position]
}

func (self *World) PlaceAt(piece *Piece, pos Vec2) error {
	// TODO: fix this
	// if !self.CanPlacePieceAt(piece, pos) {
		// return fmt.Errorf("The placement is invalid")
	// }
	self.PlacedPieces[pos] = piece
	return nil
}

func (self *World) CanPlacePieceAt(piece *Piece, pos Vec2) bool {
	if self.GetAt(pos) != nil {
		return false
	}
	var hasAtLeastOnePiece = false
	for _, dir := range AllDirections {
		if !self.checkCollisionInDir(piece, pos, dir) { 
			return false
		}

		if self.hasPieceInDir(pos, dir) {
			hasAtLeastOnePiece = true
		}
	}

	return hasAtLeastOnePiece
}

// The placement of the piece in this position doesn't cause a collision 
// in this direction relative to it
func (self *World) checkCollisionInDir(piece *Piece, pos Vec2, dir Direction) bool {
	var vec, err = pos.MoveDirectionSafe(dir)
	if err != nil { return false }
	var found_piece = self.GetAt(vec)
	if found_piece == nil { return true }
	return piece.CanConnect(found_piece, dir)
}

func (self *World) hasPieceInDir(pos Vec2, dir Direction) bool {
	var vec, err = pos.MoveDirectionSafe(dir)
	if err != nil { return false }
	return self.GetAt(vec) != nil
}
