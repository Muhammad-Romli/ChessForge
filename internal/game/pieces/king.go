package pieces

type King struct {
	IsAlive bool
	HasMove bool
	CommonPiece
}

func NewKing(position Position, color Color) *King {
	return &King{
		IsAlive: true,
		HasMove: false,
		CommonPiece: CommonPiece{
			position: position,
			color:    color,
		},
	}
}

var kingOffsets = [8]struct{ row, col int }{
	{-1, -1}, {-1, 0}, {-1, 1},
	{0, -1}, {0, 1},
	{1, -1}, {1, 0}, {1, 1},
}

func (k *King) PossibleMoves(board BoardView) []Position {
	moves := make([]Position, 0, len(kingOffsets))

	for _, o := range kingOffsets {
		target := NewPosition(k.position.Row+o.row, k.CommonPiece.position.Column+o.col)
		if !board.InBounds(target) {
			continue
		}
		if piece, occupied := board.PieceAt(target); occupied && piece.Color() == k.color {
			continue
		}
		moves = append(moves, target)
	}
	return moves
}
