package scenes

import (
	"log/slog"
	"time"

	"github.com/Paladinking/trains-gamejam/client/connection"
	"github.com/Paladinking/trains-gamejam/client/resources"
	"github.com/Paladinking/trains-gamejam/client/game"
	"github.com/Paladinking/trains-gamejam/common/models"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const TILESIZE = 40
const PIECE_PLACE_COOLDOWN = time.Millisecond * 1500
const PIECE_RANDOM_COOLDOWN = time.Millisecond * 1200
const HAND_PIECE_COUNT = 6
const TRAIN_MOVE_TIME = time.Millisecond * 1000

type GameScene struct {
	game *game.Game
	world *models.World
	username string
	players map[string]models.PlayerColor

	held_pieces [HAND_PIECE_COUNT]*models.Piece
	dragged_piece *models.Piece
	last_place time.Time
	last_random time.Time

	conn *connection.ServerConnection
}

func NewGameScene(parent *game.Game, conn *connection.ServerConnection) *GameScene {
	var world = models.NewWorld(models.Vec2{X: 32, Y: 32})

	var piece = models.RandomPiece()
	for d, v := range piece.Connections {
		v.IsConnected = true
		piece.Connections[d] = v
	}

	resources.PlaySound(resources.LOBBY_JOIN)
	// world.PlacedPieces[models.Vec2{X: 16, Y: 16}] = piece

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
		last_random: time.Now(),
		dragged_piece: nil,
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
		var x float32 = 255 + float32(i) * (TILESIZE + 50)
		var y float32 = 875
		if (mouse.X >= x && mouse.Y >= y && 
			mouse.X < x + TILESIZE && mouse.Y < y + TILESIZE) {
				return clickedPiece{ix: i, piece: piece};
		}
	}
	return clickedPiece{ix: 0, piece: nil};
}

func (self *GameScene) is_on_cooldown() bool {
	return self.last_place.Add(PIECE_PLACE_COOLDOWN).After(time.Now())
}

func (self *GameScene) is_random_cooldown() bool {
	return self.last_random.Add(PIECE_RANDOM_COOLDOWN).After(time.Now())
}

