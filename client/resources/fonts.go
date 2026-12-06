package resources

import rl "github.com/gen2brain/raylib-go/raylib"

var MainFont rl.Font

func LoadFonts() {
	MainFont = rl.LoadFont("assets/fonts/Press_Start_2P/PressStart2P-Regular.ttf")
}
