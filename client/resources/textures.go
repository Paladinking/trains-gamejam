package resources

import (
	"math"
	"time"

	"github.com/Paladinking/trains-gamejam/common/models"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type TextureId uint8

const (
	RAIL_1WAY TextureId = iota
	RAIL_2WAY
	RAIL_3WAY
	RAIL_4WAY

	TILE1
	TILE2
	TILE3
	TILE4
	TILE5

	PIN_MINUS
	PIN_PLUS

	BACKGROUND

	BLUE_TRAIN_V
	BLUE_TRAIN_H
	BLUE_WAGON_V
	BLUE_WAGON_H
	BLUE_BASE

	RED_TRAIN_V
	RED_TRAIN_H
	RED_WAGON_V
	RED_WAGON_H
	RED_BASE

	YELLOW_TRAIN_V
	YELLOW_TRAIN_H
	YELLOW_WAGON_V
	YELLOW_WAGON_H
	YELLOW_BASE

	GREEN_TRAIN_V
	GREEN_TRAIN_H
	GREEN_WAGON_V
	GREEN_WAGON_H
	GREEN_BASE

	EMPTY_BASE

	BTN_BACKGROUND
	LARGE_BTN_BACKGROUND
	LARGE_BTN_BACKGROUND_PRESSED
	SMALL_BTN_BACKGROUND
	SMALL_BTN_BACKGROUND_PRESSED
	GAME_NAME

	PIECE_HOLDER

	ICON_RED
	ICON_BLUE
	ICON_YELLOW
	ICON_GREEN
)

var textures = map[TextureId]rl.Texture2D{}

var tiles = map[uint32]rl.RenderTexture2D{}
var bases = map[models.PlayerColor]rl.RenderTexture2D{}

const TILESIZE = 40
const TRAIN_MOVE_TIME = time.Millisecond * 1000

func LoadTextures() {
	textures[RAIL_1WAY] = rl.LoadTexture("assets/rail/1way.png")
	textures[RAIL_2WAY] = rl.LoadTexture("assets/rail/2way.png")
	textures[RAIL_3WAY] = rl.LoadTexture("assets/rail/3way.png")
	textures[RAIL_4WAY] = rl.LoadTexture("assets/rail/4way.png")

	textures[TILE1] = rl.LoadTexture("assets/tiles/tile.png")
	textures[TILE2] = rl.LoadTexture("assets/tiles/tile1.png")
	textures[TILE3] = rl.LoadTexture("assets/tiles/tile2.png")
	textures[TILE4] = rl.LoadTexture("assets/tiles/tile3.png")
	textures[TILE5] = rl.LoadTexture("assets/tiles/tile4.png")

	textures[PIN_MINUS] = rl.LoadTexture("assets/tiles/pinMinus.png")
	textures[PIN_PLUS] = rl.LoadTexture("assets/tiles/pinPlus.png")

	textures[BACKGROUND] = rl.LoadTexture("assets/back.png")
	textures[BTN_BACKGROUND] = rl.LoadTexture("assets/buttonLarge.png")

	textures[LARGE_BTN_BACKGROUND] = rl.LoadTexture("assets/ui/extraLargeButton.png")
	textures[LARGE_BTN_BACKGROUND_PRESSED] = rl.LoadTexture("assets/ui/extraLargeButtonPressed.png")

	textures[SMALL_BTN_BACKGROUND] = rl.LoadTexture("assets/ui/smallButton.png")
	textures[SMALL_BTN_BACKGROUND_PRESSED] = rl.LoadTexture("assets/ui/smallButtonPressed.png")

	textures[GAME_NAME] = rl.LoadTexture("assets/gameName.png")
	textures[PIECE_HOLDER] = rl.LoadTexture("assets/puzzleHolder.png")

	textures[BLUE_TRAIN_V] = rl.LoadTexture("assets/BLUE/blueTrain.png")
	textures[BLUE_TRAIN_H] = rl.LoadTexture("assets/BLUE/blueTrainCooler.png")
	textures[BLUE_WAGON_V] = rl.LoadTexture("assets/BLUE/blueWagon.png")
	textures[BLUE_WAGON_H] = rl.LoadTexture("assets/BLUE/blueWagonCooler.png")
	textures[BLUE_BASE] = rl.LoadTexture("assets/rail/baseBlue.png")

	textures[GREEN_TRAIN_V] = rl.LoadTexture("assets/GREEN/greenTrain.png")
	textures[GREEN_TRAIN_H] = rl.LoadTexture("assets/GREEN/greenTrainCooler.png")
	textures[GREEN_WAGON_V] = rl.LoadTexture("assets/GREEN/greenWagon.png")
	textures[GREEN_WAGON_H] = rl.LoadTexture("assets/GREEN/greenWagonCooler.png")
	textures[GREEN_BASE] = rl.LoadTexture("assets/rail/baseGreen.png")

	textures[RED_TRAIN_V] = rl.LoadTexture("assets/RED/redTrain.png")
	textures[RED_TRAIN_H] = rl.LoadTexture("assets/RED/redTrainCooler.png")
	textures[RED_WAGON_V] = rl.LoadTexture("assets/RED/redWagon.png")
	textures[RED_WAGON_H] = rl.LoadTexture("assets/RED/redWagonCooler.png")
	textures[RED_BASE] = rl.LoadTexture("assets/rail/baseRed.png")

	textures[YELLOW_TRAIN_V] = rl.LoadTexture("assets/YELLOW/yellowTrain.png")
	textures[YELLOW_TRAIN_H] = rl.LoadTexture("assets/YELLOW/yellowTrainCooler.png")
	textures[YELLOW_WAGON_V] = rl.LoadTexture("assets/YELLOW/yellowWagon.png")
	textures[YELLOW_WAGON_H] = rl.LoadTexture("assets/YELLOW/yellowWagonCooler.png")
	textures[YELLOW_BASE] = rl.LoadTexture("assets/rail/baseYellow.png")
	
	textures[ICON_RED] = rl.LoadTexture("assets/icons/redSmall.png")
	textures[ICON_BLUE] = rl.LoadTexture("assets/icons/blueSmall.png")
	textures[ICON_YELLOW] = rl.LoadTexture("assets/icons/yellowSmall.png")
	textures[ICON_GREEN] = rl.LoadTexture("assets/icons/greenSmall.png")

	textures[EMPTY_BASE] = rl.LoadTexture("assets/baseEmpty.png")

	var pin_plus = textures[PIN_PLUS]
	var pin_minus = textures[PIN_MINUS]
	for _, id := range []TextureId{TILE1, TILE2, TILE3, TILE4, TILE5} {
		var tile = textures[id]
		_ = tile
		for bits := range 16 {
			var target = rl.LoadRenderTexture(TILESIZE + 32, TILESIZE + 32)
			rl.BeginTextureMode(target)
			
			rl.ClearBackground(rl.Color{R: 0, G: 0, B: 0, A: 0})


			rl.DrawTexturePro(tile,
				rl.NewRectangle(16, 16, float32(tile.Width) - 32, float32(tile.Height) - 32),
				rl.NewRectangle(16, 16, TILESIZE, TILESIZE),
				rl.NewVector2(0.0, 0.0),
				0.0, rl.White,
			)

			if (bits & 1 != 0) {
				rl.DrawTexturePro(pin_plus,
					rl.NewRectangle(28, 28, 8, 6),
					rl.NewRectangle(16 + TILESIZE / 2 - 4, 10, 8, 6),
					rl.NewVector2(0.0, 0.0),
					0.0, rl.White,
				)
			} else {
				rl.SetBlendFactors(rl.Zero, rl.OneMinusSrcAlpha, rl.FuncAdd)
				rl.SetBlendMode(rl.BlendCustom)
				rl.DrawTexturePro(pin_minus,
					rl.NewRectangle(28, 28, 8, 6),
					rl.NewRectangle(16 + TILESIZE / 2 - 4, 16, 8, 6),
					rl.NewVector2(0.0, 0.0),
					0.0, rl.White,
				)
				rl.SetBlendMode(rl.BlendAlpha)
			}
			if (bits & 2 != 0) {
				rl.DrawTexturePro(pin_plus,
					rl.NewRectangle(28, 28, 8, 6),
					rl.NewRectangle(16 + TILESIZE + 6, 16 + TILESIZE / 2 - 4, 8, 6),
					rl.NewVector2(0, 0),
					90.0, rl.White,
				)
			} else {
				rl.SetBlendFactors(rl.Zero, rl.OneMinusSrcAlpha, rl.FuncAdd)
				rl.SetBlendMode(rl.BlendCustom)
				rl.DrawTexturePro(pin_minus,
					rl.NewRectangle(28, 28, 8, 6),
					rl.NewRectangle(16 + TILESIZE, 16 + TILESIZE / 2 - 4, 8, 6),
					rl.NewVector2(0.0, 0.0),
					90.0, rl.White,
				)
				rl.SetBlendMode(rl.BlendAlpha)
			}
			if (bits & 4 != 0) {
				rl.DrawTexturePro(pin_plus,
					rl.NewRectangle(28, 28, 8, 6),
					rl.NewRectangle(16 + TILESIZE / 2 + 4, 16 + TILESIZE + 6, 8, 6),
					rl.NewVector2(0, 0),
					180.0, rl.White,
				)
			} else {
				rl.SetBlendFactors(rl.Zero, rl.OneMinusSrcAlpha, rl.FuncAdd)
				rl.SetBlendMode(rl.BlendCustom)
				rl.DrawTexturePro(pin_minus,
					rl.NewRectangle(28, 28, 8, 6),
					rl.NewRectangle(16 + TILESIZE / 2 + 4, 16 + TILESIZE, 8, 6),
					rl.NewVector2(0.0, 0.0),
					180.0, rl.White,
				)
				rl.SetBlendMode(rl.BlendAlpha)
			}
			if (bits & 8 != 0) {
				rl.DrawTexturePro(pin_plus,
					rl.NewRectangle(28, 28, 8, 6),
					rl.NewRectangle(16 - 6, 16 + TILESIZE / 2 + 4, 8, 6),
					rl.NewVector2(0, 0),
					270.0, rl.White,
				)
			} else {
				rl.SetBlendFactors(rl.Zero, rl.OneMinusSrcAlpha, rl.FuncAdd)
				rl.SetBlendMode(rl.BlendCustom)
				rl.DrawTexturePro(pin_minus,
					rl.NewRectangle(28, 28, 8, 6),
					rl.NewRectangle(16, 16 + TILESIZE / 2 + 4, 8, 6),
					rl.NewVector2(0.0, 0.0),
					270.0, rl.White,
				)
				rl.SetBlendMode(rl.BlendAlpha)
			}

			rl.EndTextureMode()
			tiles[uint32(bits) + 0x1000 * uint32(id)] = target
		}
	}

	for _, color := range []models.PlayerColor{models.RED, models.BLUE, 
							models.GREEN, models.YELLOW, models.NONE} {
		var id TextureId
		if color == models.RED { id = RED_BASE } else 
		if color == models.BLUE { id = BLUE_BASE } else 
		if color == models.GREEN { id = GREEN_BASE } else 
		if color == models.YELLOW { id = YELLOW_BASE } else { id = EMPTY_BASE }
		var tile = textures[id]

		var target = rl.LoadRenderTexture(TILESIZE + 32, TILESIZE + 32)
		rl.BeginTextureMode(target)
		rl.ClearBackground(rl.Color{R: 0, G: 0, B: 0, A: 0})

		rl.DrawTexturePro(tile,
			rl.NewRectangle(16, 16, float32(tile.Width) - 32, float32(tile.Height) - 32),
			rl.NewRectangle(16, 16, TILESIZE, TILESIZE),
			rl.NewVector2(0.0, 0.0),
			0.0, rl.White,
		)
		rl.DrawTexturePro(pin_plus,
			rl.NewRectangle(28, 28, 8, 6),
			rl.NewRectangle(16 + TILESIZE / 2 - 4, 10, 8, 6),
			rl.NewVector2(0.0, 0.0),
			0.0, rl.White,
		)
		rl.DrawTexturePro(pin_plus,
			rl.NewRectangle(28, 28, 8, 6),
			rl.NewRectangle(16 + TILESIZE + 6, 16 + TILESIZE / 2 - 4, 8, 6),
			rl.NewVector2(0, 0),
			90.0, rl.White,
		)
		rl.DrawTexturePro(pin_plus,
			rl.NewRectangle(28, 28, 8, 6),
			rl.NewRectangle(16 + TILESIZE / 2 + 4, 16 + TILESIZE + 6, 8, 6),
			rl.NewVector2(0, 0),
			180.0, rl.White,
		)
		rl.DrawTexturePro(pin_plus,
			rl.NewRectangle(28, 28, 8, 6),
			rl.NewRectangle(16 - 6, 16 + TILESIZE / 2 + 4, 8, 6),
			rl.NewVector2(0, 0),
			270.0, rl.White,
		)

		rl.EndTextureMode()
		bases[color] = target
	}
}


func RenderRail(x, y float32, piece* models.Piece) {
	var count = 0
	if piece.Connections[models.NORTH].IsConnected {
		count += 1
	}
	if piece.Connections[models.EAST].IsConnected {
		count += 1
	}
	if piece.Connections[models.SOUTH].IsConnected {
		count += 1
	}
	if piece.Connections[models.WEST].IsConnected {
		count += 1
	}

	if (count == 4) {
		var tex = textures[RAIL_4WAY]
		rl.DrawTexturePro(tex,
			rl.NewRectangle(16, 16, float32(tex.Width - 32), 
							float32(tex.Height - 32)),
			rl.NewRectangle(x * TILESIZE, y * TILESIZE,
							TILESIZE, TILESIZE),
			rl.NewVector2(0.0, 0.0),
			0.0, rl.White,
		)
	} else if (count == 3) {
		var tex = textures[RAIL_3WAY]
		if !piece.Connections[models.NORTH].IsConnected {
			rl.DrawTexturePro(tex,
				rl.NewRectangle(16, 16, float32(tex.Width - 32), 
								float32(tex.Height - 32)),
				rl.NewRectangle(x * TILESIZE + TILESIZE, 
								y * TILESIZE + TILESIZE,
								TILESIZE, TILESIZE),
				rl.NewVector2(0.0, 0.0),
				180.0, rl.White,
			)
		} else if !piece.Connections[models.WEST].IsConnected {
			rl.DrawTexturePro(tex,
				rl.NewRectangle(16, 16, float32(tex.Width - 32), 
								float32(tex.Height - 32)),
				rl.NewRectangle(x * TILESIZE + TILESIZE, 
								y * TILESIZE,
								TILESIZE, TILESIZE),
				rl.NewVector2(0.0, 0.0),
				90.0, rl.White,
			)
		} else if !piece.Connections[models.EAST].IsConnected {
			rl.DrawTexturePro(tex,
				rl.NewRectangle(16, 16, float32(tex.Width - 32), 
								float32(tex.Height - 32)),
				rl.NewRectangle(x * TILESIZE, 
								y * TILESIZE + TILESIZE,
								TILESIZE, TILESIZE),
				rl.NewVector2(0.0, 0.0),
				270.0, rl.White,
			)
		} else {
			rl.DrawTexturePro(tex,
				rl.NewRectangle(16, 16, float32(tex.Width - 32), 
								float32(tex.Height - 32)),
				rl.NewRectangle(x * TILESIZE, 
								y * TILESIZE,
								TILESIZE, TILESIZE),
				rl.NewVector2(0.0, 0.0),
				0.0, rl.White,
			)
		}
	} else if (count == 2) {
		if piece.Connections[models.WEST].IsConnected && 
		   piece.Connections[models.EAST].IsConnected {
			var tex	= textures[RAIL_1WAY]
			rl.DrawTexturePro(tex,
				rl.NewRectangle(16, 16, float32(tex.Width - 32), 
								float32(tex.Height - 32)),
				rl.NewRectangle(x * TILESIZE, 
								y * TILESIZE,
								TILESIZE, TILESIZE),
				rl.NewVector2(0.0, 0.0),
				0.0, rl.White,
			)
		} else if piece.Connections[models.SOUTH].IsConnected &&
				  piece.Connections[models.NORTH].IsConnected {
			var tex	= textures[RAIL_1WAY]
			rl.DrawTexturePro(tex,
				rl.NewRectangle(16, 16, float32(tex.Width - 32), 
								float32(tex.Height - 32)),
				rl.NewRectangle(x * TILESIZE + TILESIZE, 
								y * TILESIZE,
								TILESIZE, TILESIZE),
				rl.NewVector2(0.0, 0.0),
				90.0, rl.White,
			)
		} else if piece.Connections[models.EAST].IsConnected &&
				  piece.Connections[models.NORTH].IsConnected {
			var tex = textures[RAIL_2WAY]
			rl.DrawTexturePro(tex,
				rl.NewRectangle(16, 16, float32(tex.Width - 32), 
								float32(tex.Height - 32)),
				rl.NewRectangle(x * TILESIZE, 
								y * TILESIZE,
								TILESIZE, TILESIZE),
				rl.NewVector2(0.0, 0.0),
				0.0, rl.White,
			)
		} else if piece.Connections[models.EAST].IsConnected &&
				  piece.Connections[models.SOUTH].IsConnected {
			var tex = textures[RAIL_2WAY]
			rl.DrawTexturePro(tex,
				rl.NewRectangle(16, 16, float32(tex.Width - 32), 
								float32(tex.Height - 32)),
				rl.NewRectangle(x * TILESIZE + TILESIZE,
								y * TILESIZE,
								TILESIZE, TILESIZE),
				rl.NewVector2(0.0, 0.0),
				90.0, rl.White,
			)
		} else if piece.Connections[models.WEST].IsConnected &&
				  piece.Connections[models.SOUTH].IsConnected {
			var tex = textures[RAIL_2WAY]
			rl.DrawTexturePro(tex,
				rl.NewRectangle(16, 16, float32(tex.Width - 32), 
								float32(tex.Height - 32)),
				rl.NewRectangle(x * TILESIZE + TILESIZE,
								y * TILESIZE + TILESIZE,
								TILESIZE, TILESIZE),
				rl.NewVector2(0.0, 0.0),
				180.0, rl.White,
			)
		} else if piece.Connections[models.WEST].IsConnected &&
				  piece.Connections[models.NORTH].IsConnected {
			var tex = textures[RAIL_2WAY]
			rl.DrawTexturePro(tex,
				rl.NewRectangle(16, 16, float32(tex.Width - 32), 
								float32(tex.Height - 32)),
				rl.NewRectangle(x * TILESIZE,
								y * TILESIZE + TILESIZE,
								TILESIZE, TILESIZE),
				rl.NewVector2(0.0, 0.0),
				270.0, rl.White,
			)
		}
	}
}

func RenderPiece(x, y float32, piece *models.Piece) {
	var tile_bits = 0
	if !piece.Connections[models.NORTH].IsFemale {
		tile_bits |= 1
	}
	if !piece.Connections[models.EAST].IsFemale {
		tile_bits |= 2
	}
	if !piece.Connections[models.SOUTH].IsFemale {
		tile_bits |= 4
	}
	if !piece.Connections[models.WEST].IsFemale {
		tile_bits |= 8
	}

	var tile = tiles[uint32(tile_bits) + 0x1000 * uint32(TILE1)].Texture
	rl.DrawTexturePro(tile,
		rl.NewRectangle(0, 0, float32(tile.Width), -float32(tile.Height)),
		rl.NewRectangle(x * TILESIZE - 16, y * TILESIZE - 16,
						float32(tile.Width), float32(tile.Height)),
		rl.NewVector2(0.0, 0.0),
		0.0, rl.White,
	)
}

func RenderBackground() {
	var tex = textures[BACKGROUND]
	rl.DrawTexturePro(tex,
		rl.NewRectangle(0, 0, float32(tex.Width), float32(tex.Height)),
		rl.NewRectangle(0, 0, 1000, 1000),
		rl.NewVector2(0.0, 0.0),
		0.0, rl.White,
	)
}

func trainTex(ix int, dir models.Direction, color models.PlayerColor) rl.Texture2D {
	if ix == 0 {
		if dir == models.NORTH || dir == models.SOUTH {
			switch color {
			case models.RED:
				return textures[RED_TRAIN_V]
			case models.YELLOW:
				return textures[YELLOW_TRAIN_V]
			case models.GREEN:
				return textures[GREEN_TRAIN_V]
			case models.BLUE:
				return textures[BLUE_TRAIN_V]
			}
		} else {
			switch color {
			case models.RED:
				return textures[RED_TRAIN_H]
			case models.YELLOW:
				return textures[YELLOW_TRAIN_H]
			case models.GREEN:
				return textures[GREEN_TRAIN_H]
			case models.BLUE:
				return textures[BLUE_TRAIN_H]
			}
		}
	} else {
		if dir == models.NORTH || dir == models.SOUTH {
			switch color {
			case models.RED:
				return textures[RED_WAGON_V]
			case models.YELLOW:
				return textures[YELLOW_WAGON_V]
			case models.GREEN:
				return textures[GREEN_WAGON_V]
			case models.BLUE:
				return textures[BLUE_WAGON_V]
			}
		} else {
			switch color {
			case models.RED:
				return textures[RED_WAGON_H]
			case models.YELLOW:
				return textures[YELLOW_WAGON_H]
			case models.GREEN:
				return textures[GREEN_WAGON_H]
			case models.BLUE:
				return textures[BLUE_WAGON_H]
			}
		}
	}
	panic("Bad")
}

func RenderTrain(train *models.Train, stamp time.Time, color models.PlayerColor) {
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
			var tex = trainTex(ix, dir, color)
			switch dir {
			case models.NORTH:
				rl.DrawTexturePro(tex,
					rl.NewRectangle(0, 0, float32(tex.Width), -float32(tex.Height)),
					rl.NewRectangle(
						float32(part.X * TILESIZE) - float32(tex.Width) / 2 - 12,
						float32(part.Y * TILESIZE) - float32(tex.Height) / 2 + 8 - 
						float32(TILESIZE / 2 * traveled) - TILESIZE / 2,
						float32(tex.Width * 2), float32(tex.Height * 2),
					),
					rl.NewVector2(0.0, 0.0), 0.0, rl.White,
				)
			case models.SOUTH:
				rl.DrawTexturePro(tex,
					rl.NewRectangle(0, 0, float32(tex.Width), float32(tex.Height)),
					rl.NewRectangle(
						float32(part.X * TILESIZE) - float32(tex.Width) / 2 - 12,
						float32(part.Y * TILESIZE) - float32(tex.Height) / 2 + 8 +
						float32(TILESIZE / 2 * traveled) - TILESIZE / 2,
						float32(tex.Width * 2), float32(tex.Height * 2),
					),
					rl.NewVector2(0.0, 0.0), 0.0, rl.White,
				)
			case models.EAST:
				rl.DrawTexturePro(tex,
					rl.NewRectangle(0, 0, float32(tex.Width), float32(tex.Height)),
					rl.NewRectangle(
						float32(part.X * TILESIZE) - float32(tex.Width) / 2 - 16 +
						float32(TILESIZE / 2 * traveled),
						float32(part.Y * TILESIZE) - float32(tex.Height) / 2 - 12,
						float32(tex.Width * 2), float32(tex.Height * 2),
					),
					rl.NewVector2(0.0, 0.0), 0.0, rl.White,
				)
			case models.WEST:
				rl.DrawTexturePro(tex,
					rl.NewRectangle(0, 0, -float32(tex.Width), float32(tex.Height)),
					rl.NewRectangle(
						float32(part.X * TILESIZE) - float32(tex.Width) / 2 + 16 -
						float32(TILESIZE / 2 + TILESIZE / 2 * traveled),
						float32(part.Y * TILESIZE) - float32(tex.Height) / 2 - 12,
						float32(tex.Width * 2), float32(tex.Height * 2),
					),
					rl.NewVector2(0.0, 0.0), 0.0, rl.White,
				)
			}
		}
	} else {
		var traveled = passed.Seconds() / (TRAIN_MOVE_TIME / 2).Seconds()
		for ix, part := range(train.Parts) {
			var dir = from(ix)
			var tex = trainTex(ix, dir, color)
			switch dir {
			case models.NORTH:
				rl.DrawTexturePro(tex,
					rl.NewRectangle(0, 0, float32(tex.Width), float32(tex.Height)),
					rl.NewRectangle(
						float32(part.X * TILESIZE) - float32(tex.Width) / 2 - 12,
						float32(part.Y * TILESIZE) - float32(tex.Height) / 2 + 8 + 
						float32(TILESIZE / 2 * traveled) - TILESIZE,
						float32(tex.Width * 2), float32(tex.Height * 2),
					),
					rl.NewVector2(0.0, 0.0), 0.0, rl.White,
				)
			case models.SOUTH:
				rl.DrawTexturePro(tex,
					rl.NewRectangle(0, 0, float32(tex.Width), -float32(tex.Height)),
					rl.NewRectangle(
						float32(part.X * TILESIZE) - float32(tex.Width) / 2 - 12,
						float32(part.Y * TILESIZE) - float32(tex.Height) / 2 + 8 -
						float32(TILESIZE / 2 * traveled),
						float32(tex.Width * 2), float32(tex.Height * 2),
					),
					rl.NewVector2(0.0, 0.0), 0.0, rl.White,
				)
			case models.EAST:
				rl.DrawTexturePro(tex,
					rl.NewRectangle(0, 0, -float32(tex.Width), float32(tex.Height)),
					rl.NewRectangle(
						float32(part.X * TILESIZE) - float32(tex.Width) / 2 + 16 -
						float32(TILESIZE / 2 * traveled),
						float32(part.Y * TILESIZE) - float32(tex.Height) / 2 - 12,
						float32(tex.Width * 2), float32(tex.Height * 2),
					),
					rl.NewVector2(0.0, 0.0), 0.0, rl.White,
				)
			case models.WEST:
				rl.DrawTexturePro(tex,
					rl.NewRectangle(0, 0, float32(tex.Width), float32(tex.Height)),
					rl.NewRectangle(
						float32(part.X * TILESIZE) - float32(tex.Width) / 2 - TILESIZE / 2 - 16 +
						float32(TILESIZE / 2 * traveled),
						float32(part.Y * TILESIZE) - float32(tex.Height) / 2 - 12,
						float32(tex.Width * 2), float32(tex.Height * 2),
					),
					rl.NewVector2(0.0, 0.0), 0.0, rl.White,
				)
			}
		}
	}
}

