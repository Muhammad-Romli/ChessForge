package pieces

type Bishop struct {
	color    Color
	Location Position
	CommonPiece
}

func NewBishop(position Position, color Color) *Bishop {
	return &Bishop{
		color:    color,
		Location: position,
		CommonPiece: CommonPiece{
			position: position,
			color:    color,
		},
	}
}

func (b *Bishop) PossibleMoves(board BoardView) []Position {
	return slideDiagonal(b, board)
}
