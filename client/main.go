package main

import (
	"github.com/Paladinking/trains-gamejam/client/game"
	"github.com/Paladinking/trains-gamejam/client/game/scenes"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.SetConfigFlags(rl.FlagMsaa4xHint)
	rl.InitWindow(800, 600, "trains")

	var game = game.NewGame(&game.GameState {
	})

	game.AddScene(scenes.NewMainMenu(game))

	for !rl.WindowShouldClose() {
		game.Update()
		rl.BeginDrawing()
		rl.ClearBackground(rl.SkyBlue)
		game.Draw()
		rl.EndDrawing()
	}

	rl.CloseWindow()
}