func RenderBase(x, y float32, color models.PlayerColor) {
	var tile = bases[color].Texture
	rl.DrawTexturePro(tile,
		rl.NewRectangle(0, 0, float32(tile.Width), -float32(tile.Height)),
		rl.NewRectangle(x * TILESIZE - 16, y * TILESIZE - 16,
						float32(tile.Width), float32(tile.Height)),
		rl.NewVector2(0.0, 0.0),
		0.0, rl.White,
	)
}

func RenderButtonBackground(target rl.Rectangle, isPressed bool) {
	var tex = textures[LARGE_BTN_BACKGROUND]
	if isPressed {
		tex = textures[LARGE_BTN_BACKGROUND_PRESSED]
	}
	rl.DrawTexturePro(tex,
	    // magic numbers are offsets bc btn texture is weird
		rl.NewRectangle(
			0, 37,
			float32(tex.Width),
			float32(tex.Height) - (35 * 2),
		),
		target,
		rl.Vector2Zero(), 0.0, 
		rl.White)
}

func RenderSmallButtonBackground(target rl.Rectangle, isPressed bool) {
	var tex = textures[SMALL_BTN_BACKGROUND]
	if isPressed {
		tex = textures[SMALL_BTN_BACKGROUND_PRESSED]
	}
	rl.DrawTexturePro(tex,
	    // magic numbers are offsets bc btn texture is weird
		rl.NewRectangle(
			0, 0,
			float32(tex.Width),
			float32(tex.Height) + 1,
		),
		target,
		rl.Vector2Zero(), 0.0, 
		rl.White)
}


