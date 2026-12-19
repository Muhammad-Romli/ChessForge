package board

import "github.com/Muhammad-Romli/ChessForge/internal/game/pieces"

var BoardSize = 8

type Board struct {
	size    int
	squares map[pieces.Position]pieces.Piece
}

func New() *Board {
	return &Board{size: BoardSize, squares: map[pieces.Position]pieces.Piece{}}
}

func (b *Board) Size() int { return b.size }

func (b *Board) InBounds(p pieces.Position) bool {
	// I think we need to make InBounds for move instead of position
	// Because Inbounds move prevent Outbound positions
	return p.Row >= 0 && p.Row < b.size && p.Column >= 0 && p.Column < b.size
}
