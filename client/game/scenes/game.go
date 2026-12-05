package scenes

import (
	"github.com/Paladinking/trains-gamejam/client/game"
	"github.com/Paladinking/trains-gamejam/common/models"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type GameScene struct {
	game *game.Game
	world *models.World
	held *models.Piece
}

const TILESIZE = 25

func NewGameScene(parent *game.Game) *GameScene {
	var world = models.NewWorld(models.Vec2{X: 32, Y: 32})


	var piece = models.RandomPiece()
	world.PlacedPieces[models.Vec2{X: 16, Y: 16}] = piece

	var held = models.RandomPiece()

	return &GameScene {
		game: parent,
		world: world,
		held: held,
	}
}

func (self *GameScene) Update() {
	if (rl.IsMouseButtonPressed(rl.MouseButtonLeft)) {
		var mouse = rl.GetMousePosition()
		var pos = models.Vec2{X: uint32(mouse.X) / TILESIZE, Y: uint32(mouse.Y) / TILESIZE}
		if self.world.CanPlacePieceAt(self.held, pos) {
			self.world.PlacedPieces[pos] = self.held
			self.held = models.RandomPiece()
		}
	}
}

func drawPiece(piece *models.Piece, x, y int32, color rl.Color) {
	rl.DrawRectangle(x, y, TILESIZE, TILESIZE, color)

	if !piece.Connections[models.NORTH].IsFemale {
		rl.DrawRectangle(x + TILESIZE / 2 - TILESIZE / 8, 
						 y - TILESIZE / 4, TILESIZE / 4, TILESIZE / 4, color)
	}
	if !piece.Connections[models.EAST].IsFemale {
		rl.DrawRectangle(x + TILESIZE, y + TILESIZE / 2 - TILESIZE / 8, 
					 	 TILESIZE / 4, TILESIZE / 4, color)
	}
	if !piece.Connections[models.WEST].IsFemale {
		rl.DrawRectangle(x - TILESIZE / 4, y + TILESIZE / 2 - TILESIZE / 8, 
					 	 TILESIZE / 4, TILESIZE / 4, color)
	}
	if !piece.Connections[models.SOUTH].IsFemale {
		rl.DrawRectangle(x + TILESIZE / 2 - TILESIZE / 8, 
					 	 y + TILESIZE, TILESIZE / 4, TILESIZE / 4, color)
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
	drawPiece(self.held, x, y, rl.Red)
}

func (self *GameScene) IsTransparent() bool {
	return false
}

func (self *GameScene) GetName() string {
	return "Trains!"
}
