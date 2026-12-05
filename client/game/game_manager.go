package game

import "log/slog"

type Scene interface {
	Update()
	Draw()

	// if returned true the previous scene in the stack will be drawn
	IsTransparent() bool
	GetName() string
}

type GameState struct {
	// Pass the state here
}

type Game struct {
	State *GameState

	SceneStack []Scene
}

func NewGame(state *GameState) *Game {
	return &Game {
		State: state,

		SceneStack: make([]Scene, 0, 8),
	}
}

func (self *Game) ShouldClose() bool {
	return len(self.SceneStack) == 0
}

func (self *Game) getCurrentScene() Scene {
	if self.ShouldClose() {
		return nil
	}

	return self.SceneStack[len(self.SceneStack) - 1]
}

func (self *Game) AddScene(newScene Scene) {
	slog.Info("Adding a scene to the stack", 
		slog.String("Scene name", newScene.GetName()))
	self.SceneStack = append(self.SceneStack, newScene)
}

func (self *Game) PopScene() {
	if self.ShouldClose() { return }
	slog.Info("Deleting a scene from the stack", 
		slog.String("Scene name", self.getCurrentScene().GetName()))
	self.SceneStack = self.SceneStack[:len(self.SceneStack) - 1]
}

func (self *Game) Update() {
	var scene = self.getCurrentScene()
	scene.Update()
}

func (self *Game) Draw() {
	var idx = len(self.SceneStack) - 1
	for idx >= 0 {
		var scene = self.SceneStack[idx]
		scene.Draw()
		if !scene.IsTransparent() { break }
	}
}
