package scenes

import (
	"github.com/Paladinking/trains-gamejam/client/game"
	"github.com/Paladinking/trains-gamejam/common/models"
	rl "github.com/gen2brain/raylib-go/raylib"
	"time"
)

type GameScene struct {
	game *game.Game
	world *models.World
	held_piece *models.Piece
	last_place time.Time
}

const TILESIZE = 25
const PIECE_PLACE_COOLDOWN = time.Millisecond * 1500

func NewGameScene(parent *game.Game) *GameScene {
	var world = models.NewWorld(models.Vec2{X: 32, Y: 32})


	var piece = models.RandomPiece()
	world.PlacedPieces[models.Vec2{X: 16, Y: 16}] = piece

	var held = models.RandomPiece()

	return &GameScene {
		game: parent,
		world: world,
		held_piece: held,
		last_place: time.Now(),
	}
}

func (self *GameScene) Update() {
	if (rl.IsMouseButtonPressed(rl.MouseButtonLeft) && 
        time.Since(self.last_place) > PIECE_PLACE_COOLDOWN) {
		var mouse = rl.GetMousePosition()
		var pos = models.Vec2{X: uint32(mouse.X) / TILESIZE, Y: uint32(mouse.Y) / TILESIZE}

		if self.world.CanPlacePieceAt(self.held_piece, pos) {
			self.world.PlacedPieces[pos] = self.held_piece
			self.held_piece = models.RandomPiece()
			self.last_place = time.Now()
		}
	}
}

func drawPiece(piece *models.Piece, x, y int32, color rl.Color) {
	rl.DrawRectangle(x + TILESIZE / 4, y + TILESIZE / 4, 
					 TILESIZE - TILESIZE / 2, TILESIZE - TILESIZE / 2, 
					 color)

	rl.DrawRectangle(x, y,
					 TILESIZE / 2 - TILESIZE / 8,
					 TILESIZE / 2 - TILESIZE / 8,
					 color)
	rl.DrawRectangle(x + TILESIZE - (TILESIZE / 2 - TILESIZE / 8), y,
					 TILESIZE / 2 - TILESIZE / 8,
					 TILESIZE / 2 - TILESIZE / 8,
					 color)
	rl.DrawRectangle(x, y + TILESIZE - (TILESIZE / 2 - TILESIZE / 8),
					 TILESIZE / 2 - TILESIZE / 8,
					 TILESIZE / 2 - TILESIZE / 8,
					 color)
	rl.DrawRectangle(x + TILESIZE - (TILESIZE / 2 - TILESIZE / 8),
				     y + TILESIZE - (TILESIZE / 2 - TILESIZE / 8),
					 TILESIZE / 2 - TILESIZE / 8,
					 TILESIZE / 2 - TILESIZE / 8,
					 color)

	if !piece.Connections[models.NORTH].IsFemale {
		rl.DrawRectangle(x + TILESIZE / 2 - TILESIZE / 8, 
					 	 y - TILESIZE / 4, TILESIZE / 4 + 1, TILESIZE / 2, color)
	}
	if !piece.Connections[models.EAST].IsFemale {
		rl.DrawRectangle(x + TILESIZE - TILESIZE / 4, y + TILESIZE / 2 - TILESIZE / 8, 
						 TILESIZE / 2, TILESIZE / 4 + 1, color)
	}
	if !piece.Connections[models.WEST].IsFemale {
		rl.DrawRectangle(x - TILESIZE / 4, y + TILESIZE / 2 - TILESIZE / 8, 
					 	 TILESIZE / 2, TILESIZE / 4 + 1, color)
	}
	if !piece.Connections[models.SOUTH].IsFemale {
		rl.DrawRectangle(x + TILESIZE / 2 - TILESIZE / 8, 
					 	 y + TILESIZE - TILESIZE / 4, TILESIZE / 4 + 1, TILESIZE / 2, color)
	}
}

func (self *GameScene) Draw() {
	rl.ClearBackground(rl.Green)

	for pos, piece := range self.world.PlacedPieces {
		var x = int32(pos.X * TILESIZE)
		var y = int32(pos.Y * TILESIZE)
		drawPiece(piece, x, y, rl.Gray)
	}

	mouse := rl.GetMousePosition()
	x := (int32(mouse.X) / TILESIZE) * TILESIZE
	y := (int32(mouse.Y) / TILESIZE) * TILESIZE
	drawPiece(self.held_piece, x, y, rl.Red)

	var cooldown = PIECE_PLACE_COOLDOWN - time.Since(self.last_place)
	if cooldown > 0 {
		var w = int32((cooldown.Seconds() / PIECE_PLACE_COOLDOWN.Seconds()) * 100.0)
		rl.DrawRectangle(10, 10, w, 60, rl.Yellow)
	}
}

func (self *GameScene) IsTransparent() bool {
	return false
}

func (self *GameScene) GetName() string {
	return "Trains!"
}
