package scenes

import (
	"github.com/Paladinking/trains-gamejam/client/game"
	"github.com/Paladinking/trains-gamejam/client/game/scenes/ui"
	"github.com/Paladinking/trains-gamejam/client/resources"
	"github.com/Paladinking/trains-gamejam/common/models"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type WinScene struct {
	parent *game.Game
	exitBtn *ui.Button
	winner models.PlayerColor
	won bool
}

const you_win = `You won!`

func NewWinScene(parent *game.Game, winner models.PlayerColor, won bool) *WinScene {
	return &WinScene {
		parent: parent,
		exitBtn: &ui.Button{
			DrawFunc: draw_exit_btn,
			OnClick: func() {
				parent.PopScene()
				parent.PopScene()
			},
		},
		winner: winner,
		won: won,
	}
}

func (self *WinScene) Update() {
	self.exitBtn.Update()
}

func (self *WinScene) Draw() {
	resources.RenderBackground()
	self.exitBtn.Draw(rl.Rectangle {
		X: 0,
		Y: float32(rl.GetScreenHeight() - exit_btn_size),
		Width: float32(exit_btn_size),
		Height: float32(exit_btn_size),
	})

	var text = "You won!"
	if !self.won {
		if self.winner == models.BLUE {
			text = "Blue player won"
		} else if self.winner == models.RED {
			text = "Red player won"
		} else if self.winner == models.GREEN {
			text = "Green player won"
		} else {
			text = "Yellow player won"
		}
	}

	rl.DrawTextEx(resources.MainFont, text, rl.Vector2 {
		X: 10,
		Y: 10,
	}, 20, 0, text_color)
}

func (self *WinScene) IsTransparent() bool {
	return false
}

func (self *WinScene) GetName() string {
	return "victory"
}

