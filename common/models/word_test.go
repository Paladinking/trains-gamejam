package models

import (
	"testing"
)

func Test_GetAt(t *testing.T) {
	var world = NewWorld(Vec2{ X: 10, Y: 10 })
	world.PlacedPieces[Vec2{ X: 1, Y: 1 }] = NewPiece(
		SideType{ IsFemale: true, IsConnected: true },
		SideType{ IsFemale: true, IsConnected: true },
		SideType{ IsFemale: true, IsConnected: true },
		SideType{ IsFemale: true, IsConnected: true },
	)

	if world.GetAt(Vec2{ X: 1, Y: 1}) == nil {
		t.Error("the found title is nil")
	}
}

func Test_CanPlaceAt(t *testing.T) {
	var world = NewWorld(Vec2{ X: 10, Y: 10 })
	world.PlacedPieces[Vec2{ X: 1, Y: 1 }] = NewPiece(
		SideType{ IsFemale: true, IsConnected: true },
		SideType{ IsFemale: true, IsConnected: true },
		SideType{ IsFemale: true, IsConnected: true },
		SideType{ IsFemale: true, IsConnected: true },
	)

	var tests = []struct{ piece *Piece; pos Vec2; expectedRes bool } {
		struct{piece *Piece; pos Vec2; expectedRes bool} {
			piece: NewPiece(
				SideType{ IsFemale: false, IsConnected: true },
				SideType{ IsFemale: false, IsConnected: true },
				SideType{ IsFemale: false, IsConnected: true },
				SideType{ IsFemale: false, IsConnected: true },
			),
			pos: Vec2{ X: 2, Y: 1 },
			expectedRes: true,
		},

		struct{piece *Piece; pos Vec2; expectedRes bool} {
			piece: NewPiece(
				SideType{ IsFemale: false, IsConnected: true },
				SideType{ IsFemale: false, IsConnected: true },
				SideType{ IsFemale: false, IsConnected: true },
				SideType{ IsFemale: false, IsConnected: true },
			),
			pos: Vec2{ X: 2, Y: 2 },
			expectedRes: false,
		},

		struct{piece *Piece; pos Vec2; expectedRes bool} {
			piece: NewPiece(
				SideType{ IsFemale: false, IsConnected: true },
				SideType{ IsFemale: false, IsConnected: true },
				SideType{ IsFemale: false, IsConnected: true },
				SideType{ IsFemale: true, IsConnected: true },
			),
			pos: Vec2{ X: 2, Y: 1 },
			expectedRes: false,
		},
	}

	for i, v := range tests {
		if world.CanPlacePieceAt(v.piece, v.pos) != v.expectedRes {
			t.Errorf("Unexpected result at test #%d", i)
		}
	}
}
