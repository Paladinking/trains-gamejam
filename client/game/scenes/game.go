package scenes

import (
	"log/slog"
	"math"
	"time"

	"github.com/Paladinking/trains-gamejam/client/connection"
	"github.com/Paladinking/trains-gamejam/client/resources"
	"github.com/Paladinking/trains-gamejam/client/game"
	"github.com/Paladinking/trains-gamejam/common/models"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const TILESIZE = 40
const PIECE_PLACE_COOLDOWN = time.Millisecond * 1500
const HAND_PIECE_COUNT = 6


const TRAIN_MOVE_TIME = time.Millisecond * 3600

type GameScene struct {
	game *game.Game
	world *models.World

	held_pieces [HAND_PIECE_COUNT]*models.Piece
	dragged_piece *models.Piece
	last_place time.Time

	trains []*models.Train

	last_train_move time.Time

	conn *connection.ServerConnection
}

func NewGameScene(parent *game.Game, conn *connection.ServerConnection) *GameScene {
	var world = models.NewWorld(models.Vec2{X: 32, Y: 32})

	var piece = models.RandomPiece()
	for d, v := range piece.Connections {
		v.IsConnected = true
		piece.Connections[d] = v
	}
	world.PlacedPieces[models.Vec2{X: 16, Y: 16}] = piece

	var trains = []*models.Train{}

	trains = append(trains, models.NewTrain(models.Vec2{X: 16, Y: 16},
										    models.SOUTH, 3, "Player1"))

	return &GameScene {
		game: parent,
		world: world,
		held_pieces: [HAND_PIECE_COUNT]*models.Piece{
			models.RandomPiece(), models.RandomPiece(), 
			models.RandomPiece(), models.RandomPiece(), 
			models.RandomPiece(), models.RandomPiece(), 
		},
		last_place: time.Now(),
		dragged_piece: nil,
		trains: trains,
		last_train_move: time.Now(),
		conn: conn,
	}
}

type clickedPiece struct {
	ix int
	piece *models.Piece
}

func (self* GameScene) getClickedPiece() clickedPiece {
	var mouse = rl.GetMousePosition()
	for i, piece := range self.held_pieces {
		var x float32 = float32(50 + int32(i) * (TILESIZE + 20))
		var y float32 = 750
		if (mouse.X >= x && mouse.Y >= y && 
			mouse.X < x + TILESIZE && mouse.Y < y + TILESIZE) {
				return clickedPiece{ix: i, piece: piece};
		}
	}
	return clickedPiece{ix: 0, piece: nil};
}

func (self *GameScene) Update() {
	self.conn.Mutex.Lock()

	if (len(self.conn.WorldSync) > 0) {
		self.world = self.conn.WorldSync[len(self.conn.WorldSync) - 1]
	}
	for _, v := range self.conn.Messages {
		// todo: handle
		slog.Info("Server message", slog.String("msg", v))
	}
	// exhaust
	clear(self.conn.Messages)
	self.conn.Messages = self.conn.Messages[:0]

	for _, v := range self.conn.PiecePlacements {
		if v.Location != nil {
			self.world.PlacedPieces[*v.Location] = v.Type.Dupe()
		}
	}

	clear(self.conn.PiecePlacements)
	self.conn.PiecePlacements = self.conn.PiecePlacements[:0]

	self.conn.Mutex.Unlock()

	if self.conn.Connection == nil {
		self.game.PopScene()
	}

	if (!rl.IsMouseButtonDown(rl.MouseButtonLeft) && self.dragged_piece != nil) {
		var dragged_piece = self.dragged_piece
		self.dragged_piece = nil

		var mouse = rl.GetMousePosition()
		var pos = models.Vec2{X: uint32(mouse.X) / TILESIZE, Y: uint32(mouse.Y) / TILESIZE}

		if self.world.CanPlacePieceAt(dragged_piece, pos) {
			self.conn.ToPlace <- &connection.PiecePlacementRequest{
				Location: &pos,
				Type: dragged_piece,
			}
			self.world.PlacedPieces[pos] = dragged_piece
			for ix, p := range self.held_pieces {
				if p == dragged_piece {
					self.held_pieces[ix] = models.RandomPiece()
					break
				}
			}
			self.last_place = time.Now()
		}
	}

	if (rl.IsKeyPressed(rl.KeyQ) && self.dragged_piece != nil) {
		self.dragged_piece.Rotate(false)
	} else if (rl.IsKeyPressed(rl.KeyE) && self.dragged_piece != nil) {
		self.dragged_piece.Rotate(true)
	}

	if (rl.IsMouseButtonPressed(rl.MouseButtonLeft) &&
		self.dragged_piece == nil) {
		self.dragged_piece = self.getClickedPiece().piece
	} else if (rl.IsMouseButtonPressed(rl.MouseButtonRight) &&
			   self.dragged_piece == nil) {
		var clicked = self.getClickedPiece()
		if (clicked.piece != nil) {
			self.held_pieces[clicked.ix] = models.RandomPiece()
		}
	}

	if (time.Since(self.last_train_move) > TRAIN_MOVE_TIME) {
		for _, train := range self.trains {
			var head = train.Parts[0]
			var new_head = head.MoveDirection(train.HeadDirection)
			var head_piece = self.world.GetAt(new_head)
			if head_piece == nil {
				continue
			}
			if head_piece.Connections[train.HeadDirection].IsConnected {
				train.MoveTrain(train.HeadDirection)
			} else {
				train.MoveTrain(head_piece.RandomConnected(train.HeadDirection))
			}
			self.last_train_move = time.Now()
		}
	}
}

func drawTrain(train *models.Train, stamp time.Time) {
	var from = func(ix int) models.Direction {
		if ix == len(train.Parts) - 1 {
			return train.TailDirection
		}
		return models.PosToDir(train.Parts[ix], train.Parts[ix + 1])
	}
	var to = func(ix int) models.Direction {
		if ix == 0 {
			return train.HeadDirection
		}
		return models.PosToDir(train.Parts[ix], train.Parts[ix - 1])
	}
	var passed = time.Since(stamp)
	if (passed >= TRAIN_MOVE_TIME / 2) {
		var traveled = math.Min((passed - TRAIN_MOVE_TIME / 2).Seconds() / 
					   ((TRAIN_MOVE_TIME / 2).Seconds()),
					   1.0)
		for ix, part := range(train.Parts) {
			var dir = to(ix)
			switch dir {
			case models.NORTH:
				rl.DrawCircle(int32(part.X * TILESIZE) + TILESIZE / 2, 
							  int32(part.Y * TILESIZE) + TILESIZE / 2 -
							  int32(TILESIZE / 2 * traveled),
							  TILESIZE / 8, rl.Red)
			case models.SOUTH:
				rl.DrawCircle(int32(part.X * TILESIZE) + TILESIZE / 2, 
							  int32(part.Y * TILESIZE) + TILESIZE / 2 +
							  int32(TILESIZE / 2 * traveled),
							  TILESIZE / 8, rl.Red)
			case models.EAST:
				rl.DrawCircle(int32(part.X * TILESIZE) + TILESIZE / 2 +
							  int32(TILESIZE / 2 * traveled),
							  int32(part.Y * TILESIZE) + TILESIZE / 2,
							  TILESIZE / 8, rl.Red)
			case models.WEST:
				rl.DrawCircle(int32(part.X * TILESIZE) + TILESIZE / 2 -
							  int32(TILESIZE / 2 * traveled), 
							  int32(part.Y * TILESIZE) + TILESIZE / 2,
							  TILESIZE / 8, rl.Orange)
			}
		}
	} else {
		var traveled = passed.Seconds() / (TRAIN_MOVE_TIME / 2).Seconds()
		for ix, part := range(train.Parts) {
			var dir = from(ix)
			switch dir {
			case models.NORTH:
				rl.DrawCircle(int32(part.X * TILESIZE) + TILESIZE / 2, 
							  int32(part.Y * TILESIZE) + 
							  int32(TILESIZE / 2 * traveled),
							  TILESIZE / 8, rl.Black)
			case models.SOUTH:
				rl.DrawCircle(int32(part.X * TILESIZE) + TILESIZE / 2, 
							  int32(part.Y * TILESIZE) + TILESIZE -  
							  int32(TILESIZE / 2 * traveled),
							  TILESIZE / 8, rl.Black)
			case models.EAST:
				rl.DrawCircle(int32(part.X * TILESIZE) + 
							  TILESIZE - int32(TILESIZE / 2 * traveled),
							  int32(part.Y * TILESIZE) + TILESIZE / 2,
							  TILESIZE / 8, rl.Black)
			case models.WEST:
				rl.DrawCircle(int32(part.X * TILESIZE) +
							  int32(TILESIZE / 2 * traveled), 
							  int32(part.Y * TILESIZE) + TILESIZE / 2,
							  TILESIZE / 8, rl.Black)
			}
		}
	}
}

func drawPiece(piece *models.Piece, x, y int32, color rl.Color) {
	if piece == nil { return }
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

	if piece.Connections[models.NORTH].IsConnected {
		if piece.Connections[models.NORTH].IsFemale {
			rl.DrawRectangle(x + TILESIZE / 2 - TILESIZE / 16, y + TILESIZE / 4,
							 TILESIZE / 8, TILESIZE / 2 - TILESIZE / 4, rl.Blue)
		} else {
			rl.DrawRectangle(x + TILESIZE / 2 - TILESIZE / 16, y - TILESIZE / 4,
							 TILESIZE / 8, TILESIZE / 2 + TILESIZE / 4, rl.Blue)
		}
	}
	if piece.Connections[models.EAST].IsConnected {
		if piece.Connections[models.EAST].IsFemale {
			rl.DrawRectangle(x + TILESIZE / 2, y + TILESIZE / 2 - TILESIZE / 16,
							 TILESIZE / 2 - TILESIZE / 4, TILESIZE / 8, rl.Blue)
		} else {
			rl.DrawRectangle(x + TILESIZE / 2, y + TILESIZE / 2 - TILESIZE / 16,
							 TILESIZE / 2 + TILESIZE / 4, TILESIZE / 8, rl.Blue)
		}
	}
	if piece.Connections[models.WEST].IsConnected {
		if piece.Connections[models.WEST].IsFemale {
			rl.DrawRectangle(x + TILESIZE / 4, y + TILESIZE / 2 - TILESIZE / 16,
							 TILESIZE / 2 - TILESIZE / 4, TILESIZE / 8, rl.Blue)
		} else {
			rl.DrawRectangle(x - TILESIZE / 4, y + TILESIZE / 2 - TILESIZE / 16,
							 TILESIZE / 2 + TILESIZE / 4, TILESIZE / 8, rl.Blue)
		}
	}
	if piece.Connections[models.SOUTH].IsConnected {
		if piece.Connections[models.SOUTH].IsFemale {
			rl.DrawRectangle(x + TILESIZE / 2 - TILESIZE / 16, y + TILESIZE / 2,
							 TILESIZE / 8, TILESIZE / 2 - TILESIZE / 4, rl.Blue)
		} else {
			rl.DrawRectangle(x + TILESIZE / 2 - TILESIZE / 16, y + TILESIZE / 2,
							 TILESIZE / 8, TILESIZE / 2 + TILESIZE / 4, rl.Blue)
		}
	}
}

func (self *GameScene) Draw() {
	rl.ClearBackground(rl.Green)

	for pos, piece := range self.world.PlacedPieces {
		resources.RenderPiece(float32(pos.X), float32(pos.Y), piece)
	}
	for pos, piece := range self.world.PlacedPieces {
		resources.RenderRail(float32(pos.X), float32(pos.Y), piece)
	}

	if self.dragged_piece != nil {
		mouse := rl.GetMousePosition()
		x := (uint32(mouse.X) / TILESIZE)
		y := (uint32(mouse.Y) / TILESIZE)

		resources.RenderPiece(float32(x), float32(y), self.dragged_piece)
		resources.RenderRail(float32(x), float32(y), self.dragged_piece)
	}


	for i, piece := range self.held_pieces {
		var x int32 = 50 + int32(i) * (TILESIZE + 20)
		var y int32 = 750

		if piece == self.dragged_piece {
			continue
		}

		resources.RenderPiece(float32(x) / TILESIZE, float32(y) / TILESIZE,
							  piece)
		resources.RenderRail(float32(x) / TILESIZE, float32(y) / TILESIZE,
							  piece)
	}

	for _, train := range self.trains {
		drawTrain(train, self.last_train_move)
	}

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
