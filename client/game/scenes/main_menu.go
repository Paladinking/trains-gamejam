package scenes

import (
	"fmt"
	"log/slog"
	"sync"

	"github.com/Paladinking/trains-gamejam/client/connection"
	"github.com/Paladinking/trains-gamejam/client/game"
	"github.com/Paladinking/trains-gamejam/client/game/scenes/ui"
	"github.com/Paladinking/trains-gamejam/common/models"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type MainMenu struct {
	game *game.Game

	mut sync.Mutex
	Lobbies []*models.LobbyView

	// elements
	ConnectButtons []*ui.Button
	NewGameButton *ui.Button
}

func draw_new_game_btn(target *rl.Rectangle) {
	var len = rl.MeasureText("New lobby", 30)
	target.X -= 10
	target.Y -= 10
	target.Width -= 20
	target.Height -= 20
	rl.DrawRectangleRec(*target, rl.Brown)
	rl.DrawText("New lobby", 
		int32(target.X + (target.Width - float32(len)) / 2),
		int32(target.Y + (target.Height - 30) / 2),
		30, rl.Black,
	)
}

func NewMainMenu(parent *game.Game) *MainMenu {
	var outp = &MainMenu {
		game: parent,

		Lobbies: []*models.LobbyView{},
		mut: sync.Mutex{},

		NewGameButton: &ui.Button{
			DrawFunc: draw_new_game_btn,
			OnClick: func() {
				fmt.Println("flag")

				var val, err = connection.GetNewLobby(parent.State.Api_URL)
				if err != nil {
					slog.Error("Failed to create a new lobby",
						slog.String("error", err.Error()))
					return
				}

				var connection = connection.NewServerConnection()
				connection.Connect(val.WsUrl)

				parent.AddScene(NewGameScene(parent, connection))
			},
		},
	}
	outp.refresh_lobbies()
	return outp
}

func (self *MainMenu) Update() {
	self.NewGameButton.Update()
}

func (self *MainMenu) refresh_lobbies() {
	go func() {
		var lobbies, err = connection.GetLobbiesList(self.game.State.Api_URL)
		if err != nil {
			slog.Error("Failed to get the lobby list", 
				slog.String("error", err.Error()))
			return
		}

		self.mut.Lock()
		defer self.mut.Unlock()

		self.Lobbies = lobbies
	}()
}

func (self *MainMenu) Draw() {
	rl.ClearBackground(rl.SkyBlue)
	rl.DrawText("main menu", 0, 0, 32, rl.Gray)
	self.NewGameButton.Draw(rl.Rectangle {
		X: float32((rl.GetScreenWidth() / 5)),
		Y: float32(rl.GetScreenHeight() - rl.GetScreenHeight() / 5),
		Width: float32(rl.GetScreenWidth() / 5 * 3),
		Height: float32(rl.GetScreenHeight() / 5),
	})
}

func (self *MainMenu) IsTransparent() bool {
	return false
}

func (self *MainMenu) GetName() string {
	return "Main menu"
}
