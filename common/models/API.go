package models

import "github.com/google/uuid"

type Lobby struct {
	Id      uuid.UUID
	Name    string
	Players []string
}

