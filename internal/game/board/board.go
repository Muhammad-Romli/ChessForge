package board

import (
	"fmt"
	"slices"

	"github.com/Muhammad-Romli/ChessForge/internal/game/pieces"
)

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
	piece, ok := b.Grids[pos]
	return piece, ok
}

func (b *Board) Move(from, to pieces.Position) error {

	self, ok := b.PieceAt(from)
	if !ok {
		return fmt.Errorf("no piece at %v", from)
	}
	// covers bounds, own color and movement rules
	if !slices.Contains(self.PossibleMoves(b), to) {
		return fmt.Errorf("illegal move from %v to %v", from, to)
	}

	// Safety net: PossibleMoves should already exclude these.
	// Kept here in case a piece's implementation forgets.
	if !b.InBounds(to) {
		return fmt.Errorf("%v is outside the board", to)
	}
	if target, ok := b.PieceAt(to); ok && target.Color() == self.Color() {
		return fmt.Errorf("%v is occupied by your own piece", to)
	}

	delete(b.Grids, from)
	b.Grids[to] = self
	self.SetPiecePosition(to, b)
	return nil
}

func (b *Board) Size() int {
	return b.size
}
