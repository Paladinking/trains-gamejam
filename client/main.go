package main

import (
	"github.com/Paladinking/trains-gamejam/client/game"
	"github.com/Paladinking/trains-gamejam/client/game/scenes"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.SetConfigFlags(rl.FlagMsaa4xHint)
	rl.InitWindow(1000, 1000, "trains")

	var game = game.NewGame(&game.GameState {
		Api_URL: "http://localhost:1337",
	})

	game.AddScene(scenes.NewMainMenu(game))

	for !rl.WindowShouldClose() {
		game.Update()
		rl.ClearBackground(rl.SkyBlue)
		game.Draw()
		rl.EndDrawing()
	}

	rl.CloseWindow()
}
