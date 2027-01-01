package pieces

type Bishop struct {
	color    Color
	Location Position
}

func NewBishop(position Position, color Color) *Bishop {
	return &Bishop{
		color:    color,
		Location: position,
	}
}

func (b *Bishop) PossibleMoves(board BoardView) []Position {
	return slideDiagonal(b, board)
}
