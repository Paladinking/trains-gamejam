package ui

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Button struct {
	Location rl.Rectangle
	OnClick func()
	DrawFunc func(*rl.Rectangle)
}

func (self *Button) Update() {
	if rl.IsMouseButtonReleased(rl.MouseButtonLeft) {
		fmt.Println(rl.GetMousePosition())
		fmt.Println(self.Location)
	}

	if rl.CheckCollisionPointRec(rl.GetMousePosition(), self.Location) && 
		rl.IsMouseButtonReleased(rl.MouseButtonLeft) {
		self.OnClick()
	}
}

func (self *Button) Draw(rec rl.Rectangle) {
	self.Location = rec
	self.DrawFunc(&rec)
}
