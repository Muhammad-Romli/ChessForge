package pieces

type Rook struct {
	IsAlive bool
	HasMove bool
	Common  CommonPiece
}

func NewRook(position Position, color Color) *Rook {
	return &Rook{
		IsAlive: true,
		HasMove: false,
		Common: CommonPiece{
			position: position,
			color:    color,
		},
	}
}

func (r *Rook) PossibleMoves(board BoardView) []Position {
	return slideStraight(r, board)
}
