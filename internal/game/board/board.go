package board

import "github.com/Muhammad-Romli/ChessForge/internal/game/pieces"

type Board [8][8]pieces.Piece

var BoardSize = 8

func setUp() Board {
	instanceBoard := Board{}
	return instanceBoard
}
