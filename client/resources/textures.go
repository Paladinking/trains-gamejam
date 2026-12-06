package resources

import (
	"github.com/Paladinking/trains-gamejam/common/models"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type TextureId uint8

const (
	RAIL_1WAY TextureId = iota
	RAIL_2WAY
	RAIL_3WAY
	RAIL_4WAY

	BASE_BLUE
	BASE_GREEN
	BASE_RED
	BASE_YELLOW

	TILE1
	TILE2
	TILE3
	TILE4
	TILE5

	PIN_MINUS
	PIN_PLUS

	BACKGROUND
)

var textures = map[TextureId]rl.Texture2D{}

var tiles = map[uint32]rl.RenderTexture2D{}

const TILESIZE = 40

func LoadTextures() {
	textures[RAIL_1WAY] = rl.LoadTexture("assets/rail/1way.png")
	textures[RAIL_2WAY] = rl.LoadTexture("assets/rail/2way.png")
	textures[RAIL_3WAY] = rl.LoadTexture("assets/rail/3way.png")
	textures[RAIL_4WAY] = rl.LoadTexture("assets/rail/4way.png")

	textures[BASE_BLUE] = rl.LoadTexture("assets/rail/baseBlue.png")
	textures[BASE_GREEN] = rl.LoadTexture("assets/rail/baseGreen.png")
	textures[BASE_RED] = rl.LoadTexture("assets/rail/baseRed.png")
	textures[BASE_YELLOW] = rl.LoadTexture("assets/rail/baseYellow.png")

	textures[TILE1] = rl.LoadTexture("assets/tiles/tile.png")
	textures[TILE2] = rl.LoadTexture("assets/tiles/tile1.png")
	textures[TILE3] = rl.LoadTexture("assets/tiles/tile2.png")
	textures[TILE4] = rl.LoadTexture("assets/tiles/tile3.png")
	textures[TILE5] = rl.LoadTexture("assets/tiles/tile4.png")

	textures[PIN_MINUS] = rl.LoadTexture("assets/tiles/pinMinus.png")
	textures[PIN_PLUS] = rl.LoadTexture("assets/tiles/pinPlus.png")

	textures[BACKGROUND] = rl.LoadTexture("assets/back.png")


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