func (self *GameScene) Update() {
	self.conn.Mutex.Lock()

	if (len(self.conn.WorldSync) > 0) {
		var lastSync = self.conn.WorldSync[len(self.conn.WorldSync)-1]
		self.world = lastSync.World
		self.players = lastSync.Players
		self.username = lastSync.Name
		self.world.LastTrainMove = time.Now()
	}
	clear(self.conn.WorldSync)
	self.conn.WorldSync = self.conn.WorldSync[:0]

	for _, v := range self.conn.Connections {
		self.players[v.Name] = v.Color
		slog.Info("Player joined", slog.String("player", v.Name))
	}
	// exhaust
	clear(self.conn.Connections)
	self.conn.Connections = self.conn.Connections[:0]

	for _, v := range self.conn.PiecePlacements {
		if v.Location != nil {
			self.world.PlacedPieces[*v.Location] = v.Type.Dupe()
			resources.PlaySound(resources.PLACE_TILE)
		}
	}

	clear(self.conn.PiecePlacements)
	self.conn.PiecePlacements = self.conn.PiecePlacements[:0]

	for _, v := range self.conn.TrainMovements {
		if len(v) > len(self.world.Trains) {
			resources.PlaySound(resources.TRAIN_DEPART)
		}
		self.world.Trains = v
		self.world.LastTrainMove = time.Now()
	}
	clear(self.conn.TrainMovements)
	self.conn.TrainMovements = self.conn.TrainMovements[:0]

	for _, v := range self.conn.ClaimedBasees {
		self.world.Bases[v.Position].Player = v.Player
	}
	clear(self.conn.ClaimedBasees)
	self.conn.ClaimedBasees = self.conn.ClaimedBasees[:0]

	self.conn.Mutex.Unlock()

	if self.conn.Connection == nil {
		self.game.PopScene()
	}

	var bases = map[string]bool{}
	for _, base := range self.world.Bases {
		bases[base.Player] = true
	}
	if len(bases) == 1 {
		var winner_name string
		for name := range bases {
			winner_name = name
		}
		var winner, exist = self.players[winner_name]
		if exist {
			var won = winner_name == self.username
			self.game.AddScene(NewWinScene(self.game, winner, won))
		}
	}

	if (!rl.IsMouseButtonDown(rl.MouseButtonLeft) && self.dragged_piece != nil) {
		var dragged_piece = self.dragged_piece
		self.dragged_piece = nil

		var mouse = rl.GetMousePosition()
		var pos = models.Vec2{X: int32(mouse.X) / TILESIZE, Y: int32(mouse.Y) / TILESIZE}

		if self.world.CanPlacePieceAt(dragged_piece, pos) && !self.is_on_cooldown() {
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
		} else {
			resources.PlaySound(resources.INVALID_TILE)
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
			   self.dragged_piece == nil) && !self.is_random_cooldown() {
		var clicked = self.getClickedPiece()
		if (clicked.piece != nil) {
			self.held_pieces[clicked.ix] = models.RandomPiece()
			self.last_random = time.Now()
		}
	}
}

func (self *GameScene) draw_hand() {
	resources.RenderPieceHolder(0.6)

	for i, piece := range self.held_pieces {
		var x int32 = 255 + int32(i) * (TILESIZE + 50)
		var y int32 = 875

		if piece == self.dragged_piece {
			continue
		}

		resources.RenderPiece(float32(x) / TILESIZE, float32(y) / TILESIZE,
							  piece)
		resources.RenderRail(float32(x) / TILESIZE, float32(y) / TILESIZE,
							  piece)
	}
}

func (self *GameScene) Draw() {
	rl.ClearBackground(rl.Green)
	resources.RenderBackground()

	for pos, piece := range self.world.PlacedPieces {
		resources.RenderPiece(float32(pos.X), float32(pos.Y), piece)
	}
	for pos, base := range self.world.Bases {
		var color, exist = self.players[base.Player]
		if !exist {
			color = models.NONE
		}
		resources.RenderBase(float32(pos.X), float32(pos.Y), color)
	}
	for pos, piece := range self.world.PlacedPieces {
		if self.world.Bases[pos] != nil {
			continue
		}
		resources.RenderRail(float32(pos.X), float32(pos.Y), piece)
	}

	if self.dragged_piece != nil {
		mouse := rl.GetMousePosition()
		x := (uint32(mouse.X) / TILESIZE)
		y := (uint32(mouse.Y) / TILESIZE)

		resources.RenderPiece(float32(x), float32(y), self.dragged_piece)
		resources.RenderRail(float32(x), float32(y), self.dragged_piece)
	}

	self.draw_hand()

	for _, train := range self.world.Trains {
		var color, exist = self.players[train.Player]
		if !exist {
			color = models.BLUE
		}
		resources.RenderTrain(train, self.world.LastTrainMove, color)
	}

	var cooldown = PIECE_PLACE_COOLDOWN - time.Since(self.last_place)
	if cooldown > 0 {
		var w = int32((cooldown.Seconds() / PIECE_PLACE_COOLDOWN.Seconds()) * 100.0)
		rl.DrawRectangle(10, 10, w, 60, rl.Yellow)
	}

	cooldown = PIECE_RANDOM_COOLDOWN - time.Since(self.last_random)
	if cooldown > 0 {
		var w = int32((cooldown.Seconds() / PIECE_PLACE_COOLDOWN.Seconds()) * 100.0)
		rl.DrawRectangle(150, 900, w, 60, rl.Orange)
	}

	resources.RenderMyIcon(self.players[self.username])
}

func (self *GameScene) IsTransparent() bool {
	return false
}

func (self *GameScene) GetName() string {
	return "Trains!"
}