func RenderGameName(target rl.Rectangle) {
	var tex = textures[GAME_NAME]
	rl.DrawTexturePro(tex,
	    // magic numbers are offsets bc btn texture is weird
		rl.NewRectangle(
			0, 0, float32(tex.Width), float32(tex.Height),
		),
		target,
		rl.Vector2Zero(), 0.0, 
		rl.White)
}

// scale relative to full width
func RenderPieceHolder(scale float32) {
	var tex = textures[PIECE_HOLDER]

	var trg_width = float32(rl.GetScreenWidth()) * scale
	var trg_height = (trg_width / float32(tex.Width)) * float32(tex.Height)
	var target = rl.Rectangle {
		X: (float32(rl.GetScreenWidth()) - trg_width) / 2,
		Y: float32(rl.GetScreenHeight()) - trg_height,
		Width: trg_width,
		Height: trg_height,
	}

	rl.DrawTexturePro(tex,
		rl.NewRectangle(0, 0, float32(tex.Width), float32(tex.Height)),
		target,
		rl.Vector2Zero(), 0.0, 
		rl.White)
}

func RenderMyIcon(color models.PlayerColor) {
	var tex = textures[ICON_RED]
	switch color {
		case models.BLUE:
			tex = textures[ICON_BLUE]
		case models.GREEN:
			tex = textures[ICON_GREEN]
		case models.YELLOW:
			tex = textures[ICON_YELLOW]
	}

	var w = tex.Width - 60
	var h = tex.Height

	var target = rl.Rectangle {
		X: 0,
		Y: float32(rl.GetScreenHeight() - 100),
		Height: 100,
		Width: float32(100 * h / w),
	}

	rl.DrawTexturePro(tex,
		rl.NewRectangle(31, 34, float32(tex.Width) - (12), float32(tex.Height) - (34 * 2)),
		target,
		rl.Vector2Zero(), 0.0, 
		rl.White)
}
