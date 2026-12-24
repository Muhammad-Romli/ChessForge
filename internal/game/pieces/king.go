package pieces

type King struct {
	color    Color
	Location Position
	IsAlive  bool
	HasMove  bool
}

func NewKing(position Position, color Color) *King {
	return &King{
		IsAlive:  true,
		color:    color,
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
		if piece, occupied := board.PieceAt(target); occupied && piece.GetColor() == k.color {
			continue
		}
		moves = append(moves, target)
	}

	return moves
}

func (k *King) Position() Position {
	return k.Location
}

func (k *King) Color() Color {
	return k.color
}
