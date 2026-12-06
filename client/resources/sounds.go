package resources

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type SoundId uint8

const (
	PLACE_TILE SoundId = iota
	INVALID_TILE
	LOBBY_JOIN
	TRAIN_DEPART
)

var sounds = map[SoundId]rl.Sound{}


func PlaySound(id SoundId) {
	rl.PlaySound(sounds[id])
}

func LoadSounds() {
	rl.InitAudioDevice()

	sounds[PLACE_TILE] = rl.LoadSound("assets/sfx/arrow.wav")
	sounds[INVALID_TILE] = rl.LoadSound("assets/sfx/incorrectpalce.wav")
	sounds[LOBBY_JOIN] = rl.LoadSound("assets/sfx/lobbyjoin.wav")
	sounds[TRAIN_DEPART] = rl.LoadSound("assets/sfx/traindeparting.wav")
}
