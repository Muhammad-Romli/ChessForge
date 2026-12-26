package board

import "github.com/Muhammad-Romli/ChessForge/internal/game/pieces"

type Board struct {
	size  int
	Grids map[pieces.Position]pieces.Piece
}

const DefaultBoardSize = 8

func New(size int) *Board {
	return &Board{
		Grids: make(map[pieces.Position]pieces.Piece),
	}
}

func (b *Board) SetUpBoard() {
	for i := range DefaultBoardSize {
		whitePos := pieces.NewPosition(i, 1) // index start from 0
		blackPos := pieces.NewPosition(i, 6)
		b.Grids[whitePos] = pieces.NewPawn(whitePos, pieces.White)
		b.Grids[blackPos] = pieces.NewPawn(blackPos, pieces.Black)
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

func (b *Board) Move(self pieces.Piece, from pieces.Position, to pieces.Position) (bool, error) {
	if {

	}
}