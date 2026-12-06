package main

import (
	"github.com/Paladinking/trains-gamejam/client/game"
	"github.com/Paladinking/trains-gamejam/client/game/scenes"
	"github.com/Paladinking/trains-gamejam/client/resources"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.SetConfigFlags(rl.FlagMsaa4xHint)
	rl.SetExitKey(rl.KeyNull)
	rl.InitWindow(1000, 1000, "trains")

	resources.LoadTextures()
	resources.LoadSounds()
	resources.LoadFonts()

	var game = game.NewGame(&game.GameState {
		// Api_URL: "http://192.168.110.109:1337",
		Api_URL: "http://localhost:1337",
	})

	game.AddScene(scenes.NewMainMenu(game))

	for !rl.WindowShouldClose() {
		game.Update()
		rl.BeginDrawing()
		rl.ClearBackground(rl.SkyBlue)
		game.Draw()
		rl.DrawFPS(0, 0)
		rl.EndDrawing()
	}

	rl.CloseWindow()
}
