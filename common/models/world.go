package models

import (
	"fmt"
	"math"
)

type Vec2 struct {
	X uint32 `json:"x"`
	Y uint32 `json:"y"`
}

func (self *Vec2) InDirection(dir Direction) (Vec2, error) {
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

type World struct {
	Size Vec2 `json:"size"`
	PlacedPieces map[Vec2]*Piece `json:"placed_pieces"`
}

func NewWorld(size Vec2) *World {
	return &World {
		Size: size,
		PlacedPieces: make(map[Vec2]*Piece),
	}
}

func (self *World) GetAt(position Vec2) *Piece {
	if position.X > self.Size.X || position.Y > self.Size.Y {
		return nil
	}
	return self.PlacedPieces[position]
}

func (self *World) PlaceAt(piece *Piece, pos Vec2) error {
	if !self.CanPlacePieceAt(piece, pos) {
		return fmt.Errorf("The placement is invalid")
	}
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
	var vec, err = pos.InDirection(dir)
	if err != nil { return false }
	var found_piece = self.GetAt(vec)
	if found_piece == nil { return true }
	return piece.CanConnect(found_piece, dir)
}

func (self *World) hasPieceInDir(pos Vec2, dir Direction) bool {
	var vec, err = pos.InDirection(dir)
	if err != nil { return false }
	return self.GetAt(vec) != nil
}
