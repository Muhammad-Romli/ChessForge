package pieces

type King struct {
	IsWhite  bool
	Location Position
	IsAlive  bool
	HasMove  bool
}

func NewKing(position Position, isWhite bool) *King {
	return &King{
		IsAlive:  true,
		IsWhite:  isWhite,
		Location: position,
		HasMove:  false,
	}
}

var kingOffsets = [8]struct{ row, col int }{
	{-1, -1}, {-1, 0}, {-1, 1},
	{0, -1}, {0, 1},
	{1, -1}, {1, 0}, {1, 1},
}

func (k *King) Moves(board BoardView) []Position {
	moves := make([]Position, 0, len(kingOffsets))

	for _, o := range kingOffsets {
		target := newPosition(k.Location.Row+o.row, k.Location.Column+o.col)
		if !board.InBounds(target) {
			continue
		}
		if piece, occupied := board.PieceAt(target); occupied && piece.GetColor() == k.Color {
			continue
		}
		moves = append(moves, target)
	}

	return moves
}
