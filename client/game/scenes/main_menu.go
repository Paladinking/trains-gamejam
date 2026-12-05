package scenes

import (
	"github.com/Paladinking/trains-gamejam/client/game"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type MainMenu struct {
	game *game.Game
}

func NewMainMenu(parent *game.Game) *MainMenu {
	return &MainMenu {
		game: parent,
	}
}

func (self *MainMenu) Update() {
	if (rl.IsMouseButtonPressed(rl.MouseButtonLeft)) {
		self.game.AddScene(NewGameScene(self.game))
	}
}

func (self *MainMenu) Draw() {
	rl.ClearBackground(rl.SkyBlue)
	rl.DrawText("main menu", 0, 0, 32, rl.Gray)
}

func (self *MainMenu) IsTransparent() bool {
	return false
}

func (self *MainMenu) GetName() string {
	return "Main menu"
}
