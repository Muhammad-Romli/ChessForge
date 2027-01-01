package pieces

type Bishop struct {
	color    Color
	Location Position
	Common   CommonPiece
}

func NewBishop(position Position, color Color) *Bishop {
	return &Bishop{
		color:    color,
		Location: position,
		Common: CommonPiece{
			position: position,
			color:    color,
		},
	}
}

func (b *Bishop) PossibleMoves(board BoardView) []Position {
	return slideDiagonal(b, board)
}
