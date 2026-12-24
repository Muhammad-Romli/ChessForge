package board

import "github.com/Muhammad-Romli/ChessForge/internal/game/pieces"

type Board struct {
	size    int
	pieceAt map[pieces.Position]pieces.Piece
}

const DefaultSize = 8

func New(size int) *Board {
	return &Board{
		size:    size,
		pieceAt: make(map[pieces.Position]pieces.Piece),
	}
}

// InBounds reports whether p is inside the board.
func (b *Board) InBounds(p pieces.Position) bool {
	return p.Row >= 0 && p.Row < b.size && p.Column >= 0 && p.Column < b.size
}

func (b *Board) PieceAt(pos pieces.Position) (pieces.Piece, bool) {
	piece, ok := b.pieceAt[pos]
	return piece, ok
}
