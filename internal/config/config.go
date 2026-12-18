package config

import (
	"uuid"

	"github.com/Muhammad-Romli/ChessForge/internal/game/board"
)

type Config struct {
	DatabaseURL string
	Port        int
}

type GameConfig struct {
	Id    uuid.UUID
	Board board.Board
	Turn  bool
}

func newConfig()
