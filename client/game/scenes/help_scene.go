package scenes

import (
	"github.com/Paladinking/trains-gamejam/client/game"
	"github.com/Paladinking/trains-gamejam/client/game/scenes/ui"
	"github.com/Paladinking/trains-gamejam/client/resources"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type HelpScene struct {
	parent *game.Game
	exitBtn *ui.Button
}

const help = `
	Welcome to the Trainpasser! In this game your
	task is to claim other player's bases with your
	train. If you capture all the bases, you win! 
	To do that, you have to build a world out of 
	random puzzle pieces. Your train will travel
	using them, but be aware - other players might
	use them as well! If you lose all your bases,
	you are out. 

	The pieces only connect if both the side and 
	the rail connection match. If your train 
	reaches the end of the way, it dies. There
	is no penalty but it will take some time for
	it to reappear.

	You drag and drop pieces on the field to put
	them. If you right-click one, you can reroll
	it. All those action can be done with some 
	cooldown indicated on top of the screen.
	You can also rotate the piece you are holding
	for free by pressing 'e' key.

	This game was made for the Mini Jam 225 game
	jam. Hope you enjoy!
`

const exit_btn_size int = 100

func draw_exit_btn(target *rl.Rectangle, is_pressed bool) {
	var font_size float32 = 60
	var len = rl.MeasureTextEx(resources.MainFont, "X", font_size, 0)

	var x_offset = int32(target.X) + int32((target.Width - len.X) / 2)
	var y_offset = target.Y + ((target.Height- len.Y) / 2) - 10

	if is_pressed {
		y_offset += 10
	}

	resources.RenderSmallButtonBackground(*target, is_pressed)
	rl.DrawTextEx(resources.MainFont, "X", rl.Vector2{
		X: float32(x_offset),
		Y: float32(y_offset),
	}, font_size, 0, text_color)

}

func NewHelpScene(parent *game.Game) *HelpScene {
	return &HelpScene {
		parent: parent,
		exitBtn: &ui.Button{
			DrawFunc: draw_exit_btn,
			OnClick: func() {
				parent.PopScene()
			},
		},
	}
}

func (self *HelpScene) Update() {
	self.exitBtn.Update()
}

func (self *HelpScene) Draw() {
	resources.RenderBackground()
	self.exitBtn.Draw(rl.Rectangle {
		X: 0,
		Y: float32(rl.GetScreenHeight() - exit_btn_size),
		Width: float32(exit_btn_size),
		Height: float32(exit_btn_size),
	})

	rl.DrawTextEx(resources.MainFont, help, rl.Vector2 {
		X: 10,
		Y: 10,
	}, 20, 0, text_color)
}

func (self *HelpScene) IsTransparent() bool {
	return false
}

func (self *HelpScene) GetName() string {
	return "help"
}
