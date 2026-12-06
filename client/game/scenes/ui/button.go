package ui

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Button struct {
	Location rl.Rectangle
	IsPressed bool
	OnClick func()
	DrawFunc func(*rl.Rectangle, bool)
}

func (self *Button) Update() {
	self.IsPressed = false

	if rl.IsMouseButtonReleased(rl.MouseButtonLeft) {
		fmt.Println(rl.GetMousePosition())
		fmt.Println(self.Location)
	}

	if rl.CheckCollisionPointRec(rl.GetMousePosition(), self.Location) {
		self.IsPressed = rl.IsMouseButtonDown(rl.MouseButtonLeft)

		if rl.IsMouseButtonReleased(rl.MouseButtonLeft) {
			self.OnClick()
		}
	}
}

func (self *Button) Draw(rec rl.Rectangle) {
	self.Location = rec
	self.DrawFunc(&rec, self.IsPressed)
}
