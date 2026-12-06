package scenes

import (
	"fmt"
	"log/slog"
	"sync"

	"github.com/Paladinking/trains-gamejam/client/connection"
	"github.com/Paladinking/trains-gamejam/client/game"
	"github.com/Paladinking/trains-gamejam/client/game/scenes/ui"
	"github.com/Paladinking/trains-gamejam/client/resources"
	"github.com/Paladinking/trains-gamejam/common/models"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// the amount of lobbies on the screen
const LOBBIES_BT_HEIGH float32 = 200
const LOBBIES_SHOWN int = 3
const SCROLL_THRESHOLD float32 = 1
const SCROLL_SPEED = 5.0

const game_name = "CHANGE ME"

type MainMenu struct {
	game *game.Game

	mut sync.Mutex
	Lobbies []*models.LobbyView

	// elements
	ConnectButtons []*ui.Button
	NewGameButton *ui.Button
	RefreshGameButton *ui.Button

	lobbiesScroll int
	scroll_acc float32
}

func draw_labeled_btn(target *rl.Rectangle, label string, font_size float32) {
	var len = rl.MeasureTextEx(resources.MainFont, label, font_size, 0)
	target.X -= 10
	target.Y -= 10
	target.Width -= 20
	target.Height -= 20

	var x_offset = int32(target.X) + int32((target.Width - len.X) / 2)
	var y_offset = target.Y + ((target.Height- len.Y) / 2)

	rl.DrawRectangleRec(*target, rl.Brown)
	rl.DrawTextEx(resources.MainFont, label, rl.Vector2{
		X: float32(x_offset),
		Y: float32(y_offset),
	}, font_size, 0, rl.Black)
}

func draw_refresh_button(target *rl.Rectangle) {
	draw_labeled_btn(target, "Refresh", 20)
}

func draw_new_game_btn(target *rl.Rectangle) {
	draw_labeled_btn(target, "New lobby", 30)
}

func get_lobby_btn_draw_func(view *models.LobbyView) func(*rl.Rectangle) {
	var players_str = fmt.Sprintf("%d/4 players", view.PlayerCount)
	return func(target *rl.Rectangle) {
		var title_name_size = rl.MeasureTextEx(resources.MainFont, view.Name, 30, 0)
		target.X -= 10
		target.Y -= 10
		target.Width -= 20
		target.Height -= 20

		var y_offset = target.Y + ((target.Height- title_name_size.Y) / 2)

		rl.DrawRectangleRec(*target, rl.Brown)
		rl.DrawTextEx(resources.MainFont, view.Name, rl.Vector2 {
			X: target.X + 10,
			Y: float32(y_offset),
		}, 30, 0, rl.Black)

		rl.DrawTextEx(resources.MainFont, players_str, rl.Vector2 {
			X: target.X + 10,
			Y: float32(y_offset) + 30,
		}, 30, 0, rl.Black)
	}
}


func NewMainMenu(parent *game.Game) *MainMenu {
	var outp = &MainMenu {
		game: parent,

		Lobbies: []*models.LobbyView{},
		lobbiesScroll: 0,
		scroll_acc: 0,
		mut: sync.Mutex{},

		NewGameButton: &ui.Button{
			DrawFunc: draw_new_game_btn,
			OnClick: func() {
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

		RefreshGameButton: &ui.Button{
			DrawFunc: draw_refresh_button,
		},
	}


	outp.refresh_lobbies()
	outp.RefreshGameButton.OnClick = outp.refresh_lobbies
	return outp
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

		clear(self.ConnectButtons)
		self.ConnectButtons = self.ConnectButtons[:0]

		for _, v := range lobbies {
			self.ConnectButtons = append(self.ConnectButtons, &ui.Button{
				DrawFunc: get_lobby_btn_draw_func(v),
				OnClick: func() {
					var val, err = connection.GetLobbyConn(self.game.State.Api_URL, v)
					if err != nil {
						slog.Error("Failed to create a new lobby",
							slog.String("error", err.Error()))
						return
					}

					var connection = connection.NewServerConnection()
					connection.Connect(val.WsUrl)
					self.game.AddScene(NewGameScene(self.game, connection))
				},
			})
		}
	}()
}

func (self *MainMenu) get_viewable_conn_btns() []*ui.Button {
	if len(self.ConnectButtons) <= LOBBIES_SHOWN {
		self.lobbiesScroll = 0
		return self.ConnectButtons
	}

	if self.lobbiesScroll >= len(self.ConnectButtons) {
		self.lobbiesScroll = len(self.ConnectButtons) - LOBBIES_SHOWN
	}

	var end = self.lobbiesScroll + LOBBIES_SHOWN
	if end > len(self.ConnectButtons) {
		end = len(self.ConnectButtons)
	}

	return self.ConnectButtons[self.lobbiesScroll:end]
}

func (self *MainMenu) Update() {
	self.NewGameButton.Update()
	self.RefreshGameButton.Update()
	var btns = self.get_viewable_conn_btns()
	for _, v := range btns {
		v.Update()
	}

	self.scroll_acc -= rl.GetMouseWheelMove() * SCROLL_SPEED
	// fmt.Printf("Mouse scroll: %d\n", self.scroll_acc)
	for self.scroll_acc > SCROLL_THRESHOLD {
		self.lobbiesScroll += 1
		self.scroll_acc -= SCROLL_THRESHOLD
	}
	for self.scroll_acc < -SCROLL_THRESHOLD {
		if self.lobbiesScroll == 0 {
			self.scroll_acc = 0
			break
		}
		self.lobbiesScroll -= 1
		self.scroll_acc += SCROLL_THRESHOLD
	}
}

func draw_text_center(y float32, text string, height float32, color rl.Color) {
	var len = rl.MeasureTextEx(resources.MainFont, text, height, 0)
	var x_offset = int32((rl.GetScreenWidth() - int(len.X)) / 2)
	var y_offset = (height - len.Y) / 2
	rl.DrawTextEx(resources.MainFont, text, rl.Vector2 {
		X: float32(x_offset),
		Y: float32(y_offset) + y,
	}, height, 0, color)
}

func draw_name(height int) {
	draw_text_center(0, game_name, 50, rl.Gray)
}

func (self *MainMenu) draw_connect_btns(y_offset float32) {
	var lobbies = self.get_viewable_conn_btns()
	var x_offset = 50

	var acc = y_offset
	for _, btn := range lobbies {
		btn.Draw(rl.Rectangle {
			X: float32(x_offset),
			Y: acc,
			Width: float32(rl.GetScreenWidth() - x_offset),
			Height: LOBBIES_BT_HEIGH,
		})

		acc += LOBBIES_BT_HEIGH
	}
}

func (self *MainMenu) draw_scrollbar(target rl.Rectangle) {
	var btns = self.get_viewable_conn_btns()
	if (len(btns) < LOBBIES_SHOWN) { return }

	var unit = target.Height / float32(len(self.ConnectButtons))
	var height = unit * float32(LOBBIES_SHOWN)
	var offset = unit * float32(self.lobbiesScroll)

	rl.DrawRectangleRec(rl.Rectangle {
		X: target.X,
		Y: target.Y + offset,
		Width: target.Width,
		Height: height,
	}, rl.LightGray)
}

func (self *MainMenu) Draw() {
	rl.ClearBackground(rl.SkyBlue)
	draw_name(100)
	draw_text_center(100, "Lobbies", 30, rl.Gray)
	self.draw_connect_btns(150)

	var lobbies = self.get_viewable_conn_btns()

	self.draw_scrollbar(rl.Rectangle {
		X: 20, Y: 150,
		Width: 15, Height: float32(len(lobbies)) * LOBBIES_BT_HEIGH,
	})

	var refresh_btn_pos = 150 + float32(int(LOBBIES_BT_HEIGH) * LOBBIES_SHOWN)
	self.RefreshGameButton.Draw(rl.Rectangle {
		X: float32((rl.GetScreenWidth() / 3)),
		Y: refresh_btn_pos,
		Width: float32(rl.GetScreenHeight() / 3),
		Height: 100,
	})

	self.NewGameButton.Draw(rl.Rectangle {
		X: float32((rl.GetScreenWidth() / 5)),
		Y: float32(rl.GetScreenHeight() - rl.GetScreenHeight() / 7),
		Width: float32(rl.GetScreenWidth() / 5 * 3),
		Height: float32(rl.GetScreenHeight() / 7),
	})
}

func (self *MainMenu) IsTransparent() bool {
	return false
}

func (self *MainMenu) GetName() string {
	return "Main menu"
}
